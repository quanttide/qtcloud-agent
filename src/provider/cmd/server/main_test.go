package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-agent-provider/internal/archive"
	"github.com/quanttide/qtcloud-agent-provider/internal/auth"
	"github.com/quanttide/qtcloud-agent-provider/internal/observability"
	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func setup(t *testing.T) (store.Store, *auth.Authenticator, string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	v, err := auth.NewVerifierFromPEM(string(pub), "", "")
	if err != nil {
		t.Fatal(err)
	}
	authn := auth.New(auth.Config{Verifier: v})
	claims := map[string]any{
		"sub":   "qtcloud-provider",
		"iss":   auth.DefaultServiceIssuer,
		"aud":   auth.DefaultServiceAudience,
		"scope": auth.ScopeProvider,
		"exp":   time.Now().Add(15 * time.Minute).Unix(),
	}
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	token := unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)

	st := store.NewLocalStore(t.TempDir())
	b, err := archive.Seal("v1", map[string][]byte{
		"agents/pi/agent.yaml":         []byte("name: pi\n"),
		"skills/docs-writing/SKILL.md": []byte("---\nname: docs-writing\ndescription: 写技术文档\nsource: quanttide-knowledge\nversion: 1.2.0\n---\n"),
		"loops/daily.md":               []byte("每日巡检\n"),
		"prompts/review.md":            []byte("审查\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := archive.Publish(st, b); err != nil {
		t.Fatal(err)
	}
	if err := st.WriteFile("state/sessions/s-1.json", []byte(`{"id":"s-1","runtimeId":"rt-1","workspace":"ws","title":"对话"}`)); err != nil {
		t.Fatal(err)
	}
	return st, authn, token
}

func TestRoutes(t *testing.T) {
	st, authn, token := setup(t)
	metrics := observability.NewMetrics()
	mux := newMux(st, authn, metrics, func() bool { return true })
	handler := observability.Middleware(mux, nil, metrics)

	cases := []struct {
		path   string
		header string
		value  string
		status int
		note   string
	}{
		{"/healthz", "", "", http.StatusOK, "健康检查"},
		{"/livez", "", "", http.StatusOK, "存活探针"},
		{"/readyz", "", "", http.StatusOK, "就绪探针"},
		{"/metrics", "", "", http.StatusOK, "指标端点"},
		{"/agents", "", "", http.StatusUnauthorized, "无凭据 401"},
		{"/agents", "X-Qtcloud-Agent-Token", "dev-token", http.StatusUnauthorized, "旧静态令牌被拒"},
		{"/agents", "Authorization", "Bearer " + token, http.StatusOK, "服务 JWT 可读"},
		{"/skills", "Authorization", "Bearer " + token, http.StatusOK, "服务 JWT 可读"},
		{"/sessions", "Authorization", "Bearer " + token, http.StatusOK, "服务 JWT 可读"},
		{"/api/agents", "Authorization", "Bearer " + token, http.StatusNotFound, "旧 /api 前缀已下线"},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, c.path, nil)
		if c.header != "" {
			req.Header.Set(c.header, c.value)
		}
		// 带租户头（即便非法）也不校验、不报错。
		req.Header.Set("X-Qtcloud-Tenant", "Bad/Name")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != c.status {
			t.Errorf("%s %s: status=%d, 期望 %d（%s）", c.path, c.header, rec.Code, c.status, c.note)
		}
		if rec.Header().Get("X-Trace-Id") == "" {
			t.Errorf("%s 缺 X-Trace-Id 头", c.path)
		}
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(rec.Body.String(), "qtcloud_agent_requests_total") {
		t.Errorf("指标缺请求计数：%s", rec.Body.String())
	}
}

func TestUnconfiguredAndNotReady(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	mux := newMux(st, auth.New(auth.Config{}), nil, func() bool { return false })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/agents", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("未配置鉴权 status = %d, 期望 503", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("依赖不可用时就绪 status = %d, 期望 503", rec.Code)
	}
}

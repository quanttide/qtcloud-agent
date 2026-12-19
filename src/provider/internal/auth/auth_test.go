package auth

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
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServiceToken(t *testing.T) {
	a := New(Config{LegacyToken: "secret-token", DefaultTenant: "default"})

	r := httptest.NewRequest(http.MethodGet, "/agents", nil)
	r.Header.Set("X-Qtcloud-Agent-Token", "secret-token")
	p, status, _, _ := a.Authenticate(r)
	if status != 0 || p == nil || p.Tenant != "default" {
		t.Fatalf("合法服务令牌应通过，得到 status=%d p=%+v", status, p)
	}

	r = httptest.NewRequest(http.MethodGet, "/agents", nil)
	r.Header.Set("X-Qtcloud-Agent-Token", "wrong")
	if _, status, _, _ := a.Authenticate(r); status != http.StatusUnauthorized {
		t.Errorf("错误令牌 status = %d, 期望 401", status)
	}

	r = httptest.NewRequest(http.MethodGet, "/agents", nil)
	if _, status, _, _ := a.Authenticate(r); status != http.StatusUnauthorized {
		t.Errorf("缺少凭据 status = %d, 期望 401", status)
	}

	r = httptest.NewRequest(http.MethodGet, "/agents", nil)
	r.Header.Set("X-Qtcloud-Agent-Token", "secret-token")
	r.Header.Set("X-Qtcloud-Tenant", "Bad/Name")
	if _, status, _, _ := a.Authenticate(r); status != http.StatusBadRequest {
		t.Errorf("非法租户名 status = %d, 期望 400", status)
	}

	if _, status, _, _ := New(Config{DefaultTenant: "default"}).Authenticate(httptest.NewRequest(http.MethodGet, "/agents", nil)); status != http.StatusServiceUnavailable {
		t.Errorf("未配置鉴权 status = %d, 期望 503", status)
	}
}

func testKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "pub.pem")
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return priv, path
}

func sign(t *testing.T, priv *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestJWT(t *testing.T) {
	priv, path := testKey(t)
	v, err := NewVerifier(path, "", "")
	if err != nil {
		t.Fatal(err)
	}
	good := sign(t, priv, map[string]any{"sub": "u1", "exp": time.Now().Add(time.Hour).Unix()})
	if c, err := v.Verify(good); err != nil || c.Sub != "u1" {
		t.Fatalf("合法 JWT 应通过：%v", err)
	}
	expired := sign(t, priv, map[string]any{"sub": "u1", "exp": time.Now().Add(-time.Minute).Unix()})
	if _, err := v.Verify(expired); err == nil {
		t.Error("过期 JWT 应被拒绝")
	}
	parts := strings.Split(good, ".")
	otherPayload, _ := json.Marshal(map[string]any{"sub": "u2", "exp": time.Now().Add(time.Hour).Unix()})
	tampered := parts[0] + "." + base64.RawURLEncoding.EncodeToString(otherPayload) + "." + parts[2]
	if _, err := v.Verify(tampered); err == nil {
		t.Error("篡改 JWT 应被拒绝")
	}
	if _, err := v.Verify("not-a-jwt"); err == nil {
		t.Error("非法格式应被拒绝")
	}
}

func TestServiceJWT(t *testing.T) {
	priv, path := testKey(t)
	v, err := NewVerifier(path, "", "")
	if err != nil {
		t.Fatal(err)
	}
	a := New(Config{Verifier: v, DefaultTenant: "default"})

	claims := map[string]any{
		"iss":   DefaultServiceIssuer,
		"sub":   "qtcloud-provider",
		"aud":   DefaultServiceAudience,
		"scope": ScopeProvider,
		"exp":   time.Now().Add(15 * time.Minute).Unix(),
	}
	r := httptest.NewRequest(http.MethodGet, "/agents", nil)
	r.Header.Set("Authorization", "Bearer "+sign(t, priv, claims))
	r.Header.Set(TenantHeader, "t1")
	p, status, _, _ := a.Authenticate(r)
	if status != 0 || p == nil || p.Kind != "service" || p.Tenant != "t1" {
		t.Fatalf("合法服务 JWT 应通过，得到 status=%d p=%+v", status, p)
	}

	// audience 不符
	claims["aud"] = "qtcloud-work"
	if _, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims))); status != http.StatusUnauthorized {
		t.Errorf("audience 不符应 401，得到 %d", status)
	}

	// iss 不符
	claims["aud"] = DefaultServiceAudience
	claims["iss"] = "https://evil.example"
	if _, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims))); status != http.StatusUnauthorized {
		t.Errorf("iss 不符应 401，得到 %d", status)
	}

	// scope 不符（按用户主体处理，未配置租户表）
	delete(claims, "iss")
	claims["scope"] = "work:provider"
	if _, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims))); status != http.StatusUnauthorized {
		t.Errorf("scope 不符应 401，得到 %d", status)
	}

	// 过期
	claims["scope"] = ScopeProvider
	claims["iss"] = DefaultServiceIssuer
	claims["exp"] = time.Now().Add(-time.Minute).Unix()
	if _, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims))); status != http.StatusUnauthorized {
		t.Errorf("过期服务 JWT 应 401，得到 %d", status)
	}
}

func bearerWith(token string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/agents", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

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
	"testing"
	"time"
)

func testKey(t *testing.T) (*rsa.PrivateKey, *Verifier) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	v, err := NewVerifierFromPEM(string(pub), "", "")
	if err != nil {
		t.Fatal(err)
	}
	return priv, v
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

func bearerWith(token string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/agents", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

func TestUnconfigured(t *testing.T) {
	a := New(Config{})
	if _, status, _, _ := a.Authenticate(httptest.NewRequest(http.MethodGet, "/agents", nil)); status != http.StatusServiceUnavailable {
		t.Errorf("未配置鉴权 status = %d, 期望 503", status)
	}
}

func TestLegacyTokenRejected(t *testing.T) {
	priv, v := testKey(t)
	a := New(Config{Verifier: v})
	r := httptest.NewRequest(http.MethodGet, "/agents", nil)
	r.Header.Set("X-Qtcloud-Agent-Token", "dev-token")
	if _, status, _, _ := a.Authenticate(r); status != http.StatusUnauthorized {
		t.Errorf("旧静态令牌 status = %d, 期望 401", status)
	}
	_ = priv
	r = httptest.NewRequest(http.MethodGet, "/agents", nil)
	if _, status, _, _ := a.Authenticate(r); status != http.StatusUnauthorized {
		t.Errorf("缺少凭据 status = %d, 期望 401", status)
	}
}

func TestServiceJWT(t *testing.T) {
	priv, v := testKey(t)
	a := New(Config{Verifier: v})

	claims := map[string]any{
		"iss":   DefaultServiceIssuer,
		"sub":   "qtcloud-provider",
		"aud":   DefaultServiceAudience,
		"scope": ScopeProvider,
		"exp":   time.Now().Add(15 * time.Minute).Unix(),
	}
	r := bearerWith(sign(t, priv, claims))
	// 带租户头也不校验、不报错，且不因缺租户头回 400/403。
	r.Header.Set("X-Qtcloud-Tenant", "Bad/Name")
	p, status, _, _ := a.Authenticate(r)
	if status != 0 || p == nil || p.Kind != "service" || p.Sub != "qtcloud-provider" {
		t.Fatalf("合法服务 JWT 应通过，得到 status=%d p=%+v", status, p)
	}

	claims["aud"] = "qtcloud-work"
	if _, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims))); status != http.StatusUnauthorized {
		t.Errorf("audience 不符应 401，得到 %d", status)
	}

	claims["aud"] = DefaultServiceAudience
	claims["iss"] = "https://evil.example"
	if _, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims))); status != http.StatusUnauthorized {
		t.Errorf("iss 不符应 401，得到 %d", status)
	}

	claims["iss"] = DefaultServiceIssuer
	claims["exp"] = time.Now().Add(-time.Minute).Unix()
	if _, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims))); status != http.StatusUnauthorized {
		t.Errorf("过期服务 JWT 应 401，得到 %d", status)
	}

	if _, status, _, _ := a.Authenticate(bearerWith("not-a-jwt")); status != http.StatusUnauthorized {
		t.Errorf("非法令牌应 401，得到 %d", status)
	}
}

func TestUserJWT(t *testing.T) {
	priv, v := testKey(t)
	a := New(Config{Verifier: v, UserIssuer: "https://auth.example", UserAudience: "qtcloud-agent"})

	claims := map[string]any{
		"sub": "user-1",
		"iss": "https://auth.example",
		"aud": "qtcloud-agent",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	p, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims)))
	if status != 0 || p == nil || p.Kind != "user" || p.Sub != "user-1" {
		t.Fatalf("合法用户 JWT 应通过，得到 status=%d p=%+v", status, p)
	}

	claims["aud"] = "other"
	if _, status, _, _ := a.Authenticate(bearerWith(sign(t, priv, claims))); status != http.StatusUnauthorized {
		t.Errorf("用户 audience 不符应 401，得到 %d", status)
	}
}

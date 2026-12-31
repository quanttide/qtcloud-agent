// Package auth 提供凭据校验：只认身份云凭据。
//
// 两种凭据，满足其一即可：
//   - 服务 JWT：Authorization: Bearer <token>，身份云服务账号（client_credentials）签发，
//     scope 含 agent:provider、audience qtcloud-agent；
//   - 用户 JWT：Authorization: Bearer <token>，身份云用户令牌，本地 RS256 验签。
//
// v0.1 按单组织运行，不做租户维度：不要求也不校验 X-Qtcloud-Tenant，不读租户归属表。
// 过渡静态令牌已退出（不再接受旧共享密钥头与旧环境变量）。
package auth

import (
	"errors"
	"net/http"
	"strings"
)

var (
	ErrUnauthorized  = errors.New("auth: unauthorized")
	ErrNotConfigured = errors.New("auth: not configured")
)

// 凭据与 scope 常量。
const (
	// ScopeProvider 是服务账号访问本服务所需的 scope。
	ScopeProvider = "agent:provider"
	// DefaultServiceIssuer 是 qtcloud-auth 的 iss。
	DefaultServiceIssuer = "https://api.quanttide.com/qtcloud-auth"
	// DefaultServiceAudience 是本服务的 audience。
	DefaultServiceAudience = "qtcloud-agent"
)

// Principal 是鉴权通过后的调用方身份。
type Principal struct {
	Kind string // "service" | "user"
	Sub  string
	Role string
}

// Config 是鉴权配置。
type Config struct {
	Verifier *Verifier // 身份云公钥校验器；为空时所有请求回 503

	ServiceIssuer   string // 服务 token 的 iss，默认 DefaultServiceIssuer
	ServiceAudience string // 服务 token 的 aud，默认 DefaultServiceAudience
	ServiceScope    string // 服务 token 的 scope，默认 ScopeProvider
	UserIssuer      string // 用户 token 的 iss，为空不校验
	UserAudience    string // 用户 token 的 aud，为空不校验
}

// Authenticator 统一校验服务 JWT 与用户 JWT。
type Authenticator struct {
	cfg Config
}

// New 构造鉴别器。
func New(cfg Config) *Authenticator {
	if strings.TrimSpace(cfg.ServiceIssuer) == "" {
		cfg.ServiceIssuer = DefaultServiceIssuer
	}
	if strings.TrimSpace(cfg.ServiceAudience) == "" {
		cfg.ServiceAudience = DefaultServiceAudience
	}
	if strings.TrimSpace(cfg.ServiceScope) == "" {
		cfg.ServiceScope = ScopeProvider
	}
	return &Authenticator{cfg: cfg}
}

// Configured 报告凭据校验是否就绪（未配置时所有请求回 503）。
func (a *Authenticator) Configured() bool {
	return a != nil && a.cfg.Verifier != nil
}

// Authenticate 返回调用方身份；失败时返回 HTTP 状态、错误码与消息。
func (a *Authenticator) Authenticate(r *http.Request) (*Principal, int, string, string) {
	if !a.Configured() {
		return nil, http.StatusServiceUnavailable, "service_unavailable", "服务未配置鉴权"
	}

	token := bearerToken(r)
	if token == "" {
		return nil, http.StatusUnauthorized, "unauthorized", "缺少 Authorization Bearer 凭据"
	}
	claims, err := a.cfg.Verifier.VerifyRaw(token)
	if err != nil {
		return nil, http.StatusUnauthorized, "unauthorized", "凭据无效或已过期"
	}

	if hasString(claims.Scopes, a.cfg.ServiceScope) {
		if claims.Issuer != a.cfg.ServiceIssuer || !hasString(claims.Audience, a.cfg.ServiceAudience) {
			return nil, http.StatusUnauthorized, "unauthorized", "服务令牌签发方或 audience 不匹配"
		}
		return &Principal{Kind: "service", Sub: claims.Sub, Role: "service"}, 0, "", ""
	}

	if a.cfg.UserIssuer != "" && claims.Issuer != a.cfg.UserIssuer {
		return nil, http.StatusUnauthorized, "unauthorized", "用户令牌签发方不匹配"
	}
	if a.cfg.UserAudience != "" && !hasString(claims.Audience, a.cfg.UserAudience) {
		return nil, http.StatusUnauthorized, "unauthorized", "用户令牌 audience 不匹配"
	}
	return &Principal{Kind: "user", Sub: claims.Sub, Role: "member"}, 0, "", ""
}

func bearerToken(r *http.Request) string {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(h) > 7 && strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func hasString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

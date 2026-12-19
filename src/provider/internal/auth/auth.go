// Package auth 提供凭据校验与租户解析。
//
// 两种凭据：
//   - 服务凭据 Authorization: Bearer <qtcloud-auth 服务 JWT>，scope 含 agent:provider，
//     由应用层（qtcloud provider）用服务账号换取；租户取 X-Qtcloud-Tenant，缺省用默认租户；
//   - 用户凭据 Authorization: Bearer <用户 JWT>，本地验签后按 tenants/<租户>.json 判定归属与角色。
//
// X-Qtcloud-Agent-Token 静态令牌仅作过渡保留，配置 QTCLOUD_AGENT_TOKEN 时仍接受。
package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

var (
	ErrUnauthorized   = errors.New("auth: unauthorized")
	ErrForbidden      = errors.New("auth: forbidden")
	ErrTenantRequired = errors.New("auth: tenant required")
	ErrNotConfigured  = errors.New("auth: not configured")
)

// 凭据头与 scope。
const (
	// LegacyHeader 是过渡期的静态共享密钥头，已弃用。
	LegacyHeader = "X-Qtcloud-Agent-Token"
	// TenantHeader 是租户选择头。
	TenantHeader = "X-Qtcloud-Tenant"
	// ScopeProvider 是服务账号访问本服务所需的 scope。
	ScopeProvider = "agent:provider"
	// DefaultServiceIssuer 是 qtcloud-auth 的 iss。
	DefaultServiceIssuer = "https://api.quanttide.com/qtcloud-auth"
	// DefaultServiceAudience 是本服务的 audience。
	DefaultServiceAudience = "qtcloud-agent"
)

// Principal 是鉴权通过后的调用方身份。
type Principal struct {
	Kind   string // "service" | "user"
	Sub    string
	Tenant string
	Role   string
}

// TenantMember 是 tenants/<租户>.json 的成员记录。
type TenantMember struct {
	Sub  string `json:"sub"`
	Role string `json:"role"`
}

// TenantRecord 是 tenants/<租户>.json 的结构。
type TenantRecord struct {
	Members []TenantMember `json:"members"`
}

type tenantInfo struct {
	Name string
	Role string
}

// Tenants 读取桶内租户归属表。
type Tenants struct {
	st store.Store
}

func NewTenants(st store.Store) *Tenants { return &Tenants{st: st} }

func (t *Tenants) listForSub(sub string) ([]tenantInfo, error) {
	entries, err := t.st.ListDir("tenants")
	if err != nil {
		return nil, err
	}
	out := make([]tenantInfo, 0)
	for _, e := range entries {
		name := e.Name
		if e.IsDir || !strings.HasSuffix(name, ".json") {
			continue
		}
		cur := strings.TrimSuffix(name, ".json")
		if cur == "" || strings.Contains(cur, "/") {
			continue
		}
		raw, err := t.st.ReadFile("tenants/" + name)
		if err != nil {
			continue
		}
		var rec TenantRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, fmt.Errorf("auth: parse tenants/%s: %w", name, err)
		}
		for _, m := range rec.Members {
			if m.Sub == sub {
				out = append(out, tenantInfo{Name: cur, Role: m.Role})
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (t *Tenants) resolve(sub, header string) (string, string, error) {
	list, err := t.listForSub(sub)
	if err != nil {
		return "", "", err
	}
	if len(list) == 0 {
		return "", "", ErrForbidden
	}
	if header != "" {
		for _, info := range list {
			if info.Name == header {
				return info.Name, info.Role, nil
			}
		}
		return "", "", ErrForbidden
	}
	if len(list) > 1 {
		return "", "", ErrTenantRequired
	}
	return list[0].Name, list[0].Role, nil
}

// Config 是鉴权配置。
type Config struct {
	LegacyToken   string    // 过渡期的静态共享密钥，为空时不接受
	Verifier      *Verifier // 身份云公钥校验器，为空时只认过渡令牌
	Tenants       *Tenants
	DefaultTenant string

	ServiceIssuer   string // 服务 token 的 iss，默认 DefaultServiceIssuer
	ServiceAudience string // 服务 token 的 aud，默认 DefaultServiceAudience
	ServiceScope    string // 服务 token 的 scope，默认 ScopeProvider
	UserIssuer      string // 用户 token 的 iss，为空不校验
	UserAudience    string // 用户 token 的 aud，为空不校验
}

// Authenticator 统一校验服务凭据与用户 JWT。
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

// Authenticate 返回调用方身份；失败时返回 HTTP 状态、错误码与消息。
func (a *Authenticator) Authenticate(r *http.Request) (*Principal, int, string, string) {
	if a == nil || (a.cfg.LegacyToken == "" && a.cfg.Verifier == nil) {
		return nil, http.StatusServiceUnavailable, "service_unavailable", "服务未配置鉴权"
	}

	headerTenant := strings.TrimSpace(r.Header.Get(TenantHeader))
	if headerTenant != "" && !validName(headerTenant) {
		return nil, http.StatusBadRequest, "invalid_request", "租户名不合法"
	}

	if token := strings.TrimSpace(r.Header.Get(LegacyHeader)); token != "" {
		if a.cfg.LegacyToken == "" || !constantTimeEqual(token, a.cfg.LegacyToken) {
			return nil, http.StatusUnauthorized, "unauthorized", "服务令牌无效"
		}
		return a.servicePrincipal(headerTenant), 0, "", ""
	}

	token := bearerToken(r)
	if token == "" {
		return nil, http.StatusUnauthorized, "unauthorized", "缺少 Authorization Bearer 凭据"
	}
	if a.cfg.Verifier == nil {
		return nil, http.StatusUnauthorized, "unauthorized", "服务未配置身份云公钥"
	}
	claims, err := a.cfg.Verifier.VerifyRaw(token)
	if err != nil {
		return nil, http.StatusUnauthorized, "unauthorized", "凭据无效或已过期"
	}

	if hasString(claims.Scopes, a.cfg.ServiceScope) {
		if claims.Issuer != a.cfg.ServiceIssuer || !hasString(claims.Audience, a.cfg.ServiceAudience) {
			return nil, http.StatusUnauthorized, "unauthorized", "服务令牌签发方或 audience 不匹配"
		}
		return a.servicePrincipal(headerTenant), 0, "", ""
	}

	if a.cfg.UserIssuer != "" && claims.Issuer != a.cfg.UserIssuer {
		return nil, http.StatusUnauthorized, "unauthorized", "用户令牌签发方不匹配"
	}
	if a.cfg.UserAudience != "" && !hasString(claims.Audience, a.cfg.UserAudience) {
		return nil, http.StatusUnauthorized, "unauthorized", "用户令牌 audience 不匹配"
	}
	if a.cfg.Tenants == nil {
		return nil, http.StatusUnauthorized, "unauthorized", "服务未配置租户表"
	}
	tenant, role, err := a.cfg.Tenants.resolve(claims.Sub, headerTenant)
	switch {
	case errors.Is(err, ErrTenantRequired):
		return nil, http.StatusBadRequest, "tenant_required", "凭据对应多个租户，请携带 X-Qtcloud-Tenant"
	case errors.Is(err, ErrForbidden):
		return nil, http.StatusForbidden, "forbidden", "无权访问该租户"
	case err != nil:
		return nil, http.StatusInternalServerError, "internal_error", "租户解析失败"
	}
	return &Principal{Kind: "user", Sub: claims.Sub, Tenant: tenant, Role: role}, 0, "", ""
}

func (a *Authenticator) servicePrincipal(headerTenant string) *Principal {
	tenant := headerTenant
	if tenant == "" {
		tenant = a.cfg.DefaultTenant
	}
	return &Principal{Kind: "service", Tenant: tenant, Role: "service"}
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

func validName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
			return false
		}
	}
	return true
}

func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

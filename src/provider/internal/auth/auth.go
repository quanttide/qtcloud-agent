// Package auth 提供凭据校验与租户解析。
//
// 两种凭据：
//   - 服务令牌 X-Qtcloud-Agent-Token（应用层调用本服务时使用）；
//   - 用户凭据 Authorization: Bearer <JWT>，本地验签后按 tenants/<租户>.json 判定归属与角色。
package auth

import (
	"crypto/subtle"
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

// Authenticator 统一校验服务令牌与用户 JWT。
type Authenticator struct {
	ServiceToken  string
	Verifier      *Verifier
	Tenants       *Tenants
	DefaultTenant string
}

func New(serviceToken string, verifier *Verifier, tenants *Tenants, defaultTenant string) *Authenticator {
	return &Authenticator{
		ServiceToken:  serviceToken,
		Verifier:      verifier,
		Tenants:       tenants,
		DefaultTenant: defaultTenant,
	}
}

// Authenticate 返回调用方身份；失败时返回 HTTP 状态、错误码与消息。
func (a *Authenticator) Authenticate(r *http.Request) (*Principal, int, string, string) {
	if a == nil || (a.ServiceToken == "" && a.Verifier == nil) {
		return nil, http.StatusServiceUnavailable, "service_unavailable", "服务未配置鉴权"
	}

	headerTenant := strings.TrimSpace(r.Header.Get("X-Qtcloud-Tenant"))
	if headerTenant != "" && !validName(headerTenant) {
		return nil, http.StatusBadRequest, "invalid_request", "租户名不合法"
	}

	if token := strings.TrimSpace(r.Header.Get("X-Qtcloud-Agent-Token")); token != "" {
		if a.ServiceToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(a.ServiceToken)) != 1 {
			return nil, http.StatusUnauthorized, "unauthorized", "服务令牌无效"
		}
		tenant := headerTenant
		if tenant == "" {
			tenant = a.DefaultTenant
		}
		return &Principal{Kind: "service", Tenant: tenant, Role: "service"}, 0, "", ""
	}

	token := bearerToken(r)
	if token == "" {
		return nil, http.StatusUnauthorized, "unauthorized", "缺少凭据"
	}
	if a.Verifier == nil {
		return nil, http.StatusUnauthorized, "unauthorized", "服务未配置身份云公钥"
	}
	claims, err := a.Verifier.Verify(token)
	if err != nil {
		return nil, http.StatusUnauthorized, "unauthorized", "凭据无效或已过期"
	}
	if a.Tenants == nil {
		return nil, http.StatusUnauthorized, "unauthorized", "服务未配置租户表"
	}
	tenant, role, err := a.Tenants.resolve(claims.Sub, headerTenant)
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

func bearerToken(r *http.Request) string {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(h) > 7 && strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func validName(name string) bool {
	if name == "" {
		return false
	}
	for i, c := range name {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' {
			if i == 0 && c == '-' {
				return false
			}
			continue
		}
		return false
	}
	return true
}

// Package config 读取环境变量配置。
package config

import (
	"os"

	"github.com/quanttide/qtcloud-agent-provider/internal/auth"
)

// Config 是 provider 的运行配置。
// v0.1 按单组织运行，不做租户维度：没有默认租户与租户头相关配置。
type Config struct {
	Addr        string // QTCLOUD_AGENT_ADDR，默认 :8080
	Root        string // QTCLOUD_AGENT_ROOT，对象存储前缀根（档案包 archives/、状态 state/）
	StoreDriver string // QTCLOUD_AGENT_STORE： oss | local（默认）

	AuthPublicKeyPath   string // QTCLOUD_AGENT_AUTH_PUBLIC_KEY
	AuthPublicKeyPEM    string // QTCLOUD_AGENT_AUTH_PUBLIC_KEY_PEM（PEM 内容，容器部署用）
	AuthJWKSURL         string // QTCLOUD_AGENT_AUTH_JWKS_URL
	AuthIssuer          string // QTCLOUD_AGENT_AUTH_ISSUER，用户 token 的 iss，留空不校验
	AuthAudience        string // QTCLOUD_AGENT_AUTH_AUDIENCE，用户 token 的 aud，留空不校验
	AuthServiceIssuer   string // QTCLOUD_AGENT_AUTH_SERVICE_ISSUER，服务 token 的 iss
	AuthServiceAudience string // QTCLOUD_AGENT_AUTH_SERVICE_AUDIENCE，服务 token 的 aud
	AuthServiceScope    string // QTCLOUD_AGENT_AUTH_SERVICE_SCOPE，服务 token 的 scope
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Load 读取环境变量并填默认值。
func Load() Config {
	return Config{
		Addr:                getenv("QTCLOUD_AGENT_ADDR", ":8080"),
		Root:                getenv("QTCLOUD_AGENT_ROOT", "data/agent"),
		StoreDriver:         getenv("QTCLOUD_AGENT_STORE", "local"),
		AuthPublicKeyPath:   os.Getenv("QTCLOUD_AGENT_AUTH_PUBLIC_KEY"),
		AuthPublicKeyPEM:    os.Getenv("QTCLOUD_AGENT_AUTH_PUBLIC_KEY_PEM"),
		AuthJWKSURL:         os.Getenv("QTCLOUD_AGENT_AUTH_JWKS_URL"),
		AuthIssuer:          os.Getenv("QTCLOUD_AGENT_AUTH_ISSUER"),
		AuthAudience:        os.Getenv("QTCLOUD_AGENT_AUTH_AUDIENCE"),
		AuthServiceIssuer:   getenv("QTCLOUD_AGENT_AUTH_SERVICE_ISSUER", auth.DefaultServiceIssuer),
		AuthServiceAudience: getenv("QTCLOUD_AGENT_AUTH_SERVICE_AUDIENCE", auth.DefaultServiceAudience),
		AuthServiceScope:    getenv("QTCLOUD_AGENT_AUTH_SERVICE_SCOPE", auth.ScopeProvider),
	}
}

// Package config 读取环境变量配置。
package config

import (
	"os"

	"github.com/quanttide/qtcloud-agent-provider/internal/auth"
)

// Config 是 provider 的运行配置。
type Config struct {
	Addr          string // QTCLOUD_AGENT_ADDR，默认 :8080
	Root          string // QTCLOUD_AGENT_ROOT，默认 data/profile（租户目录的父级）
	DefaultTenant string // QTCLOUD_AGENT_TENANT，默认 default
	StoreDriver   string // QTCLOUD_AGENT_STORE： oss | local（默认）

	ServiceToken        string // QTCLOUD_AGENT_TOKEN，过渡期静态令牌，已弃用
	AuthPublicKeyPath   string // QTCLOUD_AGENT_AUTH_PUBLIC_KEY
	AuthPublicKeyPEM    string // QTCLOUD_AGENT_AUTH_PUBLIC_KEY_PEM（PEM 内容，容器部署用）
	AuthJWKSURL         string // QTCLOUD_AGENT_AUTH_JWKS_URL
	AuthIssuer          string // QTCLOUD_AGENT_AUTH_ISSUER，用户 token 的 iss，留空不校验
	AuthAudience        string // QTCLOUD_AGENT_AUTH_AUDIENCE，用户 token 的 aud，留空不校验
	AuthServiceIssuer   string // QTCLOUD_AGENT_AUTH_SERVICE_ISSUER，服务 token 的 iss
	AuthServiceAudience string // QTCLOUD_AGENT_AUTH_SERVICE_AUDIENCE，服务 token 的 aud
	AuthServiceScope    string // QTCLOUD_AGENT_AUTH_SERVICE_SCOPE，服务 token 的 scope

	DSHHome string // DSH_HOME，默认 ~/.dsh
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Load 读取环境变量并填默认值。
func Load() Config {
	home, _ := os.UserHomeDir()
	return Config{
		Addr:                getenv("QTCLOUD_AGENT_ADDR", ":8080"),
		Root:                getenv("QTCLOUD_AGENT_ROOT", "data/profile"),
		DefaultTenant:       getenv("QTCLOUD_AGENT_TENANT", "default"),
		StoreDriver:         getenv("QTCLOUD_AGENT_STORE", "local"),
		ServiceToken:        os.Getenv("QTCLOUD_AGENT_TOKEN"),
		AuthPublicKeyPath:   os.Getenv("QTCLOUD_AGENT_AUTH_PUBLIC_KEY"),
		AuthPublicKeyPEM:    os.Getenv("QTCLOUD_AGENT_AUTH_PUBLIC_KEY_PEM"),
		AuthJWKSURL:         os.Getenv("QTCLOUD_AGENT_AUTH_JWKS_URL"),
		AuthIssuer:          os.Getenv("QTCLOUD_AGENT_AUTH_ISSUER"),
		AuthAudience:        os.Getenv("QTCLOUD_AGENT_AUTH_AUDIENCE"),
		AuthServiceIssuer:   getenv("QTCLOUD_AGENT_AUTH_SERVICE_ISSUER", auth.DefaultServiceIssuer),
		AuthServiceAudience: getenv("QTCLOUD_AGENT_AUTH_SERVICE_AUDIENCE", auth.DefaultServiceAudience),
		AuthServiceScope:    getenv("QTCLOUD_AGENT_AUTH_SERVICE_SCOPE", auth.ScopeProvider),
		DSHHome:             getenv("DSH_HOME", home+"/.dsh"),
	}
}

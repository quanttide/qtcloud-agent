// Package config 读取环境变量配置。
package config

import "os"

// Config 是 provider 的运行配置。
type Config struct {
	Addr          string // QTCLOUD_AGENT_ADDR，默认 :8080
	Root          string // QTCLOUD_AGENT_ROOT，默认 data/profile（租户目录的父级）
	DefaultTenant string // QTCLOUD_AGENT_TENANT，默认 default
	StoreDriver   string // QTCLOUD_AGENT_STORE： oss | local（默认）

	ServiceToken      string // QTCLOUD_AGENT_TOKEN
	AuthPublicKeyPath string // QTCLOUD_AGENT_AUTH_PUBLIC_KEY
	AuthJWKSURL       string // QTCLOUD_AGENT_AUTH_JWKS_URL
	AuthIssuer        string // QTCLOUD_AGENT_AUTH_ISSUER
	AuthAudience      string // QTCLOUD_AGENT_AUTH_AUDIENCE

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
		Addr:              getenv("QTCLOUD_AGENT_ADDR", ":8080"),
		Root:              getenv("QTCLOUD_AGENT_ROOT", "data/profile"),
		DefaultTenant:     getenv("QTCLOUD_AGENT_TENANT", "default"),
		StoreDriver:       getenv("QTCLOUD_AGENT_STORE", "local"),
		ServiceToken:      os.Getenv("QTCLOUD_AGENT_TOKEN"),
		AuthPublicKeyPath: os.Getenv("QTCLOUD_AGENT_AUTH_PUBLIC_KEY"),
		AuthJWKSURL:       os.Getenv("QTCLOUD_AGENT_AUTH_JWKS_URL"),
		AuthIssuer:        os.Getenv("QTCLOUD_AGENT_AUTH_ISSUER"),
		AuthAudience:      os.Getenv("QTCLOUD_AGENT_AUTH_AUDIENCE"),
		DSHHome:           getenv("DSH_HOME", home+"/.dsh"),
	}
}

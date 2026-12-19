// qtcloud-agent provider：量潮智能体云服务端（注册中心对照 + 技能清单 + 会话清单）
//
// 路径：GET /agents、GET /skills、GET /sessions、GET /healthz。
// 数据：agents 与 skills 按租户取用（<tenant>/…），会话按 DSH 数据目录读取。
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/quanttide/qtcloud-agent-provider/internal/agent"
	"github.com/quanttide/qtcloud-agent-provider/internal/auth"
	"github.com/quanttide/qtcloud-agent-provider/internal/config"
	"github.com/quanttide/qtcloud-agent-provider/internal/session"
	"github.com/quanttide/qtcloud-agent-provider/internal/skill"
	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func main() {
	cfg := config.Load()

	st, sessionStore, err := openStores(cfg)
	if err != nil {
		log.Fatalf("数据源初始化失败：%v", err)
	}
	verifier, err := newVerifier(cfg)
	if err != nil {
		log.Fatalf("身份云校验器初始化失败：%v", err)
	}
	authn := auth.New(auth.Config{
		LegacyToken:     cfg.ServiceToken,
		Verifier:        verifier,
		Tenants:         auth.NewTenants(st),
		DefaultTenant:   cfg.DefaultTenant,
		ServiceIssuer:   cfg.AuthServiceIssuer,
		ServiceAudience: cfg.AuthServiceAudience,
		ServiceScope:    cfg.AuthServiceScope,
		UserIssuer:      cfg.AuthIssuer,
		UserAudience:    cfg.AuthAudience,
	})
	if cfg.ServiceToken == "" && verifier == nil {
		log.Printf("警告：未配置服务令牌与身份云公钥，所有请求将回 503")
	}

	mux := newMux(st, sessionStore, authn)

	log.Printf("qtcloud-agent provider listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, mux); err != nil {
		log.Fatal(err)
	}
}

func newMux(st, sessionStore store.Store, authn *auth.Authenticator) *http.ServeMux {
	agentH := agent.NewHandler(st)
	skillH := skill.NewHandler(st)
	sessionH := session.NewHandler(session.NewRepository(sessionStore))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /agents", guard(authn, func(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
		agentH.ListAll(w, r, p.Tenant)
	}))
	mux.HandleFunc("GET /skills", guard(authn, func(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
		skillH.ListAll(w, r, p.Tenant)
	}))
	mux.HandleFunc("GET /sessions", guard(authn, func(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
		sessionH.ListAll(w, r)
	}))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return mux
}

func openStores(cfg config.Config) (store.Store, store.Store, error) {
	if cfg.StoreDriver == "oss" {
		ossStore, err := store.NewOSSStoreFromEnv()
		if err != nil {
			return nil, nil, err
		}
		log.Printf("数据源：OSS")
		return ossStore, ossStore, nil
	}
	log.Printf("数据源：本地（root=%s, dsh=%s）", cfg.Root, cfg.DSHHome)
	return store.NewLocalStore(cfg.Root), store.NewLocalStore(cfg.DSHHome), nil
}

func newVerifier(cfg config.Config) (*auth.Verifier, error) {
	if cfg.AuthPublicKeyPEM != "" {
		return auth.NewVerifierFromPEM(cfg.AuthPublicKeyPEM, "", "")
	}
	if cfg.AuthPublicKeyPath == "" {
		return nil, nil
	}
	return auth.NewVerifier(cfg.AuthPublicKeyPath, "", "")
}

func guard(a *auth.Authenticator, next func(http.ResponseWriter, *http.Request, *auth.Principal)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, status, code, message := a.Authenticate(r)
		if status != 0 {
			writeJSON(w, status, map[string]any{
				"error": map[string]string{"code": code, "message": message},
			})
			return
		}
		next(w, r, p)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

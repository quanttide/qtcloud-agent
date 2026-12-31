// qtcloud-agent provider：量潮智能体云控制面（Go）。
//
// 路径：GET /agents、GET /skills、GET /sessions（读组织档案正本与会话归档正本）、
// GET /healthz、GET /livez、GET /readyz、GET /metrics。
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/quanttide/qtcloud-agent-provider/internal/agent"
	"github.com/quanttide/qtcloud-agent-provider/internal/auth"
	"github.com/quanttide/qtcloud-agent-provider/internal/config"
	"github.com/quanttide/qtcloud-agent-provider/internal/observability"
	"github.com/quanttide/qtcloud-agent-provider/internal/session"
	"github.com/quanttide/qtcloud-agent-provider/internal/skill"
	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func main() {
	cfg := config.Load()

	st, err := openStore(cfg)
	if err != nil {
		log.Fatalf("数据源初始化失败：%v", err)
	}
	verifier, err := newVerifier(cfg)
	if err != nil {
		log.Fatalf("身份云校验器初始化失败：%v", err)
	}
	authn := auth.New(auth.Config{
		Verifier:        verifier,
		ServiceIssuer:   cfg.AuthServiceIssuer,
		ServiceAudience: cfg.AuthServiceAudience,
		ServiceScope:    cfg.AuthServiceScope,
		UserIssuer:      cfg.AuthIssuer,
		UserAudience:    cfg.AuthAudience,
	})
	if !authn.Configured() {
		log.Printf("警告：未配置身份云公钥，所有受保护请求将回 503")
	}

	metrics := observability.NewMetrics()
	logger := observability.NewLogger(nil)
	ready := func() bool {
		if !authn.Configured() {
			return false
		}
		_, err := st.ListDir("state")
		return err == nil
	}
	handler := observability.Middleware(newMux(st, authn, metrics, ready), logger, metrics)

	log.Printf("qtcloud-agent provider listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatal(err)
	}
}

func newMux(st store.Store, authn *auth.Authenticator, metrics *observability.Metrics, ready func() bool) *http.ServeMux {
	agentH := agent.NewHandler(st)
	skillH := skill.NewHandler(st)
	sessionH := session.NewHandler(session.NewRepository(st))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /agents", guard(authn, func(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
		agentH.ListAll(w, r)
	}))
	mux.HandleFunc("GET /skills", guard(authn, func(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
		skillH.ListAll(w, r)
	}))
	mux.HandleFunc("GET /sessions", guard(authn, func(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
		sessionH.ListAll(w, r)
	}))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if ready == nil || !ready() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if metrics != nil {
			_, _ = w.Write([]byte(metrics.Render()))
		}
	})
	return mux
}

func openStore(cfg config.Config) (store.Store, error) {
	if cfg.StoreDriver == "oss" {
		ossStore, err := store.NewOSSStoreFromEnv()
		if err != nil {
			return nil, err
		}
		log.Printf("数据源：OSS")
		return ossStore, nil
	}
	log.Printf("数据源：本地（root=%s）", cfg.Root)
	return store.NewLocalStore(cfg.Root), nil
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

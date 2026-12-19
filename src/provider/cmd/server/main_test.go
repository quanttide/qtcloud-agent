package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quanttide/qtcloud-agent-provider/internal/auth"
	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func TestRoutes(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	authn := auth.New(auth.Config{LegacyToken: "dev-token", DefaultTenant: "default"})
	mux := newMux(st, st, authn)

	cases := []struct {
		path    string
		token   string
		status  int
		comment string
	}{
		{"/healthz", "", http.StatusOK, "健康检查不需要凭据"},
		{"/agents", "", http.StatusUnauthorized, "缺少凭据回 401"},
		{"/agents", "dev-token", http.StatusOK, "服务令牌可读智能体清单"},
		{"/skills", "dev-token", http.StatusOK, "服务令牌可读技能清单"},
		{"/sessions", "dev-token", http.StatusOK, "会话清单保留"},
		{"/api/agents", "dev-token", http.StatusNotFound, "旧 /api 前缀已下线"},
	}

	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, c.path, nil)
		if c.token != "" {
			req.Header.Set("X-Qtcloud-Agent-Token", c.token)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != c.status {
			t.Errorf("%s %s: status=%d, 期望 %d（%s）", c.path, c.token, rec.Code, c.status, c.comment)
		}
	}
}

func TestUnconfiguredAuth(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	mux := newMux(st, st, auth.New(auth.Config{DefaultTenant: "default"}))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/agents", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("未配置鉴权 status = %d, 期望 503", rec.Code)
	}
}

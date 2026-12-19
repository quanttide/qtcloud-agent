package agent

import (
	"encoding/json"
	"net/http"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

// Handler 智能体 HTTP 处理器
type Handler struct {
	st store.Store
}

// NewHandler 创建处理器
func NewHandler(st store.Store) *Handler {
	return &Handler{st: st}
}

// ListAll 处理 GET /agents
func (h *Handler) ListAll(w http.ResponseWriter, r *http.Request, tenant string) {
	agents, err := NewRepository(h.st, tenant).ListAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "registry_unavailable", "注册中心读取失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": agents})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, errorCode, message string) {
	writeJSON(w, code, map[string]any{
		"error": map[string]string{"code": errorCode, "message": message},
	})
}

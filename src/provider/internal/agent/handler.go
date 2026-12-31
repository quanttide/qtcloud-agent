// Package agent 提供 GET /agents：按组织档案正本（版本化不可变档案包）列已落地 agents。
//
// 不再做「注册中心 vs 本机配置对照」（该能力归 CLI 本地模式 registry status），
// 也不读本机目录或可变桶目录。
package agent

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-agent-provider/internal/archive"
	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

// Item 是一条已落地的 agent。
type Item struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
	Files  int    `json:"files"`
}

// Handler 智能体 HTTP 处理器。
type Handler struct {
	st store.Store
}

// NewHandler 创建处理器。
func NewHandler(st store.Store) *Handler {
	return &Handler{st: st}
}

// ListAll 处理 GET /agents：读当前生效档案包里的 agents。
func (h *Handler) ListAll(w http.ResponseWriter, r *http.Request) {
	b, err := archive.Latest(h.st)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "archive_unavailable", "组织档案正本不可用")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version": b.Metadata.Version,
		"digest":  b.Metadata.Digest,
		"agents":  list(b),
	})
}

func list(b *archive.Bundle) []Item {
	byName := map[string]map[string][]byte{}
	for p, data := range b.Files {
		rest, ok := strings.CutPrefix(p, "agents/")
		if !ok {
			continue
		}
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) < 2 {
			continue
		}
		if byName[parts[0]] == nil {
			byName[parts[0]] = map[string][]byte{}
		}
		byName[parts[0]][parts[1]] = data
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	items := make([]Item, 0, len(names))
	for _, name := range names {
		files := byName[name]
		items = append(items, Item{Name: name, Digest: archive.DigestFiles(files), Files: len(files)})
	}
	return items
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

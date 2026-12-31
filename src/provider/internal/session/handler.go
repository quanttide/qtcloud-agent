package session

import (
	"encoding/json"
	"net/http"
	"sort"
)

// Item 是返回给调用方的会话条目。
type Item struct {
	ID           string `json:"id"`
	RuntimeID    string `json:"runtimeId,omitempty"`
	Workspace    string `json:"workspace,omitempty"`
	Title        string `json:"title,omitempty"`
	MessageCount int    `json:"messageCount,omitempty"`
	ArchivedAt   string `json:"archivedAt,omitempty"`
}

// Group 按工作区分组的会话。
type Group struct {
	Workspace     string `json:"workspace"`
	TotalSessions int    `json:"totalSessions"`
	Items         []Item `json:"items"`
}

// Handler 会话 HTTP 处理器。
type Handler struct {
	repo *Repository
}

// NewHandler 创建处理器。
func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// ListAll 处理 GET /sessions：读会话归档正本。
func (h *Handler) ListAll(w http.ResponseWriter, r *http.Request) {
	records, err := h.repo.ListAll()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "archive_unavailable", "会话归档不可用")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"total":  len(records),
		"groups": groupByWorkspace(records),
	})
}

func groupByWorkspace(records []Record) []Group {
	byWS := map[string][]Item{}
	for _, rec := range records {
		item := Item{
			ID: rec.ID, RuntimeID: rec.RuntimeID, Workspace: rec.Workspace,
			Title: rec.Title, MessageCount: rec.MessageCount, ArchivedAt: rec.ArchivedAt,
		}
		byWS[rec.Workspace] = append(byWS[rec.Workspace], item)
	}
	keys := make([]string, 0, len(byWS))
	for k := range byWS {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	groups := make([]Group, 0, len(keys))
	for _, k := range keys {
		items := byWS[k]
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		groups = append(groups, Group{Workspace: k, TotalSessions: len(items), Items: items})
	}
	return groups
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

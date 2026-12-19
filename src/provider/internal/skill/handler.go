// Package skill 提供技能清单（读取 <tenant>/skills 下的 SKILL.md 摘要）。
package skill

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

// Item 是一条技能登记。
type Item struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Handler 技能 HTTP 处理器
type Handler struct {
	st store.Store
}

func NewHandler(st store.Store) *Handler { return &Handler{st: st} }

// ListAll 处理 GET /skills
func (h *Handler) ListAll(w http.ResponseWriter, r *http.Request, tenant string) {
	items, err := list(h.st, tenant)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "skills_unavailable", "技能清单读取失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"skills": items})
}

func list(st store.Store, tenant string) ([]Item, error) {
	entries, err := st.ListDir(tenant + "/skills")
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir {
			continue
		}
		item := Item{Name: e.Name}
		if raw, err := st.ReadFile(tenant + "/skills/" + e.Name + "/SKILL.md"); err == nil {
			item.Description = frontmatterDescription(string(raw))
		}
		items = append(items, item)
	}
	return items, nil
}

// frontmatterDescription 从 SKILL.md 的 YAML frontmatter 取 description。
func frontmatterDescription(raw string) string {
	lines := strings.Split(raw, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for _, line := range lines[1:] {
		trim := strings.TrimSpace(line)
		if trim == "---" {
			break
		}
		if strings.HasPrefix(trim, "description:") {
			return strings.TrimSpace(strings.TrimPrefix(trim, "description:"))
		}
	}
	return ""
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

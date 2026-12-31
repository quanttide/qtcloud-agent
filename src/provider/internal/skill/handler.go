// Package skill 提供 GET /skills：读当前生效档案包里的 skills，带来源与版本钉。
//
// 不再读 <tenant>/skills 可变桶目录。
package skill

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-agent-provider/internal/archive"
	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

// Item 是一条技能登记（含来源与版本钉）。
type Item struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Source      string `json:"source,omitempty"`
	Version     string `json:"version,omitempty"`
	Digest      string `json:"digest"`
}

// Handler 技能 HTTP 处理器。
type Handler struct {
	st store.Store
}

// NewHandler 创建处理器。
func NewHandler(st store.Store) *Handler { return &Handler{st: st} }

// ListAll 处理 GET /skills。
func (h *Handler) ListAll(w http.ResponseWriter, r *http.Request) {
	b, err := archive.Latest(h.st)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "archive_unavailable", "组织档案正本不可用")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version": b.Metadata.Version,
		"digest":  b.Metadata.Digest,
		"skills":  list(b),
	})
}

func list(b *archive.Bundle) []Item {
	byName := map[string]map[string][]byte{}
	for p, data := range b.Files {
		rest, ok := strings.CutPrefix(p, "skills/")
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
		item := Item{Name: name, Digest: archive.DigestFiles(files)}
		if raw, ok := files["SKILL.md"]; ok {
			fm := parseFrontmatter(string(raw))
			if fm["name"] != "" {
				item.Name = fm["name"]
			}
			item.Description = fm["description"]
			item.Source = fm["source"]
			item.Version = fm["version"]
		}
		items = append(items, item)
	}
	return items
}

// parseFrontmatter 读取 SKILL.md 的 YAML frontmatter 的简单标量字段。
func parseFrontmatter(raw string) map[string]string {
	out := map[string]string{}
	lines := strings.Split(raw, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return out
	}
	for _, line := range lines[1:] {
		trim := strings.TrimSpace(line)
		if trim == "---" {
			break
		}
		key, value, ok := strings.Cut(trim, ":")
		if !ok {
			continue
		}
		out[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), "\"'")
	}
	return out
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

// Package session 提供 GET /sessions：读会话归档正本（外置归档 state/sessions）。
//
// 不再直读本机会话目录（~/.dsh、sessions/ 工作区目录）。
package session

import (
	"encoding/json"
	"sort"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

const recordsPrefix = "state/sessions"

// Record 是一条会话归档记录。
type Record struct {
	ID           string `json:"id"`
	RuntimeID    string `json:"runtimeId,omitempty"`
	Workspace    string `json:"workspace,omitempty"`
	Title        string `json:"title,omitempty"`
	MessageCount int    `json:"messageCount,omitempty"`
	ArchivedAt   string `json:"archivedAt,omitempty"`
}

// Repository 会话归档数据访问。
type Repository struct {
	st store.Store
}

// NewRepository 创建仓库。
func NewRepository(st store.Store) *Repository {
	return &Repository{st: st}
}

// ListAll 读取全部归档会话（按 id 升序）。
func (r *Repository) ListAll() ([]Record, error) {
	entries, err := r.st.ListDir(recordsPrefix)
	if err != nil {
		return nil, err
	}
	out := make([]Record, 0, len(entries))
	for _, e := range entries {
		if e.IsDir {
			continue
		}
		raw, err := r.st.ReadFile(recordsPrefix + "/" + e.Name)
		if err != nil {
			continue
		}
		var rec Record
		if err := json.Unmarshal(raw, &rec); err != nil {
			continue
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

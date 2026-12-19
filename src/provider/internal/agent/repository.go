// Package agent 智能体注册中心数据访问（直读文件系统，不依赖 CLI）。
package agent

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

// FileStatus 注册文件状态
type FileStatus string

const (
	StatusOK      FileStatus = "ok"
	StatusDiff    FileStatus = "diff"
	StatusMissing FileStatus = "missing"
	StatusSkip    FileStatus = "skip"
	StatusUnknown FileStatus = "unknown"
)

// File 注册文件条目
type File struct {
	Name      string     `json:"name"`
	Status    FileStatus `json:"status"`
	DiffPaths []string   `json:"diffPaths,omitempty"`
	Reason    string     `json:"reason,omitempty"`
}

// Status 单个 Agent 的状态（注册中心 vs 本地）
type Status struct {
	Name        string `json:"name"`
	LocalDir    string `json:"localDir,omitempty"`
	LocalExists bool   `json:"localExists"`
	Files       []File `json:"files"`
	IssueCount  int    `json:"issueCount"`
}

// Repository 注册中心数据访问
type Repository struct {
	st     store.Store
	tenant string
}

// NewRepository 创建仓库；st 的根是租户目录的父级（如 data/profile），读取 <tenant>/agents
func NewRepository(st store.Store, tenant string) *Repository {
	return &Repository{st: st, tenant: tenant}
}

func (r *Repository) agentsPrefix() string {
	return r.tenant + "/agents"
}

// agentLocalDir 已知 Agent 本地配置目录映射（对齐 CLI agent_local_dir）
func agentLocalDir(name string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	switch name {
	case "zed":
		return filepath.Join(home, ".config/zed")
	case "opencode":
		return filepath.Join(home, ".config/opencode")
	case "hermes":
		return filepath.Join(home, ".hermes")
	}
	return ""
}

func skippedByExtension(name string) bool {
	_, ok := configFormat(name)
	return !ok
}

// ListAll 读取注册中心下所有 Agent 的状态
func (r *Repository) ListAll() ([]Status, error) {
	entries, err := r.st.ListDir(r.agentsPrefix())
	if err != nil {
		return nil, err
	}

	var result []Status
	for _, e := range entries {
		if !e.IsDir {
			continue
		}
		s, err := r.loadAgent(e.Name)
		if err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func (r *Repository) loadAgent(name string) (Status, error) {
	localDir := agentLocalDir(name)
	localExists := localDir != "" && isDir(localDir)

	entries, err := r.st.ListDir(r.agentsPrefix() + "/" + name)
	if err != nil {
		return Status{}, err
	}

	var localEntries []os.DirEntry
	if localExists {
		localEntries, _ = os.ReadDir(localDir)
	}

	var files []File
	issueCount := 0
	for _, e := range entries {
		if e.IsDir {
			continue
		}
		fname := e.Name
		res := r.compareFile(name, fname, localDir, localEntries)
		files = append(files, File{
			Name:      fname,
			Status:    res.Status,
			DiffPaths: res.DiffPaths,
			Reason:    res.Reason,
		})
		if countsAsIssue(res.Status) {
			issueCount++
		}
	}

	return Status{
		Name:        name,
		LocalDir:    localDir,
		LocalExists: localExists,
		Files:       files,
		IssueCount:  issueCount,
	}, nil
}

func countsAsIssue(s FileStatus) bool {
	return s == StatusDiff || s == StatusMissing || s == StatusUnknown
}

func (r *Repository) compareFile(agentName, fname, localDir string, localEntries []os.DirEntry) CompareResult {
	if skippedByExtension(fname) {
		return CompareResult{Status: StatusSkip}
	}
	regData, err := r.st.ReadFile(r.agentsPrefix() + "/" + agentName + "/" + fname)
	if err != nil {
		return CompareResult{Status: StatusUnknown, Reason: "读取注册中心失败：" + err.Error()}
	}
	if localDir == "" {
		return CompareResult{Status: StatusUnknown, Reason: "本机未定义该 agent 的配置目录"}
	}
	localName, localPath := matchLocal(fname, localDir, localEntries)
	if localName == "" {
		return CompareResult{Status: StatusMissing}
	}
	localData, err := os.ReadFile(localPath)
	if err != nil {
		return CompareResult{Status: StatusUnknown, Reason: "读取本机配置失败：" + err.Error()}
	}
	return CompareConfig(fname, regData, localName, localData, true)
}

// matchLocal 同名优先，其次同 stem 同族（.json/.jsonc 一族，.yaml/.yml 一族）
func matchLocal(regName, localDir string, entries []os.DirEntry) (string, string) {
	if p := filepath.Join(localDir, regName); isFile(p) {
		return regName, p
	}
	stem := stemOf(regName)
	family := familyOf(regName)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if stemOf(name) == stem && familyOf(name) == family {
			return name, filepath.Join(localDir, name)
		}
	}
	return "", ""
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

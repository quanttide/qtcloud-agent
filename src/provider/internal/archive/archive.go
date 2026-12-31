// Package archive 组织档案正本：版本化、按 digest 标识的不可变档案包。
//
// 档案包含 metadata.json（结构说明与文件清单）、agents、skills、loops、prompts。
// digest 由包内全部文件（按路径排序）的 SHA-256 计算，卷内路径不可变；
// 包存于对象存储前缀 archives/<digest>/，当前生效包由 archives/current.json 指向。
package archive

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

// Schema 是 metadata.json 的结构标识。
const Schema = "qtcloud-agent-archive/v1"

const (
	metadataFile = "metadata.json"
	currentPath  = "archives/current.json"
)

// ErrInvalid 表示档案包结构或 digest 不合法。
var ErrInvalid = errors.New("archive: invalid")

// ErrImmutable 表示同一 digest 的已发布包内容不一致。
var ErrImmutable = errors.New("archive: immutable violation")

// FileDigest 是包内单个文件的摘要。
type FileDigest struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Metadata 是 metadata.json 的结构。
type Metadata struct {
	Schema  string       `json:"schema"`
	Version string       `json:"version"`
	Digest  string       `json:"digest"`
	Files   []FileDigest `json:"files"`
}

// Bundle 是内存中的档案包。
type Bundle struct {
	Metadata Metadata
	Files    map[string][]byte
}

// Current 是 archives/current.json 的结构（当前生效的版本与 digest）。
type Current struct {
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// DigestFiles 按路径排序对全部文件计算 digest（sha256:<hex>）。
func DigestFiles(files map[string][]byte) string {
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, p := range paths {
		sum := sha256.Sum256(files[p])
		fmt.Fprintf(h, "%s\x00%x\x00%d\n", p, sum, len(files[p]))
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

// Seal 校验文件集合并生成带 metadata.json 的档案包。
func Seal(version string, files map[string][]byte) (*Bundle, error) {
	if strings.TrimSpace(version) == "" {
		return nil, fmt.Errorf("%w: version required", ErrInvalid)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%w: no files", ErrInvalid)
	}
	out := make(map[string][]byte, len(files))
	digests := make([]FileDigest, 0, len(files))
	paths := make([]string, 0, len(files))
	for p := range files {
		if err := validatePath(p); err != nil {
			return nil, err
		}
		if !hasSectionPrefix(p) {
			return nil, fmt.Errorf("%w: unexpected path %s", ErrInvalid, p)
		}
		out[p] = files[p]
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		sum := sha256.Sum256(out[p])
		digests = append(digests, FileDigest{Path: p, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(out[p]))})
	}
	digest := DigestFiles(out)
	md := Metadata{Schema: Schema, Version: strings.TrimSpace(version), Digest: digest, Files: digests}
	raw, err := json.MarshalIndent(md, "", "  ")
	if err != nil {
		return nil, err
	}
	out[metadataFile] = raw
	return &Bundle{Metadata: md, Files: out}, nil
}

func validatePath(p string) error {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "..") || strings.Contains(p, "\\") || p == metadataFile {
		return fmt.Errorf("%w: bad path %q", ErrInvalid, p)
	}
	return nil
}

func hasSectionPrefix(p string) bool {
	for _, prefix := range []string{"agents/", "skills/", "loops/", "prompts/"} {
		if strings.HasPrefix(p, prefix) && len(p) > len(prefix) {
			return true
		}
	}
	return false
}

func dirName(digest string) string {
	return strings.ReplaceAll(digest, ":", "-")
}

// Publish 发布不可变档案包；同 digest 已存在时只允许内容完全一致。
func Publish(st store.Store, b *Bundle) error {
	if b == nil || b.Metadata.Digest == "" {
		return fmt.Errorf("%w: empty bundle", ErrInvalid)
	}
	if got := DigestFiles(withoutMetadata(b)); got != b.Metadata.Digest {
		return fmt.Errorf("%w: digest mismatch", ErrInvalid)
	}
	prefix := "archives/" + dirName(b.Metadata.Digest)
	if entries, err := st.ListDir(prefix); err != nil {
		return err
	} else if len(entries) > 0 {
		existing, err := loadAt(st, prefix, b.Metadata)
		if err != nil {
			return err
		}
		for p, data := range b.Files {
			if string(existing.Files[p]) != string(data) {
				return fmt.Errorf("%w: %s differs", ErrImmutable, p)
			}
		}
		return writeCurrent(st, b.Metadata)
	}
	for p, data := range b.Files {
		if err := st.WriteFile(prefix+"/"+p, data); err != nil {
			return err
		}
	}
	if err := st.WriteFile(prefix+"/"+metadataFile, mustMetaJSON(b.Metadata)); err != nil {
		return err
	}
	return writeCurrent(st, b.Metadata)
}

func mustMetaJSON(md Metadata) []byte {
	raw, _ := json.MarshalIndent(md, "", "  ")
	return raw
}

func withoutMetadata(b *Bundle) map[string][]byte {
	out := make(map[string][]byte, len(b.Files))
	for p, data := range b.Files {
		if p == metadataFile {
			continue
		}
		out[p] = data
	}
	return out
}

func writeCurrent(st store.Store, md Metadata) error {
	raw, _ := json.MarshalIndent(Current{Version: md.Version, Digest: md.Digest}, "", "  ")
	return st.WriteFile(currentPath, raw)
}

// Latest 读取当前生效档案包（按 archives/current.json 指向）。
func Latest(st store.Store) (*Bundle, error) {
	raw, err := st.ReadFile(currentPath)
	if err != nil {
		return nil, err
	}
	var cur Current
	if err := json.Unmarshal(raw, &cur); err != nil {
		return nil, fmt.Errorf("%w: current pointer: %v", ErrInvalid, err)
	}
	return Load(st, cur.Digest)
}

// CurrentPointer 返回当前生效的版本与 digest。
func CurrentPointer(st store.Store) (Current, error) {
	raw, err := st.ReadFile(currentPath)
	if err != nil {
		return Current{}, err
	}
	var cur Current
	if err := json.Unmarshal(raw, &cur); err != nil {
		return Current{}, fmt.Errorf("%w: current pointer: %v", ErrInvalid, err)
	}
	return cur, nil
}

// Load 按 digest 拉取档案包并校验完整性。
func Load(st store.Store, digest string) (*Bundle, error) {
	if !strings.HasPrefix(digest, "sha256:") {
		return nil, fmt.Errorf("%w: digest %q", ErrInvalid, digest)
	}
	prefix := "archives/" + dirName(digest)
	raw, err := st.ReadFile(prefix + "/" + metadataFile)
	if err != nil {
		return nil, err
	}
	var md Metadata
	if err := json.Unmarshal(raw, &md); err != nil {
		return nil, fmt.Errorf("%w: metadata: %v", ErrInvalid, err)
	}
	if md.Schema != Schema || md.Digest != digest {
		return nil, fmt.Errorf("%w: metadata schema/digest", ErrInvalid)
	}
	return loadAt(st, prefix, md)
}

func loadAt(st store.Store, prefix string, md Metadata) (*Bundle, error) {
	files := make(map[string][]byte, len(md.Files))
	for _, f := range md.Files {
		data, err := st.ReadFile(prefix + "/" + f.Path)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != f.SHA256 {
			return nil, fmt.Errorf("%w: %s sha mismatch", ErrInvalid, f.Path)
		}
		files[f.Path] = data
	}
	if DigestFiles(files) != md.Digest {
		return nil, fmt.Errorf("%w: bundle digest mismatch", ErrInvalid)
	}
	metaRaw := mustMetaJSON(md)
	files[metadataFile] = metaRaw
	return &Bundle{Metadata: md, Files: files}, nil
}

// List 列出已发布档案包的元数据（按版本升序）。
func List(st store.Store) ([]Metadata, error) {
	entries, err := st.ListDir("archives")
	if err != nil {
		return nil, err
	}
	out := make([]Metadata, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir || e.Name == "current.json" {
			continue
		}
		raw, err := st.ReadFile("archives/" + e.Name + "/" + metadataFile)
		if err != nil {
			continue
		}
		var md Metadata
		if err := json.Unmarshal(raw, &md); err != nil {
			continue
		}
		out = append(out, md)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

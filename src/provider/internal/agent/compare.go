package agent

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// scalarKind 规范化标量类型
type scalarKind uint8

const (
	kindNull scalarKind = iota
	kindBool
	kindInt
	kindFloat
	kindString
	kindEmptyMap
	kindEmptySeq
)

type scalar struct {
	kind scalarKind
	b    bool
	i    int64
	f    float64
	s    string
}

func numeric(k scalarKind) bool { return k == kindInt || k == kindFloat }

func (a scalar) asFloat() float64 {
	if a.kind == kindInt {
		return float64(a.i)
	}
	return a.f
}

func (a scalar) equal(b scalar) bool {
	if numeric(a.kind) && numeric(b.kind) {
		if a.kind == kindInt && b.kind == kindInt {
			return a.i == b.i
		}
		af, bf := a.asFloat(), b.asFloat()
		if math.IsNaN(af) && math.IsNaN(bf) {
			return true
		}
		return af == bf
	}
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case kindNull, kindEmptyMap, kindEmptySeq:
		return true
	case kindBool:
		return a.b == b.b
	case kindInt:
		return a.i == b.i
	case kindFloat:
		if math.IsNaN(a.f) && math.IsNaN(b.f) {
			return true
		}
		return a.f == b.f
	case kindString:
		return a.s == b.s
	}
	return false
}

// CompareResult 单个文件的对照结果
type CompareResult struct {
	Status    FileStatus
	DiffPaths []string
	Reason    string
}

func configFormat(name string) (string, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".json", ".jsonc":
		return "json", true
	case ".yaml", ".yml":
		return "yaml", true
	}
	return "", false
}

func familyOf(name string) string {
	f, ok := configFormat(name)
	if ok {
		return f
	}
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
}

func stemOf(name string) string {
	ext := filepath.Ext(name)
	return strings.TrimSuffix(name, ext)
}

// CompareConfig 对照一份注册中心配置与本机配置
func CompareConfig(regName string, regData []byte, localName string, localData []byte, localExists bool) CompareResult {
	format, ok := configFormat(regName)
	if !ok {
		return CompareResult{Status: StatusSkip}
	}
	regFlat, err := parseFlat(format, regData)
	if err != nil {
		return CompareResult{Status: StatusUnknown, Reason: "注册中心配置无法解析：" + err.Error()}
	}
	if !localExists {
		return CompareResult{Status: StatusMissing}
	}
	localFormat, ok := configFormat(localName)
	if !ok {
		return CompareResult{Status: StatusUnknown, Reason: "本机文件不是可对照配置"}
	}
	if localFormat != format {
		return CompareResult{Status: StatusUnknown, Reason: "两侧配置格式不同"}
	}
	localFlat, err := parseFlat(localFormat, localData)
	if err != nil {
		return CompareResult{Status: StatusUnknown, Reason: "本机配置无法解析：" + err.Error()}
	}
	paths := diffPaths(regFlat, localFlat)
	if len(paths) == 0 {
		return CompareResult{Status: StatusOK}
	}
	return CompareResult{Status: StatusDiff, DiffPaths: paths}
}

func parseFlat(format string, data []byte) (map[string]scalar, error) {
	if format == "json" {
		return parseJSONFlat(data)
	}
	return parseYAMLFlat(data)
}

func diffPaths(a, b map[string]scalar) []string {
	paths := make([]string, 0)
	for k, av := range a {
		bv, ok := b[k]
		if !ok || !av.equal(bv) {
			paths = append(paths, displayPath(k))
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			paths = append(paths, displayPath(k))
		}
	}
	sort.Strings(paths)
	return paths
}

func displayPath(p string) string {
	if p == "" {
		return "/"
	}
	return p
}

func joinPath(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}

// ---- JSON / JSONC ----

func parseJSONFlat(data []byte) (map[string]scalar, error) {
	cleaned, err := stripJSONC(string(data))
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(cleaned)))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	var rest any
	if err := dec.Decode(&rest); err != io.EOF {
		return nil, errors.New("单个 JSON 值之后仍有内容")
	}
	out := map[string]scalar{}
	flattenJSON(v, "", out)
	return out, nil
}

// stripJSONC 去行注释与尾逗号；字符串内容与转义不参与处理
func stripJSONC(raw string) (string, error) {
	var b strings.Builder
	inString := false
	escaped := false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inString {
			b.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			b.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '/' {
			for i < len(raw) && raw[i] != '\n' {
				i++
			}
			if i < len(raw) {
				b.WriteByte('\n')
			}
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(raw) {
				c2 := raw[j]
				if c2 == ' ' || c2 == '\t' || c2 == '\n' || c2 == '\r' {
					j++
					continue
				}
				break
			}
			if j < len(raw) && (raw[j] == '}' || raw[j] == ']') {
				continue
			}
		}
		b.WriteByte(c)
	}
	if inString {
		return "", errors.New("字符串未闭合")
	}
	return b.String(), nil
}

func flattenJSON(v any, path string, out map[string]scalar) {
	switch t := v.(type) {
	case map[string]any:
		if len(t) == 0 {
			out[path] = scalar{kind: kindEmptyMap}
			return
		}
		for k, val := range t {
			flattenJSON(val, joinPath(path, k), out)
		}
	case []any:
		if len(t) == 0 {
			out[path] = scalar{kind: kindEmptySeq}
			return
		}
		for i, item := range t {
			flattenJSON(item, fmt.Sprintf("%s[%d]", path, i), out)
		}
	case string:
		out[path] = scalar{kind: kindString, s: t}
	case bool:
		out[path] = scalar{kind: kindBool, b: t}
	case nil:
		out[path] = scalar{kind: kindNull}
	case json.Number:
		out[path] = jsonNumberScalar(t)
	default:
		out[path] = scalar{kind: kindString, s: fmt.Sprint(t)}
	}
}

func jsonNumberScalar(n json.Number) scalar {
	s := n.String()
	if strings.ContainsAny(s, ".eE") {
		if f, err := n.Float64(); err == nil {
			return scalar{kind: kindFloat, f: f}
		}
		return scalar{kind: kindString, s: s}
	}
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return scalar{kind: kindInt, i: i}
	}
	if u, err := strconv.ParseUint(s, 10, 64); err == nil {
		return scalar{kind: kindFloat, f: float64(u)}
	}
	return scalar{kind: kindFloat, f: mustFloat(s)}
}

func mustFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// ---- YAML ----

var errMergeKey = errors.New("存在 merge key（<<），无法可靠比较")
var errNonStringKey = errors.New("存在非字符串键，无法可靠比较")

func parseYAMLFlat(data []byte) (map[string]scalar, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	err := dec.Decode(&doc)
	if err == io.EOF {
		return map[string]scalar{"": {kind: kindNull}}, nil
	}
	if err != nil {
		return nil, err
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, errors.New("存在多个 YAML 文档，无法比较")
	}
	out := map[string]scalar{}
	if err := flattenYAML(&doc, "", out, 0); err != nil {
		return nil, err
	}
	return out, nil
}

func flattenYAML(n *yaml.Node, path string, out map[string]scalar, depth int) error {
	if n == nil {
		out[path] = scalar{kind: kindNull}
		return nil
	}
	if depth > 100 {
		return errors.New("别名嵌套过深")
	}
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			out[path] = scalar{kind: kindNull}
			return nil
		}
		return flattenYAML(n.Content[0], path, out, depth)
	case yaml.AliasNode:
		return flattenYAML(n.Alias, path, out, depth+1)
	case yaml.SequenceNode:
		if len(n.Content) == 0 {
			out[path] = scalar{kind: kindEmptySeq}
			return nil
		}
		for i, item := range n.Content {
			if err := flattenYAML(item, fmt.Sprintf("%s[%d]", path, i), out, depth); err != nil {
				return err
			}
		}
		return nil
	case yaml.MappingNode:
		if len(n.Content) == 0 {
			out[path] = scalar{kind: kindEmptyMap}
			return nil
		}
		seen := make(map[string]bool, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			keyNode := n.Content[i]
			key, err := yamlKey(keyNode)
			if err != nil {
				return err
			}
			if seen[key] {
				return fmt.Errorf("重复键 %q", key)
			}
			seen[key] = true
			if err := flattenYAML(n.Content[i+1], joinPath(path, key), out, depth); err != nil {
				return err
			}
		}
		return nil
	case yaml.ScalarNode:
		s, err := yamlScalar(n)
		if err != nil {
			return err
		}
		out[path] = s
		return nil
	default:
		return fmt.Errorf("无法处理的 YAML 节点类型 %d", n.Kind)
	}
}

func yamlKey(n *yaml.Node) (string, error) {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n == nil {
		return "", errNonStringKey
	}
	if n.Tag == "!!merge" || n.Value == "<<" {
		return "", errMergeKey
	}
	if n.Kind != yaml.ScalarNode {
		return "", errNonStringKey
	}
	s, err := yamlScalar(n)
	if err != nil {
		return "", err
	}
	if s.kind != kindString {
		return "", errNonStringKey
	}
	return s.s, nil
}

func yamlScalar(n *yaml.Node) (scalar, error) {
	if n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		return scalar{kind: kindString, s: n.Value}, nil
	}
	switch n.Tag {
	case "!!null":
		return scalar{kind: kindNull}, nil
	case "!!bool":
		switch strings.ToLower(n.Value) {
		case "true":
			return scalar{kind: kindBool, b: true}, nil
		case "false":
			return scalar{kind: kindBool, b: false}, nil
		}
		return scalar{}, fmt.Errorf("无法识别的布尔值 %q", n.Value)
	case "!!int":
		return yamlInt(n.Value)
	case "!!float":
		return yamlFloat(n.Value)
	case "!!merge":
		return scalar{}, errMergeKey
	default:
		return scalar{kind: kindString, s: n.Value}, nil
	}
}

func yamlInt(raw string) (scalar, error) {
	s := raw
	neg := false
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	} else if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	if s == "" || strings.ContainsAny(s, "_") {
		return scalar{}, fmt.Errorf("无法识别的整数 %q", raw)
	}
	base := 10
	switch {
	case strings.HasPrefix(s, "0x"), strings.HasPrefix(s, "0X"):
		base = 16
		s = s[2:]
	case strings.HasPrefix(s, "0o"), strings.HasPrefix(s, "0O"):
		base = 8
		s = s[2:]
	case strings.HasPrefix(s, "0b"), strings.HasPrefix(s, "0B"):
		base = 2
		s = s[2:]
	}
	u, err := strconv.ParseUint(s, base, 64)
	if err != nil {
		return scalar{}, fmt.Errorf("无法识别的整数 %q", raw)
	}
	v := int64(u)
	if neg {
		v = -v
	}
	return scalar{kind: kindInt, i: v}, nil
}

func yamlFloat(raw string) (scalar, error) {
	switch strings.ToLower(raw) {
	case ".inf", "+.inf", "inf", "+inf":
		return scalar{kind: kindFloat, f: math.Inf(1)}, nil
	case "-.inf", "-inf":
		return scalar{kind: kindFloat, f: math.Inf(-1)}, nil
	case ".nan", "nan":
		return scalar{kind: kindFloat, f: math.NaN()}, nil
	}
	cleaned := strings.ReplaceAll(raw, "_", "")
	f, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return scalar{}, fmt.Errorf("无法识别的浮点数 %q", raw)
	}
	return scalar{kind: kindFloat, f: f}, nil
}

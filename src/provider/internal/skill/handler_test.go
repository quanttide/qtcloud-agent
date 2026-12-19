package skill

import (
	"testing"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func TestList(t *testing.T) {
	root := t.TempDir()
	st := store.NewLocalStore(root)
	if err := st.WriteFile("default/skills/docs-writing/SKILL.md", []byte("---\nname: docs-writing\ndescription: 写技术文档\n---\n正文\n")); err != nil {
		t.Fatal(err)
	}
	if err := st.WriteFile("default/skills/plain/SKILL.md", []byte("# 无 frontmatter\n")); err != nil {
		t.Fatal(err)
	}
	if err := st.WriteFile("default/skills/README.md", []byte("x")); err != nil {
		t.Fatal(err)
	}

	items, err := list(st, "default")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("技能数 = %d, 期望 2", len(items))
	}
	byName := map[string]string{}
	for _, it := range items {
		byName[it.Name] = it.Description
	}
	if byName["docs-writing"] != "写技术文档" {
		t.Errorf("description = %q", byName["docs-writing"])
	}
	if _, ok := byName["README.md"]; ok {
		t.Error("非目录不应计入技能")
	}

	other, err := list(st, "other")
	if err != nil || len(other) != 0 {
		t.Errorf("其他租户不应看到技能：%v %d", err, len(other))
	}
}

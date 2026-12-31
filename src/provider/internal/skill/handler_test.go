package skill

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-agent-provider/internal/archive"
	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func TestListAllReadsArchive(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	b, err := archive.Seal("v1", map[string][]byte{
		"skills/docs-writing/SKILL.md": []byte("---\nname: docs-writing\ndescription: 写技术文档\nsource: quanttide-knowledge\nversion: 1.2.0\n---\n正文\n"),
		"skills/changelog/SKILL.md":    []byte("---\nname: changelog\ndescription: 记变更\nsource: quanttide-devops\nversion: 0.9.0\n---\n"),
		"agents/pi/agent.yaml":         []byte("name: pi\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := archive.Publish(st, b); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(st)
	rec := httptest.NewRecorder()
	h.ListAll(rec, httptest.NewRequest(http.MethodGet, "/skills", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{`"name":"docs-writing"`, `"description":"写技术文档"`, `"source":"quanttide-knowledge"`, `"version":"1.2.0"`, `"digest"`} {
		if !strings.Contains(body, want) {
			t.Errorf("响应缺 %s：%s", want, body)
		}
	}
	if strings.Contains(body, "agents") || strings.Contains(body, "/pi") {
		t.Errorf("不应混入 agents：%s", body)
	}
}

func TestListAllWithoutArchive(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	rec := httptest.NewRecorder()
	NewHandler(st).ListAll(rec, httptest.NewRequest(http.MethodGet, "/skills", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("档案包缺失 status = %d, 期望 503", rec.Code)
	}
}

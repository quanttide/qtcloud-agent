package agent

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-agent-provider/internal/archive"
	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func publish(t *testing.T, st store.Store) *archive.Bundle {
	t.Helper()
	b, err := archive.Seal("v1", map[string][]byte{
		"agents/pi/agent.yaml":         []byte("name: pi\n"),
		"agents/pi/prompt.md":          []byte("提示\n"),
		"agents/hermes/agent.yaml":     []byte("name: hermes\n"),
		"skills/docs-writing/SKILL.md": []byte("---\nname: docs-writing\ndescription: 写技术文档\n---\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := archive.Publish(st, b); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestListAllReadsArchive(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	b := publish(t, st)
	h := NewHandler(st)

	rec := httptest.NewRecorder()
	h.ListAll(rec, httptest.NewRequest(http.MethodGet, "/agents", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"version":"v1"`) || !strings.Contains(body, b.Metadata.Digest) {
		t.Errorf("响应应带版本与档案包 digest：%s", body)
	}
	if !strings.Contains(body, `"name":"hermes"`) || !strings.Contains(body, `"name":"pi"`) {
		t.Errorf("应列出档案包内 agents：%s", body)
	}
	if strings.Contains(body, "docs-writing") {
		t.Errorf("不应把 skills 混入 agents：%s", body)
	}
}

func TestListAllWithoutArchive(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	h := NewHandler(st)
	rec := httptest.NewRecorder()
	h.ListAll(rec, httptest.NewRequest(http.MethodGet, "/agents", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("档案包缺失 status = %d, 期望 503", rec.Code)
	}
}

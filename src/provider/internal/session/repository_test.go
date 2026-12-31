package session

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func TestListAllReadsArchive(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	if err := st.WriteFile("state/sessions/s-1.json", []byte(`{"id":"s-1","runtimeId":"rt-1","workspace":"ws-a","title":"第一次对话","messageCount":4,"archivedAt":"2026-12-30T10:00:00Z"}`)); err != nil {
		t.Fatal(err)
	}
	if err := st.WriteFile("state/sessions/s-2.json", []byte(`{"id":"s-2","runtimeId":"rt-1","workspace":"ws-b","title":"第二次对话","messageCount":2}`)); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(NewRepository(st))
	rec := httptest.NewRecorder()
	h.ListAll(rec, httptest.NewRequest(http.MethodGet, "/sessions", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{`"id":"s-1"`, `"workspace":"ws-a"`, `"title":"第一次对话"`, `"total":2`} {
		if !strings.Contains(body, want) {
			t.Errorf("响应缺 %s：%s", want, body)
		}
	}
}

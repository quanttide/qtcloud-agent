package archive

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func sampleFiles() map[string][]byte {
	return map[string][]byte{
		"agents/pi/agent.yaml":         []byte("name: pi\n"),
		"skills/docs-writing/SKILL.md": []byte("---\nname: docs-writing\ndescription: 写技术文档\nsource: quanttide-knowledge\nversion: 1.2.0\n---\n正文\n"),
		"loops/daily.md":               []byte("每日巡检\n"),
		"prompts/review.md":            []byte("审查清单\n"),
	}
}

func TestSealPublishLatestLoad(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	b, err := Seal("v1", sampleFiles())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(b.Metadata.Digest, "sha256:") {
		t.Fatalf("digest 格式不符：%s", b.Metadata.Digest)
	}
	if err := Publish(st, b); err != nil {
		t.Fatal(err)
	}
	latest, err := Latest(st)
	if err != nil {
		t.Fatal(err)
	}
	if latest.Metadata.Version != "v1" || latest.Metadata.Digest != b.Metadata.Digest {
		t.Errorf("latest = %+v", latest.Metadata)
	}
	// metadata.json 必须落在包内，结构说明与文件清单齐全。
	raw, err := st.ReadFile("archives/" + dirName(b.Metadata.Digest) + "/metadata.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"schema": "qtcloud-agent-archive/v1"`) {
		t.Errorf("metadata.json 缺 schema：%s", raw)
	}
	if len(latest.Files) != 5 {
		t.Errorf("bundle 文件数 = %d, 期望 5（含 metadata.json）", len(latest.Files))
	}
	// 不可变：同 digest 内容不一致必须被拒。
	tampered := *b
	tamperedFiles := map[string][]byte{}
	for p, d := range b.Files {
		tamperedFiles[p] = d
	}
	tampered.Files = tamperedFiles
	tampered.Files["loops/daily.md"] = []byte("被改了\n")
	if err := Publish(st, &tampered); !errors.Is(err, ErrInvalid) {
		t.Errorf("篡改内容应报 digest 不符，得到 %v", err)
	}
}

func TestSealRejectsBadPaths(t *testing.T) {
	if _, err := Seal("", sampleFiles()); !errors.Is(err, ErrInvalid) {
		t.Errorf("空版本应被拒，得到 %v", err)
	}
	if _, err := Seal("v1", map[string][]byte{"other/x.md": []byte("x")}); !errors.Is(err, ErrInvalid) {
		t.Errorf("非档案路径应被拒，得到 %v", err)
	}
	if _, err := Seal("v1", map[string][]byte{"../escape": []byte("x")}); !errors.Is(err, ErrInvalid) {
		t.Errorf("越界路径应被拒，得到 %v", err)
	}
}

func TestCorruptPackageRejected(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	b, err := Seal("v1", sampleFiles())
	if err != nil {
		t.Fatal(err)
	}
	if err := Publish(st, b); err != nil {
		t.Fatal(err)
	}
	path := "archives/" + dirName(b.Metadata.Digest) + "/loops/daily.md"
	if err := st.WriteFile(path, []byte("被改了\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(st, b.Metadata.Digest); !errors.Is(err, ErrInvalid) {
		t.Errorf("包内文件被改应被拒，得到 %v", err)
	}
}

func TestFakeRuntimeConsumesByDigest(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	b1, _ := Seal("v1", sampleFiles())
	if err := Publish(st, b1); err != nil {
		t.Fatal(err)
	}
	rt := NewFakeRuntime(st, "rt-local-1")
	got, err := rt.Sync()
	if err != nil {
		t.Fatal(err)
	}
	if got.Metadata.Digest != b1.Metadata.Digest {
		t.Errorf("假运行时拉到的 digest = %s", got.Metadata.Digest)
	}
	results, err := Reconcile(st)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || !results[0].InSync {
		t.Errorf("对账应一致：%+v", results)
	}

	// 发布 v2 后对账发现漂移，假运行时再同步后一致。
	files := sampleFiles()
	files["loops/daily.md"] = []byte("每日巡检 + 配额检查\n")
	b2, _ := Seal("v2", files)
	if err := Publish(st, b2); err != nil {
		t.Fatal(err)
	}
	results, _ = Reconcile(st)
	if len(results) != 1 || results[0].InSync {
		t.Errorf("v2 后应发现漂移：%+v", results)
	}
	if _, err := rt.Sync(); err != nil {
		t.Fatal(err)
	}
	results, _ = Reconcile(st)
	if !results[0].InSync || results[0].InstalledDigest != b2.Metadata.Digest {
		t.Errorf("同步后应一致：%+v", results)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}

var _ = time.Now

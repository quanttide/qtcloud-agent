package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type fixtureCase struct {
	ID           string   `json:"id"`
	Registry     string   `json:"registry"`
	Local        *string  `json:"local"`
	LocalExists  bool     `json:"localExists"`
	Status       string   `json:"status"`
	DiffPaths    []string `json:"diffPaths"`
	ExpectReason bool     `json:"expectReason"`
}

func fixtureDir(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "..", "..", "comparison", "fixtures")
}

func TestCompareConfigFixtures(t *testing.T) {
	dir := fixtureDir(t)
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatalf("读取 cases.json: %v", err)
	}
	var doc struct {
		Cases []fixtureCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("解析 cases.json: %v", err)
	}
	if len(doc.Cases) == 0 {
		t.Fatal("cases.json 为空")
	}

	for _, tc := range doc.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			regName := filepath.Base(tc.Registry)
			regData, err := os.ReadFile(filepath.Join(dir, tc.Registry))
			if err != nil {
				t.Fatalf("读取注册配置: %v", err)
			}

			var localName string
			var localData []byte
			if tc.Local != nil {
				localName = filepath.Base(*tc.Local)
				localData, err = os.ReadFile(filepath.Join(dir, *tc.Local))
				if err != nil {
					t.Fatalf("读取本机配置: %v", err)
				}
			}

			res := CompareConfig(regName, regData, localName, localData, tc.LocalExists)
			if string(res.Status) != tc.Status {
				t.Errorf("状态 = %s, 期望 %s（原因: %s）", res.Status, tc.Status, res.Reason)
			}
			wantPaths := tc.DiffPaths
			if wantPaths == nil {
				wantPaths = []string{}
			}
			gotPaths := res.DiffPaths
			if gotPaths == nil {
				gotPaths = []string{}
			}
			if !reflect.DeepEqual(gotPaths, wantPaths) {
				t.Errorf("diffPaths = %v, 期望 %v", gotPaths, wantPaths)
			}
			if tc.ExpectReason != (res.Reason != "") {
				t.Errorf("reason = %q, 期望非空=%v", res.Reason, tc.ExpectReason)
			}
			if countsAsIssue(res.Status) != (tc.Status == "diff" || tc.Status == "missing" || tc.Status == "unknown") {
				t.Errorf("issueCount 归类与状态 %s 不一致", tc.Status)
			}
		})
	}
}

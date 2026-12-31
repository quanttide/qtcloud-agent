package archive

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

const runtimesPrefix = "state/runtimes"

// RuntimeState 是运行时已消费档案包的上报记录。
type RuntimeState struct {
	RuntimeID        string    `json:"runtimeId"`
	InstalledVersion string    `json:"installedVersion,omitempty"`
	InstalledDigest  string    `json:"installedDigest,omitempty"`
	ReportedAt       time.Time `json:"reportedAt,omitempty"`
}

// RuntimeList 列出已上报在位版本的运行时。
func RuntimeList(st store.Store) ([]RuntimeState, error) {
	entries, err := st.ListDir(runtimesPrefix)
	if err != nil {
		return nil, err
	}
	out := make([]RuntimeState, 0, len(entries))
	for _, e := range entries {
		if e.IsDir {
			continue
		}
		raw, err := st.ReadFile(runtimesPrefix + "/" + e.Name)
		if err != nil {
			continue
		}
		var state RuntimeState
		if err := json.Unmarshal(raw, &state); err != nil {
			continue
		}
		out = append(out, state)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RuntimeID < out[j].RuntimeID })
	return out, nil
}

func writeRuntimeState(st store.Store, state RuntimeState) error {
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return st.WriteFile(runtimesPrefix+"/"+state.RuntimeID+".json", raw)
}

// ReportInstalled 回报某个运行时已消费到位的档案包版本。
func ReportInstalled(st store.Store, runtimeID string, b *Bundle, reportedAt time.Time) error {
	if runtimeID == "" || b == nil {
		return fmt.Errorf("%w: runtimeId/bundle required", ErrInvalid)
	}
	return writeRuntimeState(st, RuntimeState{
		RuntimeID:        runtimeID,
		InstalledVersion: b.Metadata.Version,
		InstalledDigest:  b.Metadata.Digest,
		ReportedAt:       reportedAt.UTC(),
	})
}

// ReconcileResult 是一条控制器对账结论。
type ReconcileResult struct {
	RuntimeID       string
	InstalledDigest string
	DesiredDigest   string
	InSync          bool
}

// Reconcile 对照当前生效档案包与各运行时上报的在位版本。
func Reconcile(st store.Store) ([]ReconcileResult, error) {
	cur, err := CurrentPointer(st)
	if err != nil {
		return nil, err
	}
	runtimes, err := RuntimeList(st)
	if err != nil {
		return nil, err
	}
	out := make([]ReconcileResult, 0, len(runtimes))
	for _, rt := range runtimes {
		out = append(out, ReconcileResult{
			RuntimeID:       rt.RuntimeID,
			InstalledDigest: rt.InstalledDigest,
			DesiredDigest:   cur.Digest,
			InSync:          rt.InstalledDigest == cur.Digest,
		})
	}
	return out, nil
}

// FakeRuntime 是最小本地假运行时：按 digest 拉取档案包、校验包完整性后回报在位版本。
// 用于验证档案包有真实消费方（不再靠一次性同步脚本或可变桶目录）。
type FakeRuntime struct {
	st  store.Store
	ID  string
	Now func() time.Time
}

// NewFakeRuntime 创建假运行时。
func NewFakeRuntime(st store.Store, runtimeID string) *FakeRuntime {
	return &FakeRuntime{st: st, ID: runtimeID, Now: time.Now}
}

func (r *FakeRuntime) clock() time.Time {
	if r.Now == nil {
		return time.Now()
	}
	return r.Now()
}

// Install 按 digest 拉取并校验档案包，成功后回报在位版本。
func (r *FakeRuntime) Install(digest string) (*Bundle, error) {
	b, err := Load(r.st, digest)
	if err != nil {
		return nil, err
	}
	if err := ReportInstalled(r.st, r.ID, b, r.clock()); err != nil {
		return nil, err
	}
	return b, nil
}

// Sync 拉取当前生效档案包；位版本一致时不下发。
func (r *FakeRuntime) Sync() (*Bundle, error) {
	cur, err := CurrentPointer(r.st)
	if err != nil {
		return nil, err
	}
	state, err := r.Installed()
	if err == nil && state.InstalledDigest == cur.Digest {
		b, err := Load(r.st, cur.Digest)
		return b, err
	}
	return r.Install(cur.Digest)
}

// Installed 返回当前在位的档案包版本（未消费过时返回空态）。
func (r *FakeRuntime) Installed() (RuntimeState, error) {
	raw, err := r.st.ReadFile(runtimesPrefix + "/" + r.ID + ".json")
	if err != nil {
		return RuntimeState{}, err
	}
	var state RuntimeState
	if err := json.Unmarshal(raw, &state); err != nil {
		return RuntimeState{}, err
	}
	return state, nil
}

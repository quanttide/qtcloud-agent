package task

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

const (
	tasksPrefix = "state/tasks"
	idemPrefix  = "state/tasks-idem"
)

// DefaultLeaseTTL 是派发租约默认有效期。
const DefaultLeaseTTL = 10 * time.Minute

// Ledger 是外置任务账本（对象存储）。
type Ledger struct {
	st  store.Store
	now func() time.Time
}

// NewLedger 创建账本；Now 为空时用 time.Now。
func NewLedger(st store.Store) *Ledger {
	return &Ledger{st: st, now: time.Now}
}

// SetClock 注入时钟（测试用）。
func (l *Ledger) SetClock(now func() time.Time) { l.now = now }

func (l *Ledger) clock() time.Time { return l.now().UTC() }

func taskPath(id string) string { return tasksPrefix + "/" + id + ".json" }

func idemPath(key string) string {
	sum := sha256.Sum256([]byte(key))
	return idemPrefix + "/" + hex.EncodeToString(sum[:]) + ".json"
}

func (l *Ledger) save(t *Task) error {
	raw, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return l.st.WriteFile(taskPath(t.ID), raw)
}

// Get 读取任务记录。
func (l *Ledger) Get(id string) (*Task, error) {
	raw, err := l.st.ReadFile(taskPath(id))
	if err != nil {
		return nil, ErrNotFound
	}
	var t Task
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return &t, nil
}

// List 列出全部任务（按 id 升序）。
func (l *Ledger) List() ([]Task, error) {
	entries, err := l.st.ListDir(tasksPrefix)
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(entries))
	for _, e := range entries {
		if e.IsDir || !strings.HasSuffix(e.Name, ".json") {
			continue
		}
		raw, err := l.st.ReadFile(tasksPrefix + "/" + e.Name)
		if err != nil {
			continue
		}
		var t Task
		if err := json.Unmarshal(raw, &t); err != nil {
			continue
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Create 新建任务（五态首态待派）；带幂等键时重复提交返回既有记录。
func (l *Ledger) Create(t Task) (*Task, error) {
	if t.State == "" {
		t.State = StatePending
	}
	if t.State != StatePending {
		return nil, fmt.Errorf("%w: new task must be pending", ErrInvalid)
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if key := strings.TrimSpace(t.IdempotencyKey); key != "" {
		if raw, err := l.st.ReadFile(idemPath(key)); err == nil {
			var existingID string
			if err := json.Unmarshal(raw, &existingID); err == nil && existingID != "" {
				return l.Get(existingID)
			}
		}
	}
	now := l.clock()
	t.CreatedAt = now
	t.UpdatedAt = now
	if err := l.save(&t); err != nil {
		return nil, err
	}
	if key := strings.TrimSpace(t.IdempotencyKey); key != "" {
		raw, _ := json.Marshal(t.ID)
		if err := l.st.WriteFile(idemPath(key), raw); err != nil {
			return nil, err
		}
	}
	return &t, nil
}

func validateReceipt(r Receipt) error {
	if strings.TrimSpace(r.RuntimeID) == "" || strings.TrimSpace(r.AttemptID) == "" || strings.TrimSpace(r.LeaseID) == "" {
		return ErrReceiptIncomplete
	}
	return nil
}

// Dispatch 派发任务：待派 → 执行中，回执必须齐全，同时生效租约。
func (l *Ledger) Dispatch(id string, r Receipt, ttl time.Duration) (*Task, error) {
	if err := validateReceipt(r); err != nil {
		return nil, err
	}
	t, err := l.Get(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(t.Target.RuntimeID) == "" || r.RuntimeID != t.Target.RuntimeID {
		return nil, fmt.Errorf("%w: receipt runtimeId mismatch", ErrInvalid)
	}
	now := l.clock()
	if t.State == StateRunning && t.Receipt != nil && t.Receipt.AttemptID == r.AttemptID && t.Lease != nil && now.Before(t.Lease.ExpiresAt) {
		return t, nil // 同 attempt 重试视为幂等
	}
	if t.State != StatePending {
		return nil, fmt.Errorf("%w: %s cannot dispatch", ErrTransition, t.State)
	}
	if t.Lease != nil && now.Before(t.Lease.ExpiresAt) && t.Lease.AttemptID != r.AttemptID {
		return nil, ErrLeaseHeld
	}
	if ttl <= 0 {
		ttl = DefaultLeaseTTL
	}
	receipt := r
	lease := &Lease{ID: r.LeaseID, AttemptID: r.AttemptID, ExpiresAt: now.Add(ttl)}
	t.State = StateRunning
	t.Receipt = &receipt
	t.Lease = lease
	t.UpdatedAt = now
	if err := l.save(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Submit 执行端回报：执行中 → 待回读；必须带租约对应的 attempt 身份且租约未过期。
func (l *Ledger) Submit(id, attemptID string, report Report) (*Task, error) {
	t, err := l.Get(id)
	if err != nil {
		return nil, err
	}
	if t.State != StateRunning || t.Lease == nil || t.Receipt == nil {
		return nil, fmt.Errorf("%w: %s cannot submit", ErrTransition, t.State)
	}
	now := l.clock()
	if strings.TrimSpace(attemptID) == "" || attemptID != t.Lease.AttemptID || attemptID != t.Receipt.AttemptID {
		return nil, fmt.Errorf("%w: attempt mismatch", ErrInvalid)
	}
	if !now.Before(t.Lease.ExpiresAt) {
		return nil, fmt.Errorf("%w: lease expired", ErrLeaseHeld)
	}
	report.AttemptID = attemptID
	t.Report = &report
	t.State = StateAwaitingReview
	t.UpdatedAt = now
	if err := l.save(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Decide 控制面回读验收：待回读 → 已验收 / 失败。
func (l *Ledger) Decide(id string, verdict Verdict) (*Task, error) {
	t, err := l.Get(id)
	if err != nil {
		return nil, err
	}
	if t.State != StateAwaitingReview {
		return nil, fmt.Errorf("%w: %s cannot decide", ErrTransition, t.State)
	}
	if strings.TrimSpace(verdict.Conclusion) == "" {
		return nil, fmt.Errorf("%w: conclusion required", ErrInvalid)
	}
	v := verdict
	t.Verdict = &v
	if v.Passed {
		t.State = StateAccepted
	} else {
		t.State = StateFailed
	}
	t.UpdatedAt = l.clock()
	if err := l.save(t); err != nil {
		return nil, err
	}
	return t, nil
}

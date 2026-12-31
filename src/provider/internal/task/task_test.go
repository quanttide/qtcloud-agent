package task

import (
	"errors"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-agent-provider/internal/store"
)

func sampleTask(id, key string) Task {
	return Task{
		ID:             id,
		IdempotencyKey: key,
		Purpose:        "把规划落成改动",
		TargetRepo:     "qtcloud-agent",
		Layer:          LayerSubmodule,
		AllowedPaths:   []string{"README.md"},
		Forbidden:      []string{"版本字段"},
		Checks:         []string{"test"},
		Target:         Target{RuntimeID: "rt-1", Workspace: "ws"},
	}
}

func TestValidate(t *testing.T) {
	task := sampleTask("t-1", "")
	task.State = StatePending
	if err := task.Validate(); err != nil {
		t.Fatalf("合法任务应通过：%v", err)
	}
	bad := sampleTask("t-1", "")
	bad.Checks = nil
	if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("缺 checks 应报 ErrInvalid，得到 %v", err)
	}
	bad = sampleTask("t-1", "")
	bad.Layer = "unknown"
	if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("非法层位应报 ErrInvalid，得到 %v", err)
	}
	bad = sampleTask("t-1", "")
	bad.Target.RuntimeID = ""
	if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("缺工作负载身份应报 ErrInvalid，得到 %v", err)
	}
}

func TestTransitionsReceiptLeaseIdempotency(t *testing.T) {
	st := store.NewLocalStore(t.TempDir())
	l := NewLedger(st)
	now := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	l.SetClock(func() time.Time { return now })

	created, err := l.Create(sampleTask("t-1", "once-1"))
	if err != nil {
		t.Fatal(err)
	}
	if created.State != StatePending {
		t.Errorf("新任务应为待派，得到 %s", created.State)
	}

	// 幂等键：重复提交返回同一任务。
	dup, err := l.Create(sampleTask("t-2", "once-1"))
	if err != nil {
		t.Fatal(err)
	}
	if dup.ID != "t-1" {
		t.Errorf("幂等重复应返回 t-1，得到 %s", dup.ID)
	}

	// 回执不全被拒。
	if _, err := l.Dispatch("t-1", Receipt{RuntimeID: "rt-1", AttemptID: "a-1"}, 5*time.Minute); !errors.Is(err, ErrReceiptIncomplete) {
		t.Errorf("回执缺租约应被拒，得到 %v", err)
	}
	// runtimeId 与目标不一致被拒。
	if _, err := l.Dispatch("t-1", Receipt{RuntimeID: "rt-2", AttemptID: "a-1", LeaseID: "l-1"}, 5*time.Minute); !errors.Is(err, ErrInvalid) {
		t.Errorf("runtime 不符应被拒，得到 %v", err)
	}

	receipt := Receipt{RuntimeID: "rt-1", AttemptID: "a-1", LeaseID: "l-1"}
	running, err := l.Dispatch("t-1", receipt, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if running.State != StateRunning || running.Lease == nil || running.Lease.ExpiresAt != now.Add(5*time.Minute) {
		t.Errorf("派发后状态/租约不符：%+v", running)
	}
	// 同 attempt 重试幂等。
	again, err := l.Dispatch("t-1", receipt, 5*time.Minute)
	if err != nil || again.Lease == nil || again.Lease.ExpiresAt != now.Add(5*time.Minute) {
		t.Errorf("同 attempt 重试应幂等：%v %+v", err, again)
	}
	// 已执行中不能再改派。
	if _, err := l.Dispatch("t-1", Receipt{RuntimeID: "rt-1", AttemptID: "a-2", LeaseID: "l-2"}, 5*time.Minute); !errors.Is(err, ErrTransition) {
		t.Errorf("执行中改派应被拒，得到 %v", err)
	}

	// 换实例（新 Ledger 同源）账本仍在。
	l2 := NewLedger(st)
	l2.SetClock(func() time.Time { return now })
	loaded, err := l2.Get("t-1")
	if err != nil || loaded.State != StateRunning || loaded.Receipt.AttemptID != "a-1" {
		t.Errorf("换实例后账本应仍在：%v %+v", err, loaded)
	}

	// 非本 attempt 回报被拒。
	if _, err := l2.Submit("t-1", "a-2", Report{Body: "x"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("非本 attempt 回报应被拒，得到 %v", err)
	}
	// 租约过期后回报被拒。
	now = now.Add(6 * time.Minute)
	if _, err := l2.Submit("t-1", "a-1", Report{Body: "x"}); !errors.Is(err, ErrLeaseHeld) {
		t.Errorf("租约过期应被拒，得到 %v", err)
	}

	// 回到租约有效窗口内完成回报（直接改时钟回拨会不真实，改用新任务）。
	now = now.Add(0)
	l3 := NewLedger(st)
	l3.SetClock(func() time.Time { return now })
	_, _ = l3.Create(sampleTask("t-3", ""))
	_, err = l3.Dispatch("t-3", Receipt{RuntimeID: "rt-1", AttemptID: "a-3", LeaseID: "l-3"}, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l3.Submit("t-3", "a-3", Report{Body: "现场结果"}); err != nil {
		t.Fatal(err)
	}
	verdict, err := l3.Decide("t-3", Verdict{Passed: true, Conclusion: "回读通过"})
	if err != nil || verdict.State != StateAccepted {
		t.Errorf("验收应为已验收：%v %+v", err, verdict)
	}
	if _, err := l3.Decide("t-3", Verdict{Passed: true, Conclusion: "重复"}); !errors.Is(err, ErrTransition) {
		t.Errorf("已验收再验收应被拒，得到 %v", err)
	}

	// 失败路径。
	_, _ = l3.Create(sampleTask("t-4", ""))
	_, _ = l3.Dispatch("t-4", Receipt{RuntimeID: "rt-1", AttemptID: "a-4", LeaseID: "l-4"}, 10*time.Minute)
	_, _ = l3.Submit("t-4", "a-4", Report{Body: "现场结果"})
	failed, err := l3.Decide("t-4", Verdict{Passed: false, Conclusion: "回读失败"})
	if err != nil || failed.State != StateFailed {
		t.Errorf("验收失败应为失败态：%v %+v", err, failed)
	}
}

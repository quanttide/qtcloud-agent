// Package task 任务模型与状态外置账本。
//
// 任务模型字段与 v0.1.3 对外契约一致：公共字段只认工作负载身份（runtime id 与 workspace）；
// 本地开发后端在适配层把 pane 等本地 id 归一化后上报，不进公共字段。
// 账本外置在对象存储（state/tasks/<id>.json），文件驱动仅用于测试夹具。
package task

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// State 是任务五态。
type State string

const (
	StatePending        State = "pending"         // 待派
	StateRunning        State = "running"         // 执行中
	StateAwaitingReview State = "awaiting_review" // 待回读
	StateAccepted       State = "accepted"        // 已验收
	StateFailed         State = "failed"          // 失败
)

// 任务账本错误。
var (
	ErrNotFound          = errors.New("task: not found")
	ErrInvalid           = errors.New("task: invalid")
	ErrReceiptIncomplete = errors.New("task: receipt incomplete")
	ErrLeaseHeld         = errors.New("task: lease held")
	ErrTransition        = errors.New("task: invalid transition")
)

// Layer 是目标仓与层位。
type Layer string

const (
	LayerSubmodule Layer = "submodule"
	LayerParent    Layer = "parent"
	LayerRoot      Layer = "root"
)

// Target 是托管实例的工作负载身份（公共字段）。
type Target struct {
	RuntimeID string `json:"runtimeId"`
	Workspace string `json:"workspace"`
}

// Receipt 是派发回执：工作负载身份与 attempt id / 租约，缺一不算派成。
type Receipt struct {
	RuntimeID string `json:"runtimeId"`
	AttemptID string `json:"attemptId"`
	LeaseID   string `json:"leaseId"`
}

// Lease 是账本记录的租约。
type Lease struct {
	ID        string    `json:"id"`
	AttemptID string    `json:"attemptId"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// Report 是执行端交回的现场结果。
type Report struct {
	AttemptID string `json:"attemptId"`
	Body      string `json:"body"`
}

// Verdict 是控制面回读验收后的结论。
type Verdict struct {
	Passed     bool   `json:"passed"`
	Conclusion string `json:"conclusion"`
}

// Task 是一条任务账本记录。
type Task struct {
	ID             string    `json:"id"`
	IdempotencyKey string    `json:"idempotencyKey,omitempty"`
	Purpose        string    `json:"purpose"`
	TargetRepo     string    `json:"targetRepo"`
	Layer          Layer     `json:"layer"`
	AllowedPaths   []string  `json:"allowedPaths"`
	Forbidden      []string  `json:"forbidden"`
	Checks         []string  `json:"checks"`
	Target         Target    `json:"target"`
	State          State     `json:"state"`
	Receipt        *Receipt  `json:"receipt,omitempty"`
	Lease          *Lease    `json:"lease,omitempty"`
	Report         *Report   `json:"report,omitempty"`
	Verdict        *Verdict  `json:"verdict,omitempty"`
	CreatedBy      string    `json:"createdBy,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// Validate 校验任务字段与合法五态。
func (t *Task) Validate() error {
	if strings.TrimSpace(t.ID) == "" {
		return fmt.Errorf("%w: id required", ErrInvalid)
	}
	if strings.TrimSpace(t.Purpose) == "" {
		return fmt.Errorf("%w: purpose required", ErrInvalid)
	}
	if strings.TrimSpace(t.TargetRepo) == "" {
		return fmt.Errorf("%w: targetRepo required", ErrInvalid)
	}
	switch t.Layer {
	case LayerSubmodule, LayerParent, LayerRoot:
	default:
		return fmt.Errorf("%w: layer %q", ErrInvalid, t.Layer)
	}
	if len(t.AllowedPaths) == 0 {
		return fmt.Errorf("%w: allowedPaths required", ErrInvalid)
	}
	if len(t.Checks) == 0 {
		return fmt.Errorf("%w: checks required", ErrInvalid)
	}
	if strings.TrimSpace(t.Target.RuntimeID) == "" {
		return fmt.Errorf("%w: target.runtimeId required", ErrInvalid)
	}
	if !validState(t.State) {
		return fmt.Errorf("%w: state %q", ErrInvalid, t.State)
	}
	return nil
}

func validState(s State) bool {
	switch s {
	case StatePending, StateRunning, StateAwaitingReview, StateAccepted, StateFailed:
		return true
	default:
		return false
	}
}

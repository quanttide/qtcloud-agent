//! 任务模型：字段与 provider 侧共用同一份规格，公共字段只认工作负载身份。
//!
//! 五态：pending（待派）/ running（执行中）/ awaiting_review（待回读）/
//! accepted（已验收）/ failed（失败）。CLI 只读控制面账本，不落生产任务账本。
//!
//! 任务模型与状态机在本批落地（由单测覆盖），远程模式的任务查询在 v0.1.3 接入。
#![allow(dead_code)]

use serde::{Deserialize, Serialize};

/// 任务五态。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum State {
    Pending,
    Running,
    AwaitingReview,
    Accepted,
    Failed,
}

impl State {
    pub fn label(self) -> &'static str {
        match self {
            State::Pending => "待派",
            State::Running => "执行中",
            State::AwaitingReview => "待回读",
            State::Accepted => "已验收",
            State::Failed => "失败",
        }
    }
}

/// 目标仓与层位。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum Layer {
    Submodule,
    Parent,
    Root,
}

/// 托管实例的工作负载身份（公共字段）。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Target {
    pub runtime_id: String,
    pub workspace: String,
}

/// 派发回执：工作负载身份与 attempt id / 租约，缺一不算派成。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Receipt {
    pub runtime_id: String,
    pub attempt_id: String,
    pub lease_id: String,
}

/// 回读验收结论。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Verdict {
    pub passed: bool,
    pub conclusion: String,
}

/// 任务模型。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Task {
    pub id: String,
    pub purpose: String,
    pub target_repo: String,
    pub layer: Layer,
    pub allowed_paths: Vec<String>,
    pub forbidden: Vec<String>,
    pub checks: Vec<String>,
    pub target: Target,
    pub state: State,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub receipt: Option<Receipt>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub report: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub verdict: Option<Verdict>,
}

/// 任务模型字段（供 `task view` 输出，与 provider 侧规格一致）。
pub const FIELDS: [&str; 11] = [
    "id",
    "purpose",
    "targetRepo",
    "layer",
    "allowedPaths",
    "forbidden",
    "checks",
    "target",
    "state",
    "receipt",
    "verdict",
];

impl Task {
    /// 创建任务（首态待派），并校验必填字段。
    #[allow(clippy::too_many_arguments)]
    pub fn create(
        id: &str,
        purpose: &str,
        target_repo: &str,
        layer: Layer,
        allowed_paths: Vec<String>,
        forbidden: Vec<String>,
        checks: Vec<String>,
        target: Target,
    ) -> Result<Self, String> {
        if id.trim().is_empty() {
            return Err("id 必填".into());
        }
        if purpose.trim().is_empty() {
            return Err("purpose 必填".into());
        }
        if target_repo.trim().is_empty() {
            return Err("targetRepo 必填".into());
        }
        if allowed_paths.is_empty() {
            return Err("allowedPaths 必填".into());
        }
        if checks.is_empty() {
            return Err("checks 必填".into());
        }
        if target.runtime_id.trim().is_empty() {
            return Err("target.runtimeId 必填".into());
        }
        Ok(Self {
            id: id.to_string(),
            purpose: purpose.to_string(),
            target_repo: target_repo.to_string(),
            layer,
            allowed_paths,
            forbidden,
            checks,
            target,
            state: State::Pending,
            receipt: None,
            report: None,
            verdict: None,
        })
    }

    /// 派发：待派 → 执行中。回执必须齐全且 runtimeId 与目标一致。
    pub fn dispatch(&mut self, receipt: Receipt) -> Result<(), String> {
        if receipt.runtime_id.trim().is_empty()
            || receipt.attempt_id.trim().is_empty()
            || receipt.lease_id.trim().is_empty()
        {
            return Err("回执不全：runtimeId / attemptId / leaseId 缺一不可".into());
        }
        if receipt.runtime_id != self.target.runtime_id {
            return Err("回执 runtimeId 与目标工作负载身份不一致".into());
        }
        if self.state != State::Pending {
            return Err(format!("{} 状态不能派发", self.state.label()));
        }
        self.state = State::Running;
        self.receipt = Some(receipt);
        Ok(())
    }

    /// 回报：执行中 → 待回读。必须由本 attempt 回报。
    pub fn submit(&mut self, attempt_id: &str, report: &str) -> Result<(), String> {
        if self.state != State::Running {
            return Err(format!("{} 状态不能回报", self.state.label()));
        }
        let lease_attempt = self.receipt.as_ref().map(|r| r.attempt_id.as_str());
        if lease_attempt != Some(attempt_id) {
            return Err("回报 attemptId 与回执不一致".into());
        }
        if report.trim().is_empty() {
            return Err("回报内容不能为空".into());
        }
        self.report = Some(report.to_string());
        self.state = State::AwaitingReview;
        Ok(())
    }

    /// 回读验收：待回读 → 已验收 / 失败。
    pub fn decide(&mut self, verdict: Verdict) -> Result<(), String> {
        if self.state != State::AwaitingReview {
            return Err(format!("{} 状态不能验收", self.state.label()));
        }
        if verdict.conclusion.trim().is_empty() {
            return Err("验收结论不能为空".into());
        }
        self.state = if verdict.passed {
            State::Accepted
        } else {
            State::Failed
        };
        self.verdict = Some(verdict);
        Ok(())
    }
}

/// 任务模型视图（CLI 展示）。
pub fn view() -> serde_json::Value {
    serde_json::json!({
        "states": [
            {"key": "pending", "label": State::Pending.label()},
            {"key": "running", "label": State::Running.label()},
            {"key": "awaiting_review", "label": State::AwaitingReview.label()},
            {"key": "accepted", "label": State::Accepted.label()},
            {"key": "failed", "label": State::Failed.label()},
        ],
        "fields": FIELDS,
        "target": {"runtimeId": "托管实例的工作负载身份（公共字段）", "workspace": "工作区"},
        "ledger": "只读控制面账本，CLI 不落生产任务账本",
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sample() -> Task {
        Task::create(
            "t-1",
            "把规划落成改动",
            "qtcloud-agent",
            Layer::Submodule,
            vec!["README.md".into()],
            vec!["版本字段".into()],
            vec!["cargo test".into()],
            Target {
                runtime_id: "rt-1".into(),
                workspace: "ws".into(),
            },
        )
        .unwrap()
    }

    #[test]
    fn create_validates_fields() {
        assert!(
            Task::create(
                "",
                "p",
                "r",
                Layer::Root,
                vec!["a".into()],
                vec![],
                vec!["c".into()],
                Target {
                    runtime_id: "rt".into(),
                    workspace: "w".into()
                }
            )
            .is_err()
        );
        let err = Task::create(
            "t",
            "p",
            "r",
            Layer::Root,
            vec!["a".into()],
            vec![],
            vec![],
            Target {
                runtime_id: "rt".into(),
                workspace: "w".into(),
            },
        )
        .err()
        .unwrap();
        assert!(err.contains("checks"));
        let err = Task::create(
            "t",
            "p",
            "r",
            Layer::Root,
            vec!["a".into()],
            vec![],
            vec!["c".into()],
            Target {
                runtime_id: "".into(),
                workspace: "w".into(),
            },
        )
        .err()
        .unwrap();
        assert!(err.contains("runtimeId"));
        assert_eq!(sample().state, State::Pending);
    }

    #[test]
    fn transitions_follow_five_states() {
        let mut t = sample();
        // 回执不全被拒。
        let err = t
            .dispatch(Receipt {
                runtime_id: "rt-1".into(),
                attempt_id: "a-1".into(),
                lease_id: "".into(),
            })
            .unwrap_err();
        assert!(err.contains("回执不全"));
        // runtimeId 与目标不一致被拒。
        assert!(
            t.dispatch(Receipt {
                runtime_id: "rt-2".into(),
                attempt_id: "a-1".into(),
                lease_id: "l-1".into(),
            })
            .is_err()
        );
        t.dispatch(Receipt {
            runtime_id: "rt-1".into(),
            attempt_id: "a-1".into(),
            lease_id: "l-1".into(),
        })
        .unwrap();
        assert_eq!(t.state, State::Running);
        // 执行中不能回报前先验收、也不能二次派发。
        assert!(
            t.decide(Verdict {
                passed: true,
                conclusion: "x".into()
            })
            .is_err()
        );
        assert!(
            t.dispatch(Receipt {
                runtime_id: "rt-1".into(),
                attempt_id: "a-2".into(),
                lease_id: "l-2".into()
            })
            .is_err()
        );
        // 非本 attempt 回报被拒。
        assert!(t.submit("a-2", "现场结果").is_err());
        t.submit("a-1", "现场结果").unwrap();
        assert_eq!(t.state, State::AwaitingReview);
        t.decide(Verdict {
            passed: true,
            conclusion: "回读通过".into(),
        })
        .unwrap();
        assert_eq!(t.state, State::Accepted);
        assert!(
            t.decide(Verdict {
                passed: false,
                conclusion: "重复".into()
            })
            .is_err()
        );
    }

    #[test]
    fn failed_path_and_empty_conclusion() {
        let mut t = sample();
        t.dispatch(Receipt {
            runtime_id: "rt-1".into(),
            attempt_id: "a-1".into(),
            lease_id: "l-1".into(),
        })
        .unwrap();
        t.submit("a-1", "现场结果").unwrap();
        assert!(
            t.decide(Verdict {
                passed: false,
                conclusion: "".into()
            })
            .is_err()
        );
        t.decide(Verdict {
            passed: false,
            conclusion: "回读失败".into(),
        })
        .unwrap();
        assert_eq!(t.state, State::Failed);
    }

    #[test]
    fn public_fields_have_no_local_pane() {
        let json = serde_json::to_string(&sample()).unwrap();
        assert!(!json.to_lowercase().contains("pane"));
        let view = serde_json::to_string(&view()).unwrap();
        assert!(!view.to_lowercase().contains("pane"));
    }
}

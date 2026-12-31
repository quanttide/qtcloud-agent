mod audit;
mod registry;
mod remote;
mod session;
mod task;
mod util;

use clap::{Parser, Subcommand, ValueEnum};
use std::path::PathBuf;

/// 量潮智能体云 CLI：会话取用与注册中心对照
#[derive(Parser)]
#[command(name = "qtcloud-agent", version, about = "会话取用与注册中心对照")]
struct Cli {
    /// 运行模式：local 仅开发诊断；remote 为生产运维路径（指向控制面）
    #[arg(long, value_enum, default_value_t = Mode::Local)]
    mode: Mode,
    #[command(subcommand)]
    command: Command,
}

#[derive(Copy, Clone, PartialEq, Eq, ValueEnum)]
enum Mode {
    /// 本地模式：仅开发诊断（会话取用、注册中心对照）
    Local,
    /// 远程模式：生产运维路径，指向控制面，凭身份云 JWT
    Remote,
}

#[derive(Subcommand)]
enum Command {
    /// 注册中心：与本地 agent 配置对照
    #[command(subcommand)]
    Registry(RegistryCommand),
    /// 会话：找出来、看清楚、按归属筛、交出去前先审计（仅本地模式）
    #[command(subcommand)]
    Session(SessionCommand),
    /// 任务模型视图（只读；CLI 不落生产任务账本）
    #[command(subcommand)]
    Task(TaskCommand),
    /// 远程模式命令：指向控制面（需 --mode remote）
    #[command(subcommand)]
    Remote(RemoteCommand),
}

#[derive(Subcommand)]
enum TaskCommand {
    /// 看任务模型字段与五态
    View {
        /// 输出 JSON
        #[arg(long)]
        json: bool,
    },
}

#[derive(Subcommand)]
enum RemoteCommand {
    /// 连接自测：带身份云 JWT 请求控制面，验证地址与凭据可用
    Ping,
}

#[derive(Subcommand)]
enum RegistryCommand {
    /// 对照注册中心与本地 agent 配置
    Status {
        /// 注册中心路径（默认取 QTCLOUD_AGENT_REGISTRY，回退 data/profile/default/agents）
        #[arg(long)]
        path: Option<PathBuf>,
        /// 逐个列出本地自定义文件
        #[arg(long)]
        verbose: bool,
        /// 输出机器可读 JSON
        #[arg(long)]
        json: bool,
    },
}

#[derive(Subcommand)]
enum SessionCommand {
    /// 列出会话（按记录时的 cwd 判定归属）
    List {
        /// 只列某个 harness 的会话（默认全部）
        #[arg(long, value_enum)]
        agent: Option<Harness>,
        /// 按目录归属筛选（默认当前目录）
        #[arg(long, conflicts_with = "all")]
        cwd: Option<PathBuf>,
        /// 不按目录筛选
        #[arg(long)]
        all: bool,
        /// 输出 JSON
        #[arg(long)]
        json: bool,
    },
    /// 看一个会话的详情
    Show {
        /// 会话 id
        id: String,
        /// 只在某个 harness 里找
        #[arg(long, value_enum)]
        agent: Option<Harness>,
        /// 输出 JSON
        #[arg(long)]
        json: bool,
    },
    /// 审计目录里的敏感串（只读，命中即非零退出）
    Audit {
        /// 目录或文件
        path: PathBuf,
        /// 输出 JSON
        #[arg(long)]
        json: bool,
    },
}

#[derive(Copy, Clone, PartialEq, Eq, ValueEnum)]
enum Harness {
    /// DeepSeek Harness（$DSH_HOME，默认 ~/.dsh）
    Dsh,
    /// pi（~/.pi/agent/sessions）
    Pi,
    /// OpenCode（~/.local/share/opencode/opencode.db）
    Opencode,
    /// Hermes（~/.hermes/state.db）
    Hermes,
}

impl Harness {
    fn name(self) -> &'static str {
        match self {
            Harness::Dsh => "dsh",
            Harness::Pi => "pi",
            Harness::Opencode => "opencode",
            Harness::Hermes => "hermes",
        }
    }
}

const ALL: [&str; 4] = ["dsh", "pi", "opencode", "hermes"];

fn main() {
    let cli = Cli::parse();
    let code = match (cli.mode, cli.command) {
        (Mode::Local, Command::Registry(cmd)) => match cmd {
            RegistryCommand::Status {
                path,
                verbose,
                json,
            } => registry::status(&registry_path(path), verbose, json),
        },
        (Mode::Local, Command::Session(cmd)) => match cmd {
            SessionCommand::List {
                agent,
                cwd,
                all,
                json,
            } => {
                let agents: Vec<&str> = match agent {
                    Some(h) => vec![h.name()],
                    None => ALL.to_vec(),
                };
                let target = if all {
                    None
                } else {
                    Some(cwd.unwrap_or_else(current_dir))
                };
                session::list(&agents, target.as_deref(), all, json)
            }
            SessionCommand::Show { id, agent, json } => {
                let agents: Vec<&str> = match agent {
                    Some(h) => vec![h.name()],
                    None => ALL.to_vec(),
                };
                session::show(&agents, &id, json)
            }
            SessionCommand::Audit { path, json } => audit::run(&path, json),
        },
        (Mode::Local, Command::Task(TaskCommand::View { json })) => task_view(json),
        (Mode::Remote, Command::Remote(RemoteCommand::Ping)) => {
            match remote::RemoteConfig::from_env() {
                Ok(cfg) => match remote::ping(&cfg) {
                    Ok(msg) => {
                        println!("{msg}");
                        0
                    }
                    Err(e) => {
                        eprintln!("{e}");
                        3
                    }
                },
                Err(e) => {
                    eprintln!("{e}");
                    2
                }
            }
        }
        (Mode::Remote, _) => {
            eprintln!("本地诊断命令只在 --mode local 可用；远程模式不降级本地");
            2
        }
        (Mode::Local, Command::Remote(_)) => {
            eprintln!("远程命令需要 --mode remote");
            2
        }
    };
    std::process::exit(code);
}

fn task_view(json: bool) -> i32 {
    let view = task::view();
    if json {
        println!(
            "{}",
            serde_json::to_string_pretty(&view).unwrap_or_else(|_| "{}".into())
        );
    } else {
        println!("任务模型（字段与 provider 侧共用一份；只读控制面账本，CLI 不落生产任务账本）");
        for field in task::FIELDS {
            println!("- {field}");
        }
        for key in [
            "pending",
            "running",
            "awaiting_review",
            "accepted",
            "failed",
        ] {
            let label = match key {
                "pending" => task::State::Pending.label(),
                "running" => task::State::Running.label(),
                "awaiting_review" => task::State::AwaitingReview.label(),
                "accepted" => task::State::Accepted.label(),
                _ => task::State::Failed.label(),
            };
            println!("状态：{key}（{label}）");
        }
    }
    0
}

fn current_dir() -> PathBuf {
    std::env::current_dir().unwrap_or_else(|_| PathBuf::from("."))
}

fn registry_path(cli: Option<PathBuf>) -> PathBuf {
    cli.or_else(|| std::env::var_os("QTCLOUD_AGENT_REGISTRY").map(PathBuf::from))
        .unwrap_or_else(|| PathBuf::from("data/profile/default/agents"))
}

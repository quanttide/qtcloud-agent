//! 远程模式：指向控制面的生产运维路径。
//!
//! 凭据只取身份云 JWT，不要求也不发送租户头；缺少地址或凭据时直接拒绝，不降级本地模式。
//! 本批只做连接自测（对本地替身控制面做真实 HTTP 请求）。

use std::io::{BufRead, BufReader, Write};
use std::net::{SocketAddr, TcpStream, ToSocketAddrs};
use std::time::Duration;

/// 控制面地址环境变量。
pub const ENV_URL: &str = "QTCLOUD_AGENT_PROVIDER_URL";
/// 身份云 JWT 环境变量。
pub const ENV_TOKEN: &str = "QTCLOUD_AGENT_AUTH_TOKEN";

/// 远程模式配置。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RemoteConfig {
    pub base_url: String,
    pub token: String,
}

impl RemoteConfig {
    /// 从显式给出值构造并校验（缺地址或缺凭据一律拒绝）。
    pub fn from_values(base_url: &str, token: &str) -> Result<Self, String> {
        let base = base_url.trim().trim_end_matches('/').to_string();
        if base.is_empty() {
            return Err(format!(
                "远程模式缺少控制面地址：请设置 {ENV_URL}（不降级本地模式）"
            ));
        }
        if !base.starts_with("http://") {
            return Err(format!("远程模式控制面地址只支持 http://：{base}"));
        }
        if token.trim().is_empty() {
            return Err(format!(
                "远程模式缺少身份云 JWT：请设置 {ENV_TOKEN}（不降级本地模式）"
            ));
        }
        Ok(Self {
            base_url: base,
            token: token.trim().to_string(),
        })
    }

    /// 从给定查找函数取配置（测试可注入，避免改环境变量）。
    pub fn from_lookup<F>(lookup: F) -> Result<Self, String>
    where
        F: Fn(&str) -> Option<String>,
    {
        let url = lookup(ENV_URL).unwrap_or_default();
        let token = lookup(ENV_TOKEN).unwrap_or_default();
        Self::from_values(&url, &token)
    }

    /// 从进程环境读取配置。
    pub fn from_env() -> Result<Self, String> {
        Self::from_lookup(|key| std::env::var(key).ok())
    }
}

/// 解析 `http://host[:port][/path]` 为 socket 地址与端口。
fn parse_http(base_url: &str) -> Result<(String, u16), String> {
    let rest = base_url
        .strip_prefix("http://")
        .ok_or_else(|| format!("远程模式控制面地址只支持 http://：{base_url}"))?;
    let authority = rest.split('/').next().unwrap_or("");
    if authority.is_empty() {
        return Err("控制面地址缺 host".into());
    }
    let (host, port) = match authority.rsplit_once(':') {
        Some((h, p)) => (
            h.to_string(),
            p.parse::<u16>()
                .map_err(|_| format!("控制面地址端口不合法：{authority}"))?,
        ),
        None => (authority.to_string(), 80),
    };
    Ok((host, port))
}

/// 连到控制面并请求受保护路径，验证地址与凭据可用。
pub fn ping(cfg: &RemoteConfig) -> Result<String, String> {
    let (host, port) = parse_http(&cfg.base_url)?;
    let addrs: Vec<SocketAddr> = (host.as_str(), port)
        .to_socket_addrs()
        .map_err(|e| format!("解析控制面地址失败：{e}"))?
        .collect();
    let addr = addrs
        .first()
        .copied()
        .ok_or_else(|| "控制面地址无可用解析结果".to_string())?;
    let mut stream = TcpStream::connect_timeout(&addr, Duration::from_secs(5))
        .map_err(|e| format!("连不上控制面 {host}:{port}：{e}"))?;
    let _ = stream.set_read_timeout(Some(Duration::from_secs(5)));
    let _ = stream.set_write_timeout(Some(Duration::from_secs(5)));

    let request = format!(
        "GET /agents HTTP/1.1\r\nHost: {host}:{port}\r\nAuthorization: Bearer {}\r\nConnection: close\r\n\r\n",
        cfg.token
    );
    stream
        .write_all(request.as_bytes())
        .map_err(|e| format!("发送请求失败：{e}"))?;

    let mut reader = BufReader::new(stream);
    let mut status_line = String::new();
    reader
        .read_line(&mut status_line)
        .map_err(|e| format!("读取响应失败：{e}"))?;
    let mut parts = status_line.split_whitespace();
    let _proto = parts.next();
    let status = parts.next().unwrap_or("");
    if status == "200" {
        Ok(format!(
            "已连上控制面 {}：/agents 200（凭据有效）",
            cfg.base_url
        ))
    } else {
        Err(format!(
            "控制面 {} 拒绝：/agents {}（凭据或服务状态异常）",
            cfg.base_url, status
        ))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::net::TcpListener;
    use std::thread;

    fn stub(status: &str) -> String {
        let listener = TcpListener::bind("127.0.0.1:0").unwrap();
        let addr = listener.local_addr().unwrap();
        let reply = format!("HTTP/1.1 {status}\r\nContent-Length: 2\r\n\r\n{{}}");
        thread::spawn(move || {
            if let Ok((mut stream, _)) = listener.accept() {
                let mut buf = [0u8; 1024];
                let _ = std::io::Read::read(&mut stream, &mut buf);
                let _ = stream.write_all(reply.as_bytes());
            }
        });
        format!("http://{addr}")
    }

    #[test]
    fn missing_config_refuses_without_local_fallback() {
        let err = RemoteConfig::from_values("", "tok").unwrap_err();
        assert!(err.contains(ENV_URL));
        let err = RemoteConfig::from_values("http://127.0.0.1:8080", " ").unwrap_err();
        assert!(err.contains(ENV_TOKEN));
        let err = RemoteConfig::from_lookup(|_| None).unwrap_err();
        assert!(err.contains("不降级本地模式"));
    }

    #[test]
    fn ping_local_stub_control_plane() {
        let base = stub("200 OK");
        let cfg = RemoteConfig::from_values(&base, "jwt-token").unwrap();
        let msg = ping(&cfg).expect("200 应通过");
        assert!(msg.contains("200"));

        let base = stub("401 Unauthorized");
        let cfg = RemoteConfig::from_values(&base, "bad-token").unwrap();
        let err = ping(&cfg).unwrap_err();
        assert!(err.contains("401"));
    }
}

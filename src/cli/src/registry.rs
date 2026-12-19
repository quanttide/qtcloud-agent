use crate::session::{EXIT_OK, EXIT_SOURCE};
use crate::util::home_dir;
use saphyr::{LoadableYamlNode, Scalar as YamlScalar, Yaml};
use serde_json::{Map, Value};
use std::collections::{BTreeMap, BTreeSet};
use std::path::{Path, PathBuf};

const EXIT_DIFF: i32 = 1;

#[derive(Clone, Debug)]
enum Val {
    Null,
    Bool(bool),
    Int(i64),
    Float(f64),
    Str(String),
    EmptyMap,
    EmptySeq,
}

impl Val {
    fn eq(&self, other: &Val) -> bool {
        use Val::*;
        match (self, other) {
            (Int(a), Int(b)) => a == b,
            (Int(a), Float(b)) => (*a as f64) == *b,
            (Float(a), Int(b)) => *a == (*b as f64),
            (Float(a), Float(b)) => (a.is_nan() && b.is_nan()) || a == b,
            (Null, Null) | (EmptyMap, EmptyMap) | (EmptySeq, EmptySeq) => true,
            (Bool(a), Bool(b)) => a == b,
            (Str(a), Str(b)) => a == b,
            _ => false,
        }
    }
}

#[derive(Clone)]
struct FileResult {
    name: String,
    status: String,
    diff_paths: Vec<String>,
    reason: String,
}

fn counts_as_issue(status: &str) -> bool {
    matches!(status, "diff" | "missing" | "unknown")
}

fn agent_local_dir(name: &str) -> Option<PathBuf> {
    let home = home_dir()?;
    match name {
        "zed" => Some(home.join(".config/zed")),
        "opencode" => Some(home.join(".config/opencode")),
        "hermes" => Some(home.join(".hermes")),
        _ => None,
    }
}

fn ext_of(name: &str) -> &str {
    name.rsplit_once('.').map(|(_, e)| e).unwrap_or("")
}

fn stem_of(name: &str) -> &str {
    name.rsplit_once('.').map(|(s, _)| s).unwrap_or(name)
}

/// 对照格式：json/jsonc 一族，yaml/yml 一族；其余不参与
fn config_format(name: &str) -> Option<&'static str> {
    match ext_of(name) {
        "json" | "jsonc" => Some("json"),
        "yaml" | "yml" => Some("yaml"),
        _ => None,
    }
}

fn family(ext: &str) -> &str {
    match ext {
        "json" | "jsonc" => "json",
        "yaml" | "yml" => "yaml",
        other => other,
    }
}

fn display_path(path: &str) -> String {
    if path.is_empty() {
        "/".to_string()
    } else {
        path.to_string()
    }
}

fn join_path(prefix: &str, key: &str) -> String {
    if prefix.is_empty() {
        key.to_string()
    } else {
        format!("{prefix}.{key}")
    }
}

// ---- 对照 ----

fn compare_config(
    reg_name: &str,
    reg_data: &str,
    local_name: &str,
    local_data: Option<&str>,
) -> FileResult {
    let Some(format) = config_format(reg_name) else {
        return FileResult {
            name: reg_name.to_string(),
            status: "skip".into(),
            diff_paths: Vec::new(),
            reason: String::new(),
        };
    };
    let reg = match parse_flat(format, reg_data) {
        Ok(v) => v,
        Err(e) => {
            return FileResult {
                name: reg_name.to_string(),
                status: "unknown".into(),
                diff_paths: Vec::new(),
                reason: format!("注册中心配置无法解析：{e}"),
            };
        }
    };
    let Some(local_data) = local_data else {
        return FileResult {
            name: reg_name.to_string(),
            status: "missing".into(),
            diff_paths: Vec::new(),
            reason: String::new(),
        };
    };
    let Some(local_format) = config_format(local_name) else {
        return FileResult {
            name: reg_name.to_string(),
            status: "unknown".into(),
            diff_paths: Vec::new(),
            reason: "本机文件不是可对照配置".into(),
        };
    };
    if local_format != format {
        return FileResult {
            name: reg_name.to_string(),
            status: "unknown".into(),
            diff_paths: Vec::new(),
            reason: "两侧配置格式不同".into(),
        };
    }
    let local = match parse_flat(local_format, local_data) {
        Ok(v) => v,
        Err(e) => {
            return FileResult {
                name: reg_name.to_string(),
                status: "unknown".into(),
                diff_paths: Vec::new(),
                reason: format!("本机配置无法解析：{e}"),
            };
        }
    };

    let paths = diff_paths(&reg, &local);
    if paths.is_empty() {
        FileResult {
            name: reg_name.to_string(),
            status: "ok".into(),
            diff_paths: Vec::new(),
            reason: String::new(),
        }
    } else {
        FileResult {
            name: reg_name.to_string(),
            status: "diff".into(),
            diff_paths: paths,
            reason: String::new(),
        }
    }
}

fn parse_flat(format: &str, data: &str) -> Result<BTreeMap<String, Val>, String> {
    if format == "json" {
        parse_json_flat(data)
    } else {
        parse_yaml_flat(data)
    }
}

fn diff_paths(a: &BTreeMap<String, Val>, b: &BTreeMap<String, Val>) -> Vec<String> {
    let mut paths = BTreeSet::new();
    for (key, av) in a {
        match b.get(key) {
            Some(bv) if av.eq(bv) => {}
            _ => {
                paths.insert(display_path(key));
            }
        }
    }
    for key in b.keys() {
        if !a.contains_key(key) {
            paths.insert(display_path(key));
        }
    }
    paths.into_iter().collect()
}

// ---- JSON / JSONC ----

fn parse_json_flat(data: &str) -> Result<BTreeMap<String, Val>, String> {
    let cleaned = strip_jsonc(data)?;
    let value: Value = serde_json::from_str(&cleaned).map_err(|e| e.to_string())?;
    let mut out = BTreeMap::new();
    flatten_json(&value, "", &mut out);
    Ok(out)
}

/// 去行注释与尾逗号；字符串内容与转义不参与处理
fn strip_jsonc(raw: &str) -> Result<String, String> {
    let mut out = String::with_capacity(raw.len());
    let mut in_string = false;
    let mut escaped = false;
    let mut chars = raw.char_indices().peekable();
    while let Some((i, c)) = chars.next() {
        if in_string {
            out.push(c);
            if escaped {
                escaped = false;
                continue;
            }
            if c == '\\' {
                escaped = true;
            } else if c == '"' {
                in_string = false;
            }
            continue;
        }
        if c == '"' {
            in_string = true;
            out.push(c);
            continue;
        }
        if c == '/' && matches!(chars.peek(), Some((_, '/'))) {
            chars.next();
            while let Some(&(_, c2)) = chars.peek() {
                if c2 == '\n' {
                    break;
                }
                chars.next();
            }
            out.push('\n');
            continue;
        }
        if c == ',' {
            let mut lookahead = chars.clone();
            let mut skip = false;
            while let Some(&(_, c2)) = lookahead.peek() {
                if c2.is_whitespace() {
                    lookahead.next();
                    continue;
                }
                skip = c2 == '}' || c2 == ']';
                break;
            }
            if skip {
                continue;
            }
        }
        let _ = i;
        out.push(c);
    }
    if in_string {
        return Err("字符串未闭合".into());
    }
    Ok(out)
}

fn flatten_json(value: &Value, path: &str, out: &mut BTreeMap<String, Val>) {
    match value {
        Value::Object(map) => {
            if map.is_empty() {
                out.insert(path.to_string(), Val::EmptyMap);
                return;
            }
            for (k, v) in map {
                flatten_json(v, &join_path(path, k), out);
            }
        }
        Value::Array(arr) => {
            if arr.is_empty() {
                out.insert(path.to_string(), Val::EmptySeq);
                return;
            }
            for (i, item) in arr.iter().enumerate() {
                flatten_json(item, &format!("{path}[{i}]"), out);
            }
        }
        Value::Null => {
            out.insert(path.to_string(), Val::Null);
        }
        Value::Bool(b) => {
            out.insert(path.to_string(), Val::Bool(*b));
        }
        Value::String(s) => {
            out.insert(path.to_string(), Val::Str(s.clone()));
        }
        Value::Number(n) => {
            if let Some(i) = n.as_i64() {
                out.insert(path.to_string(), Val::Int(i));
            } else if let Some(u) = n.as_u64() {
                if u <= i64::MAX as u64 {
                    out.insert(path.to_string(), Val::Int(u as i64));
                } else {
                    out.insert(path.to_string(), Val::Float(u as f64));
                }
            } else {
                out.insert(path.to_string(), Val::Float(n.as_f64().unwrap_or(f64::NAN)));
            }
        }
    }
}

// ---- YAML ----

fn parse_yaml_flat(data: &str) -> Result<BTreeMap<String, Val>, String> {
    let docs = Yaml::load_from_str(data).map_err(|e| format!("{e}"))?;
    if docs.len() > 1 {
        return Err("存在多个 YAML 文档，无法比较".into());
    }
    let mut out = BTreeMap::new();
    match docs.first() {
        None => {
            out.insert(String::new(), Val::Null);
        }
        Some(doc) => flatten_yaml(doc, "", &mut out, 0)?,
    }
    Ok(out)
}

fn flatten_yaml(
    node: &Yaml,
    path: &str,
    out: &mut BTreeMap<String, Val>,
    depth: usize,
) -> Result<(), String> {
    if depth > 100 {
        return Err("别名嵌套过深".into());
    }
    match node {
        Yaml::Value(scalar) => {
            out.insert(path.to_string(), yaml_scalar(scalar)?);
            Ok(())
        }
        Yaml::Sequence(seq) => {
            if seq.is_empty() {
                out.insert(path.to_string(), Val::EmptySeq);
                return Ok(());
            }
            for (i, item) in seq.iter().enumerate() {
                flatten_yaml(item, &format!("{path}[{i}]"), out, depth)?;
            }
            Ok(())
        }
        Yaml::Mapping(map) => {
            if map.is_empty() {
                out.insert(path.to_string(), Val::EmptyMap);
                return Ok(());
            }
            let mut seen: BTreeSet<String> = BTreeSet::new();
            for (key_node, value) in map.iter() {
                let key = yaml_key(key_node)?;
                if !seen.insert(key.clone()) {
                    return Err(format!("重复键 {key:?}"));
                }
                flatten_yaml(value, &join_path(path, &key), out, depth)?;
            }
            Ok(())
        }
        Yaml::Tagged(_, inner) => flatten_yaml(inner, path, out, depth),
        Yaml::Alias(_) => Err("别名未解析".into()),
        Yaml::Representation(_, _, _) => Err("未解析的标量表示".into()),
        Yaml::BadValue => Err("YAML 值不可用".into()),
    }
}

fn yaml_key(node: &Yaml) -> Result<String, String> {
    match node {
        Yaml::Value(YamlScalar::String(s)) => {
            if s.as_ref() == "<<" {
                Err("存在 merge key（<<），无法可靠比较".into())
            } else {
                Ok(s.to_string())
            }
        }
        _ => Err("存在非字符串键，无法可靠比较".into()),
    }
}

fn yaml_scalar(scalar: &YamlScalar) -> Result<Val, String> {
    match scalar {
        YamlScalar::Null => Ok(Val::Null),
        YamlScalar::Boolean(b) => Ok(Val::Bool(*b)),
        YamlScalar::Integer(i) => Ok(Val::Int(*i)),
        YamlScalar::FloatingPoint(f) => Ok(Val::Float(f.into_inner())),
        YamlScalar::String(s) => Ok(Val::Str(s.to_string())),
    }
}

// ---- 状态命令 ----

fn compare_agent(name: &str, dir: &Path) -> Result<(Value, usize), String> {
    let local_dir = agent_local_dir(name);
    let local_exists = local_dir.as_deref().map(|p| p.is_dir()).unwrap_or(false);

    let mut local_entries = Vec::new();
    if let Some(p) = &local_dir
        && let Ok(rd) = std::fs::read_dir(p)
    {
        for e in rd
            .flatten()
            .filter(|e| e.file_type().map(|t| t.is_file()).unwrap_or(false))
        {
            local_entries.push(e.file_name().to_string_lossy().into_owned());
        }
    }

    let mut files: Vec<FileResult> = Vec::new();
    let mut registry_files: Vec<_> = std::fs::read_dir(dir)
        .map_err(|e| format!("读取注册目录 {} 失败: {e}", dir.display()))?
        .flatten()
        .filter(|e| e.file_type().map(|t| t.is_file()).unwrap_or(false))
        .collect();
    registry_files.sort_by_key(|e| e.file_name());

    for entry in registry_files {
        let fname = entry.file_name().to_string_lossy().into_owned();
        if config_format(&fname).is_none() {
            files.push(FileResult {
                name: fname,
                status: "skip".into(),
                diff_paths: Vec::new(),
                reason: String::new(),
            });
            continue;
        }
        let reg_data = std::fs::read_to_string(entry.path())
            .map_err(|e| format!("读取 {} 失败: {e}", entry.path().display()))?;
        let Some(local_dir) = &local_dir else {
            files.push(FileResult {
                name: fname,
                status: "unknown".into(),
                diff_paths: Vec::new(),
                reason: "本机未定义该 agent 的配置目录".into(),
            });
            continue;
        };
        let matched = match_local(&fname, local_dir, &local_entries);
        let Some(local_path) = matched else {
            files.push(FileResult {
                name: fname,
                status: "missing".into(),
                diff_paths: Vec::new(),
                reason: String::new(),
            });
            continue;
        };
        let local_name = local_path
            .file_name()
            .map(|n| n.to_string_lossy().into_owned())
            .unwrap_or_default();
        let local_data = std::fs::read_to_string(&local_path).ok();
        files.push(compare_config(
            &fname,
            &reg_data,
            &local_name,
            local_data.as_deref(),
        ));
    }

    let issue_count = files.iter().filter(|f| counts_as_issue(&f.status)).count();

    let mut agent_obj = Map::new();
    agent_obj.insert("name".into(), Value::String(name.to_string()));
    if let Some(p) = &local_dir {
        agent_obj.insert(
            "localDir".into(),
            Value::String(p.to_string_lossy().into_owned()),
        );
    }
    agent_obj.insert("localExists".into(), Value::Bool(local_exists));
    let files_json: Vec<Value> = files.iter().map(file_to_json).collect();
    agent_obj.insert("files".into(), Value::Array(files_json));
    agent_obj.insert("issueCount".into(), Value::from(issue_count as u64));

    Ok((Value::Object(agent_obj), issue_count))
}

fn file_to_json(f: &FileResult) -> Value {
    let mut obj = Map::new();
    obj.insert("name".into(), Value::String(f.name.clone()));
    obj.insert("status".into(), Value::String(f.status.clone()));
    if !f.diff_paths.is_empty() {
        obj.insert(
            "diffPaths".into(),
            Value::Array(f.diff_paths.iter().cloned().map(Value::String).collect()),
        );
    }
    if !f.reason.is_empty() {
        obj.insert("reason".into(), Value::String(f.reason.clone()));
    }
    Value::Object(obj)
}

fn match_local(reg_name: &str, local_dir: &Path, entries: &[String]) -> Option<PathBuf> {
    let direct = local_dir.join(reg_name);
    if direct.is_file() {
        return Some(direct);
    }
    let stem = stem_of(reg_name);
    let fam = family(ext_of(reg_name));
    entries.iter().find_map(|name| {
        if stem_of(name) == stem && family(ext_of(name)) == fam {
            Some(local_dir.join(name))
        } else {
            None
        }
    })
}

pub fn status(registry: &Path, verbose: bool, json: bool) -> i32 {
    if !registry.is_dir() {
        eprintln!("错误: 注册中心路径不存在: {}", registry.display());
        return EXIT_SOURCE;
    }

    let mut agents: Vec<_> = std::fs::read_dir(registry)
        .into_iter()
        .flatten()
        .flatten()
        .filter(|e| e.file_type().map(|t| t.is_dir()).unwrap_or(false))
        .collect();
    agents.sort_by_key(|e| e.file_name());

    if agents.is_empty() {
        eprintln!("错误: 注册中心为空: {}", registry.display());
        return EXIT_SOURCE;
    }

    let mut reports: Vec<Value> = Vec::new();
    let mut total_issue = 0usize;
    let mut uncomparable: Vec<String> = Vec::new();

    for entry in &agents {
        let name = entry.file_name().to_string_lossy().into_owned();
        if agent_local_dir(&name).is_none() {
            uncomparable.push(name.clone());
        }
        match compare_agent(&name, &entry.path()) {
            Ok((report, issues)) => {
                total_issue += issues;
                reports.push(report);
            }
            Err(e) => {
                eprintln!("错误: {e}");
                return EXIT_SOURCE;
            }
        }
    }

    if json {
        let payload = serde_json::json!({
            "agents": reports,
            "issueCount": total_issue,
            "uncomparable": uncomparable,
        });
        println!("{}", serde_json::to_string_pretty(&payload).unwrap());
    } else {
        for report in &reports {
            let name = report.get("name").and_then(|v| v.as_str()).unwrap_or("");
            println!("\n── {name} ──");
            if let Some(files) = report.get("files").and_then(|v| v.as_array()) {
                for f in files {
                    let fname = f.get("name").and_then(|v| v.as_str()).unwrap_or("");
                    let st = f.get("status").and_then(|v| v.as_str()).unwrap_or("");
                    match st {
                        "ok" => println!("  ✓ {fname:<30}   一致"),
                        "diff" => {
                            let paths: Vec<String> = f
                                .get("diffPaths")
                                .and_then(|v| v.as_array())
                                .map(|a| {
                                    a.iter()
                                        .filter_map(|x| x.as_str().map(str::to_string))
                                        .collect()
                                })
                                .unwrap_or_default();
                            println!("  ⚠ {fname:<30}   差异: {}", paths.join(", "));
                        }
                        "missing" => println!("  ✗ {fname:<30}   缺失"),
                        "unknown" => println!(
                            "  ? {fname:<30}   无法比较: {}",
                            f.get("reason").and_then(|v| v.as_str()).unwrap_or("")
                        ),
                        _ => println!("  · {fname:<30}   (文档，跳过)"),
                    }
                }
            }
            if let Some(local_dir) = report.get("localDir").and_then(|v| v.as_str())
                && verbose
                && !report
                    .get("localExists")
                    .and_then(|v| v.as_bool())
                    .unwrap_or(false)
            {
                println!("  本地目录不存在: {local_dir}");
            }
        }
        println!(
            "\n总览: {} 个 agent 中 {} 项问题",
            reports.len(),
            total_issue
        );
        if !uncomparable.is_empty() {
            println!("无法比较: {}", uncomparable.join(", "));
        }
    }

    if total_issue == 0 && uncomparable.is_empty() {
        EXIT_OK
    } else {
        EXIT_DIFF
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::Value as Json;

    fn fixture_dir() -> PathBuf {
        PathBuf::from(env!("CARGO_MANIFEST_DIR"))
            .join("..")
            .join("..")
            .join("comparison")
            .join("fixtures")
    }

    #[test]
    fn strip_jsonc_handles_strings_and_escapes() {
        let raw = "{\n  // 注释\n  \"url\": \"https://example.com/a\",\n  \"q\": \"a\\\"b\",\n}";
        let out = strip_jsonc(raw).unwrap();
        let parsed: Json = serde_json::from_str(&out).unwrap();
        assert_eq!(parsed["url"], "https://example.com/a");
        assert_eq!(parsed["q"], "a\"b");
    }

    #[test]
    fn file_name_family_pairs() {
        assert_eq!(family(ext_of("opencode.jsonc")), "json");
        assert_eq!(family(ext_of("config.yml")), "yaml");
        assert_eq!(stem_of("opencode.jsonc"), "opencode");
    }

    #[test]
    fn fixtures_match_expectations() {
        let dir = fixture_dir();
        let raw = std::fs::read_to_string(dir.join("cases.json")).unwrap();
        let doc: Json = serde_json::from_str(&raw).unwrap();
        let cases = doc.get("cases").and_then(|v| v.as_array()).unwrap();
        assert!(!cases.is_empty());

        for case in cases {
            let id = case.get("id").and_then(|v| v.as_str()).unwrap();
            let reg_rel = case.get("registry").and_then(|v| v.as_str()).unwrap();
            let reg_name = Path::new(reg_rel)
                .file_name()
                .unwrap()
                .to_string_lossy()
                .into_owned();
            let reg_data = std::fs::read_to_string(dir.join(reg_rel)).unwrap();

            let local_rel = case.get("local").and_then(|v| v.as_str());
            let local_exists = case
                .get("localExists")
                .and_then(|v| v.as_bool())
                .unwrap_or(true);
            let (local_name, local_data) = match local_rel {
                Some(rel) => {
                    let name = Path::new(rel)
                        .file_name()
                        .unwrap()
                        .to_string_lossy()
                        .into_owned();
                    (name, Some(std::fs::read_to_string(dir.join(rel)).unwrap()))
                }
                None => (String::new(), None),
            };
            let local_ref = if local_exists {
                local_data.as_deref()
            } else {
                None
            };

            let res = compare_config(&reg_name, &reg_data, &local_name, local_ref);

            let want_status = case.get("status").and_then(|v| v.as_str()).unwrap();
            assert_eq!(res.status, want_status, "case {id}");
            let want_paths: Vec<String> = case
                .get("diffPaths")
                .and_then(|v| v.as_array())
                .map(|a| {
                    a.iter()
                        .filter_map(|x| x.as_str().map(str::to_string))
                        .collect()
                })
                .unwrap_or_default();
            assert_eq!(res.diff_paths, want_paths, "case {id}");
            let expect_reason = case
                .get("expectReason")
                .and_then(|v| v.as_bool())
                .unwrap_or(false);
            assert_eq!(!res.reason.is_empty(), expect_reason, "case {id}");
            assert_eq!(
                counts_as_issue(&res.status),
                matches!(want_status, "diff" | "missing" | "unknown"),
                "case {id}"
            );
        }
    }
}

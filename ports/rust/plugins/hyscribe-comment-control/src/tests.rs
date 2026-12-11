// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against what PHP answered (`tests/golden/`), and its edges.

use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::Host;

use super::*;
use crate::json::{Json, parse};
use crate::settings::Settings;

const STATES: &str = include_str!("../reference/states.tsv");
const FILTERS: &str = include_str!("../tests/golden/filters.tsv");
const ACTIVATE: &str = include_str!("../tests/golden/activate.tsv");
const UNINSTALL: &str = include_str!("../tests/golden/uninstall.tsv");

/// The posts the oracle's rows name, `note` left out: a type that is not
/// public is not one the host lets an extension read.
const POSTS: [(&str, u64, &str); 5] = [
    ("post", 1, "post"),
    ("page", 2, "page"),
    ("attachment", 3, "attachment"),
    ("book", 4, "book"),
    ("ten", 5, "10"),
];

fn host(options_json: &str) -> Host<DisableComments> {
    let host = Host::<DisableComments>::new();
    host.init().unwrap();
    host.state(|state| {
        state
            .options
            .insert(live::OPTION.into(), Value::Json(options_json.into()));
        for (_, id, post_type) in POSTS {
            state.posts.push(Post {
                id,
                post_type: post_type.into(),
                ..Post::default()
            });
        }
    });
    host
}

fn id_of(label: &str) -> i64 {
    match label {
        "missing" => 999_999,
        "note" => 6,
        _ => POSTS.iter().find(|p| p.0 == label).unwrap().1 as i64,
    }
}

/// A filter's input and PHP's answer as the oracle prints them, and the
/// port's answer in the same form.
fn run(host: &Host<DisableComments>, hook: &str, input: &str, label: &str) -> String {
    let value = match hook {
        "get_comments_number" => Value::Text(input.into()),
        _ => Value::Bool(input == "true"),
    };
    match host.filter(hook, value, &[Value::Int(id_of(label))]) {
        Value::Bool(b) => b.to_string(),
        Value::Text(text) => text,
        other => panic!("{other:?}"),
    }
}

#[test]
fn filters_answer_as_php_does() {
    let mut rows = 0;
    for line in FILTERS.lines() {
        let [state, label, hook, input, php] = line.split('\t').collect::<Vec<_>>()[..] else {
            panic!("{line}");
        };
        let json = STATES
            .lines()
            .find_map(|l| l.strip_prefix(state)?.strip_prefix('\t'))
            .unwrap();
        let ours = run(&host(json), hook, input, label);
        let left_to_core =
            Settings::parse(json).is_none_or(|s| s.needs_type() && label == "note" && php != input);
        match left_to_core {
            // Not followed: the value stays as core has it.
            true => assert_eq!(ours, input, "{line}"),
            false => assert_eq!(ours, php, "{line}"),
        }
        rows += 1;
    }
    assert_eq!(rows, 27 * 42);
}

#[test]
fn rows_left_to_core_are_the_ones_the_port_cannot_follow() {
    let unsupported: Vec<&str> = STATES
        .lines()
        .filter_map(|l| l.split_once('\t'))
        .filter(|(_, json)| Settings::parse(json).is_none())
        .map(|(state, _)| state)
        .collect();
    assert_eq!(
        unsupported,
        [
            "exclude-logged-out",
            "exclude-administrator",
            "rules-auto-close",
            "allowed"
        ]
    );
    // PHP closes comments for an administrator's exclusion that a visitor is
    // not in, which the port does not know, and leaves a visitor's open.
    let closed = |state: &str| {
        FILTERS
            .lines()
            .any(|l| l.starts_with(&format!("{state}\tpost\tcomments_open\ttrue\tfalse")))
    };
    assert!(closed("exclude-administrator") && closed("allowed") && closed("rules-auto-close"));
    assert!(!closed("exclude-logged-out"));
}

#[test]
fn the_filters_run_where_core_runs_them() {
    let host = host("{}");
    let hooks: Vec<_> = host.state(|s| s.hooks()).into_iter().collect();
    let names: Vec<_> = hooks
        .iter()
        .map(|h| (h.hook.as_str(), h.priority))
        .collect();
    assert_eq!(
        names,
        [
            ("comments_open", 20),
            ("pings_open", 20),
            ("get_comments_number", 20)
        ]
    );
}

#[test]
fn other_values_and_options_pass_through() {
    let host = host(r#"{"disabled_post_types":[],"remove_everywhere":true}"#);
    let args = [Value::Int(1)];
    assert_eq!(
        host.filter("comments_open", Value::Null, &args),
        Value::Bool(false)
    );
    assert_eq!(
        host.filter("get_comments_number", Value::Int(3), &args),
        Value::Text("0".into())
    );
    // No post id: nothing to decide.
    assert_eq!(
        host.filter("comments_open", Value::Bool(true), &[]),
        Value::Bool(true)
    );
    // A negative id reads no post, and everywhere still closes it.
    let negative = [Value::Int(-1)];
    assert_eq!(
        host.filter("comments_open", Value::Bool(true), &negative),
        Value::Bool(false)
    );
    assert_eq!(
        host.filter("get_comments_number", Value::Null, &[]),
        Value::Null
    );
    for stored in [
        None,
        Some(Value::Text("x".into())),
        Some(Value::Json("[".into())),
    ] {
        host.state(|state| {
            state.options.remove(live::OPTION);
            if let Some(stored) = stored {
                state.options.insert(live::OPTION.into(), stored);
            }
        });
        assert_eq!(
            host.filter("comments_open", Value::Bool(true), &args),
            Value::Bool(true)
        );
    }
    host.state(|state| state.fails.insert("options.get"));
    assert_eq!(
        host.filter("comments_open", Value::Bool(true), &args),
        Value::Bool(true)
    );
}

#[test]
fn a_post_the_host_cannot_read_is_left_as_core_has_it() {
    let host = host(r#"{"disabled_post_types":["post"]}"#);
    host.state(|state| state.fails.insert("query.get-post"));
    assert_eq!(
        host.filter("comments_open", Value::Bool(true), &[Value::Int(1)]),
        Value::Bool(true)
    );
}

fn stored(host: &Host<DisableComments>, name: &str) -> String {
    host.state(|state| match state.options.get(name) {
        Some(Value::Json(json)) => json.clone(),
        Some(Value::Text(text)) => format!("{text:?}"),
        _ => "absent".into(),
    })
}

fn rows(golden: &str) -> Vec<(String, String)> {
    golden
        .lines()
        .map(|l| {
            let (name, value) = l.split_once('\t').unwrap();
            (name.into(), value.into())
        })
        .collect()
}

#[test]
fn activation_stores_what_php_stores() {
    let host = Host::<DisableComments>::new();
    host.activate().unwrap();
    for (name, value) in rows(ACTIVATE) {
        assert_eq!(stored(&host, &name), value, "{name}");
    }
}

#[test]
fn activation_keeps_current_settings_and_refuses_others() {
    let host = Host::<DisableComments>::new();
    let put = |value: Value| host.state(|s| s.options.insert(live::OPTION.into(), value));
    let current = r#"{"remove_everywhere":true,"db_version":8}"#;
    put(Value::Json(current.into()));
    host.activate().unwrap();
    assert_eq!(stored(&host, live::OPTION), current);
    // An empty array is a first load.
    put(Value::Json("[]".into()));
    host.activate().unwrap();
    assert_eq!(rows(ACTIVATE)[0].1, stored(&host, live::OPTION));
    for refused in [
        Value::Json(r#"{"db_version":7,"remove_everywhere":true}"#.into()),
        Value::Text("x".into()),
    ] {
        put(refused);
        assert!(host.activate().is_err());
    }
    // Text that is not JSON reads as no settings, which a first load writes over.
    put(Value::Json("[".into()));
    host.activate().unwrap();
    for call in ["options.get", "options.update"] {
        host.state(|s| s.fails.insert(call));
        let error = host.activate().unwrap_err();
        assert!(
            error.contains(&format!("{call} failed in the test host")),
            "{error}"
        );
        host.state(|s| s.fails.remove(call));
    }
    host.state(|s| s.options.remove(live::OPTION));
    host.state(|s| s.fails.insert("options.update"));
    assert!(host.activate().is_err());
}

#[test]
fn uninstall_leaves_what_php_leaves() {
    let host = Host::<DisableComments>::new();
    host.activate().unwrap();
    host.uninstall().unwrap();
    for (name, value) in rows(UNINSTALL) {
        assert_eq!(stored(&host, &name), value, "{name}");
    }
    host.state(|s| s.fails.insert("options.delete"));
    assert!(host.uninstall().is_err());
}

#[test]
fn deactivation_and_a_failed_registration() {
    let host = Host::<DisableComments>::new();
    host.deactivate().unwrap();
    host.state(|s| s.fails.insert("hooks.add"));
    assert!(host.init().is_err());
}

#[test]
fn unknown_callbacks_are_refused() {
    assert!(DisableComments::invoke(99, Vec::new()).is_err());
}

#[test]
fn settings_follow_php_truthiness_and_loose_equality() {
    let parse = |json: &str| Settings::parse(json).unwrap();
    assert!(parse(r#"{"disabled_post_types":[],"remove_everywhere":"1"}"#).disabled(None));
    assert!(!parse(r#"{"disabled_post_types":[],"remove_everywhere":"0"}"#).disabled(None));
    assert!(parse(r#"{"disabled_post_types":[]}"#).needs_type());
    assert!(!parse(r#"{"disabled_post_types":[],"remove_everywhere":true}"#).needs_type());
    let types = parse(r#"{"disabled_post_types":["page"," 1e1",10,1.5,true,null,[1]]}"#);
    assert!(types.disabled(Some("page")));
    assert!(types.disabled(Some("10")) && types.disabled(Some("1.5")));
    assert!(types.disabled(Some("x")), "a stored true equals any type");
    assert!(!types.disabled(Some("")) && !types.disabled(Some("0")) && !types.disabled(None));
    let float = parse(r#"{"disabled_post_types":[1.5,"+inf"]}"#);
    assert!(float.disabled(Some("1.50")) && !float.disabled(Some("2")));
    assert!(!float.disabled(Some("+Infinity")));
    let unmatched = parse(r#"{"disabled_post_types":[null,[1],false]}"#);
    assert!(!unmatched.disabled(Some("x")));
    let plain = parse(r#"{"disabled_post_types":["page",false,"-","1e"]}"#);
    assert!(!plain.disabled(Some("post")));
    assert!(plain.disabled(Some("-")) && plain.disabled(Some("1e")));
    // Not an array of types, or text that is not JSON.
    for json in ["[]", r#"{"disabled_post_types":"post"}"#, "{", "1 2"] {
        assert_eq!(Settings::parse(json), None, "{json}");
    }
}

#[test]
fn settings_left_to_core() {
    let some = |extra: &str| Settings::parse(&format!(r#"{{"disabled_post_types":[]{extra}}}"#));
    assert!(some(r#","enable_exclude_by_role":1,"exclude_by_role":["a"]"#).is_none());
    assert!(some(r#","enable_exclude_by_role":1,"exclude_by_role":[]"#).is_some());
    assert!(some(r#","enable_conditional_rules":1,"conditional_rules":[1]"#).is_none());
    assert!(some(r#","enable_conditional_rules":1,"auto_close_days":7"#).is_none());
    assert!(some(r#","enable_conditional_rules":1"#).is_some());
    assert!(some(r#","allowed_comment_types":["a"]"#).is_none());
    assert!(some(r#","allowed_comment_types":{"x":"a"},"blocked_comment_types":["b"]"#).is_none());
    assert!(some(r#","allowed_comment_types":["a"],"blocked_comment_types":["a"]"#).is_some());
    assert!(some(r#","allowed_comment_types":[1],"blocked_comment_types":["1"]"#).is_none());
    assert!(some(r#","allowed_comment_types":"a""#).is_some());
}

#[test]
fn json_is_read_whole_and_strictly() {
    let read = |text: &str| parse(text);
    assert_eq!(
        read(
            r#" {"a":[1,-2,3.5,1e2,"x\n\"\\\/\b\f\r\t\u00e9\ud83d\ude00"],"b":{},"c":null,"d":false} "#
        ),
        Some(Json::Map(vec![
            (
                "a".into(),
                Json::List(vec![
                    Json::Int(1),
                    Json::Int(-2),
                    Json::Float(3.5),
                    Json::Float(100.0),
                    Json::Str("x\n\"\\/\u{8}\u{c}\r\té😀".into())
                ])
            ),
            ("b".into(), Json::Map(Vec::new())),
            ("c".into(), Json::Null),
            ("d".into(), Json::Bool(false)),
        ]))
    );
    assert_eq!(read("true"), Some(Json::Bool(true)));
    for bad in [
        "",
        "nul",
        "tru",
        "fals",
        "[1,]",
        "[1 2]",
        "[",
        "{\"a\"}",
        "{\"a\":1,}",
        "{a:1}",
        "{\"a\":1 \"b\":2}",
        "\"abc",
        "\"\\x\"",
        "\"\\u12\"",
        "\"\\u1\u{e9}\"",
        "\"\\u1\u{e9}\u{e9}x\"",
        "\"\\ud83d\"",
        "\"\\ud83dx\"",
        "\"\\ud83d\\u12\"",
        "{\"a",
        "\"\\ud83d\\u0041\"",
        "\"\\udc00\"",
        "\"\\",
        "-",
        "1.2.3",
        "{\"a\":",
        "{",
        "\"\u{1}",
        "?",
    ] {
        assert_eq!(read(bad), None, "{bad:?}");
    }
    let deep = format!("{}{}", "[".repeat(40), "]".repeat(40));
    assert_eq!(read(&deep), None);
    assert!(read(&format!("{}{}", "[".repeat(32), "]".repeat(32))).is_some());
    let map_deep = format!("{}1{}", "{\"a\":".repeat(40), "}".repeat(40));
    assert_eq!(read(&map_deep), None);
    assert_eq!(read(&format!("{}{}", "[".repeat(33), "]".repeat(33))), None);
    let map_33 = format!("{}1{}", "{\"a\":".repeat(33), "}".repeat(33));
    assert_eq!(read(&map_33), None);
    assert!(read(&format!("{}1{}", "{\"a\":".repeat(32), "}".repeat(32))).is_some());
}

#[test]
fn json_helpers() {
    let value = parse(r#"{"a":1,"l":[1],"m":{"k":2}}"#).unwrap();
    assert_eq!(value.get("a"), Some(&Json::Int(1)));
    assert_eq!(value.get("z"), None);
    assert_eq!(Json::Int(1).get("a"), None);
    assert_eq!(value.get("l").unwrap().values().unwrap().len(), 1);
    assert_eq!(value.get("m").unwrap().values().unwrap(), [&Json::Int(2)]);
    assert_eq!(value.get("a").unwrap().values(), None);
    let truthy = |t: &str| parse(t).unwrap().truthy();
    assert!(
        truthy("true")
            && truthy("1")
            && truthy("0.5")
            && truthy("\"0.0\"")
            && truthy("[0]")
            && truthy("{\"a\":0}")
    );
    assert!(
        !truthy("null")
            && !truthy("false")
            && !truthy("0")
            && !truthy("0.0")
            && !truthy("\"\"")
            && !truthy("\"0\"")
            && !truthy("[]")
            && !truthy("{}")
    );
}

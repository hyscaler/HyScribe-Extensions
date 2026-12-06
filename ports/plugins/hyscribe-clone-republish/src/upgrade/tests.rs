// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;
use crate::CloneRepublish;
use crate::json::Json;
use crate::testing::{dump, value_of};

const GOLDEN: &str = include_str!("../../tests/golden/upgrade.tsv");

/// An option as JSON, as PHP prints a stored value: a scalar is text.
fn shown(value: &Value) -> Json {
    match value {
        Value::Text(t) => Json::Str(t.clone()),
        Value::Int(n) => Json::Str(format!("{n}")),
        Value::Json(j) => parse(j).unwrap(),
        other => panic!("{other:?}"),
    }
}

fn host(roles: &[&str], options: &[(String, Value)]) -> Host<CloneRepublish> {
    let host = Host::<CloneRepublish>::new();
    host.state(|state| {
        for role in roles {
            state.roles.insert(
                (*role).into(),
                ((*role).into(), vec![("read".into(), true)]),
            );
        }
        for (name, value) in options {
            state.options.insert(name.clone(), value.clone());
        }
    });
    host
}

#[test]
fn first_loads_and_upgrades_store_what_php_stores() {
    let mut seen = 0;
    for line in GOLDEN.lines() {
        let [name, initial, answer] = line.split('\t').collect::<Vec<_>>()[..] else {
            panic!("{line}")
        };
        let initial = parse(initial).unwrap();
        let answer = parse(answer).unwrap();
        let options: Vec<(String, Value)> = match &initial {
            Json::Map(entries) => entries
                .iter()
                .map(|(k, v)| (k.clone(), value_of(v)))
                .collect(),
            _ => Vec::new(),
        };
        let roles: Vec<String> = match answer.get("roles") {
            Some(Json::Map(entries)) => entries.iter().map(|(k, _)| k.clone()).collect(),
            other => panic!("{other:?}"),
        };
        let roles: Vec<&str> = roles.iter().map(String::as_str).collect();
        let host = host(&roles, &options);
        host.activate().unwrap();
        host.state(|state| {
            let Some(Json::Map(expected)) = answer.get("options") else {
                panic!()
            };
            let stored: Vec<(&String, Json)> = state
                .options
                .iter()
                .filter(|(k, _)| k.starts_with("duplicate_post_"))
                .map(|(k, v)| (k, shown(v)))
                .collect();
            assert_eq!(
                stored.len(),
                expected.len(),
                "{name}: {:?}",
                stored.iter().map(|(k, _)| k).collect::<Vec<_>>()
            );
            for (key, value) in expected {
                let ours = stored.iter().find(|(k, _)| *k == key).map(|(_, v)| v);
                assert_eq!(ours.map(dump), Some(dump(value)), "{name} {key}");
            }
            let Some(Json::Map(granted)) = answer.get("roles") else {
                panic!()
            };
            for (role, had) in granted {
                let has = state.roles[role]
                    .1
                    .iter()
                    .any(|(cap, on)| cap == "copy_posts" && *on);
                assert_eq!(has, matches!(had, Json::Bool(true)), "{name} {role}");
            }
        });
        seen += 1;
    }
    assert_eq!(seen, 27);
}

#[test]
fn the_upgrade_hook_runs_the_same_routine() {
    let host = host(&["editor"], &[]);
    host.upgrade("4.6").unwrap();
    host.state(|state| {
        assert_eq!(
            state.options["duplicate_post_version"],
            Value::Text("4.7".into())
        )
    });
}

#[test]
fn options_that_php_reads_in_ways_the_port_does_not_follow_stop_it() {
    let put = |name: &str, value: Value| {
        vec![
            (
                "duplicate_post_version".to_string(),
                Value::Text("4.5".into()),
            ),
            (name.to_string(), value),
        ]
    };
    for (name, value) in [
        ("duplicate_post_blacklist", Value::Json("[]".into())),
        ("duplicate_post_blacklist", Value::Float(1.0)),
        (
            "duplicate_post_taxonomies_blacklist",
            Value::Json("[true]".into()),
        ),
        (
            "duplicate_post_taxonomies_blacklist",
            Value::Json("1".into()),
        ),
        (
            "duplicate_post_taxonomies_blacklist",
            Value::Json("[".into()),
        ),
        ("duplicate_post_taxonomies_blacklist", Value::Float(1.0)),
    ] {
        let host = host(&["editor"], &put(name, value));
        assert!(host.activate().is_err(), "{name}");
    }
    for installed in [Value::Float(4.5), Value::Json("[]".into())] {
        let host = host(&[], &[("duplicate_post_version".into(), installed)]);
        assert!(host.activate().unwrap_err().starts_with("not followed"));
    }
    let host = host(
        &[],
        &[("duplicate_post_show_row".into(), Value::Float(1.0))],
    );
    assert!(host.activate().is_err());
}

#[test]
fn values_that_are_not_text_read_as_php_reads_them() {
    let table = [
        (Some(Value::Int(0)), true),
        (Some(Value::Bool(false)), true),
        (Some(Value::Null), true),
        (None, true),
        (Some(Value::Text("0".into())), true),
        (Some(Value::Text("4.7".into())), false),
        (Some(Value::Int(3)), false),
    ];
    for (value, empty) in table {
        assert_eq!(is_empty(value.as_ref()), empty, "{value:?}");
    }
    assert_eq!(quote(" "), "\" \"");
    assert_eq!(quote("a\"\\\n\r\t\u{1}é"), "\"a\\\"\\\\\\n\\r\\t\\u0001é\"");
    assert_eq!(without_post_format(Some(Value::Int(0))), Ok(None));
    assert_eq!(
        without_post_format(Some(Value::Text("post_format".into()))),
        Ok(Some("[]".into()))
    );
    assert_eq!(
        without_post_format(Some(Value::Json("[\"post_format\",\"a\",7]".into()))),
        Ok(Some("{\"1\":\"a\",\"2\":\"7\"}".into()))
    );
}

#[test]
fn a_failing_option_call_is_reported() {
    for call in [
        "options.get",
        "options.update",
        "options.add",
        "options.delete",
    ] {
        let host = host(
            &["editor"],
            &[("duplicate_post_version".into(), Value::Text("3.0".into()))],
        );
        host.state(|s| s.fails.insert(call));
        let error = host.activate().unwrap_err();
        assert!(error.contains(call), "{call}: {error}");
    }
    let host = host(&[], &[]);
    host.state(|s| s.fails.insert("roles.cap"));
    assert!(host.activate().is_err());
}

#[test]
fn current_version_changes_nothing() {
    let host = host(
        &["editor"],
        &[("duplicate_post_version".into(), Value::Text("4.7".into()))],
    );
    host.activate().unwrap();
    host.state(|s| assert_eq!(s.options.len(), 1));
}

#[test]
fn a_failing_call_after_the_reads_is_reported() {
    let version = |v: &str| ("duplicate_post_version".to_string(), Value::Text(v.into()));
    let formats = (
        "duplicate_post_taxonomies_blacklist".to_string(),
        Value::Json("[\"post_format\"]".into()),
    );
    let thumbnail = (
        "duplicate_post_blacklist".to_string(),
        Value::Text("_thumbnail_id".into()),
    );
    let cases: [(&str, Vec<(String, Value)>); 6] = [
        ("options.add", vec![]),
        ("options.update", vec![formats]),
        ("options.update", vec![thumbnail]),
        ("options.update", vec![]),
        ("options.delete", vec![version("4.5")]),
        ("options.update", vec![version("4.5")]),
    ];
    for (call, options) in cases {
        let host = host(&["editor"], &options);
        host.state(|s| s.fails.insert(call));
        assert!(host.activate().unwrap_err().contains(call), "{call}");
    }
}

#[test]
fn a_taxonomy_list_keeps_its_order_without_post_format() {
    assert_eq!(
        without_post_format(Some(Value::Json("[\"a\",\"post_format\"]".into()))),
        Ok(Some("[\"a\"]".into()))
    );
    assert!(without_post_format(Some(Value::Json("{\"a\":true}".into()))).is_err());
}

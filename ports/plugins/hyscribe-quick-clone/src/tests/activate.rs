// SPDX-License-Identifier: AGPL-3.0-or-later

//! Activation against the options PHP leaves (`tests/golden/activate.tsv`).

use hyscribe_sdk::test::Host;
use hyscribe_sdk::{Plugin, Value};
use serde_json::Value as Json;

use super::support::{cases, json, rows};
use crate::QuickClone;
use crate::settings::{DEFAULTS, OPTION, needs_defaults};

const ACTIVATE: &str = include_str!("../../tests/golden/activate.tsv");

fn stored(before: &str) -> Option<Value> {
    match json(before) {
        Json::Null => None,
        Json::String(text) => Some(Value::Text(text)),
        _ => Some(Value::Json(before.to_string())),
    }
}

#[test]
fn activation_stores_what_php_stores() {
    for case in cases(ACTIVATE) {
        let rows = rows(ACTIVATE, case);
        let host = Host::<QuickClone>::new();
        host.init().unwrap();
        if let Some(value) = stored(rows[0].1) {
            host.state(|state| state.options.insert(OPTION.into(), value));
        }
        host.activate().unwrap();
        let after = host.state(|state| state.options.get(OPTION).cloned());
        let expected = match json(rows[1].1) {
            Json::Bool(false) => None,
            _ => Some(rows[1].1.to_string()),
        };
        let ours = after.map(|value| match value {
            Value::Json(text) => text,
            Value::Text(text) => serde_json::to_string(&text).unwrap(),
            other => panic!("{other:?}"),
        });
        assert_eq!(ours, expected, "{case}");
    }
}

#[test]
fn the_defaults_are_the_ones_php_stores() {
    assert_eq!(
        DEFAULTS,
        ACTIVATE.lines().nth(1).unwrap().split('\t').nth(2).unwrap()
    );
    assert!(needs_defaults(None));
    assert!(needs_defaults(Some("{\"duplicate_post_status\":null}")));
    assert!(!needs_defaults(Some("{\"duplicate_post_status\":\"\"}")));
}

#[test]
fn a_failing_option_read_or_write_fails_the_activation() {
    for call in ["options.get", "options.update"] {
        let host = Host::<QuickClone>::new();
        host.init().unwrap();
        host.state(|state| state.fails.insert(call));
        assert!(host.activate().is_err(), "{call}");
    }
}

#[test]
fn nothing_else_runs() {
    let host = Host::<QuickClone>::new();
    host.init().unwrap();
    host.deactivate().unwrap();
    assert!(QuickClone::invoke(0, Vec::new()).is_err());
}

#[test]
fn settings_that_are_not_strings_or_integers_read_as_unset() {
    let settings = crate::settings::Settings::parse(
        r#"{"duplicate_post_status":true,"duplicate_post_redirect":1.5,"duplicate_post_suffix":[1],"duplicate_post_editor":5}"#,
    );
    assert_eq!(settings.status(), "draft");
    assert_eq!(settings.redirect(), "to_list");
    assert_eq!(settings.suffix(), "");
    assert_eq!(settings.editor(), crate::settings::Editor::Classic);
}

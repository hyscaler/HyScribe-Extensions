// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against what PHP answered (`tests/golden/`), and its edges.

use hyscribe_sdk::test::Host;

use super::*;

const STATES: &str = include_str!("../reference/states.tsv");
const FILTERS: &str = include_str!("../tests/golden/filters.tsv");
const ACTIVATE: &str = include_str!("../tests/golden/activate.tsv");
const UNINSTALL: &str = include_str!("../tests/golden/uninstall.tsv");

const TYPE_FILTER: &str = "use_block_editor_for_post_type";

fn host() -> Host<ClassicEditing> {
    let host = Host::<ClassicEditing>::new();
    host.init().unwrap();
    host
}

/// A stored option as the oracle's JSON gives it: text where it is a string.
fn stored(json: &str) -> Value {
    match json.strip_prefix('"').and_then(|t| t.strip_suffix('"')) {
        Some(text) => Value::Text(text.into()),
        None => Value::Json(json.into()),
    }
}

fn set_state(host: &Host<ClassicEditing>, editor: &str, allow: &str) {
    host.state(|state| {
        for (name, json) in [(EDITOR, editor), (ALLOW_USERS, allow)] {
            state.options.remove(name);
            if json != "-" {
                state.options.insert(name.into(), stored(json));
            }
        }
    });
}

fn options_of(host: &Host<ClassicEditing>) -> String {
    host.state(|state| {
        [EDITOR, ALLOW_USERS]
            .map(|name| match state.options.get(name) {
                Some(Value::Text(text)) => format!("{name}\t\"{text}\"\n"),
                Some(other) => panic!("{other:?}"),
                None => format!("{name}\tabsent\n"),
            })
            .concat()
    })
}

fn golden(label: &str, rows: &str) -> String {
    rows.lines()
        .filter_map(|line| line.strip_prefix(label)?.strip_prefix('\t'))
        .map(|rest| format!("{rest}\n"))
        .collect()
}

#[test]
fn the_type_filter_answers_as_php_does() {
    let host = host();
    let mut rows = 0;
    for state in STATES.lines() {
        let [name, editor, allow] = state.split('\t').collect::<Vec<_>>()[..] else {
            panic!("{state}");
        };
        set_state(&host, editor, allow);
        for line in FILTERS.lines() {
            // The `choose_editor` rows have three columns.
            let [label, post_type, input, php] = line.split('\t').collect::<Vec<_>>()[..] else {
                continue;
            };
            if label != name {
                continue;
            }
            let ours = host.filter(
                TYPE_FILTER,
                Value::Bool(input == "true"),
                &[Value::Text(post_type.into())],
            );
            assert_eq!(ours, Value::Bool(php == "true"), "{line}");
            rows += 1;
        }
    }
    assert_eq!(rows, 15 * 10);
}

#[test]
fn only_the_classic_default_without_user_choice_is_followed() {
    // PHP adds `choose_editor()` where users may switch, which the port
    // leaves to core: the filter it does add never changes the value then.
    let switching: Vec<&str> = FILTERS
        .lines()
        .filter_map(|l| l.strip_suffix("\tchoose_editor\t100")?.split('\t').next())
        .collect();
    assert_eq!(switching, ["classic-allow", "block-allow", "only-allow"]);
    let host = host();
    for name in switching {
        let line = STATES.lines().find(|l| l.starts_with(name)).unwrap();
        let [_, editor, allow] = line.split('\t').collect::<Vec<_>>()[..] else {
            panic!("{line}");
        };
        set_state(&host, editor, allow);
        for input in [true, false] {
            assert_eq!(
                host.filter(
                    TYPE_FILTER,
                    Value::Bool(input),
                    &[Value::Text("post".into())]
                ),
                Value::Bool(input),
                "{name}"
            );
        }
    }
}

#[test]
fn the_filter_runs_where_php_adds_it() {
    let hooks = host().state(|s| s.hooks());
    assert_eq!(hooks.len(), 1);
    let hook = &hooks[0];
    assert_eq!(
        (hook.hook.as_str(), hook.action, hook.priority),
        (TYPE_FILTER, false, 100)
    );
}

#[test]
fn a_call_without_a_value_answers_as_the_options_say() {
    let host = host();
    set_state(&host, "-", "-");
    assert_eq!(
        host.filter(TYPE_FILTER, Value::Null, &[]),
        Value::Bool(false)
    );
    assert_eq!(
        ClassicEditing::invoke(Callback::PostTypeEditor.into(), Vec::new()),
        Ok(Value::Bool(false))
    );
    set_state(&host, "\"block\"", "-");
    assert_eq!(
        ClassicEditing::invoke(Callback::PostTypeEditor.into(), Vec::new()),
        Ok(Value::Null)
    );
    assert!(ClassicEditing::invoke(99, Vec::new()).is_err());
}

#[test]
fn an_option_the_host_cannot_read_leaves_the_value_as_it_was() {
    let host = host();
    host.state(|state| state.fails.insert("options.get"));
    assert_eq!(
        host.filter(
            TYPE_FILTER,
            Value::Bool(true),
            &[Value::Text("post".into())]
        ),
        Value::Bool(true)
    );
}

#[test]
fn activation_stores_what_php_stores() {
    let host = host();
    host.activate().unwrap();
    assert_eq!(options_of(&host), golden("fresh", ACTIVATE));
    set_state(&host, "\"block\"", "\"allow\"");
    host.activate().unwrap();
    assert_eq!(options_of(&host), golden("kept", ACTIVATE));
}

#[test]
fn uninstall_removes_both_options() {
    let host = host();
    host.activate().unwrap();
    host.uninstall().unwrap();
    assert_eq!(options_of(&host), golden("gone", UNINSTALL));
    host.deactivate().unwrap();
}

#[test]
fn a_failed_write_is_an_error() {
    let host = host();
    host.state(|state| state.fails.insert("options.add"));
    assert!(host.activate().unwrap_err().contains("options.add"));
    host.state(|state| state.fails.insert("options.delete"));
    assert!(host.uninstall().is_err());
}

#[test]
fn a_failed_registration_is_an_error() {
    let host = Host::<ClassicEditing>::new();
    host.state(|state| state.fails.insert("hooks.add"));
    assert!(host.init().is_err());
}

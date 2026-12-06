// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against what PHP answered (`tests/golden/`), and its edges.

use super::*;
use hyscribe_sdk::test::Host;

const STATES: &str = include_str!("../reference/states.tsv");
const MIGRATIONS: &str = include_str!("../reference/migrate.tsv");
const FILTERS: &str = include_str!("../tests/golden/filters.tsv");
const MIGRATED: &str = include_str!("../tests/golden/migrate.tsv");

const SITE: &str = "http://site.test";

fn host() -> Host<ToolbarPlugin> {
    let host = Host::<ToolbarPlugin>::new();
    host.init().unwrap();
    host.state(|state| {
        state
            .options
            .insert("siteurl".into(), Value::Text(SITE.into()));
    });
    host
}

/// An option as the oracle's JSON gives it, none for a dash.
fn seed(host: &Host<ToolbarPlugin>, name: &str, json: &str) {
    host.state(|state| {
        state.options.remove(name);
        match json {
            "-" => {}
            number if number.parse::<i64>().is_ok() => {
                state
                    .options
                    .insert(name.into(), Value::Int(number.parse().unwrap()));
            }
            json => {
                state.options.insert(name.into(), Value::Json(json.into()));
            }
        }
    });
}

/// An answer as text, so a difference in key order shows.
fn as_json(value: &Value) -> String {
    match value {
        Value::Json(json) => json.clone(),
        Value::Bool(b) => b.to_string(),
        other => panic!("{other:?}"),
    }
}

/// `tadv_allowed_buttons` as the oracle's must-use plugin changes it.
fn add_button_hook(host: &Host<ToolbarPlugin>) {
    host.add("tadv_allowed_buttons", 10, |args| {
        let Some(Value::Json(text)) = args.first() else {
            panic!("{args:?}");
        };
        let all = Fields::parse(text).unwrap();
        let mut buttons = Fields::default();
        for key in all.keys().filter(|key| *key != "hr") {
            buttons.set_raw(key, all.raw(key).unwrap());
        }
        buttons.set_text("tadv_extra", "Extra");
        Value::Json(buttons.to_json())
    });
}

#[test]
fn the_filters_answer_as_php_does() {
    let mut rows = 0;
    for state in STATES.lines() {
        let [name, user, admin, hooks] = state.split('\t').collect::<Vec<_>>()[..] else {
            panic!("{state}");
        };
        let host = host();
        seed(&host, USER, user);
        seed(&host, ADMIN, admin);
        if hooks == "1" {
            add_button_hook(&host);
        }
        for line in FILTERS
            .lines()
            .filter(|l| l.starts_with(&format!("{name}\t")))
        {
            let [_, editor, hook, input, php] = line.split('\t').collect::<Vec<_>>()[..] else {
                panic!("{line}");
            };
            let given = match input {
                "true" | "false" => Value::Bool(input == "true"),
                json => Value::Json(json.into()),
            };
            let args = match (hook, editor) {
                ("excerpt_allowed_blocks", _) => vec![],
                ("use_block_editor_for_post_type", _) => vec![Value::Text("post".into())],
                (_, editor) => vec![Value::Text(editor.into())],
            };
            let ours = as_json(&host.filter(hook, given, &args));
            let expected = php.replace("%site%", SITE).replace(
                "/plugins/tinymce-advanced/",
                "/plugins/hyscribe-editor-toolbar/",
            );
            assert_eq!(ours, expected, "{line}");
            rows += 1;
        }
    }
    assert_eq!(rows, STATES.lines().count() * 55);
}

#[test]
fn the_migration_leaves_the_options_php_does() {
    let mut rows = 0;
    for state in MIGRATIONS.lines() {
        let [name, user, admin, version, old] = state.split('\t').collect::<Vec<_>>()[..] else {
            panic!("{state}");
        };
        let host = host();
        seed(&host, USER, user);
        seed(&host, ADMIN, admin);
        seed(&host, VERSION_OPTION, version);
        for option in OLD_OPTIONS {
            host.state(|state| {
                if old == "1" {
                    state
                        .options
                        .insert(option.into(), Value::Text("old".into()));
                }
            });
        }
        host.activate().unwrap();
        for line in MIGRATED
            .lines()
            .filter(|l| l.starts_with(&format!("{name}\t")))
        {
            let [_, option, php] = line.split('\t').collect::<Vec<_>>()[..] else {
                panic!("{line}");
            };
            let stored = host.state(|state| state.options.get(option).cloned());
            match (stored, php) {
                (None, "absent") => {}
                (Some(Value::Int(n)), php) => assert_eq!(n.to_string(), php, "{line}"),
                (Some(Value::Json(json)), php) => assert_eq!(json, php, "{line}"),
                (stored, _) => panic!("{line}: {stored:?}"),
            }
            rows += 1;
        }
    }
    assert_eq!(rows, MIGRATIONS.lines().count() * 11);
}

#[test]
fn uninstall_deletes_every_option() {
    let host = host();
    for name in [USER, ADMIN, VERSION_OPTION].into_iter().chain(OLD_OPTIONS) {
        seed(&host, name, "1");
    }
    host.uninstall().unwrap();
    host.state(|state| {
        let left: Vec<_> = state
            .options
            .keys()
            .filter(|k| k.starts_with("tadv_"))
            .collect();
        assert!(left.is_empty(), "{left:?}");
    });
}

#[test]
fn init_adds_the_filters_at_phps_priorities() {
    let host = host();
    let added: Vec<(String, i32, u32)> = host.state(|state| {
        state
            .hooks()
            .into_iter()
            .map(|h| (h.hook, h.priority, h.accepted_args))
            .collect()
    });
    assert_eq!(added.len(), 9);
    assert!(added.contains(&("mce_buttons".into(), 999, 2)));
    assert!(added.contains(&("tiny_mce_before_init".into(), 10, 2)));
    assert!(added.contains(&("use_block_editor_for_post_type".into(), 1000, 1)));
}

#[test]
fn a_filter_given_something_else_than_json_leaves_it_alone() {
    let host = host();
    for hook in [
        "mce_buttons",
        "tiny_mce_before_init",
        "mce_external_plugins",
        "tiny_mce_plugins",
    ] {
        let given = Value::Text("x".into());
        let out = host.filter(hook, given.clone(), &[Value::Text("content".into())]);
        assert_eq!(out, given, "{hook}");
    }
    let out = host.filter("excerpt_allowed_blocks", Value::Bool(true), &[]);
    assert_eq!(out, Value::Bool(true));
    let out = host.filter("use_block_editor_for_post_type", Value::Null, &[]);
    assert_eq!(out, Value::Null);
}

#[test]
fn a_callback_without_arguments_answers_null_and_the_editor_id_is_optional() {
    for callback in [
        Callback::Buttons1,
        Callback::Init,
        Callback::ExternalPlugins,
        Callback::TinyMcePlugins,
        Callback::ExcerptBlocks,
        Callback::BlockEditor,
    ] {
        let _ = host();
        assert_eq!(Callback::invoke(callback as u32, vec![]), Ok(Value::Null));
    }
    let given = Value::Json("[]".into());
    assert!(matches!(
        Callback::invoke(Callback::Buttons1 as u32, vec![given]),
        Ok(Value::Json(_))
    ));
}

#[test]
fn external_plugins_build_their_urls_from_the_site_address() {
    let host = host();
    host.state(|state| {
        state.options.insert(
            "siteurl".into(),
            Value::Text("http://site.test/sub/".into()),
        );
    });
    let out = host.filter(
        "mce_external_plugins",
        Value::Json("[]".into()),
        &[Value::Text("content".into())],
    );
    assert!(as_json(&out).contains(r#""wptadv":"http://site.test/sub/wp-content/plugins/hyscribe-editor-toolbar/mce/wptadv/plugin.min.js""#));
    host.state(|state| {
        state.options.remove("siteurl");
    });
    let out = host.filter(
        "mce_external_plugins",
        Value::Json("[]".into()),
        &[Value::Text("content".into())],
    );
    assert!(as_json(&out).contains(r#""wptadv":"/wp-content/plugins/"#));
}

#[test]
fn an_answer_of_tadv_allowed_buttons_that_is_not_an_object_filters_nothing() {
    let host = host();
    host.add("tadv_allowed_buttons", 10, |_| Value::Text("none".into()));
    let out = host.filter(
        "mce_buttons_2",
        Value::Json(r#"["bold","x"]"#.into()),
        &[Value::Text("content".into())],
    );
    assert_eq!(
        as_json(&out),
        r#"["fontselect","fontsizeselect","outdent","indent","pastetext","removeformat","charmap","wp_more","forecolor","table","wp_help","bold","x"]"#
    );
}

#[test]
fn a_failing_option_read_fails_the_callback_and_the_activation() {
    let host = host();
    host.state(|state| {
        state.fails.insert("options.get");
    });
    let given = vec![Value::Json("[]".into()), Value::Text("content".into())];
    for callback in [
        Callback::Buttons1,
        Callback::Init,
        Callback::ExternalPlugins,
        Callback::TinyMcePlugins,
        Callback::BlockEditor,
    ] {
        let error = Callback::invoke(callback as u32, given.clone()).unwrap_err();
        assert!(error.contains("Failed"), "{callback:?}: {error}");
    }
    assert!(host.activate().unwrap_err().contains("Failed"));
}

#[test]
fn init_outside_registration_fails() {
    let host = Host::<ToolbarPlugin>::new();
    host.state(|state| state.registering = false);
    assert!(ToolbarPlugin::init().is_err());
}

#[test]
fn a_failing_option_write_or_delete_fails_the_activation() {
    let host = host();
    host.state(|state| {
        state.fails.insert("options.update");
    });
    assert!(host.activate().unwrap_err().contains("Failed"));
    host.state(|state| {
        state.fails.clear();
        state.fails.insert("options.delete");
    });
    assert!(host.activate().unwrap_err().contains("Failed"));
    assert!(host.uninstall().unwrap_err().contains("Failed"));
    host.deactivate().unwrap();
}

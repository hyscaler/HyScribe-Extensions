// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;
use crate::tests::unhex;

/// PHP's scripts and styles for each case, `reference/scripts-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/scripts.tsv");

/// The golden's lines of a kind, their fields after it.
fn lines(kind: &str) -> Vec<Vec<&'static str>> {
    let lines = GOLDEN
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>());
    lines
        .filter(|fields| fields[0] == kind)
        .map(|fields| fields[1..].to_vec())
        .collect()
}

/// A host whose filters answer as a case of the golden sets them.
fn case(name: &str) -> Host<ContactForm7> {
    let host = Host::<ContactForm7>::new();
    host.init().unwrap();
    let filters: &[&str] = match name {
        "default" => &[],
        "no-js" => &["wpcf7_load_js"],
        "no-css" => &["wpcf7_load_css"],
        "fallback" => &["+wpcf7_support_html5_fallback"],
        _ => &["+wpcf7_support_html5_fallback", "wpcf7_load_js"],
    };
    for filter in filters {
        match filter.strip_prefix('+') {
            Some(on) => host.add(on, 99, |_| Value::Bool(true)),
            None => host.add(filter, 99, |_| Value::Bool(false)),
        }
    }
    let root = lines("inline")
        .iter()
        .map(|fields| unhex(fields[1]))
        .find(|inline| !inline.is_empty())
        .unwrap();
    let root = root.split("\"root\": \"").nth(1).unwrap();
    let root = root.split('"').next().unwrap().replace("\\/", "/");
    host.state(|state| {
        for held in ["get_rest_url", "esc_url"] {
            state.values.insert(held.into(), Value::Text(root.clone()));
        }
    });
    host.action("wp_enqueue_scripts", &[]);
    host
}

#[test]
fn scripts_and_styles_are_php_s() {
    let cases: Vec<&str> = lines("enqueued").iter().map(|f| f[0]).collect();
    assert_eq!(cases.len(), 10);
    for name in cases.iter().step_by(2) {
        let host = case(name);
        host.state(|state| {
            for (kind, wire) in [(AssetKind::Script, "script"), (AssetKind::Style, "style")] {
                let registered: Vec<String> = state
                    .assets
                    .iter()
                    .filter(|asset| asset.kind == kind)
                    .map(|asset| {
                        let version = asset.version.clone().unwrap_or_default();
                        let deps = asset.deps.join(",");
                        [
                            asset.handle.as_str(),
                            &asset.src,
                            &deps,
                            &version,
                            &asset.placement,
                        ]
                        .join("\t")
                    })
                    .collect();
                let php: Vec<String> = lines("registered")
                    .iter()
                    .filter(|fields| (fields[0], fields[1]) == (*name, wire))
                    .map(|fields| fields[2..].join("\t"))
                    .collect();
                assert_eq!(registered, php, "{name} {wire}");
                let enqueued: Vec<&str> = state
                    .enqueued
                    .iter()
                    .filter(|(queued, _)| *queued == kind)
                    .map(|(_, handle)| handle.as_str())
                    .collect();
                let php = lines("enqueued");
                let php = php.iter().find(|f| (f[0], f[1]) == (*name, wire)).unwrap();
                assert_eq!(enqueued.join(","), php[2], "{name} {wire}");
            }
            let php = lines("translations");
            let php = php.iter().find(|fields| fields[0] == *name).unwrap();
            let path = Option::<String>::None;
            assert_eq!(state.translations, [(php[1].into(), php[1].into(), path)]);
            assert_eq!(php[2], "");
            let php = lines("inline");
            let php = unhex(php.iter().find(|fields| fields[0] == *name).unwrap()[1]);
            let inline: Vec<String> = state
                .inline
                .iter()
                .map(|(kind, handle, data, before)| {
                    assert_eq!(
                        (*kind, handle.as_str(), *before),
                        (AssetKind::Script, SCRIPT, true)
                    );
                    data.clone()
                })
                .collect();
            assert_eq!(inline.join("\n"), php, "{name}");
        });
    }
}

#[test]
fn strings_are_written_as_php_writes_them() {
    let cases = lines("json");
    assert_eq!(cases.len(), 5);
    for fields in cases {
        assert_eq!(php_string(&unhex(fields[0])), unhex(fields[1]));
    }
    assert_eq!(
        settings("x"),
        "{\n    \"api\": {\n        \"root\": \"x\",\n        \"namespace\": \"contact-form-7\\/v1\"\n    }\n}"
    );
}

#[test]
fn the_rest_root_is_sanitize_url_s() {
    let host = Host::<ContactForm7>::new();
    host.state(|state| {
        let shown = Value::Text("http://a.test/?rest_route=/&#038;x=&#039;".into());
        state.values.insert("esc_url".into(), shown);
    });
    assert_eq!(
        sanitize_url("given"),
        Ok("http://a.test/?rest_route=/&x='".into())
    );
}

#[test]
fn a_failing_call_fails_the_callback() {
    let failing = |fails: &'static str, filter: Option<&'static str>, held: bool| {
        let host = Host::<ContactForm7>::new();
        if let Some(filter) = filter {
            host.add(filter, 99, |_| Value::Bool(false));
        }
        host.state(|state| {
            state.fails.insert(fails);
            if held {
                for held in ["get_rest_url", "esc_url"] {
                    state.values.insert(held.into(), Value::Text("/".into()));
                }
            }
        });
        assert!(enqueue(Vec::new()).is_err(), "{fails}");
    };
    failing("assets.register", None, true);
    failing("assets.enqueue", None, true);
    failing("assets.enqueue", Some("wpcf7_load_js"), true);
    failing("assets.add-inline", None, true);
    failing("none", None, false);
    let host = Host::<ContactForm7>::new();
    host.state(|state| {
        state
            .values
            .insert("get_rest_url".into(), Value::Text("/".into()));
    });
    assert!(enqueue(Vec::new()).is_err());
}

#[test]
fn the_date_fallback_follows_the_script_and_stylesheet() {
    let host = Host::<ContactForm7>::new();
    assert_eq!(html5_fallback(Vec::new()), Ok(Value::Null));
    host.add("wpcf7_support_html5_fallback", 10, |_| Value::Int(1));
    host.state(|state| state.fails.insert("assets.is"));
    assert!(html5_fallback(Vec::new()).is_err());
    host.state(|state| {
        state.fails.clear();
        state.fails.insert("assets.enqueue");
        state.enqueued.push((AssetKind::Style, SCRIPT.into()));
    });
    assert!(html5_fallback(Vec::new()).is_err());
    host.state(|state| state.fails.clear());
    assert_eq!(html5_fallback(Vec::new()), Ok(Value::Null));
    let enqueued = host.state(|state| state.enqueued.clone());
    assert_eq!(
        enqueued,
        [
            (AssetKind::Style, SCRIPT.into()),
            (AssetKind::Style, "jquery-ui-smoothness".into())
        ]
    );
}

#[test]
fn filters_answer_as_php_casts_them() {
    let answers = [
        (Value::Null, false),
        (Value::Bool(true), true),
        (Value::Int(0), false),
        (Value::Float(0.5), true),
        (Value::Text("0".into()), false),
        (Value::Json("[]".into()), false),
        (Value::Json("[1]".into()), true),
    ];
    for (value, expected) in answers {
        assert_eq!(truthy(&value), expected, "{value:?}");
    }
}

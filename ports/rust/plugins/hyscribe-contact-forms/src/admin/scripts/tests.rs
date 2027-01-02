// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;
use crate::ContactForm7;
use crate::admin::golden::{scripts_forms, scripts_rows, seed_scripts};
use crate::tests::unhex;

/// The block's editor script, which registering the block on `init`
/// registers, not the screen.
const BLOCK_SCRIPT: &str = "contact-form-7-contact-form-selector-editor-script";

/// A case's row of a kind, its fields after the case's name.
fn row(kind: &str, name: &str) -> Vec<&'static str> {
    let rows = scripts_rows(kind).into_iter();
    rows.filter(|f| f[0] == name)
        .map(|f| f[1..].to_vec())
        .next()
        .unwrap()
}

/// A query of the golden with its `%form:<n>%` filled in, as `$_GET`
/// with the page, as JSON.
fn get_of(page: &str, query: &str) -> String {
    let mut query = String::from(query);
    for (at, form) in scripts_forms().iter().enumerate() {
        query = query.replace(&format!("%form:{at}%"), &form.form.id.to_string());
    }
    let mut get = serde_json::Map::new();
    get.insert("page".into(), page.into());
    for pair in query.split('&').filter(|pair| !pair.is_empty()) {
        let (name, value) = pair.split_once('=').unwrap();
        get.insert(name.into(), value.into());
    }
    serde_json::Value::Object(get).to_string()
}

/// PHP's nonces as the golden masks them.
fn masked(inline: &str) -> String {
    let mut ids: Vec<String> = scripts_forms()
        .iter()
        .map(|f| f.form.id.to_string())
        .collect();
    ids.extend(["-1".into(), "999999".into()]);
    let mut inline = String::from(inline);
    for id in &ids {
        for verb in ["save", "copy", "delete"] {
            let action = format!("wpcf7-{verb}-contact-form_{id}");
            inline = inline.replace(&format!("nonce-{action}"), &format!("%nonce:{action}%"));
        }
    }
    inline
}

/// The REST root of PHP's inline settings.
fn root_of(inline: &str) -> String {
    let json = inline
        .strip_prefix("var wpcf7 = ")
        .unwrap()
        .trim_end_matches(';');
    let json = Json::parse(json).unwrap();
    json.get("apiSettings")
        .unwrap()
        .get("root")
        .unwrap()
        .string()
}

/// A site as `user` sees it, after `init`, with the REST root held.
fn site(user: u64, root: &str) -> Host<ContactForm7> {
    let host = Host::<ContactForm7>::new();
    host.init().unwrap();
    host.state(|state| {
        seed_scripts(state, user);
        for held in ["get_rest_url", "esc_url"] {
            state.values.insert(held.into(), Value::Text(root.into()));
        }
    });
    host
}

#[test]
fn the_screens_scripts_and_styles_are_php_s() {
    let cases = scripts_rows("case");
    assert_eq!(cases.len(), 16);
    for case in cases {
        let (name, user, page, query, hook) = (case[0], case[1], case[2], unhex(case[3]), case[4]);
        let php_inline = unhex(row("inline", name)[0]);
        let host = site(user.parse().unwrap(), &root_of(&php_inline));
        host.state(|state| {
            state.get = get_of(page, &query);
            if name == "edit-rtl" {
                state.conditionals.insert("is_rtl".into());
            }
        });
        host.action("admin_enqueue_scripts", &[Value::Text(hook.into())]);
        host.state(|state| {
            for (kind, wire) in [(AssetKind::Script, "script"), (AssetKind::Style, "style")] {
                let registered: Vec<String> = (state.assets.iter())
                    .filter(|asset| asset.kind == kind)
                    .map(|asset| {
                        let version = asset.version.clone().unwrap_or_default();
                        let deps = asset.deps.join(",");
                        let fields = [asset.handle.as_str(), &asset.src, &deps, &version];
                        [fields.as_slice(), &[asset.placement.as_str()]]
                            .concat()
                            .join("\t")
                    })
                    .collect();
                let php: Vec<String> = (scripts_rows("registered").into_iter())
                    .filter(|f| (f[0], f[1]) == (name, wire) && f[2] != BLOCK_SCRIPT)
                    .map(|f| f[2..].join("\t"))
                    .collect();
                assert_eq!(registered, php, "{name} {wire}");
                let enqueued: Vec<&str> = (state.enqueued.iter())
                    .filter(|(queued, _)| *queued == kind)
                    .map(|(_, handle)| handle.as_str())
                    .collect();
                let mut php = scripts_rows("enqueued").into_iter();
                let php = php.find(|f| (f[0], f[1]) == (name, wire)).unwrap();
                assert_eq!(enqueued.join(","), php[2], "{name} {wire}");
            }
            let php = row("translations", name);
            assert_eq!(php, ["contact-form-7", ""], "{name}");
            let translations = [(SCRIPT.into(), php[0].into(), None)];
            assert_eq!(state.translations, translations, "{name}");
            let inline: Vec<String> = (state.inline.iter())
                .map(|(kind, handle, data, before)| {
                    assert_eq!(
                        (*kind, handle.as_str(), *before),
                        (AssetKind::Script, SCRIPT, true)
                    );
                    masked(data)
                })
                .collect();
            assert_eq!(inline, std::slice::from_ref(&php_inline), "{name}");
            // What PHP printed carries the same settings before the script.
            let printed = row("printed", name);
            let footer = unhex(printed[2]);
            assert!(footer.contains(&php_inline), "{name}");
            assert!(
                footer.contains("admin/includes/js/index.js?ver=6.2.6"),
                "{name}"
            );
        });
    }
}

#[test]
fn other_screens_have_none() {
    let host = site(1, "/");
    for args in [
        Vec::new(),
        Vec::from([Value::Text("plugins.php".into())]),
        Vec::from([Value::Int(1)]),
    ] {
        assert_eq!(enqueue(args), Ok(Value::Null));
    }
    assert!(host.state(|state| state.assets.is_empty() && state.enqueued.is_empty()));
}

/// The inline settings of `page` with `post` for `user`.
fn settings_of(host: &Host<ContactForm7>, page: &str, post: &str) -> String {
    host.state(|state| {
        state.get = get_of(page, &format!("post={post}"));
        state.inline.clear();
    });
    let hook = format!("contact_page_{page}");
    assert_eq!(enqueue(Vec::from([Value::Text(hook)])), Ok(Value::Null));
    host.state(|state| state.inline[0].2.clone())
}

#[test]
fn errors_are_left_out_where_php_leaves_them_out() {
    let errors = scripts_forms()[2].form.id.to_string();
    let host = site(1, "/");
    assert!(settings_of(&host, "wpcf7", &errors).contains("\"mail.body\""));
    host.add("wpcf7_validate_configuration", 10, |_| Value::Bool(false));
    let unvalidated = settings_of(&host, "wpcf7", &errors);
    assert!(unvalidated.contains("\"errors\": []"), "{unvalidated}");
    // A post that is no form, or none, edits nothing.
    for post in ["0", "abc", "999999"] {
        assert!(
            !settings_of(&host, "wpcf7", post).contains("nonce"),
            "{post}"
        );
    }
    // The template as a user who may not edit forms.
    let host = site(802, "/");
    let template = settings_of(&host, "wpcf7-new", "");
    assert!(template.contains("contact-form_-1") && template.contains("\"errors\": []"));
}

#[test]
fn a_failing_call_fails_the_callback() {
    let edit = scripts_forms()[0].form.id.to_string();
    for (fails, hook) in [
        ("assets.register", "contact_page_wpcf7"),
        ("assets.enqueue", "contact_page_wpcf7"),
        ("assets.enqueue", DASHBOARD),
        ("assets.add-inline", "contact_page_wpcf7"),
        ("superglobals.get", "contact_page_wpcf7"),
        ("query.get-post", "contact_page_wpcf7"),
    ] {
        let host = site(1, "/");
        host.state(|state| {
            state.get = get_of("wpcf7", &format!("post={edit}"));
            state.fails.insert(fails);
        });
        let answer = enqueue(Vec::from([Value::Text(hook.into())]));
        assert!(answer.is_err(), "{fails} {hook}");
    }
    for held in ["get_rest_url", "esc_url"] {
        let host = site(1, "/");
        host.state(|state| state.values.remove(held));
        let answer = enqueue(Vec::from([Value::Text("contact_page_wpcf7".into())]));
        assert!(answer.is_err(), "{held}");
    }
}

#[test]
fn json_is_pretty_printed_as_php_prints_it() {
    let value = Json::map(Vec::from([
        (
            "list",
            Json::List(Vec::from([
                Json::Number("1".into()),
                Json::Bool(true),
                Json::Null,
            ])),
        ),
        ("empty", Json::Map(Vec::new())),
        ("slash", Json::text("a/b \u{e9}")),
    ]));
    let expected = "{\n    \"list\": [\n        1,\n        true,\n        null\n    ],\n    \"empty\": {},\n    \"slash\": \"a\\/b \\u00e9\"\n}";
    assert_eq!(pretty(&value), expected);
}

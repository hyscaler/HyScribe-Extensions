// SPDX-License-Identifier: AGPL-3.0-or-later

//! The links against PHP's output (`tests/golden/links.tsv`).

use super::support::{Fake, cases, json, rows, text};
use crate::copy::TypeInfo;
use crate::links::{
    Node, admin_bar_node, classic_button, editor_script_data, entity_decode, json_string,
    row_action, shows_classic,
};
use crate::settings::Settings;

const LINKS: &str = include_str!("../../tests/golden/links.tsv");

/// The posts of the oracle's fixture by name: id and type.
const POSTS: [(&str, u64, &str); 5] = [
    ("rich", 5, "post"),
    ("own_au", 6, "post"),
    ("page", 9, "page"),
    ("book", 12, "book"),
    ("empty", 15, "post"),
];

fn options(name: &str) -> Settings {
    let json = match name {
        "default" => {
            r#"{"duplicate_post_status":"draft","duplicate_post_redirect":"to_list","duplicate_post_suffix":"","duplicate_post_editor":"classic"}"#
        }
        "publish" => r#"{"duplicate_post_status":"publish","duplicate_post_editor":"all"}"#,
        "private" => r#"{"duplicate_post_status":"private","duplicate_post_editor":"gutenberg"}"#,
        "entities" => r#"{"duplicate_post_status":"a&b \"q\" &eacute;"}"#,
        "none" => "false",
        other => panic!("{other}"),
    };
    Settings::parse(json)
}

fn post(name: &str) -> (u64, &'static str) {
    POSTS
        .iter()
        .find(|p| p.0 == name)
        .map(|p| (p.1, p.2))
        .unwrap()
}

fn fake(can_edit: bool) -> Fake {
    let mut fake = Fake::default();
    for (_, id, _) in POSTS {
        fake.caps.insert(format!("edit_post:{id}"), can_edit);
    }
    fake
}

#[test]
fn row_and_classic_links_are_php_s() {
    let mut checked = 0;
    for case in cases(LINKS)
        .into_iter()
        .filter(|c| c.matches(':').count() == 2)
    {
        let mut parts = case.split(':');
        let (name, _user, source) = (
            parts.next().unwrap(),
            parts.next().unwrap(),
            parts.next().unwrap(),
        );
        let settings = options(name);
        let (id, post_type) = post(source);
        let rows = rows(LINKS, case);
        let row = json(&text(&json(rows[0].1)));
        let mut wp = fake(row.get("duplicate").is_some());
        let ours = row_action(&mut wp, &settings, id, post_type);
        assert_eq!(
            ours.as_deref(),
            row.get("duplicate").and_then(|v| v.as_str()),
            "{case}"
        );
        let classic = classic_button(&mut wp, &settings, Some(id));
        assert_eq!(classic, text(&json(rows[1].1)), "{case}");
        checked += 1;
    }
    assert_eq!(checked, 125);
}

#[test]
fn the_button_without_a_post_is_empty() {
    for name in ["default", "publish", "private", "entities", "none"] {
        let ours = classic_button(&mut fake(true), &options(name), None);
        assert_eq!(
            ours,
            text(&json(rows(LINKS, &format!("{name}:nopost"))[0].1)),
            "{name}"
        );
        let global = classic_button(&mut fake(true), &options(name), Some(9));
        assert_eq!(
            global,
            text(&json(rows(LINKS, &format!("{name}:global"))[0].1)),
            "{name}"
        );
    }
}

#[test]
fn the_editor_data_is_php_s() {
    for name in ["default", "publish", "private", "entities", "none"] {
        let golden = text(&json(rows(LINKS, &format!("{name}:guten"))[0].1));
        let ours = editor_script_data(&mut fake(true), &options(name), 9);
        assert_eq!(ours.unwrap_or_default(), golden, "{name}");
    }
}

#[test]
fn the_editor_data_decodes_the_entities_esc_attr_writes() {
    let settings = Settings::parse(
        r#"{"duplicate_post_status":"a&b \"q\" '<>/ é &#233; &#x41; &#1; &unknown; & &;","duplicate_post_editor":"all"}"#,
    );
    let data = editor_script_data(&mut fake(true), &settings, 9).unwrap();
    assert_eq!(
        data,
        r#"var dt_params = {"dp_post_id":"9","dtnonce":"%nonce%","dp_post_text":"Duplicate This","dp_post_title":"Duplicate this as a&b \"q\" '<>\/ \u00e9 \u00e9 A &#1; &unknown; & &;","dp_duplicate_link":"admin.php?action=dt_duplicate_post_as_draft"};"#
    );
    let astral = Settings::parse(
        "{\"duplicate_post_status\":\"\u{1f600}\\n\\r\\t\\\\\",\"duplicate_post_editor\":\"all\"}",
    );
    let data = editor_script_data(&mut fake(true), &astral, 9).unwrap();
    assert!(data.contains(r#"as \ud83d\ude00\n\r\t\\""#), "{data}");
}

#[test]
fn the_classic_button_is_hooked_unless_the_editor_is_the_block_editor() {
    assert!(shows_classic(&options("default")));
    assert!(shows_classic(&options("publish")));
    assert!(shows_classic(&options("none")));
    assert!(!shows_classic(&options("private")));
}

#[test]
fn the_row_of_a_field_group_gets_nothing() {
    assert_eq!(
        row_action(&mut fake(true), &options("default"), 5, "acf-field-group"),
        None
    );
}

fn bar(post_type: Option<&str>, registered: bool, post: Option<u64>, ui: bool) -> Option<Node> {
    let mut wp = fake(true);
    if let (Some(name), true) = (post_type, registered) {
        wp.types.insert(
            name.into(),
            TypeInfo {
                show_ui: ui,
                create_posts: String::new(),
                publish_posts: String::new(),
            },
        );
    }
    admin_bar_node(
        &mut wp,
        &Settings::parse(r#"{"duplicate_post_status":"pending"}"#),
        post_type,
        post,
    )
}

#[test]
fn the_admin_bar_item_is_php_s() {
    for (name, post_type, post, ui) in [
        ("post", "post", Some(5), true),
        ("page", "page", Some(9), true),
        ("book", "book", Some(12), true),
        ("hidden", "hidden", Some(14), false),
        ("noglobal", "post", None, true),
    ] {
        let golden = json(rows(LINKS, &format!("bar:{name}"))[0].1);
        let ours = bar(Some(post_type), true, post, ui);
        match golden {
            serde_json::Value::Null => assert_eq!(ours, None, "{name}"),
            serde_json::Value::String(node) => {
                let node = json(&node);
                let ours = ours.unwrap();
                assert_eq!((ours.parent, ours.id), ("edit", "duplicate_this"), "{name}");
                assert_eq!(ours.title, node["title"].as_str().unwrap(), "{name}");
                assert_eq!(ours.href, node["href"].as_str().unwrap(), "{name}");
            }
            other => panic!("{other}"),
        }
    }
    assert_eq!(bar(None, true, Some(5), true), None);
    assert_eq!(bar(Some(""), true, Some(5), true), None);
    assert_eq!(bar(Some("unregistered"), false, Some(5), true), None);
    assert!(bar(Some("attachment"), true, Some(5), false).is_some());
}

#[test]
fn entities_decode_as_html_entity_decode_does() {
    assert_eq!(
        entity_decode("&eacute;&amp;&lt;&gt;&quot;&#039;&#233;&#xE9;"),
        "é&<>\"'éé"
    );
    assert_eq!(
        entity_decode("&unknown; &#1; &#x110000; &#xzz; &#; & &; a"),
        "&unknown; &#1; &#x110000; &#xzz; &#; & &; a"
    );
    assert_eq!(entity_decode("&#9;&#10;"), "\t\n");
    assert_eq!(entity_decode("tail &"), "tail &");
}

#[test]
fn json_strings_are_wp_json_encode_s() {
    assert_eq!(
        json_string("a/b\u{8}\u{c}\u{1}\"\\é"),
        "\"a\\/b\\b\\f\\u0001\\\"\\\\\\u00e9\""
    );
}

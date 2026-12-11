// SPDX-License-Identifier: AGPL-3.0-or-later

//! The editor's edges that PHP's answers (`tests/golden/`) do not reach.

use super::*;

fn editor(user: &str, admin: &str) -> Editor {
    Editor::new(Fields::parse(user), Fields::parse(admin))
}

#[test]
fn a_filter_takes_what_is_not_a_php_array_as_it_is() {
    let editor = editor("{}", "{}");
    assert_eq!(editor.init("true", "content"), None);
    assert_eq!(editor.external_plugins("\"x\"", "content", "u/"), None);
    assert_eq!(editor.tiny_mce_plugins("1", "content"), None);
    assert_eq!(editor.buttons(1, "{", "content", &[]), None);
    assert_eq!(editor.buttons(1, r#"["a",1]"#, "content", &[]), None);
    assert_eq!(excerpt_blocks("null"), None);
}

#[test]
fn an_array_with_gaps_in_its_keys_keeps_its_values_in_order() {
    let editor = editor("{}", "{}");
    let known = ["bold".to_string()];
    let out = editor.buttons(3, r#"{"0":"bold","2":"custom"}"#, "content", &known);
    assert_eq!(out.as_deref(), Some(r#"["custom"]"#));
}

#[test]
fn a_list_given_to_the_object_filters_keeps_its_positions_as_keys() {
    let editor = editor(r#"{"plugins":"link"}"#, r#"{"options":""}"#);
    let out = editor
        .external_plugins(r#"["x"]"#, "content", "u/")
        .unwrap();
    assert_eq!(
        out,
        r#"{"0":"x","link":"u/link/plugin.min.js","wptadv":"u/wptadv/plugin.min.js"}"#
    );
}

#[test]
fn only_the_classic_blocks_first_toolbar_has_buttons() {
    let editor = editor(r#"{"toolbar_classic_block":"bold"}"#, "{}");
    assert_eq!(
        editor.buttons(1, "[]", "classic-block", &[]).as_deref(),
        Some(r#"["bold"]"#)
    );
    assert_eq!(
        editor.buttons(2, "[]", "classic-block", &[]).as_deref(),
        Some("[]")
    );
}

#[test]
fn the_all_buttons_object_lists_every_button_with_its_label() {
    let all = Fields::parse(&all_buttons()).unwrap();
    assert_eq!(all.keys().count(), 53);
    assert_eq!(all.text("tadv_mark").as_deref(), Some("Mark"));
}

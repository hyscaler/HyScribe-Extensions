// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Golden, pages};

fn entries(json: &str) -> Vec<(String, Json)> {
    match Json::parse(json) {
        Some(Json::Map(entries)) => entries,
        other => panic!("no object: {other:?}"),
    }
}

/// Each generator's ID, title and version as `print_panels()` reads them,
/// and whether its dialog is Contact Form 7's.
fn kept(list: &List) -> Vec<(&str, &str, Att, bool)> {
    let own = |panel: &Panel| matches!(panel.content, Content::Own(_));
    let kept = list.0.iter().map(|panel| {
        let id = panel.id.as_str();
        (id, panel.title.as_str(), panel.version.clone(), own(panel))
    });
    kept.collect()
}

#[test]
fn contact_form_7_s_generators_are_handed_on_with_their_callbacks() {
    let own = own();
    let ids: Vec<&str> = own.iter().map(|(id, _)| id.as_str()).collect();
    let expected = [
        "text",
        "email",
        "url",
        "tel",
        "number",
        "date",
        "textarea",
        "menu",
        "checkbox",
        "radio",
        "acceptance",
        "quiz",
        "file",
        "submit",
    ];
    assert_eq!(ids, expected);
    let entry = |at: usize| own[at].1.encode();
    assert_eq!(
        entry(1),
        r#"{"title":"email","version":"2","callback":"wpcf7_tag_generator_text"}"#
    );
    assert_eq!(
        entry(9),
        r#"{"title":"radio buttons","version":"2","callback":"wpcf7_tag_generator_checkbox"}"#
    );
}

#[test]
fn generators_are_added_as_wpcf7_tag_generator_adds_them() {
    let list = List::added(&entries(
        r#"{
        "text": {"title": "Text", "version": "2", "callback": "wpcf7_tag_generator_text"},
        " theirs\n": {"title": "Theirs", "version": 3, "content": "<p>theirs</p>"},
        "old": {"title": 7, "content": "<p>old</p>"},
        "none": {"title": "None", "version": null, "content": "<p>none</p>"},
        "9 not a name": {"title": "Dropped", "content": "<p>dropped</p>"},
        "": {"title": "Empty", "content": "<p>empty</p>"},
        "mine": {"title": "Not callable", "callback": "wpcf7_tag_generator_text"},
        "url": {"title": "Not its own", "callback": "wpcf7_tag_generator_number"},
        "tel": {"title": "No content", "content": ["<p>listed</p>"]},
        "bare": "no generator",
        "text": {"title": "Text again", "version": "2", "callback": "wpcf7_tag_generator_text"}
    }"#,
    ));
    let expected = [
        ("text", "Text again", Att::text("2"), true),
        ("theirs", "Theirs", Att::text("3"), false),
        ("old", "7", Att::text("1"), false),
        ("none", "None", Att::Off, false),
    ];
    assert_eq!(kept(&list), expected);
}

#[test]
fn an_answer_that_is_no_object_keeps_contact_form_7_s() {
    let mut site = Golden::new(&pages().remove(0));
    for answer in ["null", "[]", "\"text\""] {
        site.generators_answer = Some(answer.into());
        let list = List::of(&site, String::new());
        assert_eq!(list.0.len(), 14, "{answer}");
    }
    site.generators_answer = Some("{}".into());
    let none = List::of(&site, String::new());
    assert!(none.0.is_empty());
    assert_eq!(none.panels(), "");
}

#[test]
fn an_added_generator_prints_its_button_and_its_dialog() {
    let list = List::added(&entries(
        r#"{"theirs": {"title": "Their <b>&</b>", "content": "<p>their dialog</p>"},
        "bare": {"title": "Bare", "version": false, "content": ""}}"#,
    ));
    let buttons = list.buttons();
    assert!(
        buttons.contains("<button type=\"button\" data-taggen=\"open-dialog\" data-target=\"tag-generator-panel-theirs\" title=\"Form-tag Generator: Their &lt;b&gt;&amp;&lt;/b&gt;\">Their &lt;b&gt;&amp;&lt;/b&gt;</button>"),
        "{buttons}"
    );
    let panels = list.panels();
    assert!(
        panels.contains("<form method=\"dialog\" class=\"tag-generator-panel\" data-id=\"theirs\" data-version=\"1\">\n<p>their dialog</p>\n"),
        "{panels}"
    );
    assert!(
        panels.contains("<form method=\"dialog\" class=\"tag-generator-panel\" data-id=\"bare\">"),
        "{panels}"
    );
}

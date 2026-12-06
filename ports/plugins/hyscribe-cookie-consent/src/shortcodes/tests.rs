// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::tests::replay;

fn search(input: &Json) -> Json {
    let at = |n: usize| input.entries().remove(n).1.clone();
    let text = |n: usize| String::from(at(n).str().unwrap_or("\u{0}1"));
    array_search(&at(0), &text(1), &text(2))
}

#[test]
fn arrays_are_searched_as_php_searches_them() {
    replay("cky_array_search", search);
}

use crate::banner::Banner;
use crate::json::parse;
use crate::settings::Settings;
use crate::tests::Native;

fn codes(settings: Option<&str>, contents: &str, language: &str) -> (String, Json) {
    let banner = Banner::read(
        &Native,
        &Settings(None),
        true,
        settings.map(|text| parse(text).unwrap()),
        parse(contents),
        language,
    );
    let version = banner
        .settings
        .at(&["settings", "versionID"])
        .and_then(Json::scalar_text)
        .unwrap();
    let config = banner.settings.get("config").cloned().unwrap();
    let texts = banner.contents(&Native);
    let json = Json::List(vec![texts, config]);
    (version, json)
}

fn expand(text: &str) -> String {
    expand_with(
        None,
        r#"{"en":{"notice":{"elements":{"title":"Say \"hi\" & bye"}}}}"#,
        text,
    )
}

fn expand_with(settings: Option<&str>, contents: &str, text: &str) -> String {
    let (version, json) = codes(settings, contents, "en");
    let entries = json.entries();
    let law = settings
        .and_then(parse)
        .and_then(|s| {
            s.at(&["settings", "applicableLaw"])
                .and_then(Json::scalar_text)
        })
        .unwrap_or_else(|| "gdpr".into());
    Shortcodes::new(
        &Native,
        &version,
        entries[0].1.clone(),
        entries[1].1.clone(),
        &law,
    )
    .expand(text)
}

#[test]
fn texts_are_answered_in_the_text_and_escaped_in_attributes() {
    assert_eq!(expand("[cky_notice_title]"), "Say \"hi\" & bye");
    assert_eq!(
        expand("a [unknown] b [cky_notice_title c"),
        "a [unknown] b [cky_notice_title c"
    );
    assert_eq!(expand("[cky_notice_title"), "[cky_notice_title");
    assert_eq!(expand("[ cky_notice_title]"), "[ cky_notice_title]");
    assert_eq!(expand("[cky_notice_title2]"), "[cky_notice_title2]");
    assert_eq!(
        expand(
            r#"<a title="[cky_notice_title]" data-x='[cky_notice_title]' foo="[cky_notice_title]">[cky_notice_title]</a>"#
        ),
        r#"<a title="Say &quot;hi&quot; &amp; bye" data-x='Say &quot;hi&quot; &amp; bye' foo="[cky_notice_title]">Say "hi" & bye</a>"#
    );
    for name in [
        "href",
        "class",
        "id",
        "style",
        "title",
        "role",
        "aria-label",
        "aria-describedby",
        "aria-details",
        "aria-labelledby",
        "aria-hidden",
        "data-cky-tag",
        "HREF",
    ] {
        let given = format!(r#"<a {name}="[cky_notice_title]">"#);
        assert!(expand(&given).contains("&quot;hi&quot;"), "{name}");
    }
    assert!(expand(r#"<a onclick="[cky_notice_title]">"#).contains("[cky_notice_title]"));
}

#[test]
fn a_tag_ends_at_its_closing_bracket_outside_its_quotes() {
    assert_eq!(
        expand(r#"<a title="[cky_notice_title]>">[cky_notice_title]"#)
            .matches("bye")
            .count(),
        2
    );
    assert_eq!(expand("<a href=\"x"), "<a href=\"x");
    assert_eq!(
        expand("<a href='[cky_notice_title]"),
        "<a href='[cky_notice_title]"
    );
    assert_eq!(
        expand("<a title=x>[cky_notice_title]"),
        "<a title=x>Say \"hi\" & bye"
    );
    assert_eq!(tag_end("<a>b"), 3);
    assert_eq!(tag_end("<a \">\" b>c"), 9);
    assert_eq!(tag_end("<a"), 2);
    assert_eq!(tag_end("<a 'x>"), 6);
}

#[test]
fn the_privacy_link_is_the_notice_s_link_or_a_hash() {
    assert_eq!(expand("[cky_privacy_link]"), "#");
    let contents = r#"{"en":{"notice":{"elements":{"privacyLink":"https://e.org/a b?x=1&y=2"}}}}"#;
    assert_eq!(
        expand_with(None, contents, "[cky_privacy_link]"),
        "https://e.org/a%20b?x=1&#038;y=2"
    );
}

#[test]
fn the_buttons_are_built_from_the_banner_s_markup() {
    for (code, tag) in [
        ("[cky_accept]", "accept-button"),
        ("[cky_reject]", "reject-button"),
        ("[cky_settings]", "settings-button"),
        ("[cky_readmore]", "readmore-button"),
        ("[cky_show_desc]", "show-desc-button"),
        ("[cky_hide_desc]", "hide-desc-button"),
    ] {
        let html = expand(code);
        assert!(
            html.contains(&format!("data-cky-tag=\"{tag}\"")),
            "{code}: {html}"
        );
        assert!(!html.contains("[cky_"), "{code}: {html}");
    }
    let ccpa = Some(r#"{"settings":{"applicableLaw":"ccpa"}}"#);
    assert!(
        expand_with(ccpa, "{}", "[cky_donot_sell]").contains("data-cky-tag=\"donotsell-button\"")
    );
    assert_eq!(
        expand("[cky_category_toggle_label]"),
        "[cky_{{status}}_category_label] [cky_preference_{{category_slug}}_title]"
    );
    assert!(expand("[cky_optout_toggle_label]").starts_with("[cky_{{status}}_optout_label] "));
    let video = expand("[cky_video_placeholder]");
    assert!(video.contains("video-placeholder-normal") && video.contains("[UNIQUEID]"));
}

#[test]
fn the_texts_of_a_law_come_from_its_own_popup() {
    let contents = r#"{"en":{"optoutPopup":{"elements":{"showMore":"OPT more","showLess":"OPT less","optoutSuccess":{"elements":{"subtext":"OPT sub"}}}},"preferenceCenter":{"elements":{"showMore":"PREF more","showLess":"PREF less"}}}}"#;
    let text = "[cky_showmore_text]|[cky_showless_text]|[cky_optout_success_subtext]";
    let gdpr = expand_with(None, contents, text);
    let ccpa = expand_with(
        Some(r#"{"settings":{"applicableLaw":"ccpa"}}"#),
        contents,
        text,
    );
    assert!(gdpr.starts_with("PREF more|PREF less|"), "{gdpr}");
    assert!(ccpa.starts_with("OPT more|OPT less|"), "{ccpa}");
    assert!(ccpa.ends_with("|OPT sub"), "{ccpa}");
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json::parse;
use crate::tests::Native;

fn json(text: &str) -> Json {
    parse(text).expect(text)
}

fn read(settings: Option<&str>, contents: Option<&str>, language: &str) -> Banner {
    Banner::read(
        &Native,
        &Settings(None),
        true,
        settings.map(json),
        contents.map(json),
        language,
    )
}

fn encoded(value: &Json) -> String {
    value.encode(false, true)
}

#[test]
fn the_defaults_follow_the_version_and_the_law() {
    let defaults = |text: &str| defaults_for(&json(text));
    assert_eq!(defaults("{}"), data::config("6.2.0", "gdpr"));
    assert_eq!(defaults("null"), data::config("6.2.0", "gdpr"));
    let version = |id: &str| format!(r#"{{"settings":{{"versionID":{id}}}}}"#);
    assert_eq!(
        defaults(&version("\"default\"")),
        data::config("6.0.0", "gdpr")
    );
    assert_eq!(defaults(&version("\"\"")), data::config("6.0.0", "gdpr"));
    assert_eq!(defaults(&version("null")), data::config("6.2.0", "gdpr"));
    assert_eq!(
        defaults(&version("\"6.0.0\"")),
        data::config("6.0.0", "gdpr")
    );
    assert_eq!(
        defaults(r#"{"settings":{"versionID":"6.0.0","applicableLaw":"ccpa"}}"#),
        data::config("6.0.0", "ccpa")
    );
    assert_eq!(
        defaults(r#"{"settings":{"applicableLaw":"ccpa"}}"#),
        data::config("6.2.0", "ccpa")
    );
    assert_eq!(defaults(&version("\"1.0\"")), Json::List(Vec::new()));
}

#[test]
fn keys_are_strings_unless_they_are_integers() {
    for key in ["a", "01", "-0", " 1", "1.5", "", "+1"] {
        assert!(is_string_key(key), "{key:?}");
    }
    for key in ["0", "7", "-1", "12"] {
        assert!(!is_string_key(key), "{key:?}");
    }
}

#[test]
fn settings_are_sanitized_by_the_key_they_are_under() {
    let defaults = json(
        r##"{"enableBanner":true,"title":false,"background-color":"#fff","other":"o","selected":["s"],"after":"z"}"##,
    );
    let settings = json(
        r#"{"enableBanner":"false","title":"yes","background-color":"rgba(1, 2,3,0.5)","other":" <i>x</i> ","selected":["<b>a</b>"],"after":"y"}"#,
    );
    assert_eq!(
        encoded(&sanitize_settings(&Native, &settings, &defaults)),
        r#"{"enableBanner":false,"title":true,"background-color":"rgba(1,2,3,0.5)","other":"x","selected":["a"]}"#
    );
    assert_eq!(
        encoded(&sanitize_settings(&Native, &json("{}"), &defaults)),
        r##"{"enableBanner":true,"title":false,"background-color":"#fff","other":"o","selected":["s"]}"##
    );
    let nested = json(r#"{"a":{"b":{"c":"d"}},"l":["x"],"n":null}"#);
    let given = json(r#"{"a":{"b":{"c":"<i>e</i>"}},"l":["y"],"n":"z"}"#);
    assert_eq!(
        encoded(&sanitize_settings(&Native, &given, &nested)),
        r#"{"a":{"b":{"c":"e"}},"l":[],"n":"z"}"#
    );
    let wrong = json(r#"{"a":"text"}"#);
    assert_eq!(
        encoded(&sanitize_settings(
            &Native,
            &wrong,
            &json(r#"{"a":{"b":"c"}}"#)
        )),
        r#"{"a":"text"}"#
    );
}

#[test]
fn every_flag_of_the_banner_is_a_boolean() {
    for option in [
        "enableBanner",
        "enableConsentLog",
        "title",
        "enable",
        "isLink",
        "noFollow",
        "newTab",
        "minimizeOnClick",
        "categoryInNotice",
        "brandLogo",
        "cookieyesLogo",
        "text",
        "activeText",
        "inActiveText",
        "alwaysEnabledText",
        "poweredByLogo",
        "noticeToggler",
        "reloadOnAccept",
        "enableCallbacks",
        "status",
    ] {
        let value = Json::Str("0".into());
        assert_eq!(
            sanitize_option(&Native, option, &value),
            Json::Bool(false),
            "{option}"
        );
    }
    let other = Json::Str(" 0 ".into());
    assert_eq!(
        sanitize_option(&Native, "label", &other),
        Json::Str("0".into())
    );
    let color = Json::Str("#GGG".into());
    assert_eq!(
        sanitize_option(&Native, "background-color", &color),
        Json::Null
    );
}

#[test]
fn contents_are_compared_with_the_default_structure() {
    let defaults = json(r#"{"a":{"b":"x","c":""},"d":"y"}"#);
    let mut found = Vec::new();
    compare(&json(r#"{"a":{"b":"mine"}}"#), &defaults, &mut found);
    assert_eq!(
        found,
        [
            Json::Str("mine".into()),
            Json::Str(String::new()),
            Json::Str("y".into())
        ]
    );
    let mut found = Vec::new();
    compare(&json(r#"{"a":{"b":null},"d":"z"}"#), &defaults, &mut found);
    assert_eq!(
        found,
        [
            Json::Str("x".into()),
            Json::Str(String::new()),
            Json::Str("z".into())
        ]
    );
}

#[test]
fn php_truthiness() {
    for value in ["null", "false", "\"\"", "\"0\"", "0", "0.0", "[]", "{}"] {
        assert!(!truthy(&json(value)), "{value}");
    }
    for value in [
        "true",
        "\"a\"",
        "\"0.0\"",
        "1",
        "-1",
        "0.5",
        "[0]",
        "{\"a\":null}",
    ] {
        assert!(truthy(&json(value)), "{value}");
    }
}

#[test]
fn contents_are_sanitized_by_the_key_they_are_under() {
    let defaults =
        json(r#"{"title":"t","description":"d","subtext":"s","n":{"x":"y"},"7":"seven"}"#);
    let contents = json(
        r#"{"title":" <b>Hi</b> ","description":"a &amp; <foo>b</foo> &bogus;","subtext":"<foo>c</foo>","n":{"x":"<i>z</i>"},"7":"no"}"#,
    );
    assert_eq!(
        encoded(&sanitize_contents(&Native, &contents, &defaults)),
        r#"{"title":"Hi","description":"a &amp; b &amp;bogus;","subtext":"c","n":{"x":"z"}}"#
    );
}

#[test]
fn a_classic_banner_gets_the_pushdown_preference_center() {
    let center = |settings: &str| {
        let banner = read(Some(settings), None, "en");
        banner
            .settings
            .at(&["settings", "preferenceCenterType"])
            .cloned()
    };
    let pushdown = Some(Json::Str("pushdown".into()));
    assert_eq!(center(r#"{"settings":{"type":"classic"}}"#), pushdown);
    assert_eq!(
        center(r#"{"settings":{"type":"classic","preferenceCenterType":"popup"}}"#),
        pushdown
    );
    assert_eq!(
        center(r#"{"settings":{"type":"box","preferenceCenterType":"sidebar"}}"#),
        Some(Json::Str("sidebar".into()))
    );
    assert_eq!(center(r#"{"settings":"classic"}"#), None);
    let mut other = json(r#"[1]"#);
    set_pushdown(&mut other);
    assert_eq!(other, json("[1]"));
    let mut plain = json(r#"{"settings":"x"}"#);
    set_pushdown(&mut plain);
    assert_eq!(plain, json(r#"{"settings":"x"}"#));
}

#[test]
fn a_banner_reads_its_law_and_its_texts() {
    let banner = read(None, None, "en");
    assert!(banner.status);
    assert_eq!(banner.law(), "gdpr");
    assert_eq!(banner.language, "en");
    let title = |banner: &Banner| {
        banner
            .contents(&Native)
            .at(&["notice", "elements", "title"])
            .and_then(Json::str)
            .map(String::from)
    };
    assert_eq!(title(&banner).as_deref(), Some("We value your privacy"));

    let mine = r#"{"en":{"notice":{"elements":{"title":"Mine"}}}}"#;
    assert_eq!(
        title(&read(None, Some(mine), "en")).as_deref(),
        Some("Mine")
    );
    let none = r#"{"en":{"notice":{"elements":{"title":""}}}}"#;
    assert_eq!(title(&read(None, Some(none), "en")).as_deref(), Some(""));
    assert_eq!(
        title(&read(None, Some("{}"), "en")).as_deref(),
        Some("We value your privacy")
    );
    let german = title(&read(None, None, "de")).unwrap();
    assert_ne!(german, "We value your privacy");
    let ccpa = r#"{"settings":{"applicableLaw":"ccpa"}}"#;
    assert_eq!(read(Some(ccpa), None, "en").law(), "ccpa");
    assert_eq!(law_of(&json("{}")), "gdpr");
}

#[test]
fn the_default_version_is_the_oldest_one() {
    let with = |version: &str| json(&format!(r#"{{"settings":{{"versionID":"{version}"}}}}"#));
    assert_eq!(
        defaults_for(&with("default")),
        data::config("6.0.0", "gdpr")
    );
    assert_eq!(defaults_for(&with("")), data::config("6.0.0", "gdpr"));
    assert_eq!(defaults_for(&with("6.2.0")), data::config("6.2.0", "gdpr"));
    assert_eq!(defaults_for(&json("{}")), data::config("6.2.0", "gdpr"));
}

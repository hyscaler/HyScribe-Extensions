// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json::parse;
use crate::tests::Native;

fn json(text: &str) -> Json {
    parse(text).expect(text)
}

fn site(language: &str) -> Site<'_> {
    Site {
        site_url: "http://hs.test",
        plugin_url: "http://hs.test/wp-content/plugins/x/",
        version: "3.5.10",
        root_domain: ".hs.test",
        language,
    }
}

fn banner(settings: &str) -> Banner {
    Banner::read(
        &Native,
        &Settings(None),
        true,
        Some(json(settings)),
        None,
        "en",
    )
}

fn data_of(banner: &Banner, language: &str, categories: &[Category], cookies: &[Cookie]) -> Json {
    store_data(
        &Native,
        &site(language),
        &Settings(None),
        banner,
        categories,
        cookies,
    )
}

fn category(id: i64, slug: &str, names: &str) -> Category {
    Category {
        id,
        slug: slug.into(),
        names: json(names),
        prior_consent: false,
        sell_personal_data: true,
    }
}

fn cookie(name: &str, pattern: &str, category: i64) -> Cookie {
    Cookie {
        name: name.into(),
        domain: "d".into(),
        url_pattern: pattern.into(),
        category,
    }
}

#[test]
fn arrays_are_merged_key_by_key() {
    let merged = merge(&json(r#"{"a":1,"b":2}"#), &json(r#"{"b":3,"c":4}"#));
    assert_eq!(merged.encode(false, true), r#"{"a":1,"b":3,"c":4}"#);
    assert_eq!(merge(&json("[]"), &json("null")).encode(false, true), "[]");
}

#[test]
fn values_are_taken_or_defaulted() {
    let settings = json(r#"{"a":{"b":1,"n":null}}"#);
    assert_eq!(at(&settings, &["a", "b"]), Json::Num("1".into()));
    assert_eq!(at(&settings, &["a", "x"]), Json::Null);
    assert_eq!(or_empty(&settings, &["a", "b"]), Json::Num("1".into()));
    assert_eq!(or_empty(&settings, &["a", "n"]), Json::List(vec![]));
    assert_eq!(or_empty(&settings, &["a", "x"]), Json::List(vec![]));
}

#[test]
fn the_consent_expiry_is_the_banner_s_or_a_year() {
    let expiry = |settings: &str| {
        data_of(&banner(settings), "en", &[], &[])
            .get("_expiry")
            .cloned()
    };
    let days = |n: &str| Some(Json::Num(n.into()));
    assert_eq!(expiry("{}"), days("365"));
    assert_eq!(expiry(r#"{"settings":{"versionID":"9.9.9"}}"#), days("365"));
    assert_eq!(
        expiry(r#"{"settings":{"consentExpiry":{"value":"30"}}}"#),
        days("30")
    );
    assert_eq!(
        expiry(r#"{"settings":{"consentExpiry":{"value":"-7x"}}}"#),
        days("7")
    );
}

#[test]
fn the_expiry_defaults_to_a_year() {
    assert_eq!(expiry(&json("{}")), 365);
    assert_eq!(
        expiry(&json(r#"{"settings":{"consentExpiry":{"value":null}}}"#)),
        365
    );
    assert_eq!(
        expiry(&json(r#"{"settings":{"consentExpiry":{"value":"0"}}}"#)),
        0
    );
    assert_eq!(
        expiry(&json(r#"{"settings":{"consentExpiry":{"value":90}}}"#)),
        90
    );
}

#[test]
fn right_to_left_languages_are_marked() {
    let rtl = |language: &str| {
        data_of(&banner("{}"), language, &[], &[])
            .get("_rtl")
            .cloned()
    };
    for language in ["ar", "az", "dv", "he", "ku", "fa", "ur"] {
        assert_eq!(rtl(language), Some(Json::Bool(true)), "{language}");
    }
    for language in ["en", "de", "ar-sa", ""] {
        assert_eq!(rtl(language), Some(Json::Bool(false)), "{language}");
    }
}

#[test]
fn the_site_is_what_the_config_names() {
    let data = data_of(&banner("{}"), "en", &[], &[]);
    let text = |key: &str| data.get(key).and_then(Json::str).map(String::from);
    assert_eq!(text("_publicURL").as_deref(), Some("http://hs.test"));
    assert_eq!(text("_rootDomain").as_deref(), Some(".hs.test"));
    assert_eq!(text("_version").as_deref(), Some("3.5.10"));
    assert_eq!(text("_language").as_deref(), Some("en"));
    assert_eq!(
        text("_assetsURL").as_deref(),
        Some("http://hs.test/wp-content/plugins/x/lite/frontend/images/")
    );
    assert_eq!(data.get("_logConsent"), Some(&Json::Bool(false)));
}

#[test]
fn providers_are_collected_from_the_cookies_of_the_blocked_categories() {
    let categories = [
        category(1, "necessary", r#"{"en":"Necessary"}"#),
        category(2, "analytics", r#"{"en":"Analytics"}"#),
        category(3, "marketing", r#"{"en":"Marketing"}"#),
    ];
    let cookies = [
        cookie("a", "n.com", 1),
        cookie("b", "g.com", 2),
        cookie("c", "g.com", 2),
        cookie("d", "g.com", 3),
        cookie("e", "", 3),
        cookie("f", "x.com", 9),
    ];
    let data = data_of(&banner("{}"), "en", &categories, &cookies);
    assert_eq!(
        data.get("_providersToBlock").unwrap().encode(false, true),
        r#"[{"re":"g.com","categories":["analytics","marketing"]}]"#
    );
    let listed = data.get("_categories").unwrap().entries();
    assert_eq!(listed.len(), 3);
    assert_eq!(
        listed[0].1.get("cookies").unwrap().encode(false, true),
        r#"[{"cookieID":"a","domain":"d","provider":"n.com"}]"#
    );
    assert_eq!(listed[2].1.get("cookies").unwrap().entries().len(), 2);
}

#[test]
fn a_category_is_named_in_the_language_or_by_the_plugin_or_in_english() {
    let name = |names: &str, slug: &str, language: &str| {
        category_name(&category(1, slug, names), language)
    };
    assert_eq!(name(r#"{"en":"Mine","de":"Meins"}"#, "x", "de"), "Meins");
    assert_eq!(name(r#"{"en":"Mine"}"#, "x", "de"), "Mine");
    assert_eq!(name(r#"{"en":"Mine","de":""}"#, "x", "de"), "Mine");
    assert_eq!(name(r#"{"en":"Mine","de":"0"}"#, "x", "de"), "Mine");
    assert_eq!(
        name(r#"{"de":"Meins"}"#, "necessary", "fr"),
        crate::data::category_text("fr", "necessary", "name")
    );
    assert_eq!(name(r#"{}"#, "necessary", "en"), "Necessary");
    assert_eq!(name(r#"{"en":null}"#, "necessary", "xx"), "Necessary");
    assert_eq!(name(r#"{}"#, "nope", "en"), "");
    assert_eq!(name(r#""junk""#, "functional", "en"), "Functional");
    assert_eq!(
        name(r#"{"en":"Back\\\\slash &amp; <b>x</b>"}"#, "x", "en"),
        "Back\\slash &amp; x"
    );
    assert_eq!(name(r#"{"en":["a"]}"#, "x", "en"), "");
}

#[test]
fn the_script_data_is_written_as_wp_localize_script_writes_it() {
    let data = json(r#"{"a":5,"b":true,"c":null,"d":[1],"e":"x&amp;y&lt;","f":false,"g":1.5}"#);
    assert_eq!(
        localize("_n", &data),
        r#"var _n = {"a":"5","b":"1","c":null,"d":[1],"e":"x&y\u003C","f":"","g":"1.5"};"#
    );
    assert_eq!(
        localize("_n", &json(r#"["a&amp;b"]"#)),
        r#"var _n = ["a&amp;b"];"#
    );
    assert_eq!(localize("_n", &Json::Str("s".into())), r#"var _n = "s";"#);
}

#[test]
fn the_tags_are_listed_with_their_styles() {
    let listed = tags(&json(
        r##"{"config":{"a":{"tag":"accept-button","styles":{"color":"#fff"}},"b":{"tag":"cky-link"}}}"##,
    ));
    let entries = listed.entries();
    assert_eq!(entries.len(), 11);
    assert_eq!(
        entries[0].1.encode(false, true),
        r##"{"tag":"accept-button","styles":{"color":"#fff"}}"##
    );
    assert_eq!(
        entries[1].1.encode(false, true),
        r#"{"tag":"reject-button","styles":[]}"#
    );
    assert_eq!(
        entries[8].1.encode(false, true),
        r#"{"tag":"cky-link","styles":[]}"#
    );
}

#[test]
fn the_read_more_link_gets_its_attributes_and_its_status() {
    let entry = |status: &str, meta: &str| {
        let settings = format!(
            r#"{{"config":{{"notice":{{"elements":{{"buttons":{{"elements":{{"readMore":{{"status":{status},"meta":{meta}}}}}}}}}}}}}}}"#
        );
        let list = shortcodes(&Native, &banner(&settings));
        let entry = list.entries()[0].1.clone();
        (
            entry.get("attributes").unwrap().encode(false, true),
            entry.get("status").cloned().unwrap(),
        )
    };
    let attributes = |text: &str| String::from(text);
    assert_eq!(
        entry("true", r#"{"noFollow":true,"newTab":true}"#),
        (
            attributes(r#"{"rel":"nofollow","target":"_blank"}"#),
            Json::Bool(true)
        )
    );
    assert_eq!(
        entry("false", r#"{"noFollow":true,"newTab":false}"#),
        (attributes(r#"{"rel":"nofollow"}"#), Json::Bool(false))
    );
    assert_eq!(
        entry("true", r#"{"noFollow":false,"newTab":true}"#),
        (attributes(r#"{"target":"_blank"}"#), Json::Bool(true))
    );
    assert_eq!(
        entry("true", r#"{"noFollow":false,"newTab":false}"#),
        (attributes("[]"), Json::Bool(true))
    );
}

#[test]
fn a_classic_banner_pushes_its_preference_center_down() {
    let center = |kind: &str| {
        let settings = json(&format!(
            r#"{{"settings":{{"type":"{kind}","preferenceCenterType":"popup"}}}}"#
        ));
        banner_config(&settings)
            .at(&["settings", "preferenceCenterType"])
            .and_then(|v| v.str().map(String::from))
    };
    assert_eq!(center("classic").as_deref(), Some("pushdown"));
    assert_eq!(center("box").as_deref(), Some("popup"));
}

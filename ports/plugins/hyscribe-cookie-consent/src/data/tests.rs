// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

fn empty() -> Json {
    Json::List(Vec::new())
}

#[test]
fn the_default_settings_exist_for_two_versions_and_two_laws() {
    for version in ["6.0.0", "6.2.0"] {
        for law in ["gdpr", "ccpa"] {
            let config = config(version, law);
            assert!(
                config.at(&["settings", "type"]).is_some(),
                "{version} {law}"
            );
        }
    }
    assert_ne!(config("6.0.0", "gdpr"), config("6.2.0", "gdpr"));
    assert_ne!(config("6.2.0", "ccpa"), config("6.2.0", "gdpr"));
    assert_ne!(config("6.0.0", "ccpa"), config("6.0.0", "gdpr"));
    assert_eq!(config("9.9.9", "gdpr"), empty());
    assert_eq!(config("6.2.0", "lgpd"), empty());
}

#[test]
fn the_texts_exist_for_each_language_and_fall_back_to_english() {
    let english = translations("en", "gdpr");
    assert_eq!(
        english
            .at(&["notice", "elements", "title"])
            .and_then(Json::str),
        Some("We value your privacy")
    );
    assert_eq!(translations("xx", "gdpr"), english);
    assert_ne!(translations("de", "gdpr"), english);
    assert_eq!(translations("en", "nope"), empty());
    for (lang, _) in CONTENTS {
        assert!(translations(lang, "ccpa").is_array(), "{lang}");
    }
    assert!(default_contents().is_array());
}

#[test]
fn the_category_names_exist_for_each_language() {
    assert_eq!(category_text("en", "necessary", "name"), "Necessary");
    assert_eq!(category_text("de", "necessary", "name"), "Notwendige");
    assert_eq!(category_text("xx", "necessary", "name"), "Necessary");
    assert_eq!(category_text("en", "nope", "name"), "");
    assert_eq!(category_text("en", "necessary", "nope"), "");
    for (lang, _) in CATEGORIES {
        assert!(
            !category_text(lang, "analytics", "name").is_empty(),
            "{lang}"
        );
    }
}

#[test]
fn the_shortcodes_exist_for_two_versions() {
    for version in ["6.0.0", "6.2.0"] {
        assert!(!shortcodes(version).entries().is_empty(), "{version}");
    }
    assert_eq!(shortcodes("9.9.9"), empty());
}

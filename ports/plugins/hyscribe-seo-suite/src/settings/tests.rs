// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json::parse;

fn options(json: &str) -> Parsed {
    parse(json).unwrap()
}

fn settings(titles: &str) -> Result<Settings, String> {
    Settings::parse(&options(titles), &options("{}"))
}

#[test]
fn defaults_follow_rank_math() {
    let got = settings("{}").unwrap();
    assert_eq!(got.separator, "-");
    assert_eq!(got.homepage_title, "");
    assert_eq!(got.homepage_description, "");
    assert_eq!(
        got.search_title,
        "Searched for %search_query% %page% %sep% %sitename%"
    );
    assert_eq!(got.not_found_title, "Page not found");
    assert!(!got.noindex_search);
    assert!(!got.noindex_empty);
    assert_eq!(got.website_name, "");
    assert_eq!(got.twitter_card, "summary");
    assert_eq!(got.organization_name, "");
    assert!(!got.company);
    let titled = Archetype {
        title: "%title% %sep% %sitename%".into(),
        ..Archetype::default()
    };
    assert_eq!(got.post, titled);
    assert_eq!(got.page, titled);
    assert_eq!(got.category, Archetype::default());
    assert_eq!(got.tag, Archetype::default());
}

#[test]
fn stored_settings_are_read() {
    let got = settings(
        r#"{"title_separator":"|","homepage_title":"H","homepage_description":"HD",
        "search_title":"S","404_title":"N","noindex_search":"on",
        "noindex_empty_taxonomies":"on","website_name":"W","twitter_card_type":"app",
        "knowledgegraph_name":"O","knowledgegraph_type":"company",
        "pt_post_title":"PT","pt_post_description":"PD","pt_post_custom_robots":"on",
        "pt_post_robots":["noindex","nofollow",5,true],"pt_post_slack_enhanced_sharing":"on",
        "pt_page_title":"GT","pt_page_description":"GD","pt_page_slack_enhanced_sharing":true,
        "tax_category_title":"CT","tax_category_description":"CD","tax_category_custom_robots":1,
        "tax_post_tag_title":"TT","tax_post_tag_robots":"x"}"#,
    )
    .unwrap();
    assert_eq!(got.separator, "|");
    assert_eq!(got.homepage_title, "H");
    assert_eq!(got.homepage_description, "HD");
    assert_eq!(got.search_title, "S");
    assert_eq!(got.not_found_title, "N");
    assert!(got.noindex_search);
    assert!(got.noindex_empty);
    assert_eq!(got.website_name, "W");
    assert_eq!(got.twitter_card, "app");
    assert_eq!(got.organization_name, "O");
    assert!(got.company);
    assert_eq!(
        got.post,
        Archetype {
            title: "PT".into(),
            description: "PD".into(),
            custom_robots: true,
            robots: vec!["noindex".into(), "nofollow".into(), "5".into()],
            slack: true,
        }
    );
    assert_eq!(
        got.page,
        Archetype {
            title: "GT".into(),
            description: "GD".into(),
            custom_robots: false,
            robots: vec![],
            slack: true,
        }
    );
    assert_eq!(
        got.category,
        Archetype {
            title: "CT".into(),
            description: "CD".into(),
            custom_robots: true,
            robots: vec![],
            slack: false,
        }
    );
    assert_eq!(
        got.tag,
        Archetype {
            title: "TT".into(),
            ..Archetype::default()
        }
    );
}

#[test]
fn toggles_read_as_rank_math_stores_them() {
    let toggles = options(
        r#"{"a":"on","b":"off","c":true,"d":false,"e":"yes","f":1,"g":0,"h":null,"i":[1],"j":[]}"#,
    );
    let read = |key: &str| on(&toggles, key);
    assert!(read("a"));
    assert!(!read("b"));
    assert!(read("c"));
    assert!(!read("d"));
    assert!(!read("e"));
    assert!(read("f"));
    assert!(!read("g"));
    assert!(!read("h"));
    assert!(read("i"));
    assert!(!read("j"));
    assert!(!read("missing"));
}

#[test]
fn an_unported_titles_setting_is_refused() {
    for key in TITLES {
        let json = format!("{{\"{key}\":\"on\"}}");
        assert_eq!(
            settings(&json),
            Err(format!("the setting {key} is not ported")),
            "{key}"
        );
    }
}

#[test]
fn an_unported_general_setting_is_refused() {
    for key in GENERAL {
        let json = format!("{{\"{key}\":\"on\"}}");
        assert_eq!(
            Settings::parse(&options("{}"), &options(&json)),
            Err(format!("the setting {key} is not ported")),
            "{key}"
        );
    }
}

#[test]
fn off_and_empty_values_pass_the_checks() {
    let quiet = ["\"off\"", "\"\"", "false", "\"0\"", "null", "[]", "{}", "0"];
    let fill = |keys: &[&str]| {
        let fields: Vec<String> = keys
            .iter()
            .enumerate()
            .map(|(n, key)| format!("\"{key}\":{}", quiet[n % quiet.len()]))
            .collect();
        format!("{{{}}}", fields.join(","))
    };
    let titles = options(&fill(&TITLES));
    let general = options(&fill(&GENERAL));
    assert!(Settings::parse(&titles, &general).is_ok());
}

#[test]
fn titles_and_general_keys_are_checked_in_their_own_options() {
    let got = Settings::parse(
        &options("{\"breadcrumbs\":\"on\"}"),
        &options("{\"capitalize_titles\":\"on\"}"),
    );
    assert!(got.is_ok());
}

#[test]
fn a_changed_default_snippet_is_refused() {
    for kind in ["post", "page"] {
        for key in ["default_snippet_name", "default_snippet_desc"] {
            let json = format!("{{\"pt_{kind}_{key}\":\"custom\"}}");
            assert_eq!(
                settings(&json),
                Err(format!("the setting pt_{kind}_{key} is not ported")),
                "{kind} {key}"
            );
        }
    }
    let same = r#"{"pt_post_default_snippet_name":"%seo_title%","pt_page_default_snippet_desc":"%seo_description%"}"#;
    assert!(settings(same).is_ok());
}

#[test]
fn only_known_separators_are_ported() {
    for separator in ["-", "|", "~", "*", ":", "."] {
        let json = format!("{{\"title_separator\":\"{separator}\"}}");
        assert_eq!(settings(&json).unwrap().separator, separator);
    }
    for separator in ["/", "--", "", "»"] {
        let json = format!("{{\"title_separator\":\"{separator}\"}}");
        assert_eq!(
            settings(&json),
            Err(format!("the separator {separator} is not ported"))
        );
    }
}

#[test]
fn text_of_a_number_is_its_digits() {
    let got = settings("{\"homepage_title\":12}").unwrap();
    assert_eq!(got.homepage_title, "12");
    let got = settings("{\"homepage_title\":[1]}").unwrap();
    assert_eq!(got.homepage_title, "");
}

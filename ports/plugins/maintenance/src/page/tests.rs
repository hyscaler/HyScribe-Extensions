// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json::parse;
use crate::tests::{Native, golden};

fn site(uri: &str) -> Site<'_> {
    Site {
        home: "http://hs.test",
        siteurl: "http://hs.test",
        name: "HyScribe Default Install",
        tagline: "",
        locale: "en_US",
        rtl: false,
        request_uri: uri,
        nonce: "%nonce%",
    }
}

fn options_of(file: &str) -> (Json, String) {
    let option = parse(&golden(&format!("options/{file}.json"))).unwrap();
    let id = option.at(&["options", "theme_global"]).unwrap().text();
    (option.get("options").unwrap().clone(), id)
}

/// The requests recorded with their whole page: name, state, theme, path.
fn recorded() -> Vec<(String, String, String, String)> {
    let list = std::fs::read_to_string(concat!(
        env!("CARGO_MANIFEST_DIR"),
        "/reference/requests.list"
    ))
    .unwrap();
    list.lines()
        .filter(|line| !line.starts_with('#'))
        .map(|line| line.split('\t').collect::<Vec<_>>())
        .filter(|fields| fields[5] == "1")
        .map(|f| (f[0].into(), f[1].into(), f[2].into(), f[3].into()))
        .collect()
}

#[test]
fn every_recorded_page_is_printed_as_php_prints_it() {
    let pages = recorded();
    assert!(pages.len() == 24);
    for (name, state, theme, path) in pages {
        let (options, id) = options_of(&format!("{state}.{theme}"));
        let path = path.replace("%themeid%", &id);
        let preview = path
            .split_once("maintenance-preview")
            .map(|(_, rest)| rest.trim_start_matches('=').to_string());
        let answer = render(&Native, &site(&path), &options, preview.as_deref());
        let recorded = golden(&format!("pages/{name}.http"));
        let (head, body) = recorded.split_once("\n\n").unwrap();
        let mut lines = head.lines();
        let status: u16 = lines
            .next()
            .unwrap()
            .split(' ')
            .nth(1)
            .unwrap()
            .parse()
            .unwrap();
        let headers: Vec<String> = lines
            .filter(|line| !line.starts_with("Link:") && !line.starts_with("Content-Type:"))
            .map(String::from)
            .collect();
        let mine: Vec<String> = answer
            .headers
            .iter()
            .map(|(k, v)| format!("{k}: {v}"))
            .collect();
        assert_eq!(answer.status, status, "{name}");
        assert_eq!(mine, headers, "{name}");
        assert_eq!(answer.body, body, "{name}");
    }
}

fn options(json: &str) -> Json {
    parse(json).unwrap()
}

#[test]
fn a_right_to_left_site_marks_its_direction() {
    let mut right = site("/");
    right.rtl = true;
    right.locale = "ar";
    let answer = render(&Native, &right, &options("{}"), None);
    assert!(
        answer
            .body
            .starts_with("<!DOCTYPE html>\n<html dir=\"rtl\" lang=\"ar\">")
    );
}

#[test]
fn a_theme_that_is_not_there_prints_no_modules() {
    let answer = render(
        &Native,
        &site("/"),
        &options("{\"theme_global\":\"x\",\"themes\":{}}"),
        None,
    );
    let empty = format!(
        "<div id=\"wrapper\">\n{}</div> <!-- end wrapper -->",
        " ".repeat(28)
    );
    assert!(answer.body.contains(&empty));
}

#[test]
fn the_preview_picks_a_theme_only_by_its_id() {
    let a32 = "a".repeat(32);
    let themes = "{\"themes\":{\"AAA\":{\"background_color\":\"red\"},\"b\":{\"background_color\":\"blue\"}},\"theme_global\":\"b\"}".replace("AAA", &a32);
    let body = |preview| render(&Native, &site("/"), &options(&themes), preview).body;
    assert!(body(None).contains("body {background-color: blue}"));
    assert!(body(Some(a32.as_str())).contains("body {background-color: red}"));
    assert!(
        body(Some("cccccccccccccccccccccccccccccccc")).contains("body {background-color: blue}")
    );
    assert!(body(Some("b")).contains("body {background-color: blue}"));
}

#[test]
fn a_title_with_quotes_keeps_what_php_keeps() {
    for (title, img) in [
        ("Our \\\"logo\\\"", "<img title=\"Our \" src=\"/a.png\" />"),
        ("Our \\\"two words\\\"", "<img src=\"/a.png\" />"),
        ("Our \\\"logo", "<img src=\"/a.png\" />"),
        ("a<b", "<img src=\"/a.png\" />"),
        ("Hi", "<img title=\"Hi\" src=\"/a.png\" />"),
    ] {
        let theme = format!(
            "{{\"modules\":{{\"l\":{{\"type\":\"logo\",\"groups\":{{\"logo\":{{\"fields\":{{\"logo\":{{\"value\":\"/a.png\"}},\"title\":{{\"value\":\"{title}\"}}}}}}}}}}}},\"modules_order\":[\"l\",\"gone\"]}}"
        );
        let json = format!("{{\"theme_global\":\"t\",\"themes\":{{\"t\":{theme}}}}}");
        let body = render(&Native, &site("/"), &options(&json), None).body;
        assert!(body.contains(img), "{title}: {body}");
    }
}

#[test]
fn small_helpers_follow_php() {
    assert_eq!(half("20"), "10");
    assert_eq!(half("33"), "17");
    assert_eq!(half("x"), "0");
    assert_eq!(half("-33"), "-17");
    assert_eq!(half("-0.5"), "-0");
    assert_eq!(extension("http://a/b.c/d.jpg"), "jpg");
    assert_eq!(extension("http://a/d"), "");
    assert_eq!(extension("http://a/d.jpg?x=1"), "jpg?x=1");
    assert_eq!(extension("a/"), "");
    assert!(bunny_font("Roboto").unwrap().starts_with("Roboto:100,"));
    assert_eq!(bunny_font("Not A Font"), None);
    assert_eq!(
        bunny_font("ABeeZee").as_deref(),
        Some("ABeeZee:regular,italic")
    );
}

#[test]
fn modules_and_fonts_that_are_odd_are_skipped() {
    let theme = Json::Map(vec![(
        "modules".into(),
        Json::Map(vec![
            ("a".into(), Json::Null),
            ("b".into(), options("{\"groups\":{\"g\":{}}}")),
            (
                "c".into(),
                options(
                    "{\"groups\":{\"g\":{\"fields\":{\"f\":{\"type\":\"font\",\"value\":\"Roboto\"},\"h\":{\"type\":\"text\"},\"i\":{\"type\":\"font\"}}}}}",
                ),
            ),
        ]),
    )]);
    assert_eq!(bunny_fonts(&theme).len(), 1);
    assert!(bunny_fonts(&Json::Null).is_empty());
}

#[test]
fn a_module_of_another_type_prints_nothing() {
    let theme = options("{\"type\":\"video\"}");
    assert_eq!(module_body(&Native, &theme), "");
    assert_eq!(
        module_style(&Json::Null, &theme),
        "padding:0px; margin:0px auto; text-align:center;"
    );
}

#[test]
fn odd_settings_take_their_other_branches() {
    let theme = "{\"content_overlay\":\"1\",\"content_position\":\"weird\",\"content_overlay_color\":\"red\",\"content_width\":500,\"background_type\":\"video\",\"background_video\":\"v\",\"background_video_fallback\":\"Undefined index: x\",\"body_link_color\":\"#111\",\"body_link_hover_color\":\"#222\",\"background_blur\":\"0\",\"custom_css\":\"a{b:\\\\\\\"c\\\\\\\"}\"}";
    let json = format!(
        "{{\"theme_global\":\"t\",\"themes\":{{\"t\":{theme}}},\"password_button\":1,\"login_button\":\"1\"}}"
    );
    let body = render(&Native, &site("/"), &options(&json), None).body;
    assert!(body.contains(".mtnc-overlay{background-color: red;}.mtnc-overlay{max-width: 500px;}"));
    assert!(body.contains("a{b:\"c\"}"));
    assert!(!body.contains("blur("));
    assert!(body.contains("<div class=\"video-foreground \" >"));
    assert!(body.contains("title=\"Direct Access login\" id=\"mtnc-access-show-form\""));
    assert!(body.contains("alt=\"\" title=\"\""));
}

#[test]
fn a_background_image_alone_and_a_layout_field_without_a_value_are_handled() {
    let theme = "{\"background_image\":\"/b.jpg\",\"modules\":{\"m\":{\"type\":\"content\",\"groups\":{\"layout\":{\"fields\":{\"padding_top\":{}}}}}},\"modules_order\":[\"m\"]}";
    let json = format!("{{\"theme_global\":\"t\",\"themes\":{{\"t\":{theme}}}}}");
    let body = render(&Native, &site("/"), &options(&json), None).body;
    assert!(body.contains("url(\"/b.jpg\")"), "{body}");
    assert!(!body.contains("background-size"));
    assert!(!body.contains("background-position"));
}

#[test]
fn a_blur_that_is_not_positive_prints_none_and_a_null_tooltip_the_default() {
    let body = |extra: &str| {
        let json = format!(
            "{{\"theme_global\":\"t\",\"password_button\":\"1\",{extra}\"themes\":{{\"t\":{{\"background_blur\":\"BLUR\"}}}}}}"
        );
        move |blur: &str| {
            render(
                &Native,
                &site("/"),
                &options(&json.replace("BLUR", blur)),
                None,
            )
            .body
        }
    };
    let page = body("");
    assert!(page("3").contains("blur(3px)"));
    assert!(!page("0.0").contains("blur("));
    assert!(!page("abc").contains("blur("));
    let null = body("\"login_button_tooltip\":null,");
    assert!(null("0").contains("title=\"Direct Access login\" id=\"mtnc-access-show-form\""));
}

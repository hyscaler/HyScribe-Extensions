// SPDX-License-Identifier: AGPL-3.0-or-later

//! The robots.txt lines against PHP's answers (`reference/robots.sh`) and
//! the fence over its own cases.

use super::*;
use crate::json::parse;

const GOLDEN: &str = include_str!("../../tests/golden/robots.tsv");
const HOME: &str = "http://127.0.0.1:18075";

fn unescape(field: &str) -> String {
    field
        .replace("\\n", "\n")
        .replace("\\t", "\t")
        .replace("\\r", "\r")
        .replace("\\\\", "\\")
}

/// The states: name, options, `blog_public` and the body PHP answered.
fn states() -> Vec<(String, String, String, String)> {
    let lines: Vec<&str> = GOLDEN.lines().collect();
    lines
        .chunks(2)
        .map(|pair| {
            let head: Vec<&str> = pair[0].split('\t').collect();
            let body = unescape(pair[1].rsplit('\t').next().unwrap());
            (
                head[0].to_string(),
                head[1].to_string(),
                head[2].to_string(),
                body,
            )
        })
        .collect()
}

fn plain(url: &str) -> String {
    url.to_string()
}

#[test]
fn the_filter_gives_what_php_answered() {
    let all = states();
    let body = |name: &str| all.iter().find(|s| s.0 == name).unwrap().3.clone();
    let mut checked = 0;
    for (name, options, public, expected) in &all {
        if name.starts_with("without") {
            continue;
        }
        let base = body(if public == "0" {
            "without-private"
        } else {
            "without"
        });
        let settings = Settings::load(parse(options).as_ref()).unwrap();
        let public = Value::Text(public.clone());
        let got = filter(&base, &public, &settings, HOME, plain);
        assert_eq!(&got, expected, "{name}");
        checked += 1;
    }
    assert_eq!(checked, 4);
}

#[test]
fn the_site_is_discouraged_by_its_public_value() {
    for (value, expected) in [
        (Value::Bool(false), true),
        (Value::Bool(true), false),
        (Value::Null, false),
        (Value::Int(0), true),
        (Value::Int(1), false),
        (Value::Float(0.0), true),
        (Value::Float(1.0), false),
        (Value::Text(" 0\n".into()), true),
        (Value::Text("1".into()), false),
        (Value::Text("".into()), false),
        (Value::Json("[]".into()), false),
    ] {
        assert_eq!(discouraged(&value), expected, "{value:?}");
    }
}

#[test]
fn the_sitemap_lines_follow_the_settings() {
    let named = |json: &str| Settings::load(parse(json).as_ref()).unwrap();
    let lines = |s: &Settings| sitemap_lines(s, "http://h/", plain);
    assert_eq!(
        lines(&named("{}")),
        "\nSitemap: http://h/sitemap.xml\nSitemap: http://h/sitemap.html\n"
    );
    assert_eq!(
        lines(&named(r#"{"sm_b_html":false}"#)),
        "\nSitemap: http://h/sitemap.xml\n"
    );
    assert_eq!(
        lines(&named(r#"{"sm_b_sitemap_name":"m"}"#)),
        "\nSitemap: http://h/m.xml\nSitemap: http://h/m.html\n"
    );
    assert_eq!(
        lines(&named(r#"{"sm_b_sitemap_name":"0"}"#)),
        "\nSitemap: http://h/sitemap.xml\nSitemap: http://h/sitemap.html\n"
    );
    assert_eq!(
        lines(&named(r#"{"sm_b_sitemap_name":""}"#)),
        "\nSitemap: http://h/sitemap.xml\nSitemap: http://h/sitemap.html\n"
    );
}

#[test]
fn the_fence_is_the_plugins() {
    let golden = include_str!("../../tests/golden/fence.tsv");
    assert_eq!(golden.lines().count(), 23);
    for line in golden.lines() {
        let (input, expected) = line.split_once('\t').unwrap();
        let (input, expected) = (unescape(input), unescape(expected));
        assert_eq!(fence(&input, "Disallow: /"), expected, "{input:?}");
    }
}

#[test]
fn a_group_is_added_after_a_body_that_lacks_one() {
    let line = "Disallow: /";
    assert_eq!(
        fence("User-agent: bot\nDisallow: /x\n", line),
        "User-agent: bot\nDisallow: /\nDisallow: /x\n\nUser-agent: *\nDisallow: /\n"
    );
    assert_eq!(
        fence("User-agent: bot\nDisallow: /x", line),
        "User-agent: bot\nDisallow: /\nDisallow: /x\n\nUser-agent: *\nDisallow: /\n"
    );
}

#[test]
fn an_allow_all_line_makes_way_for_the_fence() {
    assert_eq!(
        fence("User-agent: *\nAllow: /\n", "Disallow: /"),
        "User-agent: *\nDisallow: /\n"
    );
}

#[test]
fn a_group_that_blocks_everything_is_left_as_it_is() {
    assert_eq!(
        fence("User-agent: bot\nDisallow: /\n", "Disallow: /"),
        "User-agent: bot\nDisallow: /\n\nUser-agent: *\nDisallow: /\n"
    );
}

#[test]
fn what_decides_whether_a_group_is_fenced() {
    let line = "Disallow: /";
    assert_eq!(
        fence("User-agent: bot\nAllow: /\nDisallow: /x\n", line),
        "User-agent: bot\nDisallow: /\nDisallow: /x\n\nUser-agent: *\nDisallow: /\n"
    );
    assert_eq!(
        fence("User-agent: bot\nCrawl-delay: 1\n", line),
        "User-agent: bot\nDisallow: /\nCrawl-delay: 1\n\nUser-agent: *\nDisallow: /\n"
    );
    assert_eq!(
        fence("User-agent: *\nDisallow: /\nAllow: /\n", line),
        "User-agent: *\nDisallow: /\n"
    );
}

// SPDX-License-Identifier: AGPL-3.0-or-later

//! The IndexNow requests against the ones PHP caught (`reference/ping.php`).

use super::*;

const GOLDEN: &str = include_str!("../../tests/golden/ping.tsv");

fn unescape(field: &str) -> String {
    let mut out = String::new();
    let mut chars = field.chars();
    while let Some(c) = chars.next() {
        match (c, c == '\\') {
            (_, true) => match chars.next() {
                Some('t') => out.push('\t'),
                Some('n') => out.push('\n'),
                Some('r') => out.push('\r'),
                Some(other) => out.push(other),
                None => {}
            },
            (c, false) => out.push(c),
        }
    }
    out
}

#[test]
fn the_requests_are_php_s() {
    let mut checked = 0;
    for line in GOLDEN.lines() {
        let f: Vec<String> = line.split('\t').map(unescape).collect();
        let (index, pretty, name, home) = (&f[1], f[2] == "1", &f[3], &f[7]);
        let url = match index.as_str() {
            "0" => sitemap_url(home, pretty, name),
            _ => post_url(home, pretty, name, &f[4], &f[5], &f[6]).unwrap(),
        };
        assert_eq!(url, f[8], "{} {index}", f[0]);
        assert_eq!(ENDPOINT, "https://api.indexnow.org/indexnow/");
        assert_eq!(SOURCE_INFO, f[9]);
        assert_eq!(f[10], "application/json");
        assert_eq!(
            body(home, "0123456789abcdef0123456789abcdef", &url),
            f[11],
            "{} {index}",
            f[0]
        );
        checked += 1;
    }
    assert_eq!(checked, 10);
}

#[test]
fn a_post_without_a_time_has_no_address() {
    let none = "0000-00-00 00:00:00";
    assert_eq!(
        post_url("http://h", true, "sitemap", "post", "", none),
        None
    );
    assert_eq!(
        post_url("http://h", true, "sitemap", "post", none, "not-a-date"),
        None
    );
    let found = post_url(
        "http://h",
        true,
        "sitemap",
        "post",
        none,
        "2023-11-14 22:13:20",
    );
    assert_eq!(found.as_deref(), Some("http://h/post-2023-11.xml"));
}

#[test]
fn the_body_is_json_encoded_as_php_encodes_it() {
    let got = body(
        "https://h.example/",
        "k\"\\\n\r\t\u{8}\u{c}\u{e9}\u{1f600}",
        "http://h/a b",
    );
    let expected = "{\"host\":\"h.example\\/\",\"key\":\"k\\\"\\\\\\n\\r\\t\\b\\f\\u00e9\\ud83d\\ude00\",\"keyLocation\":\"https:\\/\\/h.example\\/k\\\"\\\\\\n\\r\\t\\b\\f\\u00e9\\ud83d\\ude00.txt\",\"urlList\":[\"http:\\/\\/h\\/a b\"]}";
    assert_eq!(got, expected);
    assert!(body("h", "k", "u").contains("\"host\":\"h\""));
}

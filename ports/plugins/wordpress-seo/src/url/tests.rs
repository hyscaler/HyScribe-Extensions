// SPDX-License-Identifier: AGPL-3.0-or-later

//! The URL functions against PHP's answers for `reference/sitemaps-urls.list`.

use super::*;
use crate::tests::unescape;

const URLS: &str = include_str!("../../tests/golden/sitemap-urls.tsv");
const URL_ROWS: &str = include_str!("../../tests/golden/url.tsv");

/// A field of `url.tsv`, `None` for `\N`.
fn field(text: &str) -> Option<String> {
    (text != "\\N").then(|| unescape(text))
}

#[test]
fn parse_url_and_validation_match_php() {
    for line in URL_ROWS.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let url = unescape(f[0]);
        let expected = (f[1] == "1").then(|| Parts {
            scheme: field(f[2]),
            user: field(f[3]),
            pass: field(f[4]),
            host: field(f[5]),
            path: field(f[6]),
            query: field(f[7]),
        });
        assert_eq!(parse_url(&url), expected, "{url}");
        match validate_url(&url) {
            Ok(valid) => assert_eq!(valid, f[8] == "1", "{url}"),
            Err(why) => assert!(why.contains("IPv6") && f[8] == "1", "{url}"),
        }
    }
}

#[test]
fn urls_are_re_encoded_as_the_renderer_does() {
    let mut refused = Vec::new();
    for line in URLS.lines() {
        let fields: Vec<String> = line.split('\t').map(unescape).collect();
        match encode_url_rfc3986(&fields[0]) {
            Ok(rfc) => assert_eq!(rfc, fields[1], "{}", fields[0]),
            Err(_) => refused.push(fields[0].as_str().to_string()),
        }
        for (home, answer) in [
            ("http://127.0.0.1:8081", &fields[4]),
            ("http://127.0.0.1:8081/blog", &fields[5]),
        ] {
            assert_eq!(
                is_external(&fields[0], home),
                answer == "external",
                "{} {home}",
                fields[0]
            );
        }
    }
    assert_eq!(refused, ["http://[::1]/ab", "http://[::1]:80/"]);
}

#[test]
fn wp_parse_url_gives_a_placeholder_to_what_has_none() {
    let rooted = wp_parse_url("/a/b?x=1").unwrap();
    assert_eq!((rooted.scheme, rooted.host), (None, None));
    assert_eq!(rooted.path.as_deref(), Some("/a/b"));
    let relative = wp_parse_url("//cdn.test/a").unwrap();
    assert_eq!(
        (relative.scheme, relative.host.as_deref()),
        (None, Some("cdn.test"))
    );
    assert_eq!(
        wp_parse_url("http://h/a").unwrap().scheme.as_deref(),
        Some("http")
    );
    assert_eq!(wp_parse_url("//"), None);
}

#[test]
fn queries_are_rebuilt_as_http_build_query_does() {
    assert_eq!(rebuild_query("a=1&&b").unwrap(), "a=1&amp;b=");
    assert_eq!(rebuild_query("a=1&a=2&b=3").unwrap(), "a=2&amp;b=3");
    assert_eq!(
        rebuild_query("  a b.c=d+e&=x&%20=y").unwrap(),
        "a_b_c=d%20e"
    );
    assert!(rebuild_query("a[]=1").unwrap_err().contains("brackets"));
    assert!(encode_url_rfc3986("http://a.test/ x?a[]=1").is_err());
    assert!(
        encode_url_rfc3986("http://a.test/\u{1}")
            .unwrap_err()
            .contains("control")
    );
}

#[test]
fn paths_are_decoded_before_they_are_encoded() {
    assert_eq!(rawurldecode("a%2fb%zz%4"), b"a/b%zz%4");
    assert_eq!(
        encode_url_rfc3986("/a%20 b/%C3%BC/").unwrap(),
        "/a%20%20b/%C3%BC/"
    );
    assert_eq!(encode_url_rfc3986("/ /a/ ").unwrap(), "/%20/a/%20");
}

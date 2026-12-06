// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

const NOW: i64 = 1_800_000_000;

#[test]
fn a_url_entry_has_each_part() {
    let got = url(
        "http://h/a",
        "http://h/a",
        1_700_000_000,
        "weekly",
        0.25,
        NOW,
    );
    let expected = "\t<url>\n\t\t<loc>http://h/a</loc>\n\t\t<lastmod>2023-11-14T22:13:20+00:00</lastmod>\n\t\t<changefreq>weekly</changefreq>\n\t\t<priority>0.3</priority>\n\t</url>\n";
    assert_eq!(got, expected);
}

#[test]
fn a_url_entry_leaves_out_what_is_unknown() {
    let got = url("http://h/a", "http://h/a", 0, "", 1.0, NOW);
    assert_eq!(
        got,
        "\t<url>\n\t\t<loc>http://h/a</loc>\n\t\t<priority>1.0</priority>\n\t</url>\n"
    );
    let future = url("http://h/a", "http://h/a", NOW + 301, "daily", 0.5, NOW);
    assert!(!future.contains("lastmod"));
    let near = url("http://h/a", "http://h/a", NOW + 300, "daily", 0.5, NOW);
    assert!(near.contains("lastmod"));
    let negative = url("http://h/a", "http://h/a", -5, "daily", 0.5, NOW);
    assert!(!negative.contains("lastmod"));
}

#[test]
fn an_empty_url_makes_no_entry() {
    for loc in ["", "/", "0"] {
        assert_eq!(url(loc, loc, 1, "daily", 0.5, NOW), "");
        assert_eq!(sitemap(loc, loc, 1, NOW), "");
    }
}

#[test]
fn the_page_escapes_five_characters() {
    let got = url("u", "a&b\"c'd<e>f", 0, "daily", 0.5, NOW);
    assert!(got.contains("<loc>a&amp;b&quot;c&apos;d&lt;e&gt;f</loc>"));
}

#[test]
fn the_sitemap_entry_turns_an_apostrophe_into_a_quote() {
    let got = sitemap("u", "a&b\"c'd<e>f", 1_700_000_000, NOW);
    let expected = "\t<sitemap>\n\t\t<loc>a&amp;b\"c&quot;d&lt;e&gt;f</loc>\n\t\t<lastmod>2023-11-14T22:13:20+00:00</lastmod>\n\t</sitemap>\n";
    assert_eq!(got, expected);
    assert!(!sitemap("u", "u", 0, NOW).contains("lastmod"));
}

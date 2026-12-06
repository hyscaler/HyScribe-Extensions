// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

const SHEET: &str = "//h/main-sitemap.xsl";

fn unported(why: &str) -> Error {
    Error::Unported(why.to_string())
}

fn listed(name: &str, total: u64, modified: &str) -> Listed {
    Listed {
        name: name.into(),
        total,
        modified: modified.into(),
    }
}

fn post_row(loc: &str, date: &str, modified: &str, canonical: &str) -> PostRow {
    PostRow {
        loc: loc.into(),
        date_gmt: date.into(),
        modified_gmt: modified.into(),
        canonical: canonical.into(),
    }
}

fn term_row(loc: &str, modified: &str, canonical: &str) -> TermRow {
    TermRow {
        loc: loc.into(),
        modified: modified.into(),
        canonical: canonical.into(),
    }
}

fn document_of(body: &str) -> String {
    format!(
        "<?xml version=\"1.0\" encoding=\"UTF-8\"?><?xml-stylesheet type=\"text/xsl\" href=\"{SHEET}\"?>\n{body}{CREDITS}"
    )
}

fn url(loc: &str, lastmod: &str) -> String {
    let date = match lastmod.is_empty() {
        true => String::new(),
        false => format!("\t\t<lastmod>{lastmod}</lastmod>\n"),
    };
    format!("\t<url>\n\t\t<loc>{loc}</loc>\n{date}\t</url>\n")
}

fn urlset_of(urls: &[String]) -> String {
    document_of(&format!("{URLSET}{}</urlset>", urls.concat()))
}

#[test]
fn format_date_writes_w3c() {
    assert_eq!(
        format_date("2026-10-27 08:08:15"),
        "2026-10-27T08:08:15+00:00"
    );
    assert_eq!(
        format_date("2026-01-01 00:00:00"),
        "2026-01-01T00:00:00+00:00"
    );
    assert_eq!(
        format_date("2026-12-31 23:59:59"),
        "2026-12-31T23:59:59+00:00"
    );
}

#[test]
fn format_date_refuses_what_is_no_date() {
    for date in [
        "",
        "0000-00-00 00:00:00",
        "2026-10-27 08:08:1",
        "2026-10-27 08:08:155",
        "abcd-10-27 08:08:15",
        "2026x10-27 08:08:15",
        "2026-1x-27 08:08:15",
        "2026-10x27 08:08:15",
        "2026-10-2x 08:08:15",
        "2026-10-27x08:08:15",
        "2026-10-27 0x:08:15",
        "2026-10-27 08:0x:15",
        "2026-10-27 08:08:1x",
        "2026-00-27 08:08:15",
        "2026-13-27 08:08:15",
        "2026-10-00 08:08:15",
        "2026-10-32 08:08:15",
        "é026-10-27 08:08:15",
    ] {
        assert_eq!(format_date(date), "", "{date:?}");
    }
}

#[test]
fn special_chars_escapes_the_five() {
    assert_eq!(special_chars("&\"'<>"), "&amp;&quot;&#039;&lt;&gt;");
    assert_eq!(special_chars("plain é"), "plain é");
}

#[test]
fn encode_url_keeps_a_plain_url() {
    for url in [
        "http://a.com",
        "https://a.com:8080/x",
        "http://a.com/x?y=1&amp;z=2#f",
        "http://127.0.0.1:18081/hello-world/",
        "http://a.com/&#039;",
    ] {
        assert_eq!(encode_url(url), Ok(url.to_string()), "{url}");
    }
}

#[test]
fn encode_url_refuses_the_rest() {
    for url in [
        "",
        "ftp://a.com/",
        "http://",
        "http:///x",
        "http://:80/x",
        "http://a.com/é",
        "http://a.com/a b",
        "/relative",
    ] {
        assert_eq!(
            encode_url(url),
            Err(unported("a URL to encode is not ported")),
            "{url}"
        );
    }
}

#[test]
fn index_lists_the_sitemaps_with_objects() {
    let got = index(
        SHEET,
        "http://h/",
        &[
            listed("post", 2, "2026-10-27 08:08:15"),
            listed("empty", 0, "2026-10-27 08:08:15"),
            listed("page", 1, ""),
            listed("a&b", 200, "0000-00-00 00:00:00"),
        ],
        200,
    );
    let sitemap = |name: &str, lastmod: &str| {
        let date = match lastmod.is_empty() {
            true => String::new(),
            false => format!("\t\t<lastmod>{lastmod}</lastmod>\n"),
        };
        format!("\t<sitemap>\n\t\t<loc>http://h/{name}-sitemap.xml</loc>\n{date}\t</sitemap>\n")
    };
    let body = format!(
        "<sitemapindex xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n{}{}{}</sitemapindex>",
        sitemap("post", "2026-10-27T08:08:15+00:00"),
        sitemap("page", ""),
        sitemap("a&amp;b", ""),
    );
    assert_eq!(got, Ok(Some(document_of(&body))));
}

#[test]
fn index_without_objects_is_no_sitemap() {
    assert_eq!(index(SHEET, "http://h/", &[], 200), Ok(None));
    let none = [listed("post", 0, "2026-10-27 08:08:15")];
    assert_eq!(index(SHEET, "http://h/", &none, 200), Ok(None));
}

#[test]
fn index_refuses_several_pages() {
    let big = [listed("post", 201, "")];
    assert_eq!(
        index(SHEET, "http://h/", &big, 200),
        Err(unported("a sitemap of several pages is not ported"))
    );
    let edge = [listed("post", 200, "")];
    assert!(index(SHEET, "http://h/", &edge, 200).unwrap().is_some());
}

#[test]
fn posts_lists_the_home_page_and_the_posts() {
    let rows = [
        post_row(
            "http://h/a/",
            "2024-01-01 00:00:00",
            "2024-02-01 00:00:00",
            "",
        ),
        post_row(
            "http://h/b/",
            "2024-03-01 00:00:00",
            "2024-02-01 00:00:00",
            "http://h/b/",
        ),
        post_row(
            "http://h/c/",
            "0000-00-00 00:00:00",
            "0000-00-00 00:00:00",
            "",
        ),
        post_row(
            "http://h/d/",
            "2024-04-01 00:00:00",
            "0000-00-00 00:00:00",
            "",
        ),
    ];
    let got = posts(SHEET, "http://h/", "2026-10-27 08:08:15", &rows, 4).unwrap();
    let want = urlset_of(&[
        url("http://h/", "2026-10-27T08:08:15+00:00"),
        url("http://h/a/", "2024-02-01T00:00:00+00:00"),
        url("http://h/b/", "2024-03-01T00:00:00+00:00"),
        url("http://h/c/", ""),
        url("http://h/d/", "2024-04-01T00:00:00+00:00"),
    ]);
    assert_eq!(got, Some(want));
}

#[test]
fn posts_skips_a_post_with_another_canonical_url() {
    let rows = [post_row("http://h/a/", "", "", "http://elsewhere/")];
    let got = posts(SHEET, "http://h/", "", &rows, 10).unwrap();
    assert_eq!(got, Some(urlset_of(&[url("http://h/", "")])));
}

#[test]
fn posts_escapes_the_location() {
    let rows = [post_row("http://h/?a=1&b=2", "", "", "")];
    let got = posts(SHEET, "http://h/", "", &rows, 10).unwrap().unwrap();
    assert!(got.contains("<loc>http://h/?a=1&amp;b=2</loc>"));
}

#[test]
fn posts_refuses_a_location_to_encode() {
    let rows = [post_row("http://h/é/", "", "", "")];
    assert_eq!(
        posts(SHEET, "http://h/", "", &rows, 10),
        Err(unported("a URL to encode is not ported"))
    );
}

#[test]
fn posts_refuses_several_pages() {
    let rows = [
        post_row("http://h/a/", "", "", ""),
        post_row("http://h/b/", "", "", ""),
    ];
    assert_eq!(
        posts(SHEET, "http://h/", "", &rows, 1),
        Err(unported("a sitemap of several pages is not ported"))
    );
    assert!(posts(SHEET, "http://h/", "", &rows, 2).unwrap().is_some());
}

#[test]
fn terms_lists_each_term() {
    let rows = [
        term_row("http://h/c/a/", "2024-01-01 00:00:00", ""),
        term_row("http://h/c/b/", "", "http://h/c/b/"),
        term_row("http://h/c/c/", "2024-01-02 00:00:00", "http://elsewhere/"),
    ];
    let got = terms(SHEET, &rows, 3).unwrap();
    let want = urlset_of(&[
        url("http://h/c/a/", "2024-01-01T00:00:00+00:00"),
        url("http://h/c/b/", ""),
    ]);
    assert_eq!(got, Some(want));
}

#[test]
fn terms_without_a_term_is_no_sitemap() {
    assert_eq!(terms(SHEET, &[], 10), Ok(None));
    let skipped = [term_row("http://h/c/a/", "", "http://elsewhere/")];
    assert_eq!(terms(SHEET, &skipped, 10), Ok(None));
}

#[test]
fn terms_refuses_several_pages_and_odd_locations() {
    let rows = [
        term_row("http://h/a/", "", ""),
        term_row("http://h/b/", "", ""),
    ];
    assert_eq!(
        terms(SHEET, &rows, 1),
        Err(unported("a sitemap of several pages is not ported"))
    );
    let odd = [term_row("http://h/é/", "", "")];
    assert_eq!(
        terms(SHEET, &odd, 10),
        Err(unported("a URL to encode is not ported"))
    );
}

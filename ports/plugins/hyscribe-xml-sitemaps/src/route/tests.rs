// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

fn exists(name: &str) -> bool {
    name == "genre"
}

fn asks(path: &str) -> Option<String> {
    required(path, "sitemap", exists)
}

#[test]
fn options_are_read_pair_by_pair() {
    let got = parse_options("params=pt-post-p1-2023-11;html=true;zip=true");
    assert_eq!(
        got,
        Options {
            params: "pt-post-p1-2023-11".into(),
            html: true,
            html_true: true,
            zip: true
        }
    );
    let got = parse_options("params=;html=false;zip=0");
    assert_eq!(
        got,
        Options {
            params: String::new(),
            html: true,
            html_true: false,
            zip: false
        }
    );
    let got = parse_options("html=0;nothing;params;other=1;params=a=b");
    assert_eq!(
        got,
        Options {
            params: "a".into(),
            html: false,
            html_true: false,
            zip: false
        }
    );
    assert_eq!(parse_options(""), Options::default());
}

#[test]
fn a_file_name_asks_for_its_sitemap() {
    for (path, expected) in [
        ("/sitemap-misc.xml", Some("params=misc")),
        ("/sitemap-misc.html", Some("params=misc")),
        ("/post-sitemap.xml", Some("params=pt-post-p1-2023-11")),
        ("/post-sitemap2.xml", Some("params=pt-post-p2-2023-11")),
        ("/post-sitemap12.xml.gz", Some("params=pt-post-p12-2023-11")),
        (
            "/my-type-sitemap.html",
            Some("params=pt-my-type-p1-2023-11"),
        ),
        ("/book-sitemap3.xml", Some("params=pt-book-p3-2023-11")),
        ("/category-sitemap.xml", Some("params=tax-category-1")),
        ("/post_tag-sitemap2.xml", Some("params=tax-post_tag-2")),
        ("/genre-sitemap.xml", Some("params=tax-genre-1")),
        ("/authors-sitemap.xml", Some("params=authors")),
        ("/en-authors-sitemap.xml", Some("params=authors")),
        ("/archives-sitemap.xml", Some("params=archives")),
        ("/productcat-sitemap2.xml", Some("params=productcat-2")),
        ("/producttags-sitemap.xml", Some("params=producttags-1")),
        ("/sub/post-sitemap.xml", Some("params=pt-post-p1-2023-11")),
        ("/wp-sitemap.xml", Some("params=pt-wp-p1-2023-11")),
        ("/sitemap.xml", None),
        ("/sitemap.xml.gz", None),
        ("/sitemap1.xml", None),
        ("/", None),
        ("", None),
        ("/robots.txt", None),
        ("/page", None),
        ("/post-sitemap.php", None),
    ] {
        assert_eq!(asks(path).as_deref(), expected, "{path}");
    }
}

#[test]
fn the_own_name_asks_for_the_index() {
    assert_eq!(required("/mymap.xml", "mymap", exists), None);
    assert_eq!(
        required("/mymap-misc.xml", "mymap", exists).as_deref(),
        Some("params=misc")
    );
    assert_eq!(required("/sitemap.xml", "", exists), None);
}

#[test]
fn a_site_named_like_the_misc_sitemap_keeps_its_own_file() {
    assert_eq!(required("/x-misc.xml", "x-misc", |_| false), None);
    assert_eq!(
        required("/x-misc.xml", "other", |_| false).as_deref(),
        Some("params=misc")
    );
}

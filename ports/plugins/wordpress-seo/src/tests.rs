// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's exports, and the WordPress calls the tests answer.

use std::collections::BTreeMap;

use super::*;
use crate::head::{PROFILES, Post, User, Wp};

/// What the host answers for the calls: `wp_strip_all_tags()` as
/// WordPress writes it over a `strip_tags()` for tags that close,
/// `esc_attr()` the SDK's, and URLs and text without shortcodes as given.
pub(crate) struct TestWp;

fn strip_tags(text: &str) -> String {
    let mut out = String::new();
    let mut inside = false;
    for c in text.chars() {
        match (inside, c) {
            (false, '<') => inside = true,
            (true, '>') => inside = false,
            (false, c) => out.push(c),
            (true, _) => {}
        }
    }
    out
}

fn without_blocks(text: &str) -> String {
    let lower = text.to_ascii_lowercase();
    for name in ["script", "style"] {
        let close = format!("</{name}>");
        let Some(open) = lower.find(&format!("<{name}")) else {
            continue;
        };
        let Some(end) = lower.get(open..).and_then(|rest| rest.find(&close)) else {
            continue;
        };
        let (before, after) = (text.get(..open), text.get(open + end + close.len()..));
        return without_blocks(&format!("{}{}", before.unwrap(), after.unwrap()));
    }
    text.to_string()
}

impl Wp for TestWp {
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String {
        let mut text = strip_tags(&without_blocks(text));
        if remove_breaks {
            text = text
                .split([' ', '\t', '\n', '\r'])
                .filter(|s| !s.is_empty())
                .collect::<Vec<_>>()
                .join(" ");
        }
        text::trim(&text).to_string()
    }

    fn esc_attr(&self, text: &str) -> String {
        String::from_utf8(hyscribe_sdk::page::esc_html(text.as_bytes())).unwrap()
    }

    fn esc_url(&self, url: &str) -> String {
        url.to_string()
    }

    fn strip_shortcodes(&self, text: &str) -> String {
        text.to_string()
    }
}

/// A field as the recording scripts escape it, unescaped.
pub(crate) fn unescape(field: &str) -> String {
    let mut out = String::new();
    let mut chars = field.chars();
    while let Some(c) = chars.next() {
        match (c, c == '\\') {
            (_, true) => match chars.next().unwrap() {
                't' => out.push('\t'),
                'n' => out.push('\n'),
                'r' => out.push('\r'),
                other => out.push(other),
            },
            (c, false) => out.push(c),
        }
    }
    out
}

/// A `key<TAB>value` golden of what WordPress answered, unescaped.
pub(crate) fn context(text: &str) -> BTreeMap<String, String> {
    text.lines()
        .map(|line| {
            let (key, value) = line.split_once('\t').unwrap();
            (key.to_string(), unescape(value))
        })
        .collect()
}

/// The user `key` of a context; a field it lacks is empty.
pub(crate) fn user(c: &BTreeMap<String, String>, key: &str) -> User {
    let field = |name: &str| {
        c.get(&format!("user.{key}.{name}"))
            .cloned()
            .unwrap_or_default()
    };
    User {
        hash: field("hash"),
        name: field("display_name"),
        url: field("url"),
        avatar: field("avatar96"),
        avatar_large: field("avatar500"),
        archive: field("posts_url"),
        posts: field("posts").parse().unwrap(),
        description: field("description"),
        pronouns: field("wpseo_pronouns"),
        profiles: PROFILES.iter().map(|p| (p.to_string(), field(p))).collect(),
    }
}

/// The post `key` of a context, by `author`.
pub(crate) fn post(c: &BTreeMap<String, String>, key: &str, author: User) -> Post {
    let field = |name: &str| c[&format!("post.{key}.{name}")].clone();
    let list = |name: &str| {
        let names = field(name);
        names
            .split(',')
            .filter(|s| !s.is_empty())
            .map(String::from)
            .collect()
    };
    Post {
        page: c
            .get(&format!("post.{key}.type"))
            .is_some_and(|t| t == "page"),
        title: field("title"),
        permalink: field("permalink"),
        excerpt: field("excerpt"),
        content: field("content"),
        date_gmt: field("date_gmt"),
        modified_gmt: field("modified_gmt"),
        comments_open: field("comment_status") == "open",
        comment_count: field("comment_count").parse().unwrap(),
        categories: list("categories"),
        tags: list("tags"),
        author,
    }
}

#[test]
fn the_plugin_refuses_activation() {
    assert!(Yoast::activate().unwrap_err().contains("tables"));
    assert_eq!(Yoast::deactivate(), Ok(()));
    assert_eq!(
        Yoast::invoke(99, Vec::new()),
        Err("no such callback".into())
    );
}

#[test]
fn the_test_double_strips_as_wordpress_does() {
    let wp = TestWp;
    assert_eq!(wp.strip_all_tags(" a <b>c</b>\n\t d ", true), "a c d");
    assert_eq!(wp.strip_all_tags("<STYLE>x</style>y<script>z", false), "yz");
    assert_eq!(wp.esc_url("http://x.test/"), "http://x.test/");
    assert_eq!(wp.strip_shortcodes("[x]"), "[x]");
}

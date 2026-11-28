// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's exports, and the WordPress calls the tests answer.

use super::*;
use crate::head::Wp;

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

#[test]
fn the_plugin_registers_nothing_and_refuses_activation() {
    assert_eq!(Yoast::init(), Ok(()));
    assert!(Yoast::activate().unwrap_err().contains("tables"));
    assert_eq!(Yoast::deactivate(), Ok(()));
    assert_eq!(Yoast::invoke(0, Vec::new()), Err("no such callback".into()));
}

#[test]
fn the_test_double_strips_as_wordpress_does() {
    let wp = TestWp;
    assert_eq!(wp.strip_all_tags(" a <b>c</b>\n\t d ", true), "a c d");
    assert_eq!(wp.strip_all_tags("<STYLE>x</style>y<script>z", false), "yz");
    assert_eq!(wp.esc_url("http://x.test/"), "http://x.test/");
    assert_eq!(wp.strip_shortcodes("[x]"), "[x]");
}

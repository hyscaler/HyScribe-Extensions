// SPDX-License-Identifier: AGPL-3.0-or-later

use std::cell::Cell;

use super::*;
use crate::tests::TestWp;

#[test]
fn trim_removes_php_whitespace_only() {
    assert_eq!(trim("\0\u{b} x y \t\r\n"), "x y");
    assert_eq!(trim("\u{c}x\u{c}"), "\u{c}x\u{c}");
    assert_eq!(trim(""), "");
}

#[test]
fn spaces_turns_each_space_and_plus_into_a_space() {
    assert_eq!(spaces("a+b  c\u{c}d\u{b}e\tf\ng\rh"), "a b  c d e f g h");
    assert_eq!(spaces("plain"), "plain");
}

#[test]
fn truncate_keeps_short_text() {
    assert_eq!(truncate("short", 160, &TestWp), "short");
    assert_eq!(truncate("<b>a</b>   b", 160, &TestWp), "a b");
}

#[test]
fn truncate_cuts_at_the_last_space() {
    assert_eq!(truncate("hello world foo", 11, &TestWp), "hello");
    assert_eq!(truncate("hello world foo", 12, &TestWp), "hello");
    assert_eq!(truncate("hello world foo", 14, &TestWp), "hello world");
    assert_eq!(truncate("oneword another", 8, &TestWp), "");
}

#[test]
fn truncate_drops_part_of_an_entity() {
    assert_eq!(truncate("one two &amp; x", 10, &TestWp), "one");
    assert_eq!(truncate("z &abcdef i", 9, &TestWp), "");
    assert_eq!(truncate("z &abcdefgh i", 11, &TestWp), "z");
}

#[test]
fn truncate_keeps_what_is_no_partial_entity() {
    assert_eq!(truncate("a &b c", 6, &TestWp), "a &b c");
    assert_eq!(truncate("x &amp; y", 7, &TestWp), "x");
    assert_eq!(truncate("é &é é é", 5, &TestWp), "é");
}

#[test]
fn variables_finds_each_variable() {
    assert_eq!(variables("a %b% c"), ["%b%"]);
    assert_eq!(variables("%a% %b%"), ["%a%", "%b%"]);
    assert_eq!(variables("%a(b)% %c%"), ["%a(b)%", "%c%"]);
    assert_eq!(variables("é %x% é"), ["%x%"]);
}

#[test]
fn variables_ignores_a_percent_without_a_variable() {
    assert!(variables("").is_empty());
    assert!(variables("100%").is_empty());
    assert!(variables("%%").is_empty());
    assert!(variables("% x% y%").is_empty());
}

#[test]
fn variables_runs_to_the_last_percent_of_a_word() {
    assert_eq!(variables("%a%b% c"), ["%a%b%"]);
    assert_eq!(variables("%a%%"), ["%a%%"]);
}

fn values(name: &str) -> Result<Option<String>, String> {
    match name {
        "title" => Ok(Some("T".to_string())),
        "none" => Ok(None),
        "bad" => Err("bad value".to_string()),
        _ => Ok(Some(String::new())),
    }
}

#[test]
fn replace_returns_a_template_without_variables() {
    assert_eq!(
        replace("plain <b>x</b>", "-", values, &TestWp).unwrap(),
        "plain x"
    );
}

#[test]
fn replace_fills_in_the_variables() {
    assert_eq!(
        replace("%title% %sep% %other%", "-", values, &TestWp).unwrap(),
        "T - "
    );
    assert_eq!(replace("a%none%b", "-", values, &TestWp).unwrap(), "ab");
}

#[test]
fn replace_drops_a_trailing_separator_variable() {
    assert_eq!(
        replace("Title %sep%", "-", values, &TestWp).unwrap(),
        "Title "
    );
    assert_eq!(
        replace("%title% %sep% x", "|", values, &TestWp).unwrap(),
        "T | x"
    );
}

#[test]
fn replace_asks_once_for_a_repeated_variable() {
    let calls = Cell::new(0);
    let counted = |name: &str| {
        calls.set(calls.get() + 1);
        values(name)
    };
    let got = replace("%title% and %title%", "-", counted, &TestWp).unwrap();
    assert_eq!(got, "T and T");
    assert_eq!(calls.get(), 1);
}

#[test]
fn replace_collapses_repeated_separators() {
    assert_eq!(
        replace("%title% %sep% %sep% %other% %sep% x", "-", values, &TestWp).unwrap(),
        "T - x"
    );
}

#[test]
fn replace_refuses_functions_and_passes_errors_on() {
    assert_eq!(
        replace("%x(1)%", "-", values, &TestWp),
        Err("the variable %x(1)% is not ported".to_string())
    );
    assert_eq!(
        replace("%bad%", "-", values, &TestWp),
        Err("bad value".to_string())
    );
}

#[test]
fn collapse_merges_a_repeated_separator() {
    assert_eq!(collapse("a - - b", "-"), "a - b");
    assert_eq!(collapse("a --b", "-"), "a -b");
    assert_eq!(collapse("é--é", "-"), "é-é");
    assert_eq!(collapse("a - b - c", "-"), "a - b - c");
    assert_eq!(collapse("x", ""), "x");
    assert_eq!(collapse("", "-"), "");
}

#[test]
fn has_smilie_finds_a_sequence() {
    assert!(has_smilie("hello :)"));
    assert!(has_smilie("a :wink: b"));
    assert!(has_smilie("8-O"));
    assert!(!has_smilie("plain text"));
}

#[test]
fn words_counts_runs_of_letters() {
    assert_eq!(words(""), 0);
    assert_eq!(words("ab"), 1);
    assert_eq!(words("a b"), 2);
    assert_eq!(words("a1b"), 2);
    assert_eq!(words("Hello, wörld 42 ab"), 3);
}

#[test]
fn time_to_read_labels_the_minutes() {
    let words = |n: usize| "a ".repeat(n);
    assert_eq!(time_to_read(&words(0), &TestWp), "Less than a minute");
    assert_eq!(time_to_read(&words(199), &TestWp), "Less than a minute");
    assert_eq!(time_to_read(&words(200), &TestWp), "1 minute");
    assert_eq!(time_to_read(&words(399), &TestWp), "1 minute");
    assert_eq!(time_to_read(&words(400), &TestWp), "2 minutes");
    assert_eq!(time_to_read("<b>a</b> b", &TestWp), "Less than a minute");
}

#[test]
fn excerpt_of_takes_the_first_paragraph() {
    let blocks = "<!-- wp:paragraph -->\n<p>Hello</p>\n<!-- /wp:paragraph -->";
    assert_eq!(excerpt_of(blocks, &TestWp).unwrap(), "Hello");
    assert_eq!(
        excerpt_of("<p>a</p>\n\n  <p>b</p>\n", &TestWp).unwrap(),
        "a"
    );
    assert_eq!(
        excerpt_of("<p>a &#38; b</p>", &TestWp).unwrap(),
        "a &#38; b"
    );
}

#[test]
fn excerpt_of_empty_content_is_empty() {
    assert_eq!(excerpt_of("", &TestWp).unwrap(), "");
    assert_eq!(excerpt_of("<!-- a -->", &TestWp).unwrap(), "");
    assert_eq!(excerpt_of(" \n ", &TestWp).unwrap(), "");
}

#[test]
fn excerpt_of_refuses_what_it_does_not_port() {
    let refused = |content: &str| excerpt_of(content, &TestWp).unwrap_err();
    assert_eq!(
        refused("<!-- open"),
        "an unclosed comment in the content is not ported"
    );
    assert_eq!(
        refused("[gallery]"),
        "shortcodes in the content are not ported"
    );
    let other = "content other than plain paragraphs is not ported";
    for content in [
        "<div>x</div>",
        "text",
        "<p>a<b</p>",
        "<p>a>b</p>",
        "<p>a &amp; b</p>",
        "<p>&#;</p>",
        "<p>&#x26;</p>",
        "<p>&#38</p>",
        "<p>a &#38; <b></p>",
    ] {
        assert_eq!(refused(content), other, "{content}");
    }
}

#[test]
fn entity_only_needs_numeric_entities_and_no_tags() {
    assert!(entity_only("plain"));
    assert!(entity_only("a &#38; b &#8217;c"));
    assert!(!entity_only("a < b"));
    assert!(!entity_only("a > b"));
    assert!(!entity_only("&amp;"));
    assert!(!entity_only("&#;"));
    assert!(!entity_only("&#a;"));
    assert!(!entity_only("&#1"));
}

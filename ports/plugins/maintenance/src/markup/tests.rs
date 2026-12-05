// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json::{Json, parse};
use crate::tests::{Native, golden};

fn string(text: &str) -> String {
    match parse(text) {
        Some(Json::Str(text)) => text,
        other => panic!("{text}: {other:?}"),
    }
}

#[test]
fn what_php_prints_for_each_case_is_printed() {
    let recorded = golden("kses.tsv");
    let cases: Vec<(String, String)> = recorded
        .lines()
        .map(|line| {
            let (input, output) = line.split_once('\t').unwrap();
            (string(input), string(output))
        })
        .collect();
    assert!(cases.len() > 30);
    for (input, output) in cases {
        assert_eq!(kses(&Native, &input), output, "{input:?}");
    }
}

#[test]
fn markup_the_port_cannot_reproduce_is_flattened_to_its_text() {
    for (input, expected) in [
        ("<p title='single'>x</p>", "x"),
        ("<p title=bare>x</p>", "x"),
        ("<p hidden>x</p>", "x"),
        ("<p data-x=\"1\">x</p>", "x"),
        ("<li title=\"t\">x</li>", "x"),
        ("<a href=\"data:text/html,x\">l</a>", "l"),
        ("<a href=\"https://x.test/\u{7}\">l</a>", "l"),
        ("<p class=\"a\"id=\"b\">x</p>", "x"),
        ("<p class=\"a\" class=\"b\">x</p>", "x"),
        ("<P>x</P>", "x"),
        ("</p >", ""),
        ("</nope>", ""),
        ("<nope\u{b}>x</nope>", "x"),
        ("</nope x>", ""),
        ("</Nope>", ""),
        ("</>", ""),
        ("<p title=\"&nbsp;\">x</p>", "x"),
        ("<p title=\"a<b\">x</p>", "x"),
        ("<p title=\"a\" =\"x\">x</p>", "x"),
        ("<p", ""),
        ("<>", ""),
    ] {
        let kept = kses(&Native, input);
        assert_eq!(kept, expected, "{input:?}");
    }
}

#[test]
fn attributes_follow_the_tags_lists() {
    // Allowed on every supported tag.
    assert_eq!(
        kses(&Native, "<span class=\"c\" id=\"i\">x</span>"),
        "<span class=\"c\" id=\"i\">x</span>"
    );
    // `on*` handlers are dropped, as KSES drops them.
    assert_eq!(
        kses(&Native, "<span onclick=\"x()\">x</span>"),
        "<span>x</span>"
    );
    // `img` keeps its own.
    assert_eq!(
        kses(
            &Native,
            "<img src=\"/a.png\" alt=\"a\" width=\"3\" height=\"4\" title=\"t\" />"
        ),
        "<img src=\"/a.png\" alt=\"a\" width=\"3\" height=\"4\" title=\"t\" />"
    );
    // A value KSES has made safe is escaped again.
    assert_eq!(
        kses(
            &Native,
            "<p title=\"&#xZZ; &#x110000; &unterminated\">x</p>"
        ),
        "<p title=\"&amp;#xZZ; &amp;#x110000; &amp;unterminated\">x</p>"
    );
    assert_eq!(kses(&Native, "x &amp; <b>y"), "x &amp; <b>y");
    // A decoded value is escaped again.
    assert_eq!(
        kses(&Native, "<p title=\"&#65;&#x42; &lt;&gt;&quot;\">x</p>"),
        "<p title=\"AB &lt;&gt;&quot;\">x</p>"
    );
}

#[test]
fn css_keeps_the_declarations_kses_keeps() {
    assert_eq!(
        safe_css("color:red;;position:fixed;"),
        "color:red;position:fixed"
    );
    assert_eq!(
        safe_css("  color : red ; margin:0\t\n"),
        "color : red;margin:0"
    );
    assert_eq!(safe_css("color:rgba(0,0,0,1)"), "");
    assert_eq!(safe_css("width:calc(1px+2px)"), "");
    assert_eq!(safe_css("content:\"x\""), "");
    assert_eq!(safe_css("color:red\\"), "");
    assert_eq!(safe_css("color:a&b"), "");
    assert_eq!(safe_css("color:a=b"), "");
    assert_eq!(safe_css("color:a}"), "");
    assert_eq!(safe_css("color:red/* c */"), "");
    assert_eq!(safe_css("COLOR:red"), "");
    assert_eq!(safe_css("--x:1"), "");
    assert_eq!(safe_css("bogus"), "bogus");
    assert_eq!(safe_css("background:url(x.png)"), "");
    assert_eq!(safe_css("background-image:linear-gradient(red,blue)"), "");
    assert_eq!(safe_css("background:#fff"), "background:#fff");
    assert_eq!(safe_css("a\0b:c"), "");
    assert_eq!(safe_css(""), "");
}

#[test]
fn text_has_its_entities_normalized_and_its_nulls_dropped() {
    assert_eq!(kses(&Native, "a\0 & >"), "a &amp; &gt;");
}

#[test]
fn links_are_relative_or_of_four_schemes() {
    for good in [
        "/a",
        "#a",
        "?a=b",
        "a/b:c",
        "http://x",
        "HTTPS://x",
        "mailto:a@b",
        "tel:1",
        " /a",
    ] {
        assert!(safe_link(good), "{good}");
    }
    for bad in ["javascript:x", "data:x", "ftp://x", "a:b", "/a\u{1}"] {
        assert!(!safe_link(bad), "{bad}");
    }
}

#[test]
fn tags_the_list_lacks_are_dropped_and_their_text_kept() {
    for (input, expected) in [
        ("<script>alert(1)</script>x", "alert(1)x"),
        ("<nope>x</nope><br/>", "x<br />"),
        ("<nope/>x", "x"),
        (
            "<p onclick=\"x()\">a <a href=\"javascript:alert(1)\">b</a></p>",
            "<p>a <a href=\"alert(1)\">b</a></p>",
        ),
        (
            "<a href=\" JavaScript:javascript:x\">b</a><img src=\"javascript:y\">",
            "<a href=\"x\">b</a><img src=\"y\">",
        ),
    ] {
        assert_eq!(kses(&Native, input), expected, "{input:?}");
    }
}

#[test]
fn an_attribute_without_its_closing_quote_is_flattened() {
    assert_eq!(kses(&Native, "<p title=\"a>x</p>"), "x");
}

#[test]
fn tags_that_are_not_plain_are_flattened_with_their_surroundings() {
    for (input, expected) in [
        ("<p>a</p></Nope>b", "ab"),
        ("<p>a</p></>b", "ab"),
        ("<p>a</p>< b>c", "ac"),
        ("<p>a</p><nope \"a\">b", "ab"),
        ("<p>a</p><nope!>b", "ab"),
        ("<p>a</p><nope/>b", "<p>a</p>b"),
        ("<p>a</p><nope x>b</nope>", "<p>a</p>b"),
    ] {
        assert_eq!(kses(&Native, input), expected, "{input:?}");
    }
}

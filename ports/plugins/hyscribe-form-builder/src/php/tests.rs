// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP and WordPress functions, as PHP 8 and WordPress 7.1 answer them.

use super::*;

fn pairs(items: &[(&str, &str)]) -> Pairs {
    items
        .iter()
        .map(|(a, b)| ((*a).into(), (*b).into()))
        .collect()
}

#[test]
fn strings_are_trimmed_and_tested_as_php_does() {
    assert!(empty("") && empty("0") && !empty("00") && !empty(" "));
    assert_eq!(trim(" \t\n\r\0\u{b}x y \u{b}"), "x y");
}

#[test]
fn classes_and_keys_are_sanitized() {
    assert_eq!(sanitize_html_class("a b%20c%zz_D-9!"), "abczz_D-9");
    assert_eq!(sanitize_html_class("%20x"), "x");
    assert_eq!(sanitize_html_class("%4x"), "4x");
    assert_eq!(sanitize_html_class("41%41"), "41");
    assert_eq!(sanitize_html_class("%%41y"), "y");
    assert_eq!(sanitize_html_class("é%4"), "4");
    assert_eq!(sanitize_key("Ab_c-1 !é"), "ab_c-1");
    let classes: Vec<String> = ["a", "b", "a", "0", "", "c d"].map(String::from).to_vec();
    assert_eq!(sanitize_classes(&classes), "a b cd");
}

#[test]
fn attributes_are_printed_in_order() {
    let classes = ["x".to_string()];
    let datas = pairs(&[("form id", "1\"")]);
    let atts = pairs(&[("a", "0"), ("b", ""), ("c", "<")]);
    assert_eq!(
        html_attributes(" my id! ", &classes, &datas, &atts),
        "id=\"myid\" class=\"x\" data-formid=\"1&quot;\" a=\"0\" c=\"&lt;\""
    );
    assert_eq!(html_attributes("", &[], &Pairs::new(), &Pairs::new()), "");
}

#[test]
fn text_is_escaped_and_decoded() {
    assert_eq!(
        esc_textarea("<a href=\"x\">'&</a>"),
        "&lt;a href=&quot;x&quot;&gt;&#039;&amp;&lt;/a&gt;"
    );
    assert_eq!(encode_shortcode_delimiters("[a]"), "&#091;a&#093;");
    assert_eq!(
        entity_decode("a &amp; b &lt;&gt;&quot;&#039;&#39;").as_deref(),
        Some("a & b <>\"''")
    );
    assert_eq!(entity_decode("plain").as_deref(), Some("plain"));
    assert_eq!(entity_decode("&eacute;"), None);
    assert_eq!(entity_decode("a & b"), None);
}

#[test]
fn numbers_are_php_s() {
    for (text, numeric, float) in [
        ("1e3", true, 1000.0),
        ("  12", true, 12.0),
        ("12  ", true, 12.0),
        (".5", true, 0.5),
        ("5.", true, 5.0),
        ("-.5e-2", true, -0.005),
        ("abc", false, 0.0),
        ("1e", false, 1.0),
        ("0x1A", false, 0.0),
        ("", false, 0.0),
        ("+1.5e+3", true, 1500.0),
        ("inf", false, 0.0),
        ("nan", false, 0.0),
        ("1e5x", false, 100_000.0),
        ("5 ", true, 5.0),
        (" ", false, 0.0),
    ] {
        assert_eq!(is_numeric(text), numeric, "{text:?}");
        assert_eq!(to_float(text), float, "{text:?}");
    }
    assert_eq!(float_string(2.5), "2.5");
    assert_eq!(float_string(5.0), "5");
    assert_eq!(float_string(-0.0), "-0");
    assert_eq!(["12abc", "-7", "  3 ", "x"].map(absint), [12, 7, 3, 0]);
    assert_eq!(stripslashes("a\\\\b\\"), "a\\b");
}

#[test]
fn urls_are_escaped() {
    assert_eq!(
        esc_url("/a b?x=1&y=2&amp;z='<>"),
        "/a%20b?x=1&#038;y=2&#038;z=&#039;"
    );
    assert_eq!(
        esc_url("http://h.test/a?b&#038;c&d;e"),
        "http://h.test/a?b&#038;c&d;e"
    );
    assert_eq!(esc_url("javascript:alert(1)"), "");
    assert_eq!(esc_url("/a?b=c:d"), "/a?b=c:d");
    assert_eq!(esc_url("é&"), "é&#038;");
    assert_eq!(esc_url("a&;b"), "a&#038;;b");
}

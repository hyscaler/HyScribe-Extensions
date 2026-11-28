// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn whitespace_is_contact_form_7_s() {
    let all = "\t\n\u{b}\u{c}\r \u{85}\u{a0}\u{1680}\u{2000}\u{200a}\u{2028}\u{2029}\u{202f}\u{205f}\u{3000}";
    assert!(all.chars().all(is_ws));
    assert!(
        !['\u{feff}', '\u{200b}', 'a', '\u{1f}', '\u{2027}']
            .into_iter()
            .any(is_ws)
    );
    assert_eq!(strip_ws("\u{feff} a \u{3000}"), "a");
    assert_eq!(strip_ws_start(" a "), "a ");
    assert_eq!(strip_ws_end(" a\u{feff}"), " a");
    assert_eq!(trim("\0\u{b} a\u{a0}"), "a\u{a0}");
    assert!(truthy("00") && !truthy("0") && !truthy(""));
    assert!(b" \t\n\x0b\x0c\r".iter().all(|b| is_space(*b)) && !is_space(b'a'));
}

#[test]
fn classes_keep_their_safe_characters() {
    assert_eq!(sanitize_html_class("a b%2fc%zz_-é%4"), "abczz_-4");
    assert_eq!(sanitize_html_class("x%41y"), "xy");
    assert_eq!(sanitize_html_class("xyz%4g7"), "xyz4g7");
}

#[test]
fn attributes_format_as_php_formats_them() {
    let atts = [
        ("size", Att::text(" 40 ")),
        ("checked", Att::text("")),
        ("value", Att::text("")),
        ("readonly", Att::flag(true)),
        ("id", Att::of(None)),
        ("title", Att::text("a\"&amp;")),
        ("size", Att::text("50")),
    ];
    assert_eq!(
        format_atts(&atts),
        "size=\"50\" value=\"\" readonly=\"readonly\" title=\"a&quot;&amp;\""
    );
    let gone = [
        ("a", Att::text("1")),
        ("a", Att::flag(false)),
        ("b", Att::Off),
    ];
    assert_eq!(format_atts(&gone), "");
    assert_eq!(Att::of(Some("x".into())), Att::text("x"));
}

// SPDX-License-Identifier: AGPL-3.0-or-later

//! The string helpers against what PHP does with the same text.

use super::*;

#[test]
fn trim_and_collapse_follow_php() {
    assert_eq!(trim("\u{b}\0 a b \r\n"), "a b");
    assert_eq!(collapse("  a \t\n b\u{c}c  "), "a b c");
    assert_eq!(collapse(""), "");
    assert_eq!(collapse("a\u{a0}b"), "a\u{a0}b");
}

#[test]
fn decoding_follows_html_entity_decode() {
    assert_eq!(
        decode("Tom&#039;s Fish &amp; Chips").unwrap(),
        "Tom's Fish & Chips"
    );
    assert_eq!(
        decode("a&nbsp;b &lt;i&gt; &quot;q&quot;").unwrap(),
        "a b <i> \"q\""
    );
    assert_eq!(decode("&#x41;&#X42;&#67;").unwrap(), "ABC");
    assert_eq!(decode("&#xE000;&#x10FFFF;").unwrap(), "\u{e000}\u{10ffff}");
    let kept = "&#0; &#128; &#xD800; &#99999999999;";
    assert_eq!(decode(kept).unwrap(), kept);
    assert_eq!(
        decode("fish & chips; a &; &#; &#x;").unwrap(),
        "fish & chips; a &; &#; &#x;"
    );
    assert_eq!(
        decode("&euro;"),
        Err(String::from("the entity &euro; is not ported"))
    );
    assert_eq!(decode_all("&amp;amp;lt;").unwrap(), "<");
    assert!(decode_all("&amp;euro;").is_err());
    assert_eq!(decode_all("&amp;x").unwrap(), "&x");
}

#[test]
fn decoding_stops_after_ten_rounds() {
    let mut text = String::from("<");
    for _ in 0..12 {
        text = text.replace('&', "&amp;").replace('<', "&lt;");
    }
    assert_ne!(decode_all(&text).unwrap(), "<");
}

#[test]
fn special_characters_are_encoded_once() {
    assert_eq!(
        specialchars("a & b <c> \"d\" 'e'").unwrap(),
        "a &amp; b &lt;c&gt; &quot;d&quot; 'e'"
    );
    assert_eq!(specialchars("a &").unwrap(), "a &amp;");
    assert!(specialchars("a &amp; b").is_err());
}

#[test]
fn words_are_cut_as_wp_trim_words_does() {
    assert_eq!(trim_words("a  b\nc\td", 3), "a b c");
    assert_eq!(trim_words("a b c d", 3), "a b c");
    assert_eq!(trim_words("a b", 55), "a b");
    assert_eq!(trim_words("", 3), "");
}

#[test]
fn tags_are_replaced_whole() {
    let values = [("site_title", "S"), ("separator_sa", "-"), ("tagline", "")];
    assert_eq!(fill("#site_title #separator_sa #tagline", &values), "S - ");
    assert_eq!(
        fill("#SITE_TITLE#tagline_x #other # end", &values),
        "S#tagline_x #other # end"
    );
    assert_eq!(fill("no tags", &values), "no tags");
    assert_eq!(fill("#", &values), "#");
}

#[test]
fn titles_and_names_are_plain_when_no_filter_changes_them() {
    assert!(title("Hello world!"));
    for bad in [
        "",
        " a",
        "a ",
        "a  b",
        "Tom's",
        "a - b",
        "3x4",
        "My WordPress",
        "a<b",
        "ab\u{a0}",
    ] {
        assert!(!title(bad), "{bad:?}");
    }
    assert!(name("john.doe-2_x"));
    for bad in ["", "a  b", "O'Brien", "a<b", " a"] {
        assert!(!name(bad), "{bad:?}");
    }
}

#[test]
fn dates_become_iso_8601() {
    assert_eq!(
        iso8601("2026-12-03 17:29:35").as_deref(),
        Some("2026-12-03T17:29:35+00:00")
    );
    assert_eq!(iso8601("0000-00-00 00:00:00"), None);
    assert_eq!(iso8601("2026-12-03"), None);
    assert_eq!(iso8601("2026-12-03 17:29"), None);
}

#[test]
fn only_plain_urls_pass() {
    assert_eq!(
        url("http://127.0.0.1:18082/?p=1#a").unwrap(),
        "http://127.0.0.1:18082/?p=1#a"
    );
    assert!(url("https://x.test/a").is_ok());
    for bad in [
        "",
        "ftp://x",
        "http://",
        "http://x/a&b",
        "http://x/a b",
        "http://x/'",
    ] {
        assert!(url(bad).is_err(), "{bad:?}");
    }
}

#[test]
fn text_that_only_looks_like_an_entity_is_not_one() {
    for text in ["&#;", "&#x;", "&#ab;", "&;", "a & b; c"] {
        let escaped = specialchars(text).unwrap();
        assert_eq!(escaped, text.replace('&', "&amp;"), "{text}");
    }
    for text in ["&#12;", "&#x1f;", "&amp;", "&euro;"] {
        assert!(specialchars(text).is_err(), "{text}");
    }
}

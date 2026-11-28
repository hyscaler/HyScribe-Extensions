// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

/// Every text of up to three of these pieces, which reach each rule.
fn texts() -> Vec<String> {
    let pieces = [
        "a", "&", ";", "#", "x", "X", "0", "9", "f", "amp", "apos", "nbsp", "bogus", "<", ">",
        "\"", "'", "&#", "&#x", "1114111", "110000", "d800", "fffe", "00000065", "1234567",
        "12345678", "\u{e9}", "&lt;", "&#39;", "&#x27;", "&#0;",
    ];
    let mut texts = vec![String::new()];
    for _ in 0..3 {
        let longer: Vec<String> = texts
            .iter()
            .flat_map(|text| pieces.iter().map(move |piece| format!("{text}{piece}")))
            .collect();
        texts.extend(longer);
    }
    texts
}

#[test]
fn escapes_as_the_sdk_does() {
    let texts = texts();
    assert!(texts.len() > 30_000);
    for text in texts {
        let sdk = hyscribe_sdk::page::esc_html(text.as_bytes());
        assert_eq!(esc_attr(&text).as_bytes(), &sdk[..], "{text:?}");
        assert_eq!(esc_html(&text), esc_attr(&text));
    }
}

#[test]
fn textareas_encode_every_ampersand() {
    assert_eq!(
        esc_textarea("a&amp;<b>\"'é"),
        "a&amp;amp;&lt;b&gt;&quot;&#039;é"
    );
}

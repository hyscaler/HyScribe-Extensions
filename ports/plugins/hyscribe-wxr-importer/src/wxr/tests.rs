// SPDX-License-Identifier: AGPL-3.0-or-later

//! The reader's bounds; what it reads is checked against PHP in
//! src/tests/golden.rs.

use alloc::format;

use super::*;

const HEAD: &str = r#"<rss xmlns:wp="http://wordpress.org/export/1.2/"><channel><wp:wxr_version>1.2</wp:wxr_version>"#;

#[test]
fn files_past_the_bounds_are_refused() {
    assert_eq!(
        parse(&alloc::vec![b' '; MAX_BYTES + 1]),
        Err(Error::TooLarge)
    );
    assert_eq!(parse(&alloc::vec![b' '; MAX_BYTES]), Err(Error::Xml));
    let text = format!(
        "{HEAD}<item><title>{}</title></item></channel></rss>",
        "x".repeat(MAX_TEXT + 1)
    );
    assert_eq!(parse(text.as_bytes()), Err(Error::Xml));
    let text = format!(
        "{HEAD}<item><title>{}</title></item></channel></rss>",
        "x".repeat(MAX_TEXT)
    );
    assert!(parse(text.as_bytes()).is_ok());
    let many = format!(
        "{HEAD}{}</channel></rss>",
        "<a/>".repeat(MAX_NODES as usize)
    );
    assert_eq!(parse(many.as_bytes()), Err(Error::TooLarge));
}

#[test]
fn only_utf8_is_read() {
    for decl in [
        r#"<?xml version="1.0"?>"#,
        r#"<?xml version="1.0" encoding="UTF-8"?>"#,
        r#"<?xml version='1.0' encoding = 'utf8' ?>"#,
        "",
    ] {
        assert!(
            parse(format!("{decl}{HEAD}</channel></rss>").as_bytes()).is_ok(),
            "{decl}"
        );
    }
    for decl in [
        r#"<?xml version="1.0" encoding="UTF-16"?>"#,
        r#"<?xml version="1.0" encoding=UTF-8?>"#,
        r#"<?xml version="1.0" encoding?>"#,
    ] {
        assert_eq!(
            parse(format!("{decl}{HEAD}</channel></rss>").as_bytes()),
            Err(Error::Xml),
            "{decl}"
        );
    }
    assert_eq!(parse(b"\xff<rss/>"), Err(Error::Xml));
}

#[test]
fn versions_are_two_numbers() {
    assert!(is_version("1.2") && is_version("10.01"));
    assert!(!is_version("1.") && !is_version(".2") && !is_version("1.2.3") && !is_version("a.1"));
}

#[test]
fn a_root_without_rss_is_not_wxr() {
    let text =
        r#"<feed xmlns:wp="w"><channel><wp:wxr_version>1.2</wp:wxr_version></channel></feed>"#;
    assert_eq!(parse(text.as_bytes()), Err(Error::NotWxr));
}

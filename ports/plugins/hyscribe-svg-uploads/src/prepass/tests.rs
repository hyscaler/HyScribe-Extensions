// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn php_tags_go_with_those_they_reveal() {
    assert_eq!(strip_php_tags(b"<svg/>"), b"<svg/>");
    assert_eq!(strip_php_tags(b"a<?php echo 1; ?>b"), b"ab");
    assert_eq!(strip_php_tags(b"a<?PHP x?>b<?= y ?>c"), b"abc");
    assert_eq!(strip_php_tags(b"<?p<?php x?>hp echo 1;?>z"), b"z");
    assert_eq!(strip_php_tags(b"<?php\nx ?>"), b"<?php\nx ?>");
    assert_eq!(strip_php_tags(b"<?php?>"), b"<?php?>");
    assert_eq!(strip_php_tags(b"<?=?> <?php x"), b"<?=?> <?php x");
}

#[test]
fn doctypes_go_with_their_subsets() {
    assert_eq!(remove_doctype(b"<svg/>").as_deref(), Some(&b"<svg/>"[..]));
    assert_eq!(
        remove_doctype(b"<!DOCTYPE svg [<!ENTITY a \"]>\"> <!-- ] > -->]><svg/>").as_deref(),
        Some(&b"<svg/>"[..])
    );
    assert_eq!(
        remove_doctype(b"<!doctype svg PUBLIC 'x' \"y\">z").as_deref(),
        Some(&b"z"[..])
    );
    assert_eq!(
        remove_doctype(b"a<!DOCTYPE x ]]>b").as_deref(),
        Some(&b"ab"[..])
    );
    assert_eq!(
        remove_doctype(b"<!DOCTYPE x \"open").as_deref(),
        Some(&b""[..])
    );
    assert_eq!(
        remove_doctype(b"<!DOCTYPE x <!-- open").as_deref(),
        Some(&b""[..])
    );
    assert_eq!(remove_doctype(b"<!DOCTYPE x"), Some(Vec::new()));
    assert_eq!(remove_doctype(b"<!DOC<!DOCTYPE x>TYPE y>"), None);
}

#[test]
fn encodings_are_read_from_bytes_or_code_units() {
    assert_eq!(check(b"<svg/>"), Ok(()));
    assert_eq!(check(b"\x4C\x6F\xA7\x94"), Err(Refusal::Rejected));
    for name in [
        "utf-8",
        "UTF8",
        "us-ascii",
        "ISO-8859-1",
        "iso_8859_15",
        "iso646-us",
        "latin1",
        "l9",
        "windows-1252",
        "cp932",
        "koi8-r",
        "shift_jis",
        "sjis",
        "windows-31j",
        "euc-jp",
        "gb2312",
        "gbk",
        "gb18030",
        "big5",
        "big5-hkscs",
        "tis-620",
        "utf-8\n",
    ] {
        assert!(ascii_compatible(name.as_bytes()), "{name}");
    }
    for name in [
        "utf-16",
        "ebcdic",
        "iso-8859",
        "iso-2022-jp",
        "latin",
        "l10",
        "windows-1",
        "koi8",
        "shift-sjis",
        "euc-xx",
        "tis620x",
        "utf-9",
    ] {
        assert!(!ascii_compatible(name.as_bytes()), "{name}");
    }
    assert_eq!(
        check(b"<?xml version=\"1.0\" encoding=\"UTF-16\"?><svg/>"),
        Err(Refusal::Rejected)
    );
    assert_eq!(
        check(b"\xEF\xBB\xBF<?xml version='1.0' encoding='latin1'?><svg/>"),
        Ok(())
    );
    assert_eq!(
        declared_encoding(b"<?xml myencoding='a' encoding = \"b\"?>"),
        Some(b"b".to_vec())
    );
    assert_eq!(declared_encoding(b"<?xml encoding='a\"?>"), None);
    assert_eq!(declared_encoding(b"<?xml encoding x"), None);
    assert_eq!(declared_encoding(b"<?xml encoding=x"), None);
    let utf16: Vec<u8> = "<?xml version=\"1.0\" encoding=\"UTF-16\"?><svg/>"
        .encode_utf16()
        .flat_map(u16::to_le_bytes)
        .collect();
    assert_eq!(
        check(&[b"\xFF\xFE".as_slice(), &utf16].concat()),
        Err(Refusal::Unsupported("UTF-16 or UTF-32 document"))
    );
    let big: Vec<u8> = "<?xml version='1.0' encoding='utf-32be'?><svg/>"
        .chars()
        .flat_map(|c| (c as u32).to_be_bytes())
        .collect();
    assert_eq!(
        check(&big),
        Err(Refusal::Unsupported("UTF-16 or UTF-32 document"))
    );
    let wrong: Vec<u8> = "<?xml version='1.0' encoding='utf-8'?><svg>\u{e9}</svg>"
        .encode_utf16()
        .flat_map(u16::to_be_bytes)
        .collect();
    assert_eq!(check(&wrong), Err(Refusal::Rejected));
    for name in ["ucs2", "UCS-4", "iso-10646-ucs-2", "utf16le"] {
        assert!(unicode_encoding(name.as_bytes()), "{name}");
    }
    assert!(
        !unicode_encoding(b"utf-8")
            && !unicode_encoding(b"ucs-3")
            && !unicode_encoding(b"utf-16xx")
    );
    let subset: Vec<u8> = "<!DOCTYPE svg [<!ENTITY a 'b'>]><svg/>"
        .encode_utf16()
        .flat_map(u16::to_le_bytes)
        .collect();
    assert_eq!(
        check(&[b"\xFF\xFE".as_slice(), &subset].concat()),
        Err(Refusal::Rejected)
    );
}

#[test]
fn doctype_subsets_are_found_in_decoded_markup() {
    assert!(has_internal_dtd_subset(
        b"<!DOCTYPE svg \"[\" [<!ENTITY a 'b'>]>"
    ));
    assert!(!has_internal_dtd_subset(
        b"<!DOCTYPE svg 'x'><!doctype y><svg/>"
    ));
    assert!(!has_internal_dtd_subset(b"<!DOCTYPE svg \"open"));
    assert!(has_internal_dtd_subset(b"<!DOCTYPE svg"));
}

#[test]
fn attributes_are_counted_per_tag() {
    let tag = |count: usize| {
        format!(
            "<!-- <g a='1'> --><?pi a=1?><![CDATA[=]]><!x><g{}/></g>",
            " a='=' b=1".repeat(count)
        )
    };
    assert!(!has_element_with_too_many_attributes(tag(2048).as_bytes()));
    assert!(has_element_with_too_many_attributes(tag(2049).as_bytes()));
    assert!(!has_element_with_too_many_attributes(b"<!-- open"));
    assert!(!has_element_with_too_many_attributes(b"<g a='open"));
    assert!(has_element_with_too_many_attributes(b"<svg/><"));
    assert!(has_element_with_too_many_attributes(b"<svg a=1"));
    assert!(is_blank(b" \t\r\n\0\x0B") && !is_blank(b" x"));
}

#[test]
fn comments_inside_a_doctype_end_where_they_close() {
    assert_eq!(
        remove_doctype(b"<!DOCTYPE x <!-->y>-->>z").as_deref(),
        Some(&b"z"[..])
    );
    assert_eq!(
        remove_doctype(b"<!DOCTYPE x <!---->y>z").as_deref(),
        Some(&b"z"[..])
    );
}

#[test]
fn code_units_past_ascii_read_as_x() {
    assert_eq!(
        read_markup(b"\xFE\xFF\x01\x3C\x00\x80\x00\x7F"),
        Some((b"xx\x7F".to_vec(), true))
    );
    assert_eq!(
        read_markup(b"\xFF\xFE\x3C\x01\x3C\x00"),
        Some((b"x<".to_vec(), true))
    );
}

#[test]
fn encoding_names_are_matched_whole() {
    assert!(!ascii_compatible(b"windows-abcd") && !ascii_compatible(b"cp12555"));
}

#[test]
fn doctype_ends_and_quotes_are_followed() {
    assert!(!has_internal_dtd_subset(b"<!DOCTYPE a> x > ["));
    assert!(has_internal_dtd_subset(b"<!DOCTYPE a \"x\" ["));
}

#[test]
fn skipped_sections_end_where_their_end_marker_does() {
    assert!(!has_element_with_too_many_attributes(b"<!-- > <a --"));
    assert!(!has_element_with_too_many_attributes(b"<![CDATA[ > <a ]]"));
    let many = "=".repeat(4097);
    assert!(!has_element_with_too_many_attributes(
        format!("<![CDATA[<a {many}]]>").as_bytes()
    ));
    assert!(has_element_with_too_many_attributes(
        format!("<?p?><a {many}>").as_bytes()
    ));
    assert_eq!(find_end(b"ab-->", b"-->", 0), Some(5));
    assert_eq!(find_ci(b"xxAB", b"ab", 1), Some(2));
}

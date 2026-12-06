// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP behaviours against PHP's own answers, and their edges.

use super::*;

const INTVAL: &str = include_str!("../../tests/golden/intval.tsv");
const ENTITIES: &str = include_str!("../../tests/golden/entities.tsv");

#[test]
fn intval_is_php_s() {
    let mut checked = 0;
    for line in INTVAL.lines() {
        let mut parts = line.split('\t');
        let (input, _, php) = (
            parts.next().unwrap(),
            parts.next().unwrap(),
            parts.next().unwrap(),
        );
        let text = input.replace("\\t", "\t");
        assert_eq!(intval(&text).to_string(), php, "{input:?}");
        checked += 1;
    }
    assert_eq!(checked, 29);
}

#[test]
fn intval_of_a_parameter() {
    assert_eq!(Param::Unset.intval(), 0);
    assert_eq!(Param::Text("12".into()).intval(), 12);
    assert_eq!(Param::List { has_items: true }.intval(), 1);
    assert_eq!(Param::List { has_items: false }.intval(), 0);
    assert!(Param::Text(String::new()).is_set());
    assert!(!Param::Unset.is_set());
    assert_eq!(intval("9007199254740993"), 9_007_199_254_740_993);
    assert_eq!(intval("1e"), 1);
    assert_eq!(intval("1e+"), 1);
    assert_eq!(intval("-"), 0);
    assert_eq!(intval("."), 0);
    assert_eq!(intval("-.5e1"), -5);
    assert_eq!(intval("2e+2x"), 200);
}

#[test]
fn htmlentities_is_php_s() {
    let mut named = std::collections::BTreeMap::new();
    for line in ENTITIES.lines() {
        let (cp, entity) = line.split_once('\t').unwrap();
        named.insert(char::from_u32(cp.parse().unwrap()).unwrap(), entity);
    }
    for cp in 1..0x3000u32 {
        let Some(c) = char::from_u32(cp) else {
            continue;
        };
        let ours = htmlentities(&c.to_string());
        assert_eq!(
            ours,
            named
                .get(&c)
                .map_or_else(|| c.to_string(), |e| (*e).to_string()),
            "U+{cp:04X}"
        );
    }
    assert_eq!(
        htmlentities("a & b <c> \"d\" 'e' é €"),
        "a &amp; b &lt;c&gt; &quot;d&quot; &#039;e&#039; &eacute; &euro;"
    );
    assert_eq!(htmlentities("\u{1f600}\u{3042}"), "\u{1f600}\u{3042}");
    assert_eq!(named.len(), 253);
}

#[test]
fn sanitize_text_field_collapses_and_strips() {
    assert_eq!(
        sanitize_text_field("  a \t\r\n b  ").as_deref(),
        Some("a b")
    );
    assert_eq!(sanitize_text_field("a%41b").as_deref(), Some("ab"));
    assert_eq!(sanitize_text_field("a %41 b").as_deref(), Some("a b"));
    assert_eq!(sanitize_text_field("%e9x%").as_deref(), Some("x%"));
    assert_eq!(sanitize_text_field("a%4%41b").as_deref(), Some("a"));
    assert_eq!(sanitize_text_field("100%").as_deref(), Some("100%"));
    assert_eq!(sanitize_text_field("%zz%4").as_deref(), Some("%zz%4"));
    assert_eq!(sanitize_text_field("\0 a \u{b}").as_deref(), Some("a"));
    assert_eq!(sanitize_text_field("a<b"), None);
}

#[test]
fn slashes_are_addslashes() {
    assert_eq!(
        wp_slash("it's \"a\" \\ \0 é"),
        "it\\'s \\\"a\\\" \\\\ \\0 é"
    );
}

#[test]
fn empty_is_php_s() {
    assert!(empty(""));
    assert!(empty("0"));
    assert!(!empty("0.0"));
    assert!(!empty("a"));
}

#[test]
fn serialized_objects_are_found_as_the_regex_finds_them() {
    for yes in [
        "O:8:\"stdClass\":0:{}",
        "xx C:12:\"ab\" yy",
        "C:1:",
        "aC:0:",
    ] {
        assert!(serialized_object(yes), "{yes}");
    }
    for no in [
        "",
        "xO:3:\"abc\"",
        "O:x:",
        "O::",
        "O:3",
        "C:",
        "C:12",
        "C:x:",
        "ABC:1",
        "O:8",
        "a:1:{}",
        "c:1:",
    ] {
        assert!(!serialized_object(no), "{no}");
    }
}

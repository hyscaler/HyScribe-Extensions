// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP's conversions against reference/php-golden.php.

use super::*;

/// PHP's answers, a line for each case of reference/php.list.
const GOLDEN: &str = include_str!("../../tests/golden/php.tsv");

/// The text a php.list field stands for.
pub(crate) fn unescape(text: &str) -> String {
    let mut out = String::new();
    let mut chars = text.chars();
    while let Some(c) = chars.next() {
        if c != '\\' {
            out.push(c);
            continue;
        }
        match chars.next().unwrap() {
            't' => out.push('\t'),
            'n' => out.push('\n'),
            'r' => out.push('\r'),
            '0' => out.push('\0'),
            'v' => out.push('\u{b}'),
            'N' => out.push_str("\\N"),
            other => out.push(other),
        }
    }
    out
}

/// The golden's cases of a kind: the input and PHP's fields.
pub(crate) fn cases(kind: &str) -> Vec<(String, Vec<String>)> {
    let cases: Vec<_> = GOLDEN
        .lines()
        .filter_map(|line| line.strip_prefix(kind)?.strip_prefix('\t'))
        .map(|rest| {
            let mut fields = rest.split('\t');
            let input = unescape(fields.next().unwrap());
            (input, fields.map(unescape).collect())
        })
        .collect();
    assert!(!cases.is_empty(), "{kind}");
    cases
}

#[test]
fn int_casts_strings_as_php_does() {
    for (input, php) in cases("int") {
        assert_eq!(int(&input).to_string(), php[0], "{input:?}");
    }
}

#[test]
fn int_casts_floats_as_php_does() {
    for (input, php) in cases("float") {
        let float: f64 = input.parse().unwrap();
        assert_eq!(float_int(float).to_string(), php[0], "{input:?}");
    }
    assert_eq!(float_int(f64::NAN), 0);
    assert_eq!(float_int(f64::NEG_INFINITY), 0);
}

#[test]
fn array_keys_become_integers_as_php_does() {
    for (input, php) in cases("key") {
        let kind = if int_key(&input).is_some() {
            "int"
        } else {
            "string"
        };
        assert_eq!(kind, php[0], "{input:?}");
    }
    assert_eq!(int_key("-5"), Some(-5));
}

#[test]
fn url_stubs_split_as_pathinfo_does() {
    for (input, php) in cases("stub") {
        let base = basename(&input, "");
        let extension = base
            .rfind('.')
            .and_then(|dot| base.get(dot + 1..))
            .unwrap_or_default();
        let stub = format!(
            "{}/{}",
            dirname(&input),
            basename(base, &format!(".{extension}"))
        );
        assert_eq!(stub, php[0], "{input:?}");
    }
    assert_eq!(dirname(""), "");
}

#[test]
fn strings_slash_and_trim_as_php_does() {
    for (input, php) in cases("addslashes") {
        assert_eq!(addslashes(&input), php[0]);
    }
    for (input, php) in cases("trim") {
        assert_eq!(trim(&input), php[0]);
    }
    assert!(truthy("a") && truthy("00") && !truthy("0") && !truthy(""));
}

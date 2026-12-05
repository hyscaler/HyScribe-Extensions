// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{bytes, escape, rows};

/// PHP's `parse_str()`, `reference/parse-str-golden.php`.
const PARSE_STR: &str = include_str!("../../tests/golden/parse-str.tsv");

/// PHP's `mb_strtolower()`, `reference/mb-golden.php`.
const MB: &str = include_str!("../../tests/golden/mb.tsv");

fn ser(array: &Array) -> String {
    let entries: Vec<String> = array
        .entries
        .iter()
        .map(|(key, value)| {
            let key = match key {
                Key::Int(number) => format!("i{number}"),
                Key::Str(bytes) => format!("s{}", escape(bytes)),
            };
            let value = match value {
                Val::Arr(inner) => ser(inner),
                Val::Str(bytes) => format!("s{}", escape(bytes)),
                Val::Null => "null".into(),
            };
            format!("{key}:{value}")
        })
        .collect();
    format!("{{{}}}", entries.join(","))
}

#[test]
fn parses_queries_as_php() {
    let mut count = 0;
    for row in rows(PARSE_STR) {
        assert_eq!(ser(&parse_str(&bytes(row[0]))), row[1], "{row:?}");
        count += 1;
    }
    assert!(count > 3000);
}

#[test]
fn lowers_as_mbstring() {
    let mut count = 0;
    for row in rows(MB) {
        assert_eq!(escape(&mb_strtolower(&bytes(row[0]))), row[1], "{row:?}");
        count += 1;
    }
    assert!(count > 1400);
    assert_eq!(mb_strtolower(b"/A-B"), b"/a-b");
}

#[test]
fn encodes_and_decodes_as_php() {
    assert_eq!(rawurlencode(b"a b~-_.\xff/"), b"a%20b~-_.%FF%2F");
    assert_eq!(urlencode(b"a b~"), b"a+b%7E");
    assert_eq!(urldecode(b"a+b%41%4g%"), b"a bA%4g%");
    assert_eq!(rawurldecode(b"a+b%2f"), b"a+b/");
}

#[test]
fn reads_integer_columns() {
    assert_eq!(intval(b" \t301"), 301);
    assert_eq!(intval(b"-12x"), -12);
    assert_eq!(intval(b"+7"), 7);
    assert_eq!(intval(b"x"), 0);
    assert_eq!(intval(b"99999999999999999999"), i64::MAX);
    assert_eq!(intval(b"-99999999999999999999"), i64::MIN);
    assert_eq!(intval(b"9007199254740993"), 9_007_199_254_740_993);
    let floats: [(&[u8], i64); 12] = [
        (b"1e+3", 1000),
        (b"1E3x", 1000),
        (b"1e-3", 0),
        (b"1ex", 1),
        (b"1e+", 1),
        (b"-1.9", -1),
        (b"1.", 1),
        (b".5e1", 5),
        (b".", 0),
        (b"-.e5", 0),
        (b"1e999", 0),
        (b"-1e30", i64::MIN),
    ];
    for (text, value) in floats {
        assert_eq!(intval(text), value, "{text:?}");
    }
}

#[test]
fn keeps_integers_past_64_bits_as_strings() {
    assert_eq!(Key::of(b"9223372036854775807"), Key::Int(i64::MAX));
    assert_eq!(Key::of(b"-9223372036854775808"), Key::Int(i64::MIN));
    assert_eq!(
        Key::of(b"92233720368547758070"),
        Key::Str(b"92233720368547758070".to_vec())
    );
    assert_eq!(
        Key::of(b"-9223372036854775809"),
        Key::Str(b"-9223372036854775809".to_vec())
    );
}

#[test]
fn builds_queries_as_php() {
    let mut data = Array::default();
    data.set(Key::of(b"a b"), Val::Str(b"c d".to_vec()));
    let mut inner = Array::default();
    inner.set(Key::of(b"y"), Val::Str(b"1".to_vec()));
    inner.set(Key::of(b"0"), Val::Str(b"2".to_vec()));
    inner.set(Key::of(b"z"), Val::Arr(Array::default()));
    data.set(Key::of(b"x"), Val::Arr(inner));
    data.set(Key::of(b"5"), Val::Str(b"q".to_vec()));
    data.set(Key::of(b"n"), Val::Null);
    data.set(Key::of(b"e"), Val::Str(Vec::new()));
    assert_eq!(
        http_build_query(&data),
        b"a+b=c+d&x%5By%5D=1&x%5B0%5D=2&5=q&e="
    );
    assert_eq!(Key::of(b"-5"), Key::Int(-5));
    assert_eq!(Key::of(b"-0"), Key::Str(b"-0".to_vec()));
    assert_eq!(
        Key::of(b"9223372036854775808"),
        Key::Str(b"9223372036854775808".to_vec())
    );
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json;

/// The lines of the PHP golden for one rule: input and answer.
pub(crate) fn golden(rule: &str) -> Vec<(String, String)> {
    let text =
        std::fs::read_to_string(concat!(env!("CARGO_MANIFEST_DIR"), "/tests/golden/php.tsv"))
            .unwrap();
    text.lines()
        .filter_map(|line| {
            let mut parts = line.splitn(3, '\t');
            (parts.next() == Some(rule)).then(|| {
                let input = json::decode(parts.next().unwrap()).unwrap();
                (
                    input.as_str().unwrap().to_string(),
                    parts.next().unwrap().to_string(),
                )
            })
        })
        .collect()
}

/// A golden pair `A B`: the two JSON values either side of the space
/// where both decode.
fn pair(text: &str) -> (Value, Value) {
    text.match_indices(' ')
        .find_map(|(at, _)| {
            let (a, b) = text.split_at(at);
            Some((json::decode(a).ok()?, json::decode(b.get(1..)?).ok()?))
        })
        .unwrap()
}

#[test]
fn floats_are_written_as_php_writes_them() {
    let (strings, jsons) = (golden("string"), golden("json"));
    assert_eq!((strings.len(), jsons.len()), (24, 24));
    for ((number, string), (_, json)) in strings.iter().zip(&jsons) {
        let value = match json::decode(number).unwrap() {
            Value::Int(n) => n as f64,
            Value::Float(f) => f,
            other => panic!("{other:?}"),
        };
        assert_eq!(&float_string(value), string, "{number}");
        let encoded = json::encode(&Value::Float(value)).unwrap_or_else(|| String::from("error"));
        assert_eq!(&encoded, json, "{number}");
    }
    assert_eq!(float_string(f64::NAN), "NAN");
}

#[test]
fn numeric_strings_and_keys_are_php_s() {
    for (text, answer) in golden("numeric") {
        assert_eq!(numeric(&text).is_some().to_string(), answer, "{text:?}");
        assert_eq!(Value::Str(text.clone()).is_numeric(), answer == "true");
    }
    for (text, answer) in golden("key") {
        let kind = match Key::from(text.as_str()) {
            Key::Int(n) => {
                assert_eq!(n.to_string(), text);
                "int"
            }
            Key::Str(s) => {
                assert_eq!(s, text);
                "string"
            }
        };
        assert_eq!(kind, answer, "{text:?}");
    }
    assert!(Value::Int(0).is_numeric() && Value::Float(0.5).is_numeric());
    assert!(!Value::Null.is_numeric() && !Value::Bool(true).is_numeric());
}

#[test]
fn empty_is_php_s() {
    for (json, answer) in golden("empty") {
        assert_eq!(
            json::decode(&json).unwrap().is_empty().to_string(),
            answer,
            "{json}"
        );
    }
}

#[test]
fn loose_and_three_way_comparisons_are_php_s() {
    let (looses, compares) = (golden("loose"), golden("compare"));
    assert_eq!((looses.len(), compares.len()), (28, 21));
    for (text, answer) in looses {
        let (a, b) = pair(&text);
        assert_eq!(a.loose_eq(&b).to_string(), answer, "{text}");
    }
    for (text, answer) in compares {
        let (a, b) = pair(&text);
        let order = a.compare(&b).unwrap() as i8;
        assert_eq!(order.to_string(), answer, "{text}");
    }
    assert_eq!(Value::Arr(Vec::new()).compare(&Value::Null), None);
}

#[test]
fn values_convert_and_compare_as_php_s() {
    let list = json::decode(r#"{"a":[1,"x"],"b":1.5}"#).unwrap();
    assert_eq!(list.get("a").to_php_string(), "Array");
    assert_eq!(list.get("b").to_php_string(), "1.5");
    assert_eq!(Value::Bool(true).to_php_string(), "1");
    assert_eq!(Value::Bool(false).to_php_string(), "");
    assert_eq!(Value::Null.to_php_string(), "");
    assert_eq!(Value::Int(-3).to_php_string(), "-3");
    assert!(list.identical(&list.clone()));
    assert!(!list.identical(&json::decode(r#"{"b":1.5,"a":[1,"x"]}"#).unwrap()));
    assert!(!list.identical(&json::decode(r#"{"a":[1,"x"]}"#).unwrap()));
    assert!(!Value::Int(1).identical(&Value::Float(1.0)));
    assert!(Value::Float(0.0).identical(&Value::Float(-0.0)));
    assert!(list.get("a").get("1").identical(&"x".into()));
    assert!(!Value::from("x").has("0") && Value::from("x").entries().is_empty());
    let mut scalar = Value::Int(1);
    scalar.set("a", Value::Null);
    assert_eq!(scalar, Value::Int(1));
    let mut map = Value::Arr(Vec::new());
    map.set("a", Value::Int(1));
    map.set("b", Value::Int(2));
    map.set("a", Value::Int(3));
    assert_eq!(json::encode(&map).unwrap(), r#"{"a":3,"b":2}"#);
    assert!(map.truthy() && !Value::Null.truthy());
    assert_eq!(Key::Str("k".into()).to_string(), "k");
    assert_eq!(trim("\0\t x \u{b}\n"), "x");
}

#[test]
fn only_numbers_have_a_number() {
    assert_eq!(Value::Null.number(), 0.0);
    assert_eq!(Value::Int(2).number(), 2.0);
}

#[test]
fn zero_is_written_with_its_sign() {
    assert_eq!(float_string(0.0), "0");
    assert_eq!(float_json(-0.0), "-0");
}

#[test]
fn casts_floors_and_ceilings_are_php_s() {
    let cases = golden("float");
    assert_eq!(cases.len(), 23);
    for (json, answer) in cases {
        let value = json::decode(&json).unwrap();
        assert_eq!(float_json(value.to_float()), answer, "{json}");
    }
    let floors = golden("floor");
    assert_eq!(floors.len(), 9);
    for ((number, floored), (_, ceiled)) in floors.iter().zip(golden("ceil")) {
        let value: f64 = number.parse().unwrap();
        assert_eq!(float_json(floor(value)), *floored, "{number}");
        assert_eq!(float_json(ceil(value)), ceiled, "{number}");
    }
    assert_eq!(trunc(f64::NAN).to_bits(), f64::NAN.to_bits());
}

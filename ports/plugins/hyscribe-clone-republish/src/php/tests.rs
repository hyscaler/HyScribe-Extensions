// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::testing::unhex;

const CAST: &str = include_str!("../../tests/golden/cast.tsv");
const SANITIZE: &str = include_str!("../../tests/golden/sanitize.tsv");

#[test]
fn casts_answer_as_php_does() {
    let mut rows = 0;
    for line in CAST.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let text = unhex(f[0]);
        assert_eq!(int_of_text(&text), f[1].parse::<i64>().unwrap(), "{text:?}");
        assert_eq!(is_numeric(&text), f[2] == "1", "{text:?}");
        assert_eq!(empty(&text), f[3] == "1", "{text:?}");
        rows += 1;
    }
    assert_eq!(rows, 55);
}

#[test]
fn text_fields_are_sanitized_as_php_does() {
    let mut rows = 0;
    for line in SANITIZE.lines() {
        let (from, to) = line.split_once('\t').unwrap();
        assert_eq!(
            sanitize_text_field(&unhex(from)).unwrap(),
            unhex(to),
            "{from}"
        );
        rows += 1;
    }
    assert_eq!(rows, 29);
}

#[test]
fn a_tag_is_not_followed() {
    assert_eq!(
        sanitize_text_field("1 < 2"),
        Err(Unserved("a tag in a text field"))
    );
}

#[test]
fn option_values_cast_as_php_casts_them() {
    let json = |s: &str| Value::Json(s.into());
    assert_eq!(int_of(None), 0);
    assert_eq!(int_of(Some(&Value::Null)), 0);
    assert_eq!(int_of(Some(&Value::Bool(true))), 1);
    assert_eq!(int_of(Some(&Value::Int(7))), 7);
    assert_eq!(int_of(Some(&Value::Float(2.9))), 2);
    assert_eq!(int_of(Some(&Value::Float(f64::NAN))), 0);
    assert_eq!(int_of(Some(&Value::Float(f64::INFINITY))), 0);
    assert_eq!(int_of(Some(&Value::Text("1abc".into()))), 1);
    assert_eq!(int_of(Some(&json("[1]"))), 1);
    assert_eq!(int_of(Some(&json("[]"))), 0);
    assert_eq!(text_of(None), Ok(String::new()));
    assert_eq!(text_of(Some(&Value::Bool(true))), Ok("1".into()));
    assert_eq!(text_of(Some(&Value::Bool(false))), Ok(String::new()));
    assert_eq!(text_of(Some(&Value::Int(-3))), Ok("-3".into()));
    assert_eq!(text_of(Some(&Value::Text("a".into()))), Ok("a".into()));
    assert!(text_of(Some(&Value::Float(1.5))).is_err());
    assert!(text_of(Some(&json("[]"))).is_err());
    assert_eq!(trim("\0 a\u{b}\n"), "a");
}

#[test]
fn lists_read_as_the_plugin_reads_them() {
    let list = |value: Value| list_of(Some(&value));
    assert_eq!(list_of(None), Ok(vec![]));
    assert_eq!(list(Value::Null), Ok(vec![]));
    assert_eq!(
        list(Value::Json("[\"a\",2]".into())),
        Ok(vec!["a".into(), "2".into()])
    );
    assert_eq!(
        list(Value::Json("{\"k\":\"a\"}".into())),
        Ok(vec!["a".into()])
    );
    assert_eq!(list(Value::Json("[]".into())), Ok(vec![]));
    assert_eq!(list(Value::Text(String::new())), Ok(vec![]));
    assert_eq!(list(Value::Text("0".into())), Ok(vec![]));
    assert_eq!(list(Value::Bool(false)), Ok(vec![]));
    assert_eq!(list(Value::Int(0)), Ok(vec![]));
    assert_eq!(list(Value::Text("post".into())), Ok(vec!["post".into()]));
    assert_eq!(list(Value::Int(5)), Ok(vec!["5".into()]));
    assert!(list(Value::Json("[true]".into())).is_err());
    assert!(list(Value::Json("[".into())).is_err());
    assert!(list(Value::Json("1".into())).is_err());
    assert!(list(Value::Float(1.0)).is_err());
}

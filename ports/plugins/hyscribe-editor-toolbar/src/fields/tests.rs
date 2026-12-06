// SPDX-License-Identifier: AGPL-3.0-or-later

//! The ordered array's reading and writing.

use super::*;

#[test]
fn an_object_keeps_its_order_and_nested_values_as_they_came() {
    let fields = Fields::parse(r#"{"b":{"z":1,"a":2},"a":[3,1],"c":"x"}"#).unwrap();
    assert_eq!(fields.keys().collect::<Vec<_>>(), ["b", "a", "c"]);
    assert_eq!(fields.raw("b"), Some(r#"{"z":1,"a":2}"#));
    assert_eq!(fields.values().nth(1), Some("[3,1]"));
    assert_eq!(fields.to_json(), r#"{"b":{"z":1,"a":2},"a":[3,1],"c":"x"}"#);
}

#[test]
fn a_list_takes_its_positions_as_keys() {
    let fields = Fields::parse(r#"["x",null]"#).unwrap();
    assert_eq!(fields.to_json(), r#"{"0":"x","1":null}"#);
    assert!(Fields::parse("[]").unwrap().is_empty());
}

#[test]
fn anything_else_is_not_an_array() {
    for json in ["1", "\"x\"", "null", "true", "{", "[1,", "{} x", ""] {
        assert_eq!(Fields::parse(json), None, "{json}");
    }
}

#[test]
fn a_key_repeated_keeps_its_first_place_and_its_last_value() {
    let fields = Fields::parse(r#"{"a":1,"b":2,"a":3}"#).unwrap();
    assert_eq!(fields.to_json(), r#"{"a":3,"b":2}"#);
}

#[test]
fn text_is_only_a_string_value() {
    let fields = Fields::parse(r#"{"s":"a\"b","n":1}"#).unwrap();
    assert_eq!(fields.text("s").as_deref(), Some("a\"b"));
    assert_eq!(fields.text("n"), None);
    assert_eq!(fields.text("missing"), None);
    assert_eq!(fields.raw("missing"), None);
}

#[test]
fn setting_a_value_replaces_in_place_or_appends() {
    let mut fields = Fields::of(&[("a", "1"), ("b", "2")]);
    fields.set_bool("a", true);
    fields.set_text("c", "q\"/");
    fields.set_raw("b", "[1]");
    assert_eq!(fields.to_json(), r#"{"a":true,"b":[1],"c":"q\"/"}"#);
    assert_eq!(Fields::of(&[("k\"", "v")]).to_json(), r#"{"k\"":"v"}"#);
}

#[test]
fn a_scalar_is_refused_with_what_was_expected() {
    let error = serde_json::from_str::<Fields>("1").unwrap_err();
    assert!(
        error.to_string().contains("a JSON object or array"),
        "{error}"
    );
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn objects_keep_their_order_and_print_as_php_prints_them() {
    let text =
        r#"{"b":[1,-2,1.5,true,false,null],"a":"x/\"\\\n\t\r\u0008\u000c\u0001 é\u2028","b":{}}"#;
    let json = Json::parse(text).unwrap();
    assert_eq!(
        json.encode(),
        r#"{"b":[1,-2,1.5,true,false,null],"a":"x/\"\\\n\t\r\b\f\u0001 é\u2028","b":{}}"#
    );
    assert_eq!(
        json.get("b"),
        Some(&Json::Map(Vec::new())),
        "the last of a key"
    );
    assert_eq!(json.get("c"), None);
    assert_eq!(Json::text("x").get("a"), None);
    assert!(Json::parse("[").is_none());
    assert_eq!(Json::default(), Json::Map(Vec::new()));
    assert!(Json::parse("{\"a\":}").is_none());
    let list = Json::parse("[1,\"2\"]").unwrap();
    assert_eq!(list.items(), [&Json::Number("1".into()), &Json::text("2")]);
    assert_eq!(json.items().len(), 3);
    assert!(Json::Null.items().is_empty());
    assert_eq!(
        Json::Number("18446744073709551615".into()),
        Json::parse("18446744073709551615").unwrap()
    );
}

#[test]
fn scalars_cast_as_php_casts_them() {
    let cases = [
        (Json::Null, "", false),
        (Json::Bool(true), "1", true),
        (Json::Bool(false), "", false),
        (Json::Number("0".into()), "0", false),
        (Json::Number("-0.0".into()), "-0.0", false),
        (Json::Number("2".into()), "2", true),
        (Json::text("0"), "0", false),
        (Json::text("0.0"), "0.0", true),
        (Json::List(Vec::new()), "", false),
        (Json::List(vec![Json::Null]), "", true),
        (Json::Map(Vec::new()), "", false),
        (Json::map(vec![("a", Json::Null)]), "", true),
    ];
    for (json, text, truthy) in cases {
        assert_eq!(
            (json.string(), json.truthy()),
            (text.to_string(), truthy),
            "{json:?}"
        );
    }
}

#[test]
fn only_json_is_read() {
    use serde::de::value::{BytesDeserializer, Error};
    let refused = Json::deserialize(BytesDeserializer::<Error>::new(b"x")).unwrap_err();
    assert!(refused.to_string().contains("JSON"));
}

// SPDX-License-Identifier: AGPL-3.0-or-later

//! `json_decode( $text, true )` and PHP's casts.

use super::*;

#[test]
fn objects_keep_their_order_and_the_last_repeat() {
    let json = Json::parse(r#"{"b":1,"a":[true,null,"x"],"b":2.5,"c":{"d":false}}"#).unwrap();
    let keys: Vec<String> = json.entries().into_iter().map(|(key, _)| key).collect();
    assert_eq!(keys, ["b", "a", "b", "c"]);
    assert_eq!(json.get("b"), Some(&Json::Number("2.5".into())));
    assert_eq!(json.get("zz"), None);
    assert_eq!(Json::Null.get("a"), None);
    let list = json.get("a").unwrap().entries();
    assert_eq!(
        list.iter().map(|(k, _)| k.as_str()).collect::<Vec<_>>(),
        ["0", "1", "2"]
    );
    assert!(Json::Bool(true).entries().is_empty());
    assert_eq!(Json::parse("{"), None);
}

#[test]
fn casts_are_php_s() {
    let json = Json::parse(r#"[true,false,null,7,-3,2.0,"s",[],{}]"#).unwrap();
    let strings: Vec<String> = json.entries().iter().map(|(_, v)| v.string()).collect();
    assert_eq!(strings, ["1", "", "", "7", "-3", "2", "s", "", ""]);
    let truthy: Vec<bool> = json.entries().iter().map(|(_, v)| v.truthy()).collect();
    assert_eq!(
        truthy,
        [true, false, false, true, true, true, true, false, false]
    );
    for zero in ["0", "0.0", "-0", "-0.0"] {
        assert!(!Json::Number(zero.into()).truthy());
    }
    assert!(!Json::Text("0".into()).truthy());
    assert!(Json::parse("[1]").unwrap().truthy() && Json::parse(r#"{"a":1}"#).unwrap().truthy());
}

#[test]
fn unslashing_reaches_every_string() {
    let json = Json::parse(r#"{"a\\b":["x\\y",{"k":"p\\\\q"}],"n":1,"t":true}"#)
        .unwrap()
        .unslash();
    assert_eq!(
        json,
        Json::Map(vec![
            (
                "a\\b".into(),
                Json::List(vec![
                    Json::Text("xy".into()),
                    Json::Map(vec![("k".into(), Json::Text("p\\q".into()))])
                ])
            ),
            ("n".into(), Json::Number("1".into())),
            ("t".into(), Json::Bool(true)),
        ])
    );
}

#[test]
fn a_visitor_says_what_it_expects() {
    let error =
        <serde_json::Error as serde::de::Error>::invalid_type(serde::de::Unexpected::Unit, &Read);
    assert!(error.to_string().ends_with("expected JSON"));
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;
use crate::admin::golden::scripts_rows;
use crate::tests::unhex;

#[test]
fn stored_errors_read_as_php_reads_them() {
    let cases = scripts_rows("errors");
    assert_eq!(cases.len(), 6);
    for case in cases {
        let host = Host::<ContactForm7>::new();
        let codes = unhex(case[2]);
        if !codes.is_empty() {
            let answer = match Json::parse(&codes).unwrap() {
                Json::Text(code) => Value::Text(code),
                Json::Null => Value::Null,
                list => Value::Json(list.encode()),
            };
            host.add(
                "wpcf7_config_validator_available_error_codes",
                10,
                move |_| answer.clone(),
            );
        }
        let stored = Json::parse(&unhex(case[1])).unwrap();
        let expected = Json::parse(&unhex(case[3])).unwrap();
        assert_eq!(messages(&stored, &Json::Null), expected, "{}", case[0]);
    }
}

#[test]
fn the_stored_meta_is_read_once() {
    let host = Host::<ContactForm7>::new();
    assert_eq!(stored(5), Json::Null);
    host.state(|state| {
        let key = (ObjectKind::Post, 5, "_config_validation".into());
        state.meta.insert(key, Vec::from([Value::Text("x".into())]));
    });
    assert_eq!(stored(5), Json::Null);
    host.state(|state| {
        let key = (ObjectKind::Post, 5, "_config_validation".into());
        state
            .meta
            .insert(key, Vec::from([Value::Json("{\"a\":[]}".into())]));
    });
    assert_eq!(stored(5), Json::parse("{\"a\":[]}").unwrap());
    host.state(|state| state.fails.insert("meta.get"));
    assert_eq!(stored(5), Json::Null);
}

#[test]
fn the_configuration_is_validated_unless_a_filter_says_not() {
    let host = Host::<ContactForm7>::new();
    assert!(validates());
    host.add("wpcf7_validate_configuration", 10, |_| Value::Int(0));
    assert!(!validates());
}

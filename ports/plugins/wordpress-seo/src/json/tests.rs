// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use alloc::vec;

#[test]
fn values_encode_as_wp_json_encode_with_unescaped_unicode() {
    let value = Json::Map(vec![
        (
            "a/b",
            Json::from("</script>\"\\\u{8}\u{c}\n\r\t\u{1}\u{7f}é\u{2028}\u{2029}"),
        ),
        ("n", Json::Int(17)),
        ("t", Json::Bool(true)),
        ("f", Json::Bool(false)),
        (
            "l",
            Json::List(vec![Json::from(String::from("x")), id("y")]),
        ),
    ]);
    assert_eq!(
        value.encode(),
        "{\"a\\/b\":\"<\\/script>\\\"\\\\\\b\\f\\n\\r\\t\\u0001\u{7f}é\\u2028\\u2029\",\"n\":17,\"t\":true,\"f\":false,\"l\":[\"x\",{\"@id\":\"y\"}]}"
    );
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json;

#[test]
fn utils_is_empty_keeps_zero_and_reads_an_array_by_its_first_entry() {
    for (value, empty) in [
        ("\"\"", true),
        ("\"0\"", false),
        ("0", true),
        ("null", true),
        ("[]", true),
        ("[\"0\"]", false),
        ("[\"\"]", true),
        ("{\"a\":\"x\"}", true),
        ("\"x\"", false),
    ] {
        assert_eq!(utils_empty(&json::decode(value).unwrap()), empty, "{value}");
    }
}

#[test]
fn an_icon_is_new_unless_an_old_one_is_set_and_not_migrated() {
    let new = |text: &str| new_icon(&json::decode(text).unwrap());
    assert_eq!(new("{}"), Ok(true));
    assert_eq!(new(r#"{"icon":""}"#), Ok(false));
    assert_eq!(
        new(r#"{"icon":"fa fa-star","__fa4_migrated":{"selected_icon":true}}"#),
        Ok(true)
    );
    assert_eq!(
        new(r#"{"icon":"fa fa-star"}"#).unwrap_err().0,
        "a Font Awesome 4 icon"
    );
}

// SPDX-License-Identifier: AGPL-3.0-or-later

//! A menu item's classes against `process_menu_item()`'s code; the import
//! itself is checked against PHP in src/tests/golden.rs.

use super::*;
use crate::php::tests::cases;
use crate::value::maybe_unserialize;

#[test]
fn menu_classes_join_as_php_does() {
    for (input, php) in cases("classes") {
        let meta = Meta {
            key: "_menu_item_classes".into(),
            php: maybe_unserialize(&input).ok(),
            value: input.clone(),
        };
        let ours = menu_classes(Some(&meta)).unwrap();
        assert_eq!(ours.unwrap_or_else(|| "\\N".into()), php[0], "{input:?}");
    }
    assert_eq!(menu_classes(None), Some(None));
    for refused in ["d:1.5;", "O:8:\"stdClass\":0:{}", "a:1:{i:0;d:1.5;}"] {
        let meta = Meta {
            key: String::new(),
            php: maybe_unserialize(refused).ok(),
            value: refused.into(),
        };
        assert_eq!(menu_classes(Some(&meta)), None, "{refused}");
    }
}

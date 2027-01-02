// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::tests::unhex;

/// PHP's `wpcf7_kses_allowed_html()` and each screen's list, as JSON,
/// `reference/kses-golden.php`.
const GOLDEN: &str = include_str!("../../../tests/golden/kses.tsv");

#[test]
fn each_screen_s_list_is_php_s() {
    let screens = [
        ("default", &[][..]),
        ("list", LIST),
        ("editor", EDITOR),
        ("panels", PANELS),
        ("integration", ACTION_FORM),
    ];
    let rows: Vec<Vec<&str>> = GOLDEN
        .lines()
        .map(|line| line.split('\t').collect())
        .collect();
    assert_eq!(rows.len(), screens.len());
    for (row, (name, screen)) in rows.iter().zip(screens) {
        assert_eq!((row[0], row[1]), ("screen", name));
        let php: serde_json::Value = serde_json::from_str(&unhex(row[2])).unwrap();
        let port: serde_json::Value = serde_json::from_str(&allowed_html(screen)).unwrap();
        assert_eq!(port, php, "{name}");
    }
    assert_eq!(form_html(), allowed_html(&[]));
}

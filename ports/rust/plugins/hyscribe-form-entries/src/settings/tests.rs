// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{hex, rows};

#[test]
fn the_delimiter_field_prints_as_php_prints_it() {
    let cases = rows("setup.tsv", "field");
    let delimiters: Vec<_> = cases.iter().filter(|c| c[0] == "delimiter").collect();
    assert_eq!(delimiters.len(), 6);
    for case in delimiters {
        let value = Val::parse_json(&hex(&case[1])).unwrap();
        let value = match value {
            Val::Null => ",".into(),
            value => value.text(),
        };
        assert_eq!(field(&value), hex(&case[2]), "{value:?}");
    }
}

#[test]
fn the_delimiter_is_sanitized_as_php_sanitizes_it() {
    let cases = rows("setup.tsv", "sanitize");
    assert!(!cases.is_empty());
    for case in cases {
        assert_eq!(sanitize(&hex(&case[0])), hex(&case[1]));
    }
}

#[test]
fn submissions_come_first_among_the_links() {
    let case = &rows("setup.tsv", "links")[0];
    let given = Val::parse_json(&hex(&case[0])).unwrap();
    assert_eq!(links(&given, admin::SLUG).json(), hex(&case[1]));
    let plain = hex(&case[1]).replace(admin::SLUG, admin::PLAIN_SLUG);
    assert_eq!(links(&given, admin::PLAIN_SLUG).json(), plain);
}

#[test]
fn the_page_wraps_what_the_host_prints() {
    let page = page("<f>", "<s>", "<b>");
    assert!(page.contains("<form method=\"post\" action=\"options.php\">\n                <f><s><b>            </form>"));
}

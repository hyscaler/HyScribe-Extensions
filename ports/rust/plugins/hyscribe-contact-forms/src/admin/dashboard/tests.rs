// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Golden, forms, news, pages, same};

const LOADING: &str = "<p class=\"widget-loading hide-if-no-js\">Loading&hellip;</p>";

/// Each recorded dashboard, the News widget showing what its Ajax action
/// answers in place of PHP's loading text, which its script replaces.
#[test]
fn the_dashboard_is_php_s() {
    let news = news();
    assert!(
        news.starts_with("<div class=\"rss-widget\"><p><strong>RSS Error:</strong>"),
        "{news}"
    );
    let cases: Vec<_> = pages()
        .into_iter()
        .filter(|case| case.page == "wpcf7-dashboard")
        .collect();
    assert_eq!(cases.len(), 5);
    for case in cases {
        let count = match case.name.as_str() {
            "dashboard-none" => 0,
            _ => forms().len() as u64,
        };
        let site = Golden::new(&case);
        let printed = site.masked(&page(&site, count).unwrap());
        assert_eq!(case.answer.matches(LOADING).count(), 1, "{}", case.name);
        let php = case.answer.replace(LOADING, &news);
        same(&printed, &php, &case.name);
    }
}

#[test]
fn the_count_is_singular_for_one_form() {
    let case = pages()
        .into_iter()
        .find(|case| case.name == "dashboard-none")
        .unwrap();
    let printed = page(&Golden::new(&case), 1).unwrap();
    assert!(printed.contains(">1 Contact form</a>"), "{printed}");
    assert!(
        page(&Golden::new(&case), 1234)
            .unwrap()
            .contains(">1,234 Contact forms</a>")
    );
}

#[test]
fn a_url_the_page_cannot_read_is_refused() {
    let case = pages()
        .into_iter()
        .find(|case| case.name == "dashboard-administrator")
        .unwrap();
    let mut site = Golden::new(&case);
    site.uri = "/wp-admin/admin.php?a[=1".into();
    assert!(page(&site, 0).is_err());
}

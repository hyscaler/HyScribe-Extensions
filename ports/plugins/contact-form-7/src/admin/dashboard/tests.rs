// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Golden, forms, pages, same};

fn board() -> Board {
    Board {
        forms: forms().len() as u64,
        news: None,
        integrations: false,
        update: false,
    }
}

#[test]
fn dashboards_are_php_s() {
    let mut seen = 0;
    for case in pages().iter().filter(|case| case.page == "wpcf7-dashboard") {
        let site = Golden::new(case);
        let printed = page(&site, &board()).unwrap();
        same(&site.masked(&printed), &case.answer, &case.name);
        seen += 1;
    }
    assert_eq!(seen, 5);
}

#[test]
fn what_is_not_ported_is_refused() {
    let case = pages()
        .into_iter()
        .find(|case| case.page == "wpcf7-dashboard")
        .unwrap();
    let site = Golden::new(&case);
    let refused = |board: Board, why: &str| assert_eq!(page(&site, &board), Err(why.into()));
    let cached = Board {
        news: Some("x".into()),
        ..board()
    };
    refused(cached, "the dashboard's cached news is not ported");
    let update = Board {
        update: true,
        ..board()
    };
    refused(update, "the dashboard's new version link is not ported");
    let active = Board {
        integrations: true,
        ..board()
    };
    refused(
        active,
        "active integrations on the dashboard are not ported",
    );
    let mut author = case.clone();
    author.user = 802;
    let site = Golden::new(&author);
    assert!(
        page(
            &site,
            &Board {
                integrations: true,
                ..board()
            }
        )
        .is_ok()
    );
    let mut bracketed = case;
    bracketed.query = "x[]=1".into();
    let refused = Err(String::from("the query argument x[] is not ported"));
    assert_eq!(page(&Golden::new(&bracketed), &board()), refused);
}

#[test]
fn the_news_cache_is_keyed_as_wordpress_keys_it() {
    assert_eq!(
        news_key("en_US"),
        "dash_v2_08cae30878bc5f9c3a7af3a72346cb74"
    );
}

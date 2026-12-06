// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::admin::golden::{Golden, forms, pages, same};

/// The forms a recorded list shows, in its order.
fn shown(golden: &str) -> Vec<u64> {
    let mut ids: Vec<u64> = Vec::new();
    let mut rest = golden;
    while let Some(at) = rest.find("class=\"row-title\" href=\"") {
        rest = rest.get(at..).unwrap();
        let from = rest.find("post=").unwrap() + 5;
        let id = crate::post_id(rest.get(from..).unwrap());
        if !ids.contains(&id) {
            ids.push(id);
        }
        rest = rest.get(from..).unwrap();
    }
    ids
}

/// The total a recorded list counted.
fn counted(golden: &str) -> u64 {
    let at = golden.find("<span class=\"displaying-num\">").unwrap() + 29;
    let digits: String = golden
        .get(at..)
        .unwrap()
        .chars()
        .take_while(|c| c.is_ascii_digit() || *c == ',')
        .collect();
    digits.replace(',', "").parse().unwrap()
}

#[test]
fn lists_are_php_s() {
    let all = forms();
    let lists = pages().into_iter().filter(|case| {
        case.page == "wpcf7" && case.answer.contains("id=\"wpcf7-contact-form-list-table\"")
    });
    let mut seen = 0;
    for case in lists {
        let site = Golden::new(&case);
        let rows = shown(&case.answer).into_iter().map(|id| {
            let form = all.iter().find(|form| form.form.id == id).unwrap();
            let errors = form
                .errors
                .items()
                .iter()
                .map(|errors| errors.items().len())
                .sum();
            Row {
                form: form.form.clone(),
                author: Some(form.author.clone()),
                date: form.date.clone(),
                errors,
            }
        });
        let listed = Listed {
            rows: rows.collect(),
            total: counted(&case.answer),
        };
        let per_page = per_page(case.name.starts_with("list-paged").then_some("2"));
        let printed = page(&site, &listed, per_page).unwrap();
        same(&site.masked(&printed), &case.answer, &case.name);
        seen += 1;
    }
    assert_eq!(seen, 21);
}

#[test]
fn find_args_are_prepare_items_s() {
    let case = |query: &str| crate::admin::golden::Case {
        name: String::new(),
        user: 1,
        page: "wpcf7".into(),
        query: query.into(),
        posted: "[]".into(),
        post: false,
        filtered: false,
        answer: String::new(),
    };
    let args = |query: &str, per| find_args(&Golden::new(&case(query)), per);
    let expected = |values: [&str; 5]| -> Vec<(&'static str, String)> {
        let names = ["posts_per_page", "orderby", "order", "offset", "s"];
        names.into_iter().zip(values.map(String::from)).collect()
    };
    assert_eq!(args("", 20), expected(["20", "title", "asc", "0", ""]));
    assert_eq!(
        args("orderby=date&order=desc&paged=3&s=+hi+", 2),
        expected(["2", "date", "desc", "4", "hi"])
    );
    assert_eq!(
        args("paged=-2&order=desc", 5),
        expected(["5", "title", "asc", "5", ""])
    );
}

#[test]
fn per_page_is_the_user_s_option_or_twenty() {
    assert_eq!(per_page(None), 20);
    assert_eq!(per_page(Some("0")), 20);
    assert_eq!(per_page(Some("1")), 1);
    assert_eq!(per_page(Some(" 7x")), 7);
}

#[test]
fn dates_print_as_php_formats_them() {
    assert_eq!(when("2026-11-05 00:05:00"), "2026/11/05 at 12:05 am");
    assert_eq!(when("2026-11-05 12:59:00"), "2026/11/05 at 12:59 pm");
    assert_eq!(when("0000-00-00 00:00:00"), "");
    assert_eq!(when("2026-01-00 00:00:00"), "");
    assert_eq!(when("nonsense"), "");
}

#[test]
fn unknown_orders_and_bracketed_urls() {
    let case = |query: &str| crate::admin::golden::Case {
        name: String::new(),
        user: 1,
        page: "wpcf7".into(),
        query: query.into(),
        posted: "[]".into(),
        post: false,
        filtered: false,
        answer: String::new(),
    };
    let form = forms().remove(0);
    let listed = || Listed {
        rows: Vec::from([Row {
            form: form.form.clone(),
            author: None,
            date: form.date.clone(),
            errors: 0,
        }]),
        total: 1,
    };
    let site = Golden::new(&case("orderby=foo"));
    let printed = page(&site, &listed(), 20).unwrap();
    assert!(!printed.contains("<caption"));
    assert!(printed.contains("data-colname=\"Author\"></td>"));
    let mut site = Golden::new(&case(""));
    site.admin = "/a?b[]=1".into();
    let refused = Err("the query argument b[] is not ported".into());
    assert_eq!(page(&site, &listed(), 20), refused);
    let site = Golden::new(&case("x[]=1"));
    let refused = Err("the query argument x[] is not ported".into());
    assert_eq!(page(&site, &listed(), 20), refused);
}

#[test]
fn the_validation_page_is_php_s() {
    let cases = pages().into_iter().filter(|case| {
        case.answer
            .starts_with("<div class=\"wrap\">\n\t<h1>Validate")
    });
    let mut seen = 0;
    for case in cases {
        let site = Golden::new(&case);
        let printed = validate_page(&site, 4).unwrap();
        same(&site.masked(&printed), &case.answer, &case.name);
        seen += 1;
    }
    assert_eq!(seen, 2);
    let site = Golden::new(&pages().remove(0));
    assert!(
        validate_page(&site, 1)
            .unwrap()
            .contains("Validate 1 contact form now")
    );
}

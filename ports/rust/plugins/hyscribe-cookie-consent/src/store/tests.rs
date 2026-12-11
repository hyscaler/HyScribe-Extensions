// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::SdkError;
use hyscribe_sdk::test::Host;

use super::*;
use crate::CookieConsent;
use crate::tests::Native;

type Rows = Result<
    (
        String,
        Vec<String>,
        Vec<Vec<Option<Vec<u8>>>>,
        u64,
        u64,
        Option<String>,
    ),
    SdkError,
>;

fn table(columns: &[&str], rows: &[&[Option<&str>]]) -> Rows {
    let data = rows
        .iter()
        .map(|row| {
            row.iter()
                .map(|f| f.map(|f| f.as_bytes().to_vec()))
                .collect()
        })
        .collect();
    let columns = columns.iter().map(|c| String::from(*c)).collect();
    Ok((String::new(), columns, data, 0, 0, None))
}

fn answer(rows: Rows) -> Host<CookieConsent> {
    let host = Host::<CookieConsent>::new();
    host.state(|state| state.answers.push_back(rows));
    host
}

#[test]
fn banners_are_the_rows_of_the_banner_table() {
    let host = answer(table(
        &["banner_id", "status", "settings", "contents"],
        &[
            &[Some("1"), Some("1"), Some(r#"{"a":1}"#), Some("not json")],
            &[Some("2"), Some("0"), None, Some("[]")],
            &[Some("3"), Some("x"), Some("{}"), Some("{}")],
            &[Some("4"), Some("-1"), Some("{}"), Some("{}")],
        ],
    ));
    let banners = banners();
    assert_eq!(banners.len(), 4);
    assert!(banners[0].status && !banners[1].status && !banners[2].status && banners[3].status);
    assert_eq!(
        banners[0].settings.as_ref().unwrap().get("a"),
        Some(&Json::Num("1".into()))
    );
    assert_eq!(banners[0].contents, None);
    assert_eq!(banners[1].settings, None);
    assert_eq!(banners[1].contents, Some(Json::List(vec![])));
    let statements = host.state(|state| state.statements.clone());
    assert_eq!(statements.len(), 1);
}

#[test]
fn categories_are_cleaned_as_the_controller_cleans_them() {
    let _host = answer(table(
        &[
            "category_id",
            "name",
            "slug",
            "prior_consent",
            "sell_personal_data",
        ],
        &[
            &[
                Some("4"),
                Some(r#"{"en":"A <foo>b</foo> &amp;","n":5}"#),
                Some(" Custom <i>Slug</i>! "),
                Some("1"),
                Some("0"),
            ],
            &[Some("-5"), Some("junk"), Some("x"), Some("0"), Some("1")],
            &[Some("x"), None, None, None, None],
        ],
    ));
    let categories = categories(&Native);
    assert_eq!(categories.len(), 3);
    assert_eq!(categories[0].id, 4);
    assert_eq!(categories[0].slug, "custom-slug");
    assert_eq!(
        categories[0].names.encode(false, true),
        r#"{"en":"A b &amp;","n":5}"#
    );
    assert!(categories[0].prior_consent && !categories[0].sell_personal_data);
    assert_eq!(categories[1].id, 5);
    assert_eq!(categories[1].names, Json::Str(String::new()));
    assert!(!categories[1].prior_consent && categories[1].sell_personal_data);
    assert_eq!(categories[2].id, 0);
    assert_eq!(categories[2].slug, "");
    assert!(!categories[2].sell_personal_data);
}

#[test]
fn a_table_without_the_sell_column_sells() {
    let _host = answer(table(
        &["category_id", "name", "slug", "prior_consent"],
        &[&[Some("1"), Some("{}"), Some("a"), Some("0")]],
    ));
    assert!(categories(&Native)[0].sell_personal_data);
}

#[test]
fn cookies_are_cleaned_as_the_controller_cleans_them() {
    let _host = answer(table(
        &["name", "domain", "url_pattern", "category"],
        &[
            &[
                Some(" <i>_ga</i> "),
                Some("  a   b "),
                Some("one.com\ntwo.com"),
                Some("3"),
            ],
            &[Some("x"), Some("y"), Some("z"), Some("-2")],
        ],
    ));
    let cookies = cookies(&Native);
    assert_eq!(cookies[0].name, "_ga");
    assert_eq!(cookies[0].domain, "a b");
    assert_eq!(cookies[0].url_pattern, "one.com two.com");
    assert_eq!(cookies[0].category, 3);
    assert_eq!(cookies[1].category, 2);
}

#[test]
fn what_is_not_rows_or_has_no_table_is_empty() {
    assert!(rows_of(Results::Numbered(vec![])).is_empty());
    assert!(rows_of(Results::Keyed(vec![])).is_empty());
    let host = Host::<CookieConsent>::new();
    host.state(|state| state.fails.insert("db.prefix"));
    assert!(banners().is_empty());
    host.state(|state| state.fails.remove("db.prefix"));
    assert!(banners().is_empty());
}

#[test]
fn content_is_cleaned_in_every_string() {
    let value = parse(r#"{"a":["<foo>x</foo>",5,null,true],"b":{"c":"y &bogus;"}}"#).unwrap();
    assert_eq!(
        sanitize_content(&value).encode(false, true),
        r#"{"a":["x",5,null,true],"b":{"c":"y &amp;bogus;"}}"#
    );
}

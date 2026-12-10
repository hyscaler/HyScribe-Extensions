// SPDX-License-Identifier: AGPL-3.0-or-later

//! The first install against what PHP stored, `reference/install.sh`:
//! `tests/golden/install.tsv` holds the schema and rows of the three tables,
//! `cky_settings` and the banner template as CookieYes 3.5.10 made them over
//! a default install (dates as `@date@`, the site's address as `@site@`,
//! the install time as `@time@`).

use hyscribe_sdk::SdkError;
use hyscribe_sdk::test::{Host, State};

use super::*;
use crate::CookieConsent;
use crate::json::parse;

const GOLDEN: &str = include_str!("../../tests/golden/install.tsv");

const NOW: i64 = 1_764_000_000;
const DATE: &str = "2026-12-10 18:37:06";
const SITE: &str = "http://s.test";

/// A statement's answer: query, columns, rows, rows changed, insert id
/// and error.
type Answer = (
    String,
    Vec<String>,
    Vec<Vec<Option<Vec<u8>>>>,
    u64,
    u64,
    Option<String>,
);

fn count(rows: &str) -> Result<Answer, SdkError> {
    let row = vec![Some(rows.as_bytes().to_vec())];
    Ok((String::new(), vec!["n".into()], vec![row], 0, 0, None))
}

fn written(id: u64) -> Result<Answer, SdkError> {
    Ok(("INSERT".into(), Vec::new(), Vec::new(), 1, id, None))
}

/// The golden's rows of one kind: their cells after the kind.
fn golden(kind: &str) -> Vec<Vec<&'static str>> {
    GOLDEN
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>())
        .filter(|cells| cells[0] == kind)
        .map(|cells| cells[1..].to_vec())
        .collect()
}

/// The golden's row `table` holds, its column `name` as the database holds
/// it.
fn column(row: &Json, name: &str) -> String {
    row.get(name).and_then(Json::scalar_text).unwrap()
}

fn site(host: &Host<CookieConsent>, banners: &str, categories: &str) {
    host.state(|state| {
        state.prefix = "wp_".into();
        state.charset_collate = "DEFAULT CHARACTER SET utf8mb4".into();
        state.now = NOW;
        state.times.insert(("mysql".into(), false), DATE.into());
        state
            .options
            .insert("siteurl".into(), Value::Text(SITE.into()));
        let text = |name: &str, kind: &str| {
            (
                name.into(),
                kind.into(),
                Some("utf8mb4_unicode_520_ci".into()),
            )
        };
        let all = |names: &[&str]| names.iter().map(|name| text(name, "longtext")).collect();
        state.columns.insert(
            "wp_cky_banners".into(),
            all(&[
                "name",
                "slug",
                "settings",
                "contents",
                "date_created",
                "date_modified",
            ]),
        );
        state.columns.insert(
            "wp_cky_cookie_categories".into(),
            all(&[
                "name",
                "slug",
                "description",
                "meta",
                "date_created",
                "date_modified",
            ]),
        );
        state.answers.push_back(count(banners));
        if banners == "0" {
            state
                .answers
                .extend([written(1), written(0), written(2), written(0)]);
        }
        state.answers.push_back(count(categories));
        if categories == "0" {
            state.answers.extend((1..=5).map(written));
        }
    });
}

/// The statements `$wpdb` ran that start with `verb`: their arguments as
/// text, an integer as its decimal.
fn arguments(state: &State, verb: &str) -> Vec<Vec<String>> {
    state
        .statements
        .iter()
        .filter(|statement| statement[0].0.starts_with(verb))
        .map(|statement| {
            let args = statement[0].1.clone().unwrap_or_default();
            args.iter()
                .map(|arg| match format!("{:?}", arg.0).as_str() {
                    "Int" => arg.1.to_string(),
                    _ => arg.3.clone(),
                })
                .collect()
        })
        .collect()
}

fn installed() -> Host<CookieConsent> {
    let host = Host::<CookieConsent>::new();
    site(&host, "0", "0");
    host.activate().unwrap();
    host
}

/// The rows the golden holds of `table`, as their columns.
fn rows_of(table: &str) -> Vec<Json> {
    golden("row")
        .iter()
        .filter(|cells| cells[0] == table)
        .map(|cells| parse(cells[1]).unwrap())
        .collect()
}

#[test]
fn the_tables_are_made_with_the_columns_php_made() {
    let host = installed();
    host.state(|state| {
        let schemas = golden("schema");
        assert_eq!(schemas.len(), 3);
        assert_eq!(state.deltas.len(), 3);
        for (cells, delta) in schemas.iter().zip(&state.deltas) {
            let columns: Vec<&str> = cells[1]
                .split("\\n")
                .filter_map(|line| line.strip_prefix("  `"))
                .filter_map(|line| line.split('`').next())
                .collect();
            assert!(columns.len() > 8, "{}", cells[0]);
            assert!(delta.contains(&format!("wp_{}", cells[0])), "{}", cells[0]);
            let words: Vec<&str> = delta
                .split(|c: char| !c.is_alphanumeric() && c != '_')
                .collect();
            for name in columns {
                assert!(words.contains(&name), "{name}");
            }
            assert!(delta.contains("DEFAULT CHARACTER SET utf8mb4;"));
        }
    });
}

#[test]
fn the_default_banners_are_what_php_stored() {
    let host = installed();
    host.state(|state| {
        let rows = rows_of("cky_banners");
        assert_eq!(rows.len(), 2);
        let (inserts, updates) = (arguments(state, "INSERT"), arguments(state, "UPDATE"));
        assert_eq!((inserts.len(), updates.len()), (7, 2));
        let names = [
            "name",
            "slug",
            "status",
            "settings",
            "banner_default",
            "contents",
        ];
        for (at, row) in rows.iter().enumerate() {
            let expected: Vec<String> = names.iter().map(|name| column(row, name)).collect();
            assert_eq!(updates[at][..6], expected[..]);
            assert_eq!(updates[at][6], (at + 1).to_string());
            let mut created = expected.clone();
            created[1] = String::new();
            created.extend([DATE.to_string(), DATE.to_string()]);
            assert_eq!(inserts[at], created);
        }
    });
}

#[test]
fn the_default_categories_are_what_php_stored() {
    let host = installed();
    host.state(|state| {
        let rows = rows_of("cky_cookie_categories");
        assert_eq!(rows.len(), 5);
        let inserts = arguments(state, "INSERT");
        let names = [
            "name",
            "slug",
            "description",
            "prior_consent",
            "visibility",
            "priority",
            "sell_personal_data",
            "meta",
        ];
        for (at, row) in rows.iter().enumerate() {
            let mut expected: Vec<String> = names.iter().map(|name| column(row, name)).collect();
            expected.extend([DATE.to_string(), DATE.to_string()]);
            assert_eq!(inserts[at + 2], expected, "{}", column(row, "slug"));
        }
    });
}

#[test]
fn the_settings_and_the_template_are_what_php_stored() {
    let host = installed();
    host.state(|state| {
        let escaped = SITE.replace('/', "\\/");
        let cell = |name: &str| {
            let rows = golden("option");
            let found = rows.iter().find(|cells| cells[0] == name).unwrap().clone();
            found[found.len() - 1].replace("@site@", &escaped)
        };
        let settings = cell("cky_settings").replace("\"@time@\"", &NOW.to_string());
        assert_eq!(state.options["cky_settings"], Value::Json(settings));
        let template = format!("{{\"en\":{}}}", cell("cky_banner_template"));
        assert_eq!(state.options["cky_banner_template"], Value::Json(template));
    });
}

#[test]
fn a_site_that_has_its_rows_keeps_them() {
    let host = Host::<CookieConsent>::new();
    site(&host, "2", "5");
    host.state(|state| {
        let mine = Value::Json("{\"mine\":1}".into());
        state.options.insert("cky_settings".into(), mine.clone());
        state.options.insert("cky_banner_template".into(), mine);
    });
    host.activate().unwrap();
    host.state(|state| {
        assert_eq!(state.deltas.len(), 3);
        assert!(arguments(state, "INSERT").is_empty());
        let mine = Value::Json("{\"mine\":1}".into());
        assert_eq!(state.options["cky_settings"], mine);
        assert_eq!(state.options["cky_banner_template"], mine);
    });
}

#[test]
fn an_empty_answer_counts_as_no_rows() {
    let host = Host::<CookieConsent>::new();
    site(&host, "0", "0");
    host.state(|state| {
        state.answers.clear();
        state
            .answers
            .push_back(Ok((String::new(), Vec::new(), Vec::new(), 0, 0, None)));
        state
            .answers
            .extend([written(1), written(0), written(2), written(0)]);
        state.answers.push_back(count("0"));
        state.answers.extend((1..=5).map(written));
    });
    host.activate().unwrap();
}

#[test]
fn a_call_the_host_refuses_fails_the_install() {
    let calls = [
        "options.get",
        "options.add",
        "options.update",
        "clock.time",
        "clock.current-time",
        "db.prefix",
        "db.charset-collate",
        "db.delta",
        "db.columns",
        "db.query",
    ];
    for call in calls {
        let host = Host::<CookieConsent>::new();
        site(&host, "0", "0");
        host.state(|state| {
            state.fails.insert(call);
        });
        assert!(host.activate().is_err(), "{call}");
    }
}

#[test]
fn a_statement_the_database_refuses_fails_the_install() {
    for refused in 0..4 {
        let host = Host::<CookieConsent>::new();
        site(&host, "0", "0");
        host.state(|state| {
            let failure = Ok((
                "INSERT".into(),
                Vec::new(),
                Vec::new(),
                0,
                0,
                Some("no".into()),
            ));
            state.answers[refused + 1] = failure;
        });
        assert!(host.activate().is_err(), "{refused}");
    }
    let host = Host::<CookieConsent>::new();
    site(&host, "2", "0");
    host.state(|state| {
        let failure = Ok((
            "INSERT".into(),
            Vec::new(),
            Vec::new(),
            0,
            0,
            Some("no".into()),
        ));
        state.answers[2] = failure;
    });
    assert!(host.activate().is_err());
}

#[test]
fn numbers_become_the_strings_the_plugin_stores() {
    let list = Json::List(vec![Json::Num("1".into()), Json::Bool(true)]);
    let map = Json::Map(vec![
        ("n".into(), Json::Num("1000".into())),
        ("l".into(), list),
    ]);
    let expected = Json::Map(vec![
        ("n".into(), Json::Str("1000".into())),
        (
            "l".into(),
            Json::List(vec![Json::Str("1".into()), Json::Bool(true)]),
        ),
    ]);
    assert_eq!(stringified(&map), expected);
}

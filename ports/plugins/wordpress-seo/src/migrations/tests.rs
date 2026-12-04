// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::string::ToString;
use alloc::vec;

use hyscribe_sdk::test::Host;

use super::*;
use crate::Yoast;
use crate::tests::unescape;

/// The tables, without the prefix, as the manifest's `[database] own` names them.
const OWN: [&str; 6] = [
    "yoast_migrations",
    "yoast_indexable",
    "yoast_primary_term",
    "yoast_indexable_hierarchy",
    "yoast_seo_links",
    "yoast_expiring_store",
];

const GOLDEN: &str = include_str!("../../tests/golden/tables.tsv");
const MANIFEST: &str = include_str!("../../hyscribe.ext.toml");
const COLLATE: &str = "DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_520_ci";
const TABLE: &str = "wp_yoast_migrations";

/// The golden's lines of `engine` whose first field is `kind`, unescaped.
fn lines(engine: &str, kind: &str) -> Vec<Vec<String>> {
    let prefix = format!("{engine}\t{kind}\t");
    let found = GOLDEN.lines().filter(|line| line.starts_with(&prefix));
    let fields = |line: &str| line.split('\t').skip(2).map(unescape).collect();
    found.map(fields).collect()
}

#[test]
fn the_statements_make_the_tables_yoast_makes_on_both_engines() {
    let (_, statements) = TABLES.split_once('\n').unwrap();
    for engine in ["mariadb", "mysql"] {
        assert_eq!(lines(engine, "statements"), [vec![statements.to_string()]]);
        let made = lines(engine, "delta");
        assert_eq!(made, lines(engine, "yoast"), "{engine}");
        let names: Vec<&str> = made.iter().map(|fields| fields[0].as_str()).collect();
        assert_eq!(names, OWN, "{engine}");
        let answers: Vec<Vec<String>> = OWN
            .iter()
            .map(|name| vec![format!("Created table wp_{name}")])
            .collect();
        assert_eq!(lines(engine, "answer"), answers, "{engine}");
        let migrated: Vec<Vec<String>> = MIGRATIONS
            .iter()
            .enumerate()
            .map(|(at, version)| vec![(at + 1).to_string(), version.to_string()])
            .collect();
        assert_eq!(lines(engine, "migrated"), migrated, "{engine}");
        let status = [vec![String::from("a:1:{s:7:\"version\";s:4:\"28.9\";}")]];
        assert_eq!(lines(engine, "status"), status, "{engine}");
    }
}

#[test]
fn the_manifest_owns_the_tables() {
    let own = OWN.map(|name| format!("\"{name}\"")).join(", ");
    assert!(MANIFEST.contains(&format!("own = [{own}]")));
    assert!(MANIFEST.contains(&format!("\"{STATUS}\"]")));
}

/// A fresh site whose `yoast_migrations` holds `versions`.
fn site(versions: &[&str]) -> Host<Yoast> {
    let host = Host::<Yoast>::new();
    host.state(|state| {
        state.prefix = "wp_".into();
        state.charset_collate = COLLATE.into();
        state.now = 1_800_000_000;
        let rows = versions.iter().map(|v| vec![Some(v.as_bytes().to_vec())]);
        let selected = (
            "SELECT".into(),
            vec!["version".into()],
            rows.collect(),
            0,
            0,
            None,
        );
        state.answers.push_back(Ok(selected));
        let columns = vec![
            ("id".into(), "int(11) unsigned".into(), None),
            (
                "version".into(),
                "varchar(191)".into(),
                Some("utf8mb4_unicode_520_ci".into()),
            ),
        ];
        state.columns.insert(TABLE.into(), columns);
    });
    host
}

fn with_status(host: &Host<Yoast>, json: &str) {
    host.state(|state| {
        let status = Value::Json(json.into());
        state.options.insert(STATUS.into(), status)
    });
}

/// Each statement's query and its text arguments.
fn statements(host: &Host<Yoast>) -> Vec<(String, Option<Vec<String>>)> {
    host.state(|state| {
        let pieces = state.statements.iter().map(|pieces| {
            assert_eq!(pieces.len(), 1);
            let (query, args) = &pieces[0];
            let args = args
                .as_ref()
                .map(|args| args.iter().map(|arg| arg.3.clone()).collect());
            (query.clone(), args)
        });
        pieces.collect()
    })
}

fn ran(host: &Host<Yoast>) -> bool {
    host.state(|state| !state.deltas.is_empty())
}

#[test]
fn activation_makes_the_tables_and_notes_every_migration() {
    let host = site(&[]);
    assert_eq!(host.activate(), Ok(()));
    let deltas = host.state(|state| state.deltas.clone());
    let expected = TABLES.split_once('\n').unwrap().1;
    let expected = expected
        .replace("{prefix}", "wp_")
        .replace("{charset_collate}", COLLATE);
    assert_eq!(deltas, [expected]);
    assert!(deltas[0].contains("UNIQUE KEY wp_yoast_migrations_version (version)"));
    let mut expected = vec![(
        "SELECT version FROM `wp_yoast_migrations`".to_string(),
        None,
    )];
    for version in MIGRATIONS {
        let insert = "INSERT INTO `wp_yoast_migrations` (`version`) VALUES (%s)";
        expected.push((insert.into(), Some(vec![version.to_string()])));
    }
    assert_eq!(statements(&host), expected);
    let status = host.state(|state| state.options.get(STATUS).cloned());
    assert_eq!(status, Some(Value::Json("{\"version\":\"28.9\"}".into())));
    assert_eq!(host.deactivate(), Ok(()));
    assert_eq!(host.uninstall(), Ok(()));
    assert!(host.state(|state| state.dropped.is_empty()));
}

#[test]
fn an_upgrade_runs_the_migrations_and_tables_already_current_get_only_the_status() {
    let host = site(&MIGRATIONS);
    assert_eq!(host.upgrade("28.8.0"), Ok(()));
    assert!(ran(&host));
    assert_eq!(statements(&host).len(), 1);
    assert!(host.state(|state| state.options.contains_key(STATUS)));
}

#[test]
fn a_current_status_or_a_fresh_lock_runs_nothing() {
    for status in [
        "{\"version\":\"28.9\"}",
        "{\"version\":\"29.0.1\"}",
        "{\"version\":\"0.0\",\"lock\":1799999500}",
        "{\"version\":\"0.0\",\"lock\":1799999400}",
    ] {
        let host = site(&[]);
        with_status(&host, status);
        assert_eq!(host.activate(), Ok(()), "{status}");
        assert!(!ran(&host), "{status}");
        assert!(statements(&host).is_empty(), "{status}");
    }
}

#[test]
fn a_status_without_a_version_or_with_a_stale_lock_runs() {
    for status in [
        "[]",
        "{\"version\":null}",
        "not json",
        "{\"version\":\"28.9\",\"lock\":1799999399}",
    ] {
        let host = site(&[]);
        with_status(&host, status);
        assert_eq!(host.activate(), Ok(()), "{status}");
        assert!(ran(&host), "{status}");
    }
    let host = site(&[]);
    host.state(|state| state.options.insert(STATUS.into(), Value::Text("".into())));
    assert_eq!(host.activate(), Ok(()));
    assert!(ran(&host));
}

#[test]
fn an_older_yoasts_tables_are_not_upgraded() {
    let host = site(&[]);
    with_status(&host, "{\"version\":\"20.0\"}");
    assert!(host.activate().unwrap_err().contains("older"));
    assert!(!ran(&host));
    let host = site(&MIGRATIONS[..20]);
    assert!(host.activate().unwrap_err().contains("older"));
    assert_eq!(statements(&host).len(), 1);
    assert!(!host.state(|state| state.options.contains_key(STATUS)));
}

#[test]
fn a_status_the_port_cannot_read_is_refused() {
    for status in [
        "{\"version\":28.9}",
        "{\"version\":\"28.9-RC1\"}",
        "{\"version\":\"20.0\",\"lock\":\"soon\"}",
        "{\"version\":\"20.0\",\"lock\":1.5}",
    ] {
        let host = site(&[]);
        with_status(&host, status);
        assert!(host.activate().unwrap_err().contains("status"), "{status}");
        assert!(!ran(&host), "{status}");
    }
}

#[test]
fn a_failed_statement_stops_the_migrations() {
    let host = site(&[]);
    host.state(|state| {
        let failed = ("SELECT".into(), vec![], vec![], 0, 0, Some("gone".into()));
        state.answers[0] = Ok(failed);
    });
    assert_eq!(host.activate(), Err("gone".into()));
    let host = site(&[]);
    host.state(|state| state.columns.clear());
    assert_eq!(host.activate(), Err("no table wp_yoast_migrations".into()));
    assert!(!host.state(|state| state.options.contains_key(STATUS)));
}

#[test]
fn a_host_call_that_fails_stops_the_migrations() {
    for call in [
        "options.get",
        "clock.time",
        "db.prefix",
        "db.charset-collate",
        "db.delta",
        "options.update",
    ] {
        let host = site(&[]);
        host.state(|state| state.fails.insert(call));
        assert!(host.activate().unwrap_err().contains(call), "{call}");
    }
}

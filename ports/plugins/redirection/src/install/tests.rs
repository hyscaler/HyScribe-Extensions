// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::SdkError;
use hyscribe_sdk::test::Host;

use super::*;
use crate::Redirection;
use crate::golden::{bytes, rows};

/// PHP's activation and install over MariaDB and MySQL,
/// `reference/activate.sh`.
const ACTIVATE: [&str; 2] = [
    include_str!("../../tests/golden/activate.tsv"),
    include_str!("../../tests/golden/activate-mysql.tsv"),
];

/// The statements `create_tables()` sends, `reference/schema-golden.php`.
const SCHEMA: &str = include_str!("../../tests/golden/schema.tsv");

const CHARSET: &str = "DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_520_ci";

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

fn answer(rows: &[&str]) -> Result<Answer, SdkError> {
    let rows = rows
        .iter()
        .map(|value| vec![Some(value.as_bytes().to_vec())])
        .collect();
    Ok((String::new(), vec!["x".into()], rows, 0, 0, None))
}

fn written(rows: u64, id: u64) -> Result<Answer, SdkError> {
    Ok(("INSERT".into(), Vec::new(), Vec::new(), rows, id, None))
}

fn site(host: &Host<Redirection>, groups: &str) {
    host.state(|state| {
        state.prefix = "wp_".into();
        state.charset_collate = CHARSET.into();
        state.now = 1_764_000_000;
        state.values.insert(
            "wp_hash".into(),
            Value::Text("0123456789abcdef0123456789abcdef".into()),
        );
        let text = |name: &str, kind: &str| {
            (
                name.into(),
                kind.into(),
                Some("utf8mb4_unicode_520_ci".into()),
            )
        };
        state.columns.insert(
            "wp_redirection_groups".into(),
            vec![
                text("name", "varchar(50)"),
                text("module_id", "int(11) unsigned"),
                text("position", "int(11) unsigned"),
            ],
        );
        state.answers.extend([
            answer(&[groups]),
            written(1, 1),
            written(1, 2),
            answer(&["1"]),
        ]);
    });
}

#[test]
fn sends_the_statements_php_sends() {
    let php = "DEFAULT CHARACTER SET utf8mb4 COLLATE=utf8mb4_unicode_520_ci";
    let ours = tables("wp_", php);
    let golden: Vec<Vec<u8>> = rows(SCHEMA).map(|row| bytes(row[1])).collect();
    let ours: Vec<&[u8]> = ours.iter().map(|sql| sql.as_bytes()).collect();
    assert_eq!(ours, golden);
    assert_eq!(squeeze("a  b\tc \t"), "ab\tc");
    assert_eq!(squeeze("a "), "a ");
}

#[test]
fn activates_as_php() {
    for golden in ACTIVATE {
        let host = Host::<Redirection>::new();
        site(&host, "0");
        host.activate().unwrap();
        let option = rows(golden).find(|row| row[0] == "option").unwrap();
        host.state(|state| {
            assert_eq!(state.deltas, [tables("wp_", CHARSET).join(";\n")]);
            let expected = option[1].replace("\"TOKEN\"", "\"0123456789abcdef0123456789abcdef\"");
            assert_eq!(state.options[NAME], Value::Json(expected));
            let inserts: Vec<_> = state
                .statements
                .iter()
                .filter(|s| s[0].0.starts_with("INSERT"))
                .collect();
            assert_eq!(inserts.len(), 2);
            assert!(
                inserts[0][0]
                    .0
                    .contains("`wp_redirection_groups` (`name`, `module_id`, `position`)")
            );
        });
        let groups: Vec<&str> = rows(golden)
            .filter(|row| row[0] == "group")
            .map(|row| row[1])
            .collect();
        assert!(
            groups[0].contains(r#""name":"Redirections""#)
                && groups[1].contains(r#""name":"Modified Posts""#)
        );
        assert_eq!(rows(golden).find(|row| row[0] == "cron").unwrap()[1], "0");
    }
}

#[test]
fn keeps_saved_options_and_groups() {
    let host = Host::<Redirection>::new();
    site(&host, "2");
    host.state(|state| {
        state.options.insert(NAME.into(), Value::Json("{}".into()));
    });
    host.activate().unwrap();
    host.state(|state| {
        assert_eq!(state.options[NAME], Value::Json("{}".into()));
        assert_eq!(state.statements.len(), 1);
    });
}

#[test]
fn stops_at_the_first_failure() {
    let calls = [
        "cron.unschedule",
        "db.prefix",
        "db.charset-collate",
        "db.delta",
        "options.get",
        "clock.time",
        "context.get",
        "options.update",
    ];
    for call in calls {
        let host = Host::<Redirection>::new();
        site(&host, "0");
        host.state(|state| {
            state.fails.insert(call);
        });
        assert!(host.activate().is_err(), "{call}");
        host.state(|state| assert!(!state.options.contains_key(NAME)));
    }
    let host = Host::<Redirection>::new();
    site(&host, "0");
    host.state(|state| {
        state.columns.clear();
    });
    assert!(host.activate().is_err());
}

#[test]
fn uninstalls_as_php() {
    let host = Host::<Redirection>::new();
    host.state(|state| {
        for name in REMOVED_OPTIONS {
            state.options.insert(name.into(), Value::Text("x".into()));
        }
    });
    host.uninstall().unwrap();
    host.state(|state| {
        assert_eq!(
            state.dropped,
            [
                "redirection_items",
                "redirection_logs",
                "redirection_groups",
                "redirection_404"
            ]
        );
        assert!(state.options.is_empty());
    });
    for call in ["db.drop-table", "options.delete"] {
        let host = Host::<Redirection>::new();
        host.state(|state| {
            state.fails.insert(call);
        });
        assert!(host.uninstall().is_err());
    }
}

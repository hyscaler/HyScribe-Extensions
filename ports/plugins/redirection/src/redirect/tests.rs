// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{bytes, escape, rows};
use crate::options;
use crate::url::{match_url, match_url_with_params};

/// PHP's decisions, `reference/decide-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/decide.tsv");

fn field(row: &Value, name: &str) -> Option<Vec<u8>> {
    row[name].as_str().map(|text| text.as_bytes().to_vec())
}

fn stored(variant: &str) -> Option<Value> {
    let json = match variant {
        "fresh" => return None,
        "saved" => {
            r#"{"flag_case":false,"flag_trailing":false,"flag_query":"exact","flag_regex":false}"#
        }
        "ignore" => r#"{"flag_case":true,"flag_trailing":false,"flag_query":"ignore"}"#,
        _ => r#"{"flag_case":false,"flag_trailing":true,"flag_query":"pass","flag_regex":true}"#,
    };
    Some(serde_json::from_str(json).unwrap())
}

#[test]
fn decides_as_php() {
    let mut table: Vec<(Vec<u8>, Row)> = Vec::new();
    let mut decided = 0;
    for cells in rows(GOLDEN) {
        if cells[0] == "rows" {
            let json: Value = serde_json::from_slice(&bytes(cells[2])).unwrap();
            let row = Row {
                id: field(&json, "id"),
                url: field(&json, "url"),
                match_data: field(&json, "match_data"),
                regex: field(&json, "regex"),
                position: field(&json, "position"),
                status: field(&json, "status"),
                action_type: field(&json, "action_type"),
                action_code: field(&json, "action_code"),
                action_data: field(&json, "action_data"),
                match_type: field(&json, "match_type"),
            };
            table.push((field(&json, "match_url").unwrap(), row));
            continue;
        }
        let options = options::flags(stored(cells[0]).as_ref());
        let (rest, url) = (bytes(cells[1]), bytes(cells[2]));
        // The items query: the request's match URLs, case blind, or a regex.
        let request = Request::new(&url);
        let without = match_url(&request.decoded);
        let with = match_url_with_params(&request.decoded).unwrap();
        let found: Vec<Row> = table
            .iter()
            .filter(|(match_url, row)| {
                row.status.as_deref() == Some(b"enabled")
                    && (match_url.eq_ignore_ascii_case(&without)
                        || match_url.eq_ignore_ascii_case(&with)
                        || match_url == b"regex")
            })
            .map(|(_, row)| row.clone())
            .collect();
        let ours = match decide(&url, &rest, &found, &options).unwrap() {
            None => "-".to_string(),
            Some(decision) => {
                let action = format!("{:?}", decision.action).to_lowercase();
                let target = decision
                    .target
                    .map_or("\\N".to_string(), |target| escape(&target));
                format!("{} {action} {} {target}", decision.id, decision.code)
            }
        };
        assert_eq!(ours, cells[3], "{cells:?}");
        decided += 1;
    }
    assert!(decided > 3700);
}

#[test]
fn leaves_other_match_types_unanswered() {
    let row = Row {
        url: Some(b"/a".to_vec()),
        status: Some(b"enabled".to_vec()),
        action_type: Some(b"url".to_vec()),
        action_data: Some(b"/b".to_vec()),
        match_type: Some(b"Referrer".to_vec()),
        ..Row::default()
    };
    let options = options::flags(None);
    assert_eq!(
        decide(b"/a", b"", std::slice::from_ref(&row), &options),
        Err(Unsupported)
    );
    assert_eq!(decide(b"/c", b"", &[row], &options), Ok(None));
}

fn row(url: &str, regex: bool, target: &str, match_data: &str) -> Row {
    Row {
        id: Some(b"1".to_vec()),
        url: Some(url.as_bytes().to_vec()),
        regex: Some(if regex { b"1".to_vec() } else { b"0".to_vec() }),
        match_data: Some(match_data.as_bytes().to_vec()),
        status: Some(b"enabled".to_vec()),
        action_type: Some(b"url".to_vec()),
        action_code: Some(b"301".to_vec()),
        action_data: Some(target.as_bytes().to_vec()),
        ..Row::default()
    }
}

#[test]
fn answers_only_what_it_runs() {
    let options = options::flags(None);
    let regex = r#"{"source":{"flag_regex":true}}"#;
    let lookahead = row("(?=a)", true, "/b", regex);
    assert_eq!(decide(b"/a", b"", &[lookahead], &options), Err(Unsupported));
    let pass = r#"{"source":{"flag_query":"pass"}}"#;
    let fragment = row("/a", false, "page#x", pass);
    assert_eq!(
        decide(b"/a?b=1", b"", &[fragment], &options),
        Err(Unsupported)
    );
    let disabled = Row {
        status: Some(b"disabled".to_vec()),
        ..row("/a", false, "/b", "")
    };
    assert_eq!(decide(b"/a", b"", &[disabled], &options), Ok(None));
    let untyped = Row {
        action_type: None,
        ..row("/a", false, "/b", "")
    };
    let decided = decide(b"/a", b"", &[untyped], &options).unwrap().unwrap();
    assert_eq!((decided.action, decided.target), (Action::Nothing, None));
    let deep = row(
        "/a",
        false,
        "/b",
        &format!("{}{}", "[".repeat(200), "]".repeat(200)),
    );
    assert_eq!(decide(b"/a", b"", &[deep], &options), Err(Unsupported));
}

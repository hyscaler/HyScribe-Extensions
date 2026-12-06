// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{bytes, rows as cells};

/// PHP's CSV import, `reference/csv-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/csv.tsv");

fn fields(cell: &str) -> Vec<Vec<u8>> {
    if cell == "\\N" {
        return vec![Vec::new()];
    }
    cell.split(' ').map(bytes).collect()
}

#[test]
fn imports_as_php() {
    let mut file = Vec::new();
    let mut expected: Vec<Vec<Vec<u8>>> = Vec::new();
    let mut items = Vec::new();
    let (mut files, mut found) = (0, 0);
    for row in cells(GOLDEN) {
        match row[0] {
            "file" => {
                file = bytes(row[2]);
                files += 1;
            }
            "row" => expected.push(fields(row[3])),
            "item" => items.push((row[3] != "F").then(|| Item {
                url: bytes(row[3]),
                target: bytes(row[4]),
                regex: row[5] == "1",
                action_type: if row[6] == "error" { "error" } else { "url" },
                action_code: row[7].parse().unwrap(),
            })),
            _ => {
                let read = rows(&file, row[2].as_bytes()[0]);
                assert_eq!(
                    read,
                    expected,
                    "{:?} {row:?}",
                    String::from_utf8_lossy(&file)
                );
                let parsed: Vec<Option<Item>> = read.iter().map(|r| parse_row(r)).collect();
                assert_eq!(parsed, items, "{row:?}");
                let valid = parsed.into_iter().flatten().filter(is_valid).count();
                assert_eq!(valid.to_string(), row[3], "{row:?}");
                found += valid;
                expected.clear();
                items.clear();
            }
        }
    }
    assert!(files > 1200 && found > 400, "{files} {found}");
}

#[test]
fn tries_each_separator() {
    let item = |url: &[u8], target: &[u8]| Item {
        url: url.to_vec(),
        target: target.to_vec(),
        regex: false,
        action_type: "url",
        action_code: 301,
    };
    assert_eq!(import(b"/a,/b\n/c;/d\n"), vec![item(b"/a", b"/b")]);
    assert_eq!(import(b"/c;/d\n/e|/f\n"), vec![item(b"/c", b"/d")]);
    assert_eq!(import(b"/e|/f\n"), vec![item(b"/e", b"/f")]);
    assert_eq!(import(b"/a,/a\n"), Vec::new());
}

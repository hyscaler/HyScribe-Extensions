// SPDX-License-Identifier: AGPL-3.0-or-later

//! The ports checked against what PHP answered (`reference/php-golden.php`).

use super::*;

const GOLDEN: &str = include_str!("../../tests/golden/php.tsv");

fn lines(kind: &str) -> Vec<Vec<String>> {
    GOLDEN
        .lines()
        .map(|l| {
            l.split('\t')
                .map(|f| f.replace("\\\\", "\\"))
                .collect::<Vec<_>>()
        })
        .filter(|f| f[0] == kind)
        .collect()
}

#[test]
fn rounding_matches_php() {
    let rows = lines("round");
    assert!(rows.len() > 100);
    for row in rows {
        let value: f64 = row[1].parse().unwrap();
        let expected: f64 = row[2].parse().unwrap();
        assert_eq!(round1(value), expected, "round({value}, 1)");
        assert_eq!(number_format1(value), row[3], "number_format({value}, 1)");
    }
}

#[test]
fn rounding_leaves_what_it_cannot_round() {
    assert!(round1(f64::NAN).is_nan());
    assert_eq!(round1(f64::INFINITY), f64::INFINITY);
    assert_eq!(round1(1e20), 1e20);
    assert_eq!(round1(0.0), 0.0);
    assert_eq!(round1(0.04), 0.0);
    assert_eq!(round1(0.06), 0.1);
    assert_eq!(round1(-0.06), -0.1);
}

#[test]
fn dates_match_php() {
    let rows = lines("date");
    assert!(rows.len() > 200);
    for row in rows {
        let time: i64 = row[2].parse().unwrap();
        assert_eq!(
            gmdate(&row[1], time).unwrap(),
            row[3],
            "{} of {time}",
            row[1]
        );
    }
}

#[test]
fn a_date_format_character_it_cannot_give_is_refused() {
    for c in ['B', 'o', 'u', 'v', 'W'] {
        assert!(gmdate(&c.to_string(), 0).is_err());
    }
    assert_eq!(gmdate("a\\", 0).unwrap(), "am");
    assert_eq!(gmdate("\\", 0).unwrap(), "");
}

#[test]
fn mysql_dates_match_php() {
    let rows = lines("mysql");
    assert!(rows.len() > 15);
    for row in rows {
        let text = row[1].replace("\\t", "\t");
        assert_eq!(mysql_timestamp(&text).to_string(), row[2], "{text:?}");
    }
}

#[test]
fn strrpos_matches_php() {
    let rows = lines("strrpos");
    assert!(rows.len() > 30);
    for row in rows {
        let found = strrpos(&row[1], '-', row[2].parse().unwrap());
        let shown = found.map_or("false".to_string(), |at| at.to_string());
        let expected = if row[3] == "error" { "false" } else { &row[3] };
        assert_eq!(shown, expected, "{} {}", row[1], row[2]);
    }
}

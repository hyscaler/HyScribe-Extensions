// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::tests::TestWp;
use alloc::string::ToString;
use alloc::vec;

/// PHP's answers, `reference/text-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/text.tsv");

fn unhex(hex: &str) -> String {
    let bytes: Vec<u8> = (0..hex.len())
        .step_by(2)
        .map(|at| u8::from_str_radix(hex.get(at..at + 2).unwrap(), 16).unwrap())
        .collect();
    String::from_utf8(bytes).unwrap()
}

#[test]
fn the_helpers_answer_as_yoast_does() {
    let mut checked = 0;
    for line in GOLDEN.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        let (input, expected) = (unhex(fields[1]), unhex(fields[2]));
        let answer = match fields[0] {
            "smart_strip_tags" => smart_strip_tags(&input, &TestWp),
            "standardize_whitespace" => standardize_whitespace(&input),
            "str_word_count" => str_word_count(&input).to_string(),
            _ => match article_word_count(&input, "Title", &TestWp) {
                Ok(words) => words.to_string(),
                Err(why) => {
                    assert!(why.contains("Cyrillic"), "{input:?}");
                    continue;
                }
            },
        };
        assert_eq!(answer, expected, "{}({input:?})", fields[0]);
        checked += 1;
    }
    assert_eq!(checked, GOLDEN.lines().count() - 2);
}

#[test]
fn variables_are_found_as_yoast_s_pattern_finds_them() {
    assert_eq!(variables("%%a%% %%b%%%c%% d"), vec!["a", "b"]);
    assert_eq!(variables("%%%x%%"), vec!["x"]);
    assert_eq!(variables("%%x%%single%% %%y"), vec!["x%%single"]);
    assert_eq!(variables("%%x%%SINGLE%y%%"), vec!["x%%SINGLE"]);
    assert_eq!(variables("%%x%%single"), vec!["x"]);
    assert_eq!(variables("%%é%"), vec!["é"]);
    assert!(variables("%% %").len() == 1 && variables("100%%").is_empty());
}

fn lookup(name: &str) -> Result<Option<String>, String> {
    match name {
        "a" => Ok(Some("A".into())),
        "sep" => Ok(Some("-".into())),
        "none" => Ok(None),
        other => Err(other.to_string()),
    }
}

#[test]
fn templates_are_replaced_and_cleaned_as_yoast_does() {
    let wp = TestWp;
    assert_eq!(
        replace(" <b>plain</b>  text ", lookup, &wp),
        Ok("plain text".into())
    );
    assert_eq!(
        replace("%%a%% %%none%% %%sep%% %%a%%", lookup, &wp),
        Ok("A - A".into())
    );
    assert_eq!(
        replace("%%a%% %%sep%% %%none%% %%sep%%\t%%sep%%", lookup, &wp),
        Ok("A -".into())
    );
    assert_eq!(replace("%%none%%%%a%%", lookup, &wp), Ok("A".into()));
    assert_eq!(replace("%%other%%", lookup, &wp), Err("other".into()));
    let empty_sep = |name: &str| Ok(Some(if name == "sep" { "" } else { "x" }.into()));
    assert_eq!(
        replace("%%sep%%%%sep%% %%a%%", empty_sep, &wp),
        Ok("x".into())
    );
}

#[test]
fn reading_time_rounds_as_php_rounds() {
    let words = |n: usize| vec!["word"; n].join(" ");
    let wp = TestWp;
    assert_eq!(reading_minutes(&words(99), &wp), 0);
    assert_eq!(reading_minutes(&words(100), &wp), 1);
    assert_eq!(reading_minutes(&format!("<p>{}</p>", words(300)), &wp), 2);
}

#[test]
fn tag_patterns_match_as_php_s() {
    let wp = TestWp;
    assert_eq!(smart_strip_tags("a<br   >abc", &wp), "a abc");
    assert_eq!(smart_strip_tags("a</hx>b</h1x>c", &wp), "abc");
    assert_eq!(article_word_count("<pre>abc</pre>defg hij", "", &wp), Ok(2));
    let sep = |name: &str| Ok(Some(if name == "sep" { "--" } else { "x" }.into()));
    assert_eq!(replace("abcd-- %%sep%%w", sep, &wp), Ok("abcd--w".into()));
}

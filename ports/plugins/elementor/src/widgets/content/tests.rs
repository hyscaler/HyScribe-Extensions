// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn html_classes_lose_escapes_and_other_characters() {
    assert_eq!(sanitize_html_class("Section 1! %20x%2"), "Section1x2");
    assert_eq!(sanitize_html_class("a%zz_b-c%4"), "azz_b-c4");
    assert_eq!(sanitize_html_class("é%C3%A9"), "");
}

#[test]
fn words_start_upper_cased_after_white_space() {
    assert_eq!(
        ucwords("x-twitter linkedin\tin\nfoo é"),
        "X-twitter Linkedin\tIn\nFoo é"
    );
}

#[test]
fn values_of_more_than_two_decimals_are_refused_rather_than_rounded() {
    for value in [3.5, 2.25, 4.0, -1.5, 1e300] {
        assert_eq!(round_2(value), Ok(value), "{value}");
    }
    for value in [1.005, 0.0001, 2.345] {
        assert!(round_2(value).is_err(), "{value}");
    }
}

#[test]
fn rating_scales_past_a_hundred_are_refused() {
    assert_eq!(scale(&Value::from("100.9")), Ok(100.0));
    assert_eq!(
        scale(&Value::Int(101)).unwrap_err().0,
        "a rating scale past 100"
    );
}

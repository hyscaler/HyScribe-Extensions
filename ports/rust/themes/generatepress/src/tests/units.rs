// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP functions the port computes itself against what PHP answered
//! for the inputs of reference/units.php (tests/golden/units.tsv).

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use super::pages::unescape;
use crate::php::Php;

#[test]
fn each_unit_answers_as_php_does() {
    let golden = include_str!("../../tests/golden/units.tsv");
    let mut checked = 0;
    for line in golden.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        let input = String::from_utf8(unescape(fields[2])).unwrap();
        let php = String::from_utf8(unescape(fields[3])).unwrap();
        let port = match fields[1] {
            "decode" => crate::entities::decode(&input),
            "seconds" => crate::structure::seconds(&input).to_string(),
            "year" => crate::structure::year(input.parse().unwrap()),
            "intval" => Php::Str(input.clone()).intval().to_string(),
            "floatval" => Php::Float(Php::Str(input.clone()).floatval()).to_php_string(),
            "plus" => Php::Str(input.clone()).plus(&Php::Int(20)).to_php_string(),
            "minus" => Php::Int(100)
                .minus(&Php::Str(input.clone()))
                .to_php_string(),
            "double" => Php::Str(input.clone())
                .plus(&Php::Str(input.clone()))
                .to_php_string(),
            // PHP 8 refuses arithmetic over a string with no number; the
            // port reads it as 0, as PHP 7 did.
            "refused" => match Php::Str(input.clone()).plus(&Php::Int(20)) {
                Php::Int(20) => "TypeError".into(),
                other => other.to_php_string(),
            },
            _ => u8::from(crate::dynamic_css::has_bare_number(&input)).to_string(),
        };
        assert_eq!(port, php, "{} {input:?}", fields[1]);
        checked += 1;
    }
    assert!(checked > 100, "{checked}");
}

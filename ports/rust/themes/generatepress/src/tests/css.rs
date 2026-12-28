// SPDX-License-Identifier: AGPL-3.0-or-later

//! The dynamic CSS PHP WordPress 7.2 printed with GeneratePress 3.6.1 for
//! the drawn cases of reference/css.php (tests/golden/css.tsv) against the
//! port's, each case's filters answering as the closures PHP added.

use alloc::string::String;
use alloc::vec::Vec;

use crate::dynamic_css::{self, Filters, Page};
use crate::php::Php;
use crate::settings::Settings;

/// The filters of a case: the last one added to a hook answers it.
struct Added(Vec<(String, Php)>);

impl Filters for Added {
    fn value(&self, hook: &str, value: Php) -> Php {
        let found = self.0.iter().rev().find(|(name, _)| name == hook);
        found.map_or(value, |(_, answer)| answer.clone())
    }
}

/// A case of the golden and the CSS PHP printed for it.
fn cases() -> Vec<(Php, String)> {
    let golden = include_str!("../../tests/golden/css.tsv");
    golden
        .lines()
        .map(|line| {
            let fields: Vec<&str> = line.split('\t').collect();
            assert_eq!(fields[0], "css");
            let case = Php::from_json(&crate::json::parse(fields[1]).unwrap());
            let css = String::from_utf8(super::pages::unescape(fields[2])).unwrap();
            (case, css)
        })
        .collect()
}

/// The port's CSS for a case, as `generate_enqueue_dynamic_css()` adds it.
fn port(case: &Php) -> String {
    let filters = Added(
        case.key("filters")
            .members()
            .into_iter()
            .map(|(_, pair)| (pair.key("0").to_php_string(), pair.key("1")))
            .collect(),
    );
    let o = Settings {
        stored: case.key("settings"),
        spacing: case.key("spacing"),
        rtl: case.key("rtl").truthy(),
        color_names: Some(
            ["Contrast", "Contrast %s", "Base", "Base %s", "Accent"].map(String::from),
        ),
        font_categories: case
            .key("mods")
            .members()
            .into_iter()
            .map(|(name, value)| (name, value.to_php_string()))
            .collect(),
    };
    let location = filters.text(
        "generate_navigation_location",
        &o.text("nav_position_setting"),
    );
    let floats = location == "nav-float-right" || location == "nav-float-left";
    let page = Page {
        layout: case.key("layout").to_php_string(),
        inline_toggle: filters.on("generate_has_inline_mobile_toggle", o.flexbox() && floats),
        location,
    };
    let css =
        dynamic_css::dynamic(&o, &page, &filters) + &dynamic_css::no_cache(&o, &page, &filters);
    css.trim().into()
}

#[test]
fn the_dynamic_css_of_every_case_is_php_s() {
    let cases = cases();
    assert!(cases.len() > 350, "{}", cases.len());
    for (case, php) in cases {
        assert_eq!(port(&case), php, "{}", crate::site::to_json(&case));
    }
}

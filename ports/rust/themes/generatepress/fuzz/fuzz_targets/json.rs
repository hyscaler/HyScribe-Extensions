// SPDX-License-Identifier: AGPL-3.0-or-later

//! The stored `generate_settings` and `generate_spacing_settings` options
//! are read as JSON of any shape and depth, and GeneratePress's dynamic CSS
//! of them ends without panicking.

#![no_main]

use hyscribe_sdk::Value;
use hyscribe_theme_generatepress::dynamic_css::{self, Filters, Page};
use hyscribe_theme_generatepress::php::Php;
use hyscribe_theme_generatepress::settings::Settings;
use libfuzzer_sys::fuzz_target;

/// No filter changes a value.
struct Unfiltered;

impl Filters for Unfiltered {
    fn value(&self, _: &str, value: Php) -> Php {
        value
    }
}

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let (main, spacing) = text.split_once('\u{0}').unwrap_or((&text, ""));
    let stored = Php::from_value(&Value::Json(main.into()));
    let _ = stored.to_php_string();
    let settings = Settings {
        stored,
        spacing: Php::from_value(&Value::Json(spacing.into())),
        rtl: data.first().is_some_and(|b| b & 1 == 1),
        ..Settings::default()
    };
    let page = Page::default();
    let _ = dynamic_css::dynamic(&settings, &page, &Unfiltered);
    let _ = dynamic_css::no_cache(&settings, &page, &Unfiltered);
});

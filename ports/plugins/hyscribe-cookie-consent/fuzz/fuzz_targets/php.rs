// SPDX-License-Identifier: AGPL-3.0-or-later

//! Text through the PHP and WordPress functions the plugin repeats: no
//! panic.

#![no_main]

use hyscribe_plugin_cookie_consent::json::Json;
use hyscribe_plugin_cookie_consent::php::{self, Wp};
use libfuzzer_sys::fuzz_target;

struct Plain;

impl Wp for Plain {
    fn strip_tags(&self, text: &str) -> String {
        let mut out = String::new();
        let mut inside = false;
        for c in text.chars() {
            match (inside, c) {
                (false, '<') => inside = true,
                (true, '>') => inside = false,
                (false, c) => out.push(c),
                (true, _) => {}
            }
        }
        out
    }

    fn esc_url(&self, url: &str) -> String {
        String::from(url)
    }
}

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    let _ = php::kses(text);
    let _ = php::sanitize_text_field(&Plain, text);
    let _ = php::sanitize_textarea_field(&Plain, text);
    let value = Json::Str(String::from(text));
    let _ = php::sanitize_text(&Plain, &value);
    let _ = php::sanitize_bool(&value);
    let _ = php::sanitize_color(&Plain, &value);
    let _ = php::sanitize_hex_color(text);
    let _ = php::stripslashes(text);
    let _ = php::absint(&value);
    let _ = php::html_entity_decode(text);
    let _ = php::sanitize_title(text);
});

// SPDX-License-Identifier: AGPL-3.0-or-later

//! Markup through the shortcode expander of a default banner: no panic in
//! the tag and attribute scanner.

#![no_main]

use hyscribe_plugin_cookie_consent::banner::Banner;
use hyscribe_plugin_cookie_consent::json::Json;
use hyscribe_plugin_cookie_consent::php::Wp;
use hyscribe_plugin_cookie_consent::settings::Settings;
use hyscribe_plugin_cookie_consent::shortcodes::Shortcodes;
use libfuzzer_sys::fuzz_target;

struct Plain;

impl Wp for Plain {
    fn strip_tags(&self, text: &str) -> String {
        String::from(text)
    }

    fn esc_url(&self, url: &str) -> String {
        String::from(url)
    }
}

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    let banner = Banner::read(&Plain, &Settings(None), true, None, None, "en");
    let config = banner.settings.get("config").cloned().unwrap_or(Json::Null);
    let codes = Shortcodes::new(&Plain, "6.2.0", banner.contents(&Plain), config, "gdpr");
    let _ = codes.expand(text);
});

// SPDX-License-Identifier: AGPL-3.0-or-later

//! Any `_elementor_data` is read, rendered and its CSS built without
//! panicking, within the parser's bounds: the JSON parser, the element
//! tree, the settings and conditions, the rules and the markup.

#![no_main]

use hyscribe_plugin_elementor::{Globals, Site, Wp, json, render};
use libfuzzer_sys::fuzz_target;

/// WordPress's calls answered with the text as given.
struct Same;

impl Wp for Same {
    fn esc_attr(&self, text: &str) -> String {
        text.into()
    }
    fn esc_url(&self, url: &str, _: bool) -> String {
        url.into()
    }
    fn kses_post(&self, text: &str) -> String {
        text.into()
    }
    fn parse_text_editor(&self, text: &str) -> String {
        text.into()
    }
    fn do_shortcode(&self, text: &str) -> String {
        text.into()
    }
    fn do_blocks(&self, text: &str) -> String {
        text.into()
    }
}

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    if let Ok(value) = json::decode(&text) {
        let _ = json::encode(&value);
    }
    let globals = Globals::default_kit();
    let site = Site {
        post_id: 5,
        template_type: "wp-page",
        version: "4.4.2",
        page_settings: false,
        assets_url: "http://x.test/assets/",
        globals: &globals,
    };
    let _ = render(&text, &site, &Same);
});

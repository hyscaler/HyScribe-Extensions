// SPDX-License-Identifier: AGPL-3.0-or-later

//! Any `_elementor_data` is read, rendered and its CSS built without
//! panicking, within the parser's bounds: the JSON parser, the element
//! tree, the settings, repeaters and conditions, the rules and every
//! widget's markup.

#![no_main]

use hyscribe_plugin_page_builder::{Globals, Site, Wp, json, render};
use libfuzzer_sys::fuzz_target;

/// WordPress's calls answered with the text as given.
struct Same;

impl Wp for Same {
    fn esc_attr(&self, text: &str) -> String {
        text.into()
    }
    fn esc_html(&self, text: &str) -> String {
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
    fn shortcode(&self, text: &str) -> String {
        text.into()
    }
    fn strip_all_tags(&self, text: &str) -> String {
        text.into()
    }
    fn do_blocks(&self, text: &str) -> String {
        text.into()
    }
    fn wp_get_attachment_url(&self, _: u64) -> Option<String> {
        None
    }
    fn wp_get_attachment_image_src(&self, _: u64, _: &str) -> Option<String> {
        None
    }
    fn get_post_field(&self, _: &str, _: u64) -> Option<String> {
        None
    }
    fn get_post_meta(&self, _: u64, _: &str) -> String {
        String::new()
    }
    fn dynamic_sidebar(&self, _: &str) -> String {
        String::new()
    }
    fn do_shortcode_linked(&self, text: &str, _: &mut dyn FnMut(&str, u64) -> String) -> String {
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
        maps_key: "",
        singular: true,
    };
    let _ = render(&text, &site, &Same);
});

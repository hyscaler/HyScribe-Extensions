// SPDX-License-Identifier: AGPL-3.0-or-later

//! The admin screens read any request URL without panicking; their markup
//! goes through the host's `wp_kses()`, which the host fuzzes.

#![no_main]

use hyscribe_plugin_contact_forms::admin::list::{Listed, page};
use hyscribe_plugin_contact_forms::admin::{Kses, Site};
use hyscribe_plugin_contact_forms::services::Services;
use libfuzzer_sys::fuzz_target;

struct Fuzzed(String);

impl Site for Fuzzed {
    fn can(&self, _: &str, _: Option<u64>) -> bool {
        true
    }
    fn nonce(&self, _: &str) -> String {
        "0123456789".into()
    }
    fn page_url(&self, slug: &str) -> String {
        format!("http://site.test/hs-admin/admin?page={slug}")
    }
    fn request_uri(&self) -> String {
        self.0.clone()
    }
    fn origin(&self) -> String {
        "http://site.test".into()
    }
    fn arg(&self, _: &str) -> Option<String> {
        None
    }
    fn get(&self) -> String {
        "[]".into()
    }
    fn post(&self) -> String {
        "[]".into()
    }
    fn verify_nonce(&self, _: &str, _: &str) -> bool {
        false
    }
    fn strip_all_tags(&self, text: &str) -> Result<String, String> {
        Ok(text.into())
    }
    fn kses(&self, html: &str, _: Kses) -> Result<String, String> {
        Ok(html.into())
    }
    fn locale(&self) -> String {
        "en_US".into()
    }
    fn bulk_validate(&self) -> (String, u64) {
        (String::new(), 0)
    }
    fn editor_panels(&self, panels: String, _: String) -> String {
        panels
    }
    fn tag_generators(&self, generators: String, _: String) -> String {
        generators
    }
    fn admin_footer(&self, _: String) -> String {
        String::new()
    }
    fn copy(&self, new: String, _: String) -> String {
        new
    }
    fn services(&self) -> Services {
        Services::default()
    }
}

fuzz_target!(|data: &[u8]| {
    let uri = String::from_utf8_lossy(data);
    let listed = Listed {
        rows: Vec::new(),
        total: 3,
    };
    let _ = page(&Fuzzed(uri.into()), &listed, 1);
});

// SPDX-License-Identifier: AGPL-3.0-or-later

//! The admin screens read any request URL and any markup through their
//! `wp_kses()`, and the configuration validator any form, without
//! panicking: the first line of the input is the request's URL and the
//! form's template, the rest markup and the mail's fields.

#![no_main]

use hyscribe_plugin_contact_form_7::admin::Site;
use hyscribe_plugin_contact_form_7::admin::kses::kses;
use hyscribe_plugin_contact_form_7::admin::list::{Listed, page};
use hyscribe_plugin_contact_form_7::admin::validator::validate_text;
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
    fn strip_all_tags(&self, text: &str, _: bool) -> Result<String, String> {
        Ok(text.into())
    }
    fn locale(&self) -> String {
        "en_US".into()
    }
    fn bulk_validate(&self) -> (String, u64) {
        (String::new(), 0)
    }
    fn method(&self) -> String {
        "GET".into()
    }
    fn site(&self) -> [String; 2] {
        ["admin@site.test".into(), "http://site.test".into()]
    }
    fn captcha(&self) -> bool {
        false
    }
    fn rest_url(&self, path: &str) -> Result<String, String> {
        Ok(format!("http://site.test/wp-json/{path}"))
    }
}

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data);
    let (uri, markup) = text.split_once('\n').unwrap_or((&text, ""));
    let listed = Listed {
        rows: Vec::new(),
        total: 3,
    };
    let _ = page(&Fuzzed(uri.into()), &listed, 1);
    let _ = kses(markup);
    let _ = validate_text(uri, markup);
});

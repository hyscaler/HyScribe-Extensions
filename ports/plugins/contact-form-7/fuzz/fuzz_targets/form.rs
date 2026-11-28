// SPDX-License-Identifier: AGPL-3.0-or-later

//! A form prints from any template, through the scanner, `wpcf7_autop()`
//! and the form-tags' markup, without panicking.

#![no_main]

use std::collections::BTreeMap;

use hyscribe_plugin_contact_form_7::form::{ContactForm, Page, form_html};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let form = ContactForm {
        id: 1,
        locale: "en_US".into(),
        form: String::from_utf8_lossy(data).into_owned(),
        additional_settings: String::new(),
    };
    let page = Page {
        request_uri: "/".into(),
        home: "http://site.test".into(),
        html_type: "text/html".into(),
        in_loop: None,
        count: 1,
    };
    let _ = form_html(&form, &BTreeMap::new(), &page);
});

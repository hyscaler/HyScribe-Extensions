// SPDX-License-Identifier: AGPL-3.0-or-later

//! A submission's fields and a form-tag's options as a visitor and an
//! editor send them: the casts, the option matching and the spam check
//! never panic.

#![no_main]

use hyscribe_plugin_cf7_honeypot::php::{Val, intval, sanitize_html_class};
use hyscribe_plugin_cf7_honeypot::spam::check;
use hyscribe_plugin_cf7_honeypot::tag::{Pattern, Tag};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    let _ = (intval(text), sanitize_html_class(text));
    let tag = Tag {
        kind: "honeypot".into(),
        name: "hp".into(),
        options: text.split(' ').map(String::from).collect(),
        values: Vec::new(),
    };
    let _ = (tag.option("id", Pattern::Id), tag.class_option(text));
    let post = Val::map(Vec::from([
        ("hp", Val::str(text)),
        ("hp-time-start", Val::str(text)),
        ("hp-time-check", Val::str(text)),
    ]));
    let form = r#"{"form_tags":[{"type":"honeypot","name":"hp","options":["timecheck_enabled:true"]}]}"#;
    let form = Val::parse_json(form).unwrap_or(Val::Null);
    let _ = check(&form, &post, &Val::Null, intval(text));
});

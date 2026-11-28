// SPDX-License-Identifier: AGPL-3.0-or-later

//! Contact Form 7 6.2.6 ported to HyScribe (ADR 0022): the
//! `wpcf7_contact_form` post type, the form-tag scanner and the
//! `[contact-form-7]` shortcode's lookup and form markup, and its styles
//! and scripts, and the feedback route's checks. Its admin
//! screens, the default form it saves on activation and the modules for
//! files, quizzes, CAPTCHAs and the services it talks to are not ported.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{Plugin, SdkError, Value, content, hooks, rest as routes, shortcodes};

mod assets;
mod escape;
pub mod form;
pub mod form_tag;
mod formatter;
mod rest;
mod tags;
mod text;

use form::ContactForm;

/// `WPCF7_VERSION`.
pub const VERSION: &str = "6.2.6";

hyscribe_sdk::callbacks! {
    enum Cb {
        Shortcode => shortcode,
        Enqueue => assets::enqueue,
        Feedback => rest::create_feedback,
        Anyone => rest::anyone,
    }
}

type Answer = Result<Value, String>;

pub(crate) fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// `WPCF7_ContactForm::register_post_type()`'s arguments, its labels
/// translated.
fn post_type_args() -> String {
    let t = |text: &str| hyscribe_sdk::json::string(&translate(text));
    format!(
        concat!(
            r#"{{"labels":{{"name":{},"singular_name":{}}},"rewrite":false,"query_var":false,"#,
            r#""public":false,"capability_type":"page","capabilities":{{"#,
            r#""edit_post":"wpcf7_edit_contact_form","read_post":"wpcf7_read_contact_form","#,
            r#""delete_post":"wpcf7_delete_contact_form","edit_posts":"wpcf7_edit_contact_forms","#,
            r#""edit_others_posts":"wpcf7_edit_contact_forms","publish_posts":"wpcf7_edit_contact_forms","#,
            r#""read_private_posts":"wpcf7_edit_contact_forms"}}}}"#
        ),
        t("Contact Forms"),
        t("Contact Form"),
    )
}

/// The shortcode's attributes as `shortcode_parse_atts()` gave them.
fn shortcode_atts(atts: &Value) -> BTreeMap<String, String> {
    let given = match atts {
        Value::Json(json) => serde_json::from_str(json).unwrap_or_default(),
        _ => serde_json::Map::new(),
    };
    let defaults = [
        ("id", ""),
        ("title", ""),
        ("html_id", ""),
        ("html_name", ""),
        ("html_title", ""),
        ("html_class", ""),
        ("output", "form"),
    ];
    let value = |key: &str, default: &str| match given.get(key) {
        Some(serde_json::Value::String(text)) => text.clone(),
        Some(other) => other.to_string(),
        None => default.into(),
    };
    let pairs = defaults
        .iter()
        .map(|(key, default)| (String::from(*key), value(key, default)));
    pairs.collect()
}

/// PHP's `(int)` of a post id: its leading digits.
pub(crate) fn post_id(text: &str) -> u64 {
    let digits = text
        .find(|c: char| !c.is_ascii_digit())
        .unwrap_or(text.len());
    text.get(..digits)
        .and_then(|digits| digits.parse().ok())
        .unwrap_or(0)
}

/// `wpcf7_contact_form_tag_func()`, for `[contact-form-7]`: the form by
/// hash, id or title. Printing a found form needs what a shortcode of a
/// plugin cannot read yet: `is_feed()`, the request URI, `home_url()`, the
/// `html_type` option and the loop.
fn shortcode(args: Vec<Value>) -> Answer {
    let atts = shortcode_atts(args.first().unwrap_or(&Value::Null));
    let field = |name: &str| text::trim(atts.get(name).map_or("", String::as_str)).to_string();
    let (id, title) = (field("id"), field("title"));
    let mut found = ContactForm::by_hash(&id)?;
    if found.is_none() && post_id(&id) != 0 {
        found = ContactForm::find(post_id(&id))?;
    }
    if found.is_none() {
        found = ContactForm::by_title(&title)?;
    }
    match found {
        Some(_) => Err("the form's page is not given to a plugin's shortcode yet".into()),
        None => Ok(Value::Text(format!(
            "<p class=\"wpcf7-contact-form-not-found\"><strong>{}</strong> {}</p>",
            escape::esc_html(&translate("Error:")),
            escape::esc_html(&translate("Contact form not found.")),
        ))),
    }
}

/// The plugin.
pub struct ContactForm7;

impl Plugin for ContactForm7 {
    fn init() -> Result<(), String> {
        let done = [
            content::register_post_type("wpcf7_contact_form", &post_type_args()),
            shortcodes::register("contact-form-7", Cb::Shortcode),
            hooks::on_action("wp_enqueue_scripts", Cb::Enqueue, 10, 0),
            routes::route(
                rest::NAMESPACE,
                rest::FEEDBACK,
                &["POST"],
                Cb::Feedback,
                Cb::Anyone,
                "{}",
            ),
        ];
        done.into_iter()
            .collect::<Result<Vec<()>, SdkError>>()
            .map(|_| ())
            .map_err(why)
    }

    /// `wpcf7_install()` saves a first contact form, which the SDK cannot
    /// insert yet; writing its option alone would stop PHP from saving it.
    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Cb::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::ContactForm7);
}

#[cfg(test)]
mod tests;

// SPDX-License-Identifier: AGPL-3.0-or-later

//! Contact Form 7 6.2.6 ported to HyScribe (ADR 0022): the
//! `wpcf7_contact_form` post type, the form-tag scanner, the
//! `[contact-form-7]` shortcode's forms, its styles and scripts, the
//! feedback route's submissions and those posted without JavaScript, with
//! their validation, spam checks and mail, the first form its activation
//! saves, its admin screens with their saves, scripts and styles, and the
//! Integration page with reCAPTCHA v3 and Cloudflare Turnstile. Its
//! configuration validator, the files a submission uploads (the field,
//! its validation and its schema are ported), its own CAPTCHA, and the
//! other services it talks to (Brevo, Stripe, Constant Contact, Akismet)
//! are not ported.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::collections::BTreeMap;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::esc_html;
use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{
    Plugin, SdkError, Value, content, context, hooks, options, rest as routes, shortcodes,
};

pub mod admin;
mod assets;
mod escape;
pub mod file;
pub mod form;
pub mod form_tag;
mod formatter;
mod install;
mod json;
mod mail;
mod posted;
mod rest;
pub mod services;
mod sha256;
mod submission;
mod tags;
mod text;

use form::{ContactForm, Page};
use json::Json;

/// `WPCF7_VERSION`.
pub const VERSION: &str = "6.2.6";

hyscribe_sdk::callbacks! {
    enum Cb {
        Shortcode => shortcode,
        Enqueue => assets::enqueue,
        Html5Fallback => assets::html5_fallback,
        Control => posted::control,
        Feedback => rest::create_feedback,
        Schema => rest::get_schema,
        Refill => rest::get_refill,
        Anyone => rest::anyone,
        Dashboard => admin::host::dashboard,
        Forms => admin::host::forms,
        AddNew => admin::host::add_new,
        LoadAdmin => admin::host::load,
        AdminScripts => admin::scripts::enqueue,
        UpdateForm => rest::update_contact_form,
        CanEdit => rest::can_edit,
        RecaptchaScripts => services::enqueue_recaptcha,
        ServiceTags => services::footer,
        LoadIntegration => admin::host::load_integration,
        Integration => admin::host::integration,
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
        Value::Json(json) => Json::parse(json).unwrap_or(Json::Null),
        _ => Json::Null,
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
        Some(Json::Text(text)) => text.clone(),
        Some(other) => other.encode(),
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

/// `WPCF7_ContactForm::$found_items`: an instance serves one request.
fn found_items<R>(update: impl FnOnce(&mut u32) -> R) -> R {
    use core::sync::atomic::{AtomicU32, Ordering};
    #[cfg(not(test))]
    static FOUND: AtomicU32 = AtomicU32::new(0);
    // Tests run in threads of one process: each keeps its own.
    #[cfg(test)]
    std::thread_local! {
        static FOUND: AtomicU32 = const { AtomicU32::new(0) };
    }
    let counted = |found: &AtomicU32| {
        let mut count = found.load(Ordering::Relaxed);
        let answer = update(&mut count);
        found.store(count, Ordering::Relaxed);
        answer
    };
    #[cfg(not(test))]
    return counted(&FOUND);
    #[cfg(test)]
    FOUND.with(counted)
}

/// `$_SERVER['REQUEST_URI']`, empty when it is not set.
pub(crate) fn request_uri() -> Result<String, SdkError> {
    let uri = hyscribe_sdk::superglobals::server("REQUEST_URI")?.unwrap_or_default();
    Ok(String::from_utf8_lossy(&uri).into_owned())
}

/// A conditional tag; the host fails one where no page renders, as in a
/// post's REST content, where PHP's main query is empty and answers false.
fn is(tag: Result<bool, SdkError>) -> Result<bool, SdkError> {
    match tag {
        Err(SdkError::Failed(_)) => Ok(false),
        answer => answer,
    }
}

/// What `form_html()` reads of the page being rendered.
fn page() -> Result<Page, SdkError> {
    let uri = request_uri()?;
    let uri = format!("/{}", uri.trim_start_matches('/'));
    let html_type = match options::get("html_type")? {
        Some(Value::Text(text)) => text,
        _ => String::new(),
    };
    // A block template has no loop the host can read: an answer it cannot
    // give is a page that is not in the loop.
    let in_loop = match context::in_the_loop() {
        Ok(true) => context::get_the_id().ok().flatten(),
        _ => None,
    };
    Ok(Page {
        request_uri: hyscribe_sdk::format::esc_url(&uri, None)?,
        home: context::home_url("")?,
        html_type,
        in_loop,
        rtl: is(context::is_rtl())?,
    })
}

/// `wpcf7_contact_form_tag_func()`, for `[contact-form-7]`: the form by
/// hash, id or title, or the shortcode itself in a feed.
fn shortcode(args: Vec<Value>) -> Answer {
    if is(context::is_feed()).map_err(why)? {
        return Ok(Value::Text("[contact-form-7]".into()));
    }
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
        Some(form) => {
            let page = page().map_err(why)?;
            let html = found_items(|found| form::form_html(&form, &atts, &page, found))?;
            Ok(Value::Text(html))
        }
        None => Ok(Value::Text(format!(
            "<p class=\"wpcf7-contact-form-not-found\"><strong>{}</strong> {}</p>",
            esc_html(&translate("Error:")),
            esc_html(&translate("Contact form not found.")),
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
            hooks::on_action("wp_enqueue_scripts", Cb::Html5Fallback, 20, 0),
            hooks::on_action("parse_request", Cb::Control, 20, 0),
            routes::route(
                rest::NAMESPACE,
                rest::FEEDBACK,
                &["POST"],
                Cb::Feedback,
                Cb::Anyone,
                "{}",
            ),
            routes::route(
                rest::NAMESPACE,
                rest::SCHEMA,
                &["GET"],
                Cb::Schema,
                Cb::Anyone,
                "{}",
            ),
            routes::route(
                rest::NAMESPACE,
                rest::FORM,
                &["POST", "PUT", "PATCH"],
                Cb::UpdateForm,
                Cb::CanEdit,
                "{}",
            ),
            routes::route(
                rest::NAMESPACE,
                rest::REFILL,
                &["GET"],
                Cb::Refill,
                Cb::Anyone,
                "{}",
            ),
            admin::host::capabilities(),
            admin::host::menu(),
            hooks::on_action("load-contact_page_wpcf7", Cb::LoadAdmin, 10, 0),
            hooks::on_action("load-contact_page_wpcf7-new", Cb::LoadAdmin, 10, 0),
            hooks::on_action("admin_enqueue_scripts", Cb::AdminScripts, 10, 1),
            hooks::on_action("wp_enqueue_scripts", Cb::RecaptchaScripts, 20, 0),
            hooks::on_action("wp_footer", Cb::ServiceTags, 19, 0),
            hooks::on_action(
                "load-contact_page_wpcf7-integration",
                Cb::LoadIntegration,
                10,
                0,
            ),
        ];
        done.into_iter()
            .collect::<Result<Vec<()>, SdkError>>()
            .map(|_| ())
            .map_err(why)
    }

    fn activate() -> Result<(), String> {
        install::install()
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
pub(crate) mod tests;

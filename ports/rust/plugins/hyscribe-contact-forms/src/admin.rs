// SPDX-License-Identifier: AGPL-3.0-or-later

//! Contact Form 7's admin screens (`admin/`) and their saves, as pure functions
//! of what the request and the site answer through [`Site`].

use alloc::format;
use alloc::string::{String, ToString};

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;

use crate::escape::esc_url;
use crate::text::{Att, format_atts};

pub(crate) mod config;
pub mod dashboard;
pub mod editor;
#[cfg(test)]
pub(crate) mod golden;
pub(crate) mod host;
pub mod integration;
pub mod kses;
pub mod list;
pub(crate) mod save;
pub(crate) mod scripts;
mod taggen;
pub(crate) mod url;

use url::Url;

/// The `$context` of `wpcf7_kses()`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Kses {
    /// A form's template: the post list and the form elements.
    Form,
    /// A mail's body: the post list.
    Mail,
}

/// What a screen reads of the request and the site.
pub trait Site {
    /// `current_user_can( $cap, $post )`, Contact Form 7's capabilities
    /// mapped as `wpcf7_map_meta_cap()` maps them.
    fn can(&self, cap: &str, post: Option<u64>) -> bool;
    /// `wp_create_nonce( $action )`.
    fn nonce(&self, action: &str) -> String;
    /// `menu_page_url( $slug, false )`.
    fn page_url(&self, slug: &str) -> String;
    /// `$_SERVER['REQUEST_URI']`.
    fn request_uri(&self) -> String;
    /// The scheme and host the request was made to, as
    /// `set_url_scheme( 'http://' . $_SERVER['HTTP_HOST'] )` gives them.
    fn origin(&self) -> String;
    /// `$_REQUEST[ $name ]`, unslashed, when it is a string.
    fn arg(&self, name: &str) -> Option<String>;
    /// `wp_unslash( $_GET )` as JSON.
    fn get(&self) -> String;
    /// `wp_unslash( $_POST )` as JSON.
    fn post(&self) -> String;
    /// `wp_verify_nonce( $nonce, $action )` for the current user.
    fn verify_nonce(&self, nonce: &str, action: &str) -> bool;
    /// `wp_strip_all_tags( $text, true )`.
    fn strip_all_tags(&self, text: &str) -> Result<String, String>;
    /// `wpcf7_kses( $html, $context )`.
    fn kses(&self, html: &str, context: Kses) -> Result<String, String>;
    /// `determine_locale()`.
    fn locale(&self) -> String;
    /// `WPCF7::get_option( 'bulk_validate' )`'s `version`, empty when
    /// unset, and its `count_invalid`.
    fn bulk_validate(&self) -> (String, u64);
    /// `apply_filters( 'wpcf7_editor_panels', $panels )` of the panels as
    /// JSON, handed the form as [`crate::form::admin_json`] gives it too:
    /// the panels other extensions leave, as JSON.
    fn editor_panels(&self, panels: String, form: String) -> String;
    /// `hyscribe_wpcf7_tag_generators` of Contact Form 7's form-tag
    /// generators as JSON, handed the form as [`crate::form::admin_json`]
    /// gives it too: the generators other extensions leave, as JSON, where
    /// PHP plugins add theirs with `WPCF7_TagGenerator::add()` on
    /// `wpcf7_admin_init`.
    fn tag_generators(&self, generators: String, form: String) -> String;
    /// `do_action( 'wpcf7_admin_footer', $post )`, the form as JSON: what
    /// other extensions print there, each answering the markup so far.
    fn admin_footer(&self, form: String) -> String;
    /// `apply_filters( 'wpcf7_copy', $new, $this )` of the copy and the
    /// original as JSON: the copy other extensions answer, as JSON.
    fn copy(&self, new: String, original: String) -> String;
    /// The services as their instances read the `wpcf7` option.
    fn services(&self) -> crate::services::Services;
}

/// `wpcf7_is_name( $text )`.
pub(crate) fn is_name(text: &str) -> bool {
    let mut bytes = text.bytes();
    let first = bytes.next().is_some_and(|b| b.is_ascii_alphabetic());
    first && bytes.all(|b| b.is_ascii_alphanumeric() || b"-_:.".contains(&b))
}

/// `wp_kses_no_null( $text )`: control characters but tabs and line
/// breaks taken out, then each run of backslashes followed by zeros.
pub(crate) fn no_null(text: &str) -> String {
    let kept: String = text
        .chars()
        .filter(|c| !matches!(c, '\0'..='\x08' | '\x0b' | '\x0c' | '\x0e'..='\x1f'))
        .collect();
    let mut out = String::with_capacity(kept.len());
    let mut rest = kept.as_str();
    while let Some(at) = rest.find('\\') {
        out.push_str(rest.get(..at).unwrap_or_default());
        let after = rest.get(at..).unwrap_or_default();
        let slashes = after.len() - after.trim_start_matches('\\').len();
        let zeros = after.get(slashes..).unwrap_or_default();
        let tail = zeros.trim_start_matches('0');
        match tail.len() < zeros.len() {
            true => rest = tail,
            false => {
                out.push_str(after.get(..slashes).unwrap_or_default());
                rest = zeros;
            }
        }
    }
    out.push_str(rest);
    out
}

/// `wpcf7_superglobal_request( $name )`: the argument without its NUL
/// bytes and the whitespace around it.
pub(crate) fn request(site: &dyn Site, name: &str) -> String {
    let value = no_null(&site.arg(name).unwrap_or_default());
    String::from(crate::text::strip_ws(&value))
}

/// `number_format_i18n( $number )` in English.
pub(crate) fn number(n: u64) -> String {
    let digits = n.to_string();
    let mut out = String::new();
    for (at, digit) in digits.chars().enumerate() {
        if at > 0 && (digits.len() - at).is_multiple_of(3) {
            out.push(',');
        }
        out.push(digit);
    }
    out
}

/// `WPCF7_ConfigValidator::last_important_update`.
const LAST_IMPORTANT_UPDATE: &str = "6.2.6";

/// `wpcf7_link( $url, $anchor_text, $atts )`.
pub(crate) fn link(url: &str, text: &str, class: Option<&str>) -> String {
    let atts = [
        ("id", Att::Off),
        ("class", Att::of(class.map(String::from))),
        ("href", Att::Text(esc_url(url))),
    ];
    format!("<a {}>{}</a>", format_atts(&atts), esc_html(text))
}

/// `wp_admin_notice( $message, array( 'type' => $type ) )`.
pub(crate) fn notice(kind: &str, message: &str) -> String {
    format!("<div class=\"notice notice-{kind}\"><p>{message}</p></div>")
}

/// The request's URL and the contact form list's, read once.
pub(crate) struct Here {
    /// `$_SERVER['REQUEST_URI']`.
    pub(crate) uri: Url,
    /// `menu_page_url( 'wpcf7', false )`.
    pub(crate) list: Url,
}

impl Here {
    pub(crate) fn new(site: &dyn Site) -> Result<Here, String> {
        Ok(Here {
            uri: Url::parse(&site.request_uri())?,
            list: Url::parse(&site.page_url("wpcf7"))?,
        })
    }
}

/// `wp_nonce_field( $action )`.
pub(crate) fn nonce_field(site: &dyn Site, here: &Here, action: &str) -> String {
    let referer = here.uri.without(&["_wp_http_referer"]).text();
    format!(
        "<input type=\"hidden\" id=\"_wpnonce\" name=\"_wpnonce\" value=\"{}\" /><input type=\"hidden\" name=\"_wp_http_referer\" value=\"{}\" />",
        esc_attr(&site.nonce(action)),
        esc_url(&referer)
    )
}

/// `version_compare( $a, $b, '<=' )` of the dotted numeric versions it
/// reads; false for an empty `b`.
fn version_le(a: &str, b: &str) -> bool {
    let parts = |v: &str| -> alloc::vec::Vec<u64> {
        v.split('.').map(|p| p.parse().unwrap_or(0)).collect()
    };
    parts(a) <= parts(b)
}

/// The `wpcf7_admin_warnings` and `wpcf7_admin_notices` actions of `$page`,
/// `$action` and the form shown, as Contact Form 7 hooks them: the
/// configuration validator's reminder, reCAPTCHA's v2 keys on the
/// Integration page, a form the user may not edit, then the warnings about
/// Constant Contact and reCAPTCHA while they are active.
pub(crate) fn notices(
    site: &dyn Site,
    here: &Here,
    page: &str,
    action: &str,
    form: Option<u64>,
) -> String {
    let mut out = String::new();
    let (version, invalid) = site.bulk_validate();
    let current = version_le(LAST_IMPORTANT_UPDATE, &version);
    let validating = page == "wpcf7" && action == "validate";
    if site.can("wpcf7_edit_contact_forms", None) && !current && !validating {
        let url = here.list.with(&[("action", "validate")]).text();
        out.push_str(&notice(
            "warning",
            &format!(
                "{} &raquo; {}",
                translate("Misconfiguration leads to mail delivery failure or other troubles. Validate your contact forms now."),
                link(&url, &translate("Validate Contact Form 7 Configuration"), None)
            ),
        ));
    }
    let services = site.services();
    if page == "wpcf7-integration" && services.v2v3 {
        let text = translate(
            "API keys for reCAPTCHA v3 are different from those for v2; keys for v2 do not work with the v3 API. You need to register your sites again to get new keys for v3. For details, see <a href=\"%s\">reCAPTCHA (v3)</a>.",
        );
        out.push_str(&notice(
            "warning",
            &text.replace("%s", "https://contactform7.com/recaptcha/"),
        ));
    }
    if form.is_some_and(|id| !site.can("wpcf7_edit_contact_form", Some(id))) {
        out.push_str(&notice(
            "warning",
            &translate("You are not allowed to edit this contact form."),
        ));
    }
    if services.constant_contact.is_some() {
        let text = translate(
            "Contact Form 7 has completed the <a href=\"%1$s\">removal of the Constant Contact integration</a>. We recommend <a href=\"%2$s\">Brevo</a> as an alternative.",
        );
        let text = text
            .replace("%1$s", "https://contactform7.com/2025/01/08/complete-removal-of-constant-contact-integration/")
            .replace("%2$s", "https://contactform7.com/sendinblue-integration/");
        out.push_str(&notice("warning", &text));
    }
    if services.recaptcha.is_some() {
        let text = translate(
            "<strong>Attention reCAPTCHA users:</strong> Google attempts to make all reCAPTCHA users migrate to reCAPTCHA Enterprise, meaning Google charges you for API calls exceeding the free tier. Contact Form 7 supports <a href=\"%s\">Cloudflare Turnstile</a>, and we recommend it unless you have reasons to use reCAPTCHA.",
        );
        out.push_str(&notice(
            "warning",
            &text.replace("%s", "https://contactform7.com/turnstile-integration/"),
        ));
    }
    let message = request(site, "message");
    if !["wpcf7", "wpcf7-new"].contains(&page) {
        return out;
    }
    let (kind, text) = match message.as_str() {
        "created" => ("success", translate("Contact form created.")),
        "saved" => ("success", translate("Contact form saved.")),
        "deleted" => ("success", translate("Contact form deleted.")),
        "failed" => (
            "error",
            translate("There was an error saving the contact form."),
        ),
        "validated" => match invalid {
            0 => (
                "success",
                translate("Configuration validation completed. No invalid contact form was found."),
            ),
            n => (
                "warning",
                hyscribe_sdk::i18n::plural(
                    "Configuration validation completed. %s invalid contact form was found.",
                    "Configuration validation completed. %s invalid contact forms were found.",
                    n,
                )
                .replace("%s", &number(n)),
            ),
        },
        _ => return out,
    };
    out.push_str(&notice(kind, &text));
    out
}

#[cfg(test)]
mod tests;

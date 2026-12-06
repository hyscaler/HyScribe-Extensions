// SPDX-License-Identifier: AGPL-3.0-or-later

//! Contact Form 7's admin screens (`admin/`) and their saves, as pure functions
//! of what the request and the site answer through [`Site`].

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::translate;

use crate::text::{Att, format_atts};

pub(crate) mod dashboard;
pub mod editor;
#[cfg(test)]
pub(crate) mod golden;
pub(crate) mod host;
pub mod integration;
pub mod kses;
pub mod list;
pub(crate) mod save;
mod taggen;
pub(crate) mod url;
pub mod validator;

use url::Url;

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
    /// `wp_strip_all_tags( $text, $remove_breaks )`.
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> Result<String, String>;
    /// `determine_locale()`.
    fn locale(&self) -> String;
    /// `WPCF7::get_option( 'bulk_validate' )`'s `version`, empty when
    /// unset, and its `count_invalid`.
    fn bulk_validate(&self) -> (String, u64);
    /// `$_SERVER['REQUEST_METHOD']`.
    fn method(&self) -> String;
    /// The `admin_email` and `home` options.
    fn site(&self) -> [String; 2];
    /// Whether the `wpcf7` option holds reCAPTCHA or Turnstile settings.
    fn captcha(&self) -> bool;
    /// `rest_url( $path )`.
    fn rest_url(&self, path: &str) -> Result<String, String>;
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
        ("href", Att::text(url)),
    ];
    format!("<a {}>{}</a>", format_atts(&atts), esc_html(text))
}

/// `wp_admin_notice( $message, array( 'type' => $type ) )`.
fn notice(kind: &str, message: &str) -> String {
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
        esc_attr(&referer)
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

/// Whether the last bulk validation is as recent as the last important
/// update of the validator.
fn validated(site: &dyn Site) -> bool {
    version_le(LAST_IMPORTANT_UPDATE, &site.bulk_validate().0)
}

/// `wpcf7_admin_menu_change_notice( $menu_slug )`: the badge of a menu
/// item, `slug` empty for the top level's sum.
#[cfg(test)]
pub(crate) fn change_notice(site: &dyn Site, slug: &str) -> String {
    let pending = site.can("wpcf7_edit_contact_forms", None) && !validated(site);
    let count = u64::from(pending && ["", "wpcf7"].contains(&slug));
    match count {
        0 => String::new(),
        n => format!(
            " <span class=\"update-plugins {n}\"><span class=\"plugin-count\">{}</span></span>",
            esc_html(&number(n))
        ),
    }
}

/// The `wpcf7_admin_warnings` and `wpcf7_admin_notices` actions of `$page`,
/// `$action` and the form shown, as Contact Form 7 hooks them.
pub(crate) fn notices(
    site: &dyn Site,
    here: &Here,
    page: &str,
    action: &str,
    form: Option<u64>,
) -> String {
    let mut out = String::new();
    let (_, invalid) = site.bulk_validate();
    let current = validated(site);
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
    if form.is_some_and(|id| !site.can("wpcf7_edit_contact_form", Some(id))) {
        out.push_str(&notice(
            "warning",
            &translate("You are not allowed to edit this contact form."),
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

// SPDX-License-Identifier: AGPL-3.0-or-later

//! The settings page, `inc/admin-settings.php`: the form it prints, what a
//! submitted form stores and where its script sends the browser after. The
//! review request the original prints above the heading and its AJAX close
//! handler, and its link to the paid edition, are not ported.

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::format::esc_attr;

use crate::copy::Wp;
use crate::settings::{Settings, from_form};

/// What the page is asked: the form just saved, and `$_GET['msg']`.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct View {
    /// A save was accepted: "Saving Please wait..." is printed.
    pub saving: bool,
    /// `intval( $_GET['msg'] )`, none when not sent.
    pub msg: Option<i64>,
}

/// The settings form as posted: `$_POST` keys the page reads.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct Form<'a> {
    /// `isset( $_POST['submit_duplicate_page'] )`.
    pub submitted: bool,
    /// `$_POST['duplicatepage_nonce_field']`.
    pub nonce: Option<&'a str>,
    /// Editor, status, redirect and suffix.
    pub fields: [Option<&'a str>; 4],
}

/// What a form stores, as the option's JSON, when the user may manage
/// options and the form is submitted with a valid nonce; else none.
pub fn accept(wp: &mut impl Wp, form: &Form) -> Option<String> {
    if !wp.can("manage_options", None) || !form.submitted {
        return None;
    }
    let nonce = crate::php::sanitize_text_field(form.nonce.unwrap_or_default())?;
    wp.verify_nonce(&nonce, "duplicatepage_action")
        .then_some(())?;
    Some(from_form(&form.fields))
}

/// The script that sends the browser back to the page, `dp_redirect()`'s
/// inline script: `msg=1` when the option changed, `msg=2` when it did not.
pub fn redirect_script(wp: &mut impl Wp, changed: bool) -> String {
    let msg = if changed { 1 } else { 2 };
    let url = wp.esc_url_raw(&format!(
        "options-general.php?page=duplicate_page_settings&msg={msg}"
    ));
    format!(" window.location.href=\"{url}\" ;")
}

fn selected(on: bool) -> &'static str {
    if on { "selected = 'selected'" } else { "" }
}

/// What the page prints inside its frame; `nonce_field` is
/// `wp_nonce_field( 'duplicatepage_action', 'duplicatepage_nonce_field' )`.
pub fn render(wp: &mut impl Wp, settings: &Settings, view: View, nonce_field: &str) -> String {
    // The original's file ends its lines with CR LF, and so does its output.
    let crlf = |text: &str| text.replace("\r\n", "\n").replace('\n', "\r\n");
    let get = |key: &str| settings.get(key);
    let is = |key: &str, value: &str| get(key).as_deref() == Some(value);
    let mut t = |text: &str| wp.translate(&crlf(text));
    let mut out = String::from("<div class=\"wrap duplicate_page_settings\">\n<h1>");
    out.push_str(&t("Duplicate Page Settings "));
    out.push_str("</h1>\n");
    if view.saving {
        out.push_str(&t(
            "<div class=\"saving-txt\"><strong>Saving Please wait...</strong></div>",
        ));
    }
    match view.msg {
        Some(1) => out.push_str(&t("<div class=\"updated settings-error notice is-dismissible\" id=\"setting-error-settings_updated\"> \n    <p><strong>Settings saved.</strong></p><button class=\"notice-dismiss button-custom-dismiss\" type=\"button\"><span class=\"screen-reader-text\">Dismiss this notice</span></button></div>")),
        Some(2) => out.push_str(&t("<div class=\"error settings-error notice is-dismissible\" id=\"setting-error-settings_updated\"> \n  <p><strong>Settings not saved.</strong></p><button class=\"notice-dismiss button-custom-dismiss\" type=\"button\"><span class=\"screen-reader-text\">Dismiss this notice</span></button></div>")),
        _ => {}
    }
    out.push_str(" \n<div id=\"poststuff\">\n<div id=\"post-body\" class=\"metabox-holder columns-2\">\n<div id=\"post-body-content\" style=\"position: relative;\">\n<form action=\"\" method=\"post\" name=\"duplicate_page_form\">\n");
    out.push_str(nonce_field);
    out.push_str("<table class=\"form-table\">\n<tbody>\n<tr>\n<th scope=\"row\"><label for=\"duplicate_post_editor\">");
    out.push_str(&t("Choose Editor"));
    out.push_str("</label></th>\n<td>\n    <select id=\"duplicate_post_editor\" name=\"duplicate_post_editor\">\n");
    for (value, label) in [
        ("all", "All Editors"),
        ("classic", "Classic Editor"),
        ("gutenberg", "Gutenberg Editor"),
    ] {
        let lead = if value == "all" { "        " } else { "    \t" };
        out.push_str(&format!(
            "{lead}<option value=\"{value}\" {}>{}</option>\n",
            selected(is("duplicate_post_editor", value)),
            t(label)
        ));
    }
    out.push_str("        </select>\n    <p>");
    out.push_str(&t(
        "Please select which editor you are using.<strong> Default: </strong> Classic Editor",
    ));
    out.push_str(
        "</p>\n</td>\n</tr>\t\n<tr>\n<th scope=\"row\"><label for=\"duplicate_post_status\">",
    );
    out.push_str(&t("Duplicate Post Status"));
    out.push_str("</label></th>\n<td>\n    <select id=\"duplicate_post_status\" name=\"duplicate_post_status\">\n");
    for (value, label) in [
        ("draft", "Draft"),
        ("publish", "Publish"),
        ("private", "Private"),
        ("pending", "Pending"),
    ] {
        out.push_str(&format!(
            "    \t<option value=\"{value}\" {}>{}</option>\n",
            selected(is("duplicate_post_status", value)),
            t(label)
        ));
    }
    out.push_str("        </select>\n    <p>");
    out.push_str(&t("Please select any post status you want to assign for duplicate post.<strong> Default: </strong> Draft"));
    out.push_str(
        "</p>\n</td>\n</tr>\n<tr>\n<th scope=\"row\"><label for=\"duplicate_post_redirect\">",
    );
    out.push_str(&t(
        "Redirect to after click on <strong>Duplicate This Link</strong>",
    ));
    out.push_str("</label></th>\n<td><select id=\"duplicate_post_redirect\" name=\"duplicate_post_redirect\">\n");
    for (value, label) in [
        ("to_list", "To All Posts List"),
        ("to_page", "To Duplicate Edit Screen"),
    ] {
        out.push_str(&format!(
            "\t<option value=\"{value}\" {}>{}</option>\n",
            selected(is("duplicate_post_redirect", value)),
            t(label)
        ));
    }
    out.push_str("    </select>\n    <p>");
    out.push_str(&t("Please select any post redirection, redirect you to selected after click on duplicate this link.<strong> Default: </strong>To All Posts List"));
    out.push_str(
        "</p>\n</td>\n</tr>\n<tr>\n<th scope=\"row\"><label for=\"duplicate_post_suffix\">",
    );
    out.push_str(&t("Duplicate Post Suffix"));
    let suffix = get("duplicate_post_suffix")
        .filter(|s| !crate::php::empty(s))
        .map(|s| esc_attr(&s))
        .unwrap_or_default();
    // The value is the user's own text: its line breaks stay as they are.
    out.push_str("</label></th>\n<td>\n <input type=\"text\" class=\"regular-text\" value=\"");
    let mut page = crlf(&out);
    page.push_str(&suffix);
    let mut tail =
        String::from("\" id=\"duplicate_post_suffix\" name=\"duplicate_post_suffix\">\n    <p>");
    tail.push_str(&t(
        "Add a suffix for duplicate or clone post as Copy, Clone etc. It will show after title.",
    ));
    tail.push_str(
        "</p>\n</td>\n</tr>\n</tbody></table>\n<p class=\"submit\"><input type=\"submit\" value=\"",
    );
    tail.push_str(&t("Save Changes"));
    tail.push_str("\" class=\"button button-primary\" id=\"submit\" name=\"submit_duplicate_page\"></p>\n</form>\n</div>\n</div>\n</div>\n</div>\n");
    page.push_str(&crlf(&tail));
    page
}

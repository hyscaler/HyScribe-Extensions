// SPDX-License-Identifier: AGPL-3.0-or-later

//! Getwid's settings screen, `SettingsPage` (Settings > Getwid,
//! `options-general.php?page=getwid`): its tabs, sections and fields as
//! PHP prints them, the settings `options.php` saves with their
//! sanitizers, and the notices `InstagramTokenManager` and the page print.
//! The Instagram token is shown but never saved: Getwid stores it
//! encrypted with the site's salt, which an extension can neither read nor
//! apply, so it is not registered and `options.php` leaves its row as it is.
//! The markup keeps the white space of Getwid's templates.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::admin as pages;
use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::{Value, auth, format as escape, hooks, i18n, options, superglobals, urls};

use crate::blocks::REGISTERED;
use crate::live::{is_disabled, why};
use crate::{BlockKit, Callback, php, settings};

/// The page's slug.
pub const SLUG: &str = "getwid";

/// The tabs, `getSettingsGroups()`: id and title. Each but the last is a
/// settings group and page named `getwid_<id>`.
pub const TABS: [(&str, &str); 4] = [
    ("general", "General"),
    ("appearance", "Appearance"),
    ("blocks", "Blocks"),
    ("post_templates", "Post Templates"),
];

/// The settings of the General and Appearance tabs, `registerFields()`,
/// but the token (see the module): group, option and `type`.
pub const SETTINGS: [(&str, &str, &str); 8] = [
    (
        "getwid_appearance",
        "getwid_section_content_width",
        "number",
    ),
    ("getwid_appearance", SMOOTH, "boolean"),
    ("getwid_general", "getwid_instagram_cache_timeout", "number"),
    ("getwid_general", "getwid_google_api_key", "text"),
    (
        "getwid_general",
        "getwid_contact_form_recipient_email",
        "text",
    ),
    ("getwid_general", "getwid_recaptcha_v2_site_key", "text"),
    ("getwid_general", "getwid_recaptcha_v2_secret_key", "text"),
    ("getwid_general", "getwid_mailchimp_api_key", "text"),
];

/// The smooth animation setting.
const SMOOTH: &str = "getwid_smooth_animation";

/// The Instagram access token.
pub const TOKEN: &str = "getwid_instagram_token";

/// What the token's refresh event failed with.
pub const TOKEN_ERROR: &str = "getwid_instagram_token_cron_error_message";

/// The nonce action of the Instagram links' `state`.
const TOKEN_NONCE: &str = "getwid_nonce_save_instagram_token";

/// The fields in the order `registerFields()` adds them: id, title,
/// callback, page and section.
const FIELDS: [(&str, &str, Callback, &str, &str); 10] = [
    (
        "getwid_section_content_width",
        "Section Content Width",
        Callback::Width,
        "getwid_appearance",
        "getwid_appearance",
    ),
    (
        "getwid_animation",
        "Animation",
        Callback::Animation,
        "getwid_appearance",
        "getwid_appearance",
    ),
    (
        TOKEN,
        "Instagram Access Token",
        Callback::Token,
        "getwid_general",
        "getwid_general",
    ),
    (
        "getwid_instagram_cache_timeout",
        "Instagram Cache Timeout",
        Callback::Timeout,
        "getwid_general",
        "getwid_general",
    ),
    (
        "getwid_google_api_key",
        "Google Maps API Key",
        Callback::Google,
        "getwid_general",
        "getwid_general",
    ),
    (
        "getwid_contact_form_recipient_email",
        "Recipient Email Address",
        Callback::Email,
        "getwid_general",
        "getwid_contact_from",
    ),
    (
        "getwid_recaptcha_v2_site_key",
        "Recaptcha Site Key",
        Callback::SiteKey,
        "getwid_general",
        "getwid_contact_from",
    ),
    (
        "getwid_recaptcha_v2_secret_key",
        "Recaptcha Secret Key",
        Callback::SecretKey,
        "getwid_general",
        "getwid_contact_from",
    ),
    (
        "getwid_mailchimp_api_key",
        "Mailchimp API Key",
        Callback::Mailchimp,
        "getwid_general",
        "getwid_general",
    ),
    (
        "getwid_disabled_blocks",
        "Disable Getwid Blocks",
        Callback::Blocks,
        "getwid_blocks",
        "getwid_blocks",
    ),
];

fn t(text: &str) -> String {
    i18n::translate(text)
}

/// `esc_html__()`.
fn esc_html_t(text: &str) -> String {
    esc_html(&t(text))
}

/// The page, its sections, fields and settings, in `init`.
pub(crate) fn init() -> Result<(), String> {
    let title = esc_html(&i18n::translate_with_context(
        "Getwid Settings",
        "Settings page title",
    ));
    let menu = esc_html(&i18n::translate_with_context(
        "Getwid",
        "Settings page title(in menu)",
    ));
    let mut done = Vec::from([pages::add_options_page(
        &title,
        &menu,
        "manage_options",
        SLUG,
        Callback::Page,
    )]);
    for (id, _) in TABS {
        let page = format!("getwid_{id}");
        done.push(pages::add_settings_section(&page, "", None, &page));
        if id == "general" {
            let title = t("Contact Form Settings");
            done.push(pages::add_settings_section(
                "getwid_contact_from",
                &title,
                None,
                &page,
            ));
        }
    }
    for (id, title, callback, page, section) in FIELDS {
        done.push(pages::add_settings_field(
            id,
            &t(title),
            callback,
            page,
            section,
            "[]",
        ));
    }
    let boolean = Some(u32::from(Callback::Sanitize));
    for (group, option, kind) in SETTINGS {
        let sanitize = if option == SMOOTH { boolean } else { None };
        let args = format!("{{\"type\":\"{kind}\"}}");
        done.push(pages::register_setting(group, option, &args, sanitize));
    }
    for (name, ..) in REGISTERED {
        let option = format!("{name}::disabled");
        let args = "{\"type\":\"boolean\"}";
        done.push(pages::register_setting(
            "getwid_blocks",
            &option,
            args,
            boolean,
        ));
    }
    done.push(hooks::on_action("admin_notices", Callback::Notices, 10, 0));
    done.into_iter()
        .collect::<Result<Vec<()>, _>>()
        .map(drop)
        .map_err(why)
}

/// `$_GET`'s `key` as a string, none when it is not sent or not a string.
fn query(get: &serde_json::Value, key: &str) -> Option<String> {
    get.get(key)
        .and_then(|value| value.as_str())
        .map(Into::into)
}

/// `wp_unslash( $_GET )`.
fn get() -> Result<serde_json::Value, String> {
    let get = superglobals::get().map_err(why)?;
    Ok(serde_json::from_str(&get).unwrap_or(serde_json::Value::Null))
}

/// `getActiveTabID()`: the tab `active_tab` names, else `general`.
pub fn active_tab(asked: Option<&str>) -> &'static str {
    let tab = TABS.iter().find(|(id, _)| Some(*id) == asked);
    tab.map_or("general", |(id, _)| id)
}

/// `add_query_arg( $args, $url )` of a URL with no arguments of its own
/// or with some, the new ones joined after them.
pub fn add_query(url: &str, args: &str) -> String {
    let joint = if url.contains('?') { '&' } else { '?' };
    format!("{url}{joint}{args}")
}

/// `getTabUrl( $tab )`.
pub fn tab_url(admin: &str, tab: &str) -> String {
    add_query(admin, &format!("page={SLUG}&active_tab={tab}"))
}

/// `admin_url( 'options-general.php' )`.
fn options_url() -> Result<String, String> {
    urls::admin_url("options-general.php", None).map_err(why)
}

fn esc_url(url: &str) -> Result<String, String> {
    escape::esc_url(url, None).map_err(why)
}

/// The tabs' links, the active one marked.
pub fn nav(active: &str, links: &[String]) -> String {
    let mut out = String::new();
    for ((id, title), link) in TABS.iter().zip(links) {
        let class = if *id == active { "nav-tab-active" } else { "" };
        out.push_str(&format!(
            "\t\t\t\t\t<a href=\"{link}\" class=\"nav-tab {}\">\n\t\t\t\t\t\t{}\t\t\t\t\t</a>\n\t\t\t\t\t",
            esc_attr(class),
            esc_html(&t(title))
        ));
    }
    out
}

/// `renderPage()`: the title, the tabs and the tab's body.
pub fn page(title: &str, nav: &str, body: &str) -> String {
    format!(
        "\t\t<div class=\"wrap\">\n\t\t\t<h1>{}</h1>\n\n\t\t\t<h2 class=\"nav-tab-wrapper\">\n\t\t\t\t{nav}\t\t\t</h2>\n\t\t\t{body}\t\t</div>\n\t\t",
        esc_html(title)
    )
}

/// A tab's form: `settings_fields()`, `do_settings_sections()` and
/// `submit_button()`.
pub fn form(fields: &str, sections: &str) -> String {
    format!(
        "\t\t\t<form action=\"options.php\" method=\"post\">\n\t\t\t\t\t{fields}{sections}{}\t\t\t</form>\n\t\t\t\t\t",
        pages::SUBMIT_BUTTON
    )
}

/// `renderPostTemplatesTab()`, `link` escaped.
pub fn post_templates(link: &str) -> String {
    format!(
        "\t\t<p>{}</p>\n\t\t<a class=\"button button-primary\" href=\"{link}\">{}</a>\n\t\t",
        esc_html_t(
            "Post Templates are used for presenting posts in a certain format and style. You can change how a post looks by choosing a post template in the Custom Post Type and related blocks."
        ),
        esc_html_t("Manage Post Templates")
    )
}

/// The page's callback.
pub(crate) fn on_page(_: Vec<Value>) -> Result<Value, String> {
    if !auth::can("manage_options", &[]) {
        return Ok(Value::from(""));
    }
    let asked = get()?;
    let active = active_tab(query(&asked, "active_tab").as_deref());
    let admin = options_url()?;
    let links = TABS
        .iter()
        .map(|(id, _)| esc_url(&tab_url(&admin, id)))
        .collect::<Result<Vec<_>, _>>()?;
    let body = if active == "post_templates" {
        let list = urls::admin_url("edit.php?post_type=getwid_template_part", None).map_err(why)?;
        post_templates(&esc_url(&list)?)
    } else {
        let group = format!("getwid_{active}");
        let fields = pages::settings_fields(&group).map_err(why)?;
        let sections = pages::do_settings_sections::<BlockKit>(&group);
        form(
            &String::from_utf8_lossy(&fields),
            &String::from_utf8_lossy(&sections),
        )
    };
    let title = i18n::translate_with_context("Getwid Settings", "Settings page title");
    Ok(Value::from(page(
        &esc_html(&title),
        &nav(active, &links),
        &body,
    )))
}

/// An option as `get_option( $name, $default )` answers it, as a string.
fn stored(name: &str, default: &str) -> Result<String, String> {
    let value = options::get(name).map_err(why)?;
    Ok(value.map_or(default.into(), |value| php::string(Some(&value))))
}

/// A text field of one setting.
pub fn text_field(id: &str, value: &str) -> String {
    format!(
        "\t\t<input type=\"text\" id=\"{id}\" name=\"{id}\" class=\"regular-text\" value=\"{}\" />\n\t\t",
        esc_attr(value)
    )
}

/// `renderSectionContentWidth()`.
pub fn width_field(value: &str) -> String {
    format!(
        "\t\t<input type=\"number\" id=\"getwid_section_content_width\" name=\"getwid_section_content_width\" value=\"{}\" />\n\t\t{}\t\t<p class=\"description\">{}</p>\n\t\t",
        esc_attr(value),
        esc_html(&i18n::translate_with_context("px", "pixels")),
        esc_html_t(
            "Default width of the content area in the Section block. Leave empty to use $content_width set in your theme. Set 0 to disable this option and control it via CSS."
        )
    )
}

/// `checked( '1', $value )`.
fn checked(value: &str) -> &'static str {
    if value == "1" {
        " checked='checked'"
    } else {
        ""
    }
}

/// `renderAnimation()`.
pub fn animation_field(value: &str) -> String {
    format!(
        "\t\t<label for=\"getwid_smooth_animation\">\n\t\t\t<input type=\"checkbox\" id=\"getwid_smooth_animation\" name=\"getwid_smooth_animation\" value=\"1\"\n\t\t\t{}\t\t\t/>\n\t\t\t{}\t\t</label>\n\t\t<p class=\"description\">\n\t\t{}\t\t\t</p>\n\t\t",
        checked(value),
        esc_html_t("Enable smooth animation of blocks"),
        esc_html_t(
            "Hides block until the entrance animation starts. Prevents possible occurrence of horizontal scroll during the animation."
        )
    )
}

/// `renderInstagramToken()`, the links escaped; the refresh link only
/// for a token that is not `empty()`. The account Getwid asks Instagram
/// for is not shown.
pub fn token_field(value: &str, connect: &str, refresh: Option<&str>) -> String {
    let mut out = format!(
        "\t\t<input type=\"text\" id=\"getwid_instagram_token\" name=\"getwid_instagram_token\" class=\"regular-text\" value=\"{}\" />\n\t\t\t\t<p><a href=\"\n\t\t{connect}\t\t\t\t\t\" class=\"button button-default\">{}</a>\n\t\t",
        esc_attr(value),
        esc_html_t("Connect Instagram Account")
    );
    if let Some(refresh) = refresh {
        out.push_str(&format!(
            "\t\t\t<a href=\"\n\t\t\t{refresh}\t\t\t\t\t\t\" class=\"button button-default\">{}</a>\n\t\t\t",
            esc_html_t("Refresh Access Token")
        ));
    }
    out.push_str("\t\t</p>\n\t\t");
    out.push_str(&token_note());
    out
}

/// The port's note under the token field, in Getwid's description markup:
/// the token is not saved here.
pub fn token_note() -> String {
    format!(
        "<p class=\"description\">{}</p>\n\t\t",
        esc_html_t("The Instagram access token can only be changed on a WordPress site for now.")
    )
}

/// The two Instagram links of the token field, before escaping: connect,
/// and refresh with the token.
pub fn token_links(admin: &str, nonce: &str, token: &str) -> (String, String) {
    let state = add_query(admin, &format!("nonce={nonce}"));
    let connect = format!(
        "https://www.instagram.com/oauth/authorize?enable_fb_login=0&force_authentication=0&client_id=1815611002603068&redirect_uri=https://api.getmotopress.com/get_instagram_token2.php&scope=instagram_business_basic&response_type=code&state={state}"
    );
    let refresh = format!(
        "https://api.getmotopress.com/refresh_instagram_token2.php?access_token={token}&state={state}"
    );
    (connect, refresh)
}

/// `renderInstagramCacheTimeout()`.
pub fn timeout_field(value: &str) -> String {
    format!(
        "\t\t<input type=\"number\" id=\"getwid_instagram_cache_timeout\" name=\"getwid_instagram_cache_timeout\" value=\"{}\" />\n\t\t<p class=\"description\">{}</p>\n\t\t",
        esc_attr(value),
        esc_html_t(
            "Time until expiration of media data in minutes. Setting to 0 means no expiration."
        )
    )
}

/// `renderContactFormRecipientEmail()`.
pub fn email_field(value: &str, placeholder: &str) -> String {
    format!(
        "\t\t<input type=\"text\" id=\"getwid_contact_form_recipient_email\" name=\"getwid_contact_form_recipient_email\" class=\"regular-text\" value=\"{}\"  placeholder=\"{}\"/>\n\t\t",
        esc_attr(value),
        esc_attr(placeholder)
    )
}

/// A block of the Blocks tab: its option, whether it is disabled as
/// `checked()` reads it, and its label.
pub struct Listed {
    /// `<name>::disabled`.
    pub option: String,
    /// `(string) $block->is_disabled()`.
    pub disabled: String,
    /// `get_label()`.
    pub label: &'static str,
}

/// `renderDisabledBlocks()`: the counts and a checkbox for each block.
pub fn blocks_field(total: usize, disabled: usize, blocks: &[Listed]) -> String {
    let counts = t("Total: %1$s, Disabled: %2$s")
        .replace("%1$s", &format!("{total}"))
        .replace("%2$s", &format!("{disabled}"));
    let mut out = format!(
        "\t\t<p class=\"description\">\n\t\t\t{}\t\t\t<br/>\n\t\t\t<input type=\"button\" id=\"getwid-disabled-blocks-select-all\" class=\"button button-link\" value=\"{}\" />\n\t\t\t&nbsp;/&nbsp;\n\t\t\t<input type=\"button\" id=\"getwid-disabled-blocks-deselect-all\" class=\"button button-link\" value=\"{}\" />\n\t\t</p>\n\t\t<fieldset id=\"getwid-disabled-blocks\">\n\t\t",
        esc_html(&counts),
        esc_html_t("Select All"),
        esc_html_t("Deselect All")
    );
    for block in blocks {
        let key = esc_attr(&block.option);
        out.push_str(&format!(
            "\t\t\t<label for=\"{key}\">\n\t\t\t\t<input type=\"checkbox\" id=\"{key}\" name=\"{key}\" value=\"1\"\n\t\t\t\t{}\t\t\t\t/>\n\t\t\t\t{}\t\t\t</label><br/>\n\t\t\t",
            checked(&block.disabled),
            esc_html(&t(block.label))
        ));
    }
    out.push_str("\t\t</fieldset>\n\t\t<script>\n\t\t\tjQuery(document).ready(function(){\n\t\t\t\tjQuery('#getwid-disabled-blocks-select-all').click(function(){\n\t\t\t\t\tjQuery('#getwid-disabled-blocks input:checkbox').attr('checked','checked');\n\t\t\t\t});\n\t\t\t\tjQuery('#getwid-disabled-blocks-deselect-all').click(function(){\n\t\t\t\t\tjQuery('#getwid-disabled-blocks input:checkbox').removeAttr('checked');\n\t\t\t\t});\n\t\t\t})\n\t\t</script>\n\t\t");
    out
}

pub(crate) fn on_width(_: Vec<Value>) -> Result<Value, String> {
    let value = stored("getwid_section_content_width", "")?;
    Ok(Value::from(width_field(&value)))
}

pub(crate) fn on_animation(_: Vec<Value>) -> Result<Value, String> {
    let value = stored(SMOOTH, "")?;
    Ok(Value::from(animation_field(&value)))
}

/// The token field. Getwid decrypts the stored token with the site's salt,
/// which an extension cannot read: a token is shown as stored, as PHP's
/// decryption shows a token it cannot decrypt.
pub(crate) fn on_token(_: Vec<Value>) -> Result<Value, String> {
    let token = stored(TOKEN, "")?;
    let nonce = auth::create_nonce(TOKEN_NONCE);
    let (connect, refresh) = token_links(&options_url()?, &nonce, &token);
    let refresh = match php::empty(&token) {
        true => None,
        false => Some(esc_url(&refresh)?),
    };
    let field = token_field(&token, &esc_url(&connect)?, refresh.as_deref());
    Ok(Value::from(field))
}

/// The cache timeout, 30 by `register_setting()`'s default when not stored.
pub(crate) fn on_timeout(_: Vec<Value>) -> Result<Value, String> {
    let value = stored("getwid_instagram_cache_timeout", "30")?;
    Ok(Value::from(timeout_field(&value)))
}

fn text(id: &str) -> Result<Value, String> {
    let value = stored(id, "")?;
    Ok(Value::from(text_field(id, &value)))
}

pub(crate) fn on_google(_: Vec<Value>) -> Result<Value, String> {
    text("getwid_google_api_key")
}

pub(crate) fn on_site_key(_: Vec<Value>) -> Result<Value, String> {
    text("getwid_recaptcha_v2_site_key")
}

pub(crate) fn on_secret_key(_: Vec<Value>) -> Result<Value, String> {
    text("getwid_recaptcha_v2_secret_key")
}

pub(crate) fn on_mailchimp(_: Vec<Value>) -> Result<Value, String> {
    text("getwid_mailchimp_api_key")
}

pub(crate) fn on_email(_: Vec<Value>) -> Result<Value, String> {
    let value = stored("getwid_contact_form_recipient_email", "");
    let admin = stored("admin_email", "");
    let field = value.and_then(|value| admin.map(|admin| email_field(&value, &admin)));
    field.map(Value::from)
}

/// The Blocks tab: the blocks that can be disabled, sorted by name as
/// `ksort()` sorts them, and the count of every registered block disabled.
pub(crate) fn on_blocks(_: Vec<Value>) -> Result<Value, String> {
    let mut listed = Vec::new();
    let mut disabled = 0;
    let mut blocks = REGISTERED;
    blocks.sort_by_key(|(name, ..)| *name);
    for (name, label, controlled) in blocks {
        let filtered = is_disabled(name)?;
        disabled += usize::from(settings::truthy(Some(&filtered)));
        if controlled {
            listed.push(Listed {
                option: format!("{name}::disabled"),
                disabled: php::string(Some(&filtered)),
                label,
            });
        }
    }
    Ok(Value::from(blocks_field(listed.len(), disabled, &listed)))
}

/// `rest_sanitize_boolean()`, the sanitizer of the boolean settings.
pub(crate) fn on_sanitize(args: Vec<Value>) -> Result<Value, String> {
    Ok(Value::Bool(settings::sanitize_boolean(args.first())))
}

/// `getwid_instagram_notice_token_error()`.
pub fn token_error_notice(message: &str) -> String {
    let text =
        t("An error occurred while updating Instagram access token: %s").replacen("%s", message, 1);
    format!(
        "\t\t\t<div class=\"notice notice-error\">\n\t\t\t\t<p>\n\t\t\t\t\t{}\t\t\t\t</p>\n\t\t\t</div>\n\t\t",
        esc_html(&text)
    )
}

/// The page's notices after Instagram's answer, of `kind` and `text`.
pub fn instagram_notice(kind: &str, text: &str) -> String {
    format!(
        "\t\t<div class=\"notice notice-{kind}\">\n\t\t\t<p>{}</p>\n\t\t</div>\n\t\t",
        esc_html_t(text)
    )
}

/// `admin_notices`: the token refresh's error on the settings page, then
/// what `checkInstagramQueryURL()` adds for the arguments Instagram's
/// answer sends back, on any screen.
pub(crate) fn on_notices(_: Vec<Value>) -> Result<Value, String> {
    let asked = get()?;
    let mut out = String::new();
    if query(&asked, "page").as_deref() == Some(SLUG) && auth::can("manage_options", &[]) {
        let message = stored(TOKEN_ERROR, "")?;
        if !php::empty(&message) {
            out.push_str(&token_error_notice(&message));
        }
    }
    if asked.get("getwid-instagram-success").is_some() {
        out.push_str(&instagram_notice(
            "success",
            "Instagram: access token updated.",
        ));
    }
    if asked.get("instagram-error").is_some() {
        out.push_str(&instagram_notice("error", "Instagram: access denied."));
    }
    Ok(Value::from(out))
}

#[cfg(test)]
mod tests;

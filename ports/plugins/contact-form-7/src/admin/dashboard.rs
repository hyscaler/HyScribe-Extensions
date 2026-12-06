// SPDX-License-Identifier: AGPL-3.0-or-later

//! The Contact Form 7 Dashboard (`admin/dashboard.php`,
//! `admin/includes/dashboard.php`): its five widgets in `wp_dashboard()`'s
//! meta boxes, as a user who has not moved, closed or hidden one sees them.

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::{plural, translate};

use super::{Here, Site, notices, number, request};
use crate::formatter::Formatter;
use crate::text::Att;

/// What the dashboard reads of the site beside [`Site`].
pub(crate) struct Board {
    /// `WPCF7_ContactForm::count()` of every form.
    pub(crate) forms: u64,
    /// `wp_dashboard_cached_rss_widget()`'s cached news, if any.
    pub(crate) news: Option<String>,
    /// Whether an integration service is active.
    pub(crate) integrations: bool,
    /// Whether `get_plugin_updates()` lists Contact Form 7.
    pub(crate) update: bool,
}

/// `wp_dashboard_cached_rss_widget()`'s cache key of the news widget for
/// the user's `locale`.
pub(crate) fn news_key(locale: &str) -> String {
    let key = format!("wpcf7_dashboard_news_{locale}");
    format!("dash_v2_{}", crate::md5::hex(key.as_bytes()))
}

/// A meta box of `do_meta_boxes()`, neither closed nor hidden.
fn postbox(id: &str, title: &str, inside: &str) -> String {
    let button = |class: &str, label: &str, indicator: &str, bubble: &str, expanded: &str| {
        format!(
            "<span class=\"wp-tooltip wp-is-tooltip\">\n\t\t\t\t<button aria-label=\"{label}\" type=\"button\" class=\"{class} wp-tooltip__toggle\"{expanded} aria-describedby=\"{id}-title\">\n\t\t\t\t\t\t\t<span class=\"screen-reader-text\">{label}</span>\n\t\t\t\t\t\t\t<span class=\"{indicator}\" aria-hidden=\"true\"></span>\n\t\t\t\t\t\t</button>\n\t\t\t\t<span popover=\"hint\" id=\"{id}-{bubble}\" class=\"wp-tooltip__bubble\" role=\"tooltip\"><span id=\"{id}-{bubble}-text\" class=\"wp-tooltip__text\">{label}</span></span></span>"
        )
    };
    let (up, down, toggle) = (
        translate("Move up"),
        translate("Move down"),
        translate("Show or hide panel"),
    );
    format!(
        "<div id=\"{id}\" class=\"postbox \" role=\"region\" aria-label=\"{}\">\n<div class=\"postbox-header\"><h2 class=\"hndle\" id=\"{id}-title\">{title}</h2>\n<div class=\"handle-actions hide-if-no-js\">{}{}{}</div></div><div class=\"inside\">\n{inside}</div>\n</div>\n",
        esc_attr(title),
        button(
            "handle-order-higher",
            &up,
            "order-higher-indicator",
            "handle-order-higher-description",
            ""
        ),
        button(
            "handle-order-lower",
            &down,
            "order-lower-indicator",
            "handle-order-lower-description",
            ""
        ),
        button(
            "handlediv",
            &toggle,
            "toggle-indicator",
            "handlediv",
            " aria-expanded=\"true\""
        ),
    )
}

/// `wpcf7_dashboard_right_now()`.
fn right_now(site: &dyn Site, board: &Board) -> Result<String, String> {
    if board.integrations && site.can("wpcf7_manage_integration", None) {
        return Err("active integrations on the dashboard are not ported".into());
    }
    if board.update {
        return Err("the dashboard's new version link is not ported".into());
    }
    let mut f = Formatter::new();
    f.start("ul", &[]);
    f.start("li", &[("class", Att::text("page-count"))]);
    f.start("a", &[("href", Att::Text(site.page_url("wpcf7")))]);
    let count = plural("%s Contact form", "%s Contact forms", board.forms);
    f.append_preformatted(&esc_html(&count.replace("%s", &number(board.forms))));
    f.end_tag("ul");
    f.start("p", &[]);
    let running = translate("Contact Form 7 version %s is running.");
    f.append_preformatted(&esc_html(&running.replace("%s", crate::VERSION)));
    Ok(f.print())
}

/// `wpcf7_dashboard_news()`: the loading notice until its script fetches
/// the news.
fn news(board: &Board) -> Result<String, String> {
    if board.news.is_some() {
        return Err("the dashboard's cached news is not ported".into());
    }
    Ok(format!(
        "<div class=\"cf7com-news hide-if-no-js\"><p class=\"widget-loading hide-if-no-js\">{}</p><div class=\"notice notice-error inline hide-if-js\"><p>{}</p></div></div>",
        translate("Loading&hellip;"),
        translate("This widget requires JavaScript.")
    ))
}

/// A widget of paragraphs, each its text with its links filled in.
fn paragraphs(parts: &[(&str, &[&str])]) -> String {
    let mut f = Formatter::new();
    for (text, links) in parts {
        f.start("p", &[]);
        let mut text = translate(text);
        for (n, link) in links.iter().enumerate() {
            text = text.replace(&format!("%{}$s", n + 1), link);
        }
        f.append_preformatted(&text.replace("%s", links.first().copied().unwrap_or_default()));
    }
    f.print()
}

/// `wpcf7_get_support()`.
fn support() -> String {
    let mut f = Formatter::new();
    f.start("p", &[]);
    f.append_preformatted(&translate(
        "Do you need help? These support channels are available:",
    ));
    f.start("ul", &[]);
    let channels = [
        (
            "public",
            "https://wordpress.org/support/plugin/contact-form-7/",
            "Public support forum on WordPress.org",
        ),
        (
            "private",
            "https://contactform7.com/custom-development/",
            "Private support by Codeable experts",
        ),
    ];
    for (class, href, text) in channels {
        f.start("li", &[("class", Att::text(class))]);
        f.start("a", &[("href", Att::text(href))]);
        f.append_preformatted(&translate(text));
    }
    f.end_tag("ul");
    f.start("p", &[]);
    let consult =
        translate("Or, consult the <a href=\"%1$s\">docs</a> and <a href=\"%2$s\">FAQ</a>.");
    f.append_preformatted(
        &consult
            .replace("%1$s", "https://contactform7.com/docs/")
            .replace("%2$s", "https://contactform7.com/faq/"),
    );
    f.print()
}

/// `wpcf7_admin_dashboard_page()` of `board`.
pub(crate) fn page(site: &dyn Site, board: &Board) -> Result<String, String> {
    let here = Here::new(site)?;
    let protection: [(&str, &[&str]); 3] = [
        (
            "Spammers target everything. Your contact forms are not an exception.",
            &[],
        ),
        (
            "To provide effective protection, Contact Form 7 recommends using <a href=\"%1$s\"><strong>Turnstile</strong></a> (good at blocking bots) and <a href=\"%2$s\"><strong>Akismet</strong></a> (good at blocking human spammers) together.",
            &[
                "https://contactform7.com/turnstile-integration/",
                "https://contactform7.com/spam-filtering-with-akismet/",
            ],
        ),
        (
            "You can also block submissions that contain specific keywords or come from specific IP addresses (<a href=\"%s\"><strong>Disallowed list</strong></a>).",
            &["https://contactform7.com/comment-blacklist/"],
        ),
    ];
    let messages: [(&str, &[&str]); 2] = [
        (
            "Contact Form 7 itself doesn&#8217;t have a feature to store submitted messages; therefore, there is always a risk of losing important messages. Contact Form 7 recommends installing a separate plugin called <a href=\"%s\"><strong>Flamingo</strong></a>, which is dedicated to storing messages in the database.",
            &["https://contactform7.com/save-submitted-messages-with-flamingo/"],
        ),
        (
            "If you use contact forms for customer relationship management, consider activating the <a href=\"%s\"><strong>Brevo</strong></a> integration. With the integration, Contact Form 7 can safely connect to the leading CRM platform in Europe, while protecting user privacy.",
            &["https://contactform7.com/sendinblue-integration/"],
        ),
    ];
    let normal = postbox(
        "wpcf7_dashboard_right_now",
        &translate("At a Glance"),
        &right_now(site, board)?,
    ) + &postbox("wpcf7_dashboard_news", &translate("News"), &news(board)?);
    let side = postbox("wpcf7_get_support", &translate("Get Support"), &support())
        + &postbox(
            "wpcf7_spam_protection",
            &translate("Spam Protection"),
            &paragraphs(&protection),
        )
        + &postbox(
            "wpcf7_save_messages",
            &translate("Save Messages"),
            &paragraphs(&messages),
        );
    let container = |n: u8, context: &str, boxes: &str| {
        format!(
            "\t<div id=\"postbox-container-{n}\" class=\"postbox-container\">\n\t<div id=\"{context}-sortables\" class=\"meta-box-sortables\">{boxes}</div>\t</div>\n"
        )
    };
    let hidden = |id: &str, action: &str| {
        format!(
            "<input type=\"hidden\" id=\"{id}\" name=\"{id}\" value=\"{}\" />",
            esc_attr(&site.nonce(action))
        )
    };
    let dashboard = format!(
        "<div id=\"dashboard-widgets\" class=\"metabox-holder\">\n{}{}{}{}</div>\n\n\t{}{}",
        container(1, "normal", &normal),
        container(2, "side", &side),
        container(3, "column3", ""),
        container(4, "column4", ""),
        hidden("closedpostboxesnonce", "closedpostboxes"),
        hidden("meta-box-order-nonce", "meta-box-order"),
    );
    let mut f = Formatter::new();
    f.start("div", &[("class", Att::text("wrap"))]);
    f.start("h1", &[]);
    f.append_preformatted(&esc_html(&translate("Contact Form 7 Dashboard")));
    f.end_tag("h1");
    let action = request(site, "action");
    f.call(&notices(site, &here, "wpcf7-dashboard", &action, None));
    f.start("div", &[("id", Att::text("dashboard-widgets-wrap"))]);
    f.call(&dashboard);
    Ok(f.print())
}

#[cfg(test)]
mod tests;

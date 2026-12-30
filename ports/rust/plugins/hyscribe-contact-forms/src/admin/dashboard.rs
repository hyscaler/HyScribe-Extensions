// SPDX-License-Identifier: AGPL-3.0-or-later

//! The Contact Form 7 Dashboard (`admin/dashboard.php`) and the widgets of
//! `admin/includes/dashboard.php`, laid out as `wp_dashboard()` and
//! `do_meta_boxes()` lay them out for a user who has not moved, closed or
//! hidden one.

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::{plural, translate};

use super::{Here, Site, notices, number, request};
use crate::formatter::Formatter;
use crate::text::Att;

/// `wpcf7_dashboard_widgets()`: each widget's ID, title and context.
const WIDGETS: [(&str, &str, &str); 5] = [
    ("wpcf7_dashboard_right_now", "At a Glance", "normal"),
    ("wpcf7_dashboard_news", "News", "normal"),
    ("wpcf7_get_support", "Get Support", "side"),
    ("wpcf7_spam_protection", "Spam Protection", "side"),
    ("wpcf7_save_messages", "Save Messages", "side"),
];

/// The page, `count` the contact forms there are.
pub fn page(site: &dyn Site, count: u64) -> Result<String, String> {
    let here = Here::new(site)?;
    let mut f = Formatter::new();
    f.start("div", &[("class", Att::text("wrap"))]);
    f.start("h1", &[]);
    f.append_preformatted(&esc_html(&translate("Contact Form 7 Dashboard")));
    f.end_tag("h1");
    let action = request(site, "action");
    f.call(&notices(site, &here, "wpcf7-dashboard", &action, None));
    f.start("div", &[("id", Att::text("dashboard-widgets-wrap"))]);
    f.call(&dashboard(site, count));
    Ok(f.print())
}

/// `wp_dashboard()` of the screen, which sets no column count.
fn dashboard(site: &dyn Site, count: u64) -> String {
    let mut out = String::from("<div id=\"dashboard-widgets\" class=\"metabox-holder\">\n");
    for (at, context) in ["normal", "side", "column3", "column4"].iter().enumerate() {
        out.push_str(&format!(
            "\t<div id=\"postbox-container-{}\" class=\"postbox-container\">\n\t{}\t</div>\n",
            at + 1,
            meta_boxes(site, context, count)
        ));
    }
    out.push_str("</div>\n\n\t");
    for (action, name) in [
        ("closedpostboxes", "closedpostboxesnonce"),
        ("meta-box-order", "meta-box-order-nonce"),
    ] {
        out.push_str(&format!(
            "<input type=\"hidden\" id=\"{name}\" name=\"{name}\" value=\"{}\" />",
            esc_attr(&site.nonce(action))
        ));
    }
    out
}

/// `do_meta_boxes( $screen, $context, '' )`.
fn meta_boxes(site: &dyn Site, context: &str, count: u64) -> String {
    let mut out = format!("<div id=\"{context}-sortables\" class=\"meta-box-sortables\">");
    for (id, title, _) in WIDGETS.iter().filter(|(_, _, held)| *held == context) {
        let title = translate(title);
        out.push_str(&format!(
            "<div id=\"{id}\" class=\"postbox \"  role=\"region\" aria-label=\"{}\">\n<div class=\"postbox-header\"><h2 class=\"hndle\" id=\"{id}-title\">{title}</h2>\n<div class=\"handle-actions hide-if-no-js\">",
            esc_attr(&title)
        ));
        let buttons = [
            (
                "Move up",
                "handle-order-higher",
                "order-higher-indicator",
                "-handle-order-higher-description",
                "",
            ),
            (
                "Move down",
                "handle-order-lower",
                "order-lower-indicator",
                "-handle-order-lower-description",
                "",
            ),
            (
                "Show or hide panel",
                "handlediv",
                "toggle-indicator",
                "-handlediv",
                " aria-expanded=\"true\"",
            ),
        ];
        for (label, class, indicator, suffix, expanded) in buttons {
            let label = translate(label);
            out.push_str(&format!(
                "<span class=\"wp-tooltip wp-is-tooltip\">\n\t\t\t\t<button aria-label=\"{}\" type=\"button\" class=\"{class} wp-tooltip__toggle\"{expanded} aria-describedby=\"{id}-title\">\n\t\t\t\t\t\t\t<span class=\"screen-reader-text\">{label}</span>\n\t\t\t\t\t\t\t<span class=\"{indicator}\" aria-hidden=\"true\"></span>\n\t\t\t\t\t\t</button>\n\t\t\t\t<span popover=\"hint\" id=\"{id}{suffix}\" class=\"wp-tooltip__bubble\" role=\"tooltip\"><span id=\"{id}{suffix}-text\" class=\"wp-tooltip__text\">{}</span></span></span>",
                esc_attr(&label),
                esc_html(&label),
            ));
        }
        out.push_str("</div></div><div class=\"inside\">\n");
        out.push_str(&widget(site, id, count));
        out.push_str("</div>\n</div>\n");
    }
    out.push_str("</div>");
    out
}

/// What a widget's callback prints.
fn widget(site: &dyn Site, id: &str, count: u64) -> String {
    match id {
        "wpcf7_dashboard_right_now" => right_now(site, count),
        "wpcf7_dashboard_news" => news(),
        "wpcf7_get_support" => get_support(),
        "wpcf7_spam_protection" => paragraphs(&[
            translate("Spammers target everything. Your contact forms are not an exception."),
            translate("To provide effective protection, Contact Form 7 recommends using <a href=\"%1$s\"><strong>Turnstile</strong></a> (good at blocking bots) and <a href=\"%2$s\"><strong>Akismet</strong></a> (good at blocking human spammers) together.")
                .replace("%1$s", "https://contactform7.com/turnstile-integration/")
                .replace("%2$s", "https://contactform7.com/spam-filtering-with-akismet/"),
            translate("You can also block submissions that contain specific keywords or come from specific IP addresses (<a href=\"%s\"><strong>Disallowed list</strong></a>).")
                .replace("%s", "https://contactform7.com/comment-blacklist/"),
        ]),
        _ => paragraphs(&[
            translate("Contact Form 7 itself doesn&#8217;t have a feature to store submitted messages; therefore, there is always a risk of losing important messages. Contact Form 7 recommends installing a separate plugin called <a href=\"%s\"><strong>Flamingo</strong></a>, which is dedicated to storing messages in the database.")
                .replace("%s", "https://contactform7.com/save-submitted-messages-with-flamingo/"),
            translate("If you use contact forms for customer relationship management, consider activating the <a href=\"%s\"><strong>Brevo</strong></a> integration. With the integration, Contact Form 7 can safely connect to the leading CRM platform in Europe, while protecting user privacy.")
                .replace("%s", "https://contactform7.com/sendinblue-integration/"),
        ]),
    }
}

/// `wpcf7_dashboard_right_now()`. No integration service is ported,
/// Flamingo is not, and no update of the plugin is told an extension.
fn right_now(site: &dyn Site, count: u64) -> String {
    let mut f = Formatter::new();
    f.start("ul", &[]);
    f.start("li", &[("class", Att::text("page-count"))]);
    f.start("a", &[("href", Att::Text(site.page_url("wpcf7")))]);
    let forms = plural("%s Contact form", "%s Contact forms", count);
    f.append_preformatted(&esc_html(&forms.replace("%s", &number(count))));
    f.end_tag("ul");
    f.start("p", &[]);
    let running = translate("Contact Form 7 version %s is running.");
    f.append_preformatted(&esc_html(&running.replace("%s", crate::VERSION)));
    f.print()
}

/// `wpcf7_dashboard_news()` as its Ajax action answers it while the site
/// makes no outbound request: `wp_widget_rss_output()` of the feed
/// SimplePie could not fetch. The port does not fetch the feed, nor does
/// it package the admin script that asks for it after the page.
fn news() -> String {
    format!(
        "<div class=\"cf7com-news hide-if-no-js\"><div class=\"rss-widget\"><p><strong>{}</strong> {}</p></div></div>",
        translate("RSS Error:"),
        esc_html(&format!(
            "WP HTTP Error: User has blocked requests through HTTP to the URL: {NEWS_FEED}."
        )),
    )
}

/// The feed of `wpcf7_dashboard_cf7com_news()`.
const NEWS_FEED: &str = "https://contactform7.com/feed/";

/// `wpcf7_get_support()`.
fn get_support() -> String {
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
    let docs = translate("Or, consult the <a href=\"%1$s\">docs</a> and <a href=\"%2$s\">FAQ</a>.");
    f.append_preformatted(
        &docs
            .replace("%1$s", "https://contactform7.com/docs/")
            .replace("%2$s", "https://contactform7.com/faq/"),
    );
    f.print()
}

/// A formatter of paragraphs, each its own `p`.
fn paragraphs(texts: &[String]) -> String {
    let mut f = Formatter::new();
    for text in texts {
        f.start("p", &[]);
        f.append_preformatted(text);
    }
    f.print()
}

#[cfg(test)]
mod tests;

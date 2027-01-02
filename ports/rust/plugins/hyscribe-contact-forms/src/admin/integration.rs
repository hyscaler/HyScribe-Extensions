// SPDX-License-Identifier: AGPL-3.0-or-later

//! The Integration page (`admin/integration.php`, `includes/integration.php`):
//! each service's card, the setup forms of reCAPTCHA and Turnstile
//! (`modules/recaptcha/service.php`, `modules/turnstile/service.php`) and
//! their saves and resets on `load-contact_page_wpcf7-integration`. Brevo,
//! Stripe and Constant Contact show their cards; their setup is not ported.
//! A setup form shows the secret key masked and, unlike PHP's, does not
//! hold it in a hidden field: the reset it posts does not read it.

use alloc::boxed::Box;
use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::format::{esc_attr, esc_html};
use hyscribe_sdk::i18n::{translate, translate_with_context};

use super::save::Plan;
use super::{Here, Site, kses, link, nonce_field, notice, notices, request};
use crate::escape::esc_url;
use crate::formatter::Formatter;
use crate::json::Json;
use crate::services::{Keys, Services, mask_password};
use crate::text::Att;

/// The page's slug.
pub(crate) const SLUG: &str = "wpcf7-integration";

/// A service, in the order Contact Form 7 adds them on `wpcf7_init`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Service {
    Brevo,
    Akismet,
    Turnstile,
    Recaptcha,
    Stripe,
    ConstantContact,
}

use Service::{Akismet, Brevo, ConstantContact, Recaptcha, Stripe, Turnstile};

const SERVICES: [Service; 6] = [
    Brevo,
    Akismet,
    Turnstile,
    Recaptcha,
    Stripe,
    ConstantContact,
];

impl Service {
    /// `service_exists( $name )`.
    fn named(name: &str) -> Option<Service> {
        SERVICES.into_iter().find(|service| service.name() == name)
    }

    fn name(self) -> &'static str {
        match self {
            Brevo => "sendinblue",
            Akismet => "akismet",
            Turnstile => "turnstile",
            Recaptcha => "recaptcha",
            Stripe => "stripe",
            ConstantContact => "constant_contact",
        }
    }

    fn title(self) -> String {
        translate(match self {
            Brevo => "Brevo",
            Akismet => "Akismet",
            Turnstile => "Turnstile",
            Recaptcha => "reCAPTCHA",
            Stripe => "Stripe",
            ConstantContact => "Constant Contact",
        })
    }

    /// `get_categories()`, by their titles.
    fn category(self) -> String {
        translate(match self {
            Brevo | ConstantContact => "Email marketing",
            Akismet | Turnstile | Recaptcha => "Spam protection",
            Stripe => "Payments",
        })
    }

    /// `link()`.
    fn link(self) -> String {
        let (url, text) = match self {
            Brevo => ("https://get.brevo.com/wpcf7-integration", "brevo.com"),
            Akismet => ("https://akismet.com/", "akismet.com"),
            Turnstile => (
                "https://www.cloudflare.com/application-services/products/turnstile/",
                "cloudflare.com",
            ),
            Recaptcha => (
                "https://www.google.com/recaptcha/intro/index.html",
                "google.com/recaptcha",
            ),
            Stripe => ("https://stripe.com/", "stripe.com"),
            ConstantContact => return String::new(),
        };
        link(url, text, None)
    }

    /// `is_active()`; Akismet needs its plugin, which HyScribe has not.
    fn is_active(self, services: &Services) -> bool {
        match self {
            Brevo => services.brevo,
            Akismet => false,
            Turnstile => services.turnstile.is_some(),
            Recaptcha => services.recaptcha.is_some(),
            Stripe => services.stripe,
            ConstantContact => services.constant_contact.is_some(),
        }
    }

    /// The description, the documentation's link and its text, and the
    /// active line of `display()`; Constant Contact has a display of its own.
    fn texts(self) -> [&'static str; 4] {
        match self {
            Brevo => [
                "Store and organize your contacts while protecting user privacy on Brevo, the leading CRM & email marketing platform in Europe. Brevo offers unlimited contacts and advanced marketing features.",
                "https://contactform7.com/sendinblue-integration/",
                "Brevo integration",
                "Brevo is active on this site.",
            ],
            Akismet => [
                "CAPTCHAs are designed to distinguish spambots from humans, and are therefore helpless against human spammers. In contrast to CAPTCHAs, Akismet checks form submissions against the global database of spam; this means Akismet is a comprehensive solution against spam. This is why we consider Akismet to be the centerpiece of the spam prevention strategy.",
                "https://contactform7.com/spam-filtering-with-akismet/",
                "Spam filtering with Akismet",
                "Akismet is active on this site.",
            ],
            Turnstile => [
                "Turnstile is Cloudflare&#8217;s smart CAPTCHA alternative, which confirms web visitors are real and blocks unwanted bots without slowing down web experiences for real users.",
                "https://contactform7.com/turnstile-integration/",
                "Cloudflare Turnstile integration",
                "Turnstile is active on this site.",
            ],
            Recaptcha => [
                "reCAPTCHA protects you against spam and other types of automated abuse. With Contact Form 7&#8217;s reCAPTCHA integration module, you can block abusive form submissions by spam bots.",
                "https://contactform7.com/recaptcha/",
                "reCAPTCHA (v3)",
                "reCAPTCHA is active on this site.",
            ],
            Stripe | ConstantContact => [
                "Stripe is a simple and powerful way to accept payments online. Stripe has no setup fees, no monthly fees, and no hidden costs. Millions of businesses rely on Stripe&#8217;s software tools to accept payments securely and expand globally.",
                "https://contactform7.com/stripe-integration/",
                "Stripe integration",
                "Stripe is active on this site.",
            ],
        }
    }

    /// `admin_notice( $message )`.
    fn admin_notice(self, message: &str) -> String {
        let invalid = match self {
            Brevo => format!(
                "<strong>{}</strong>: {}",
                translate("Error"),
                translate("Invalid key values.")
            ),
            _ => translate("<strong>Error:</strong> Invalid key values."),
        };
        let (kind, text) = match (self, message) {
            (Brevo, "unauthorized") => (
                "error",
                format!(
                    "<strong>{}</strong>: {}",
                    translate("Error"),
                    translate(
                        "You have not been authenticated. Make sure the provided API key is correct."
                    )
                ),
            ),
            (Brevo | Turnstile | Recaptcha | Stripe, "invalid") => ("error", invalid),
            (Brevo | Turnstile | Recaptcha | Stripe, "success") => {
                ("success", translate("Settings saved."))
            }
            (ConstantContact, "reset") => ("success", translate("API configuration cleared.")),
            _ => return String::new(),
        };
        notice(kind, &text)
    }
}

/// A service's `menu_page_url( $args )`: the page with the service and
/// `args`.
fn page_url(here: &Here, service: Service, args: &[(&str, &str)]) -> String {
    let url = here
        .list
        .with(&[("page", SLUG), ("service", service.name())]);
    url.with(args).text()
}

/// `submit_button( $text, $type, $name )`.
fn submit_button(text: &str, class: &str, name: &str) -> String {
    format!(
        "<p class=\"submit\"><input type=\"submit\" name=\"{name}\" id=\"{name}\" class=\"button {class}\" value=\"{}\"  /></p>",
        esc_attr(text)
    )
}

/// `submit_button()` of the keys' reset.
fn remove_keys() -> String {
    submit_button(
        &translate_with_context("Remove Keys", "API keys"),
        "button-small",
        "reset",
    )
}

/// `display_setup()` of reCAPTCHA or Turnstile, the secret's hidden field
/// left out.
fn setup_form(
    site: &dyn Site,
    here: &Here,
    service: Service,
    keys: Option<&Keys>,
    global: bool,
) -> String {
    let action = esc_url(&page_url(here, service, &[("action", "setup")]));
    let field = |name: &str| {
        format!(
            "<input type=\"text\" aria-required=\"true\" value=\"\" id=\"{name}\" name=\"{name}\" class=\"regular-text code\" />"
        )
    };
    let (sitekey, secret, submit) = match keys {
        Some(keys) => (
            format!(
                "{}<input type=\"hidden\" value=\"{}\" id=\"sitekey\" name=\"sitekey\" />",
                esc_html(&keys.sitekey),
                esc_attr(&keys.sitekey)
            ),
            esc_html(&mask_password(&keys.secret, 4, 4)),
            if global { String::new() } else { remove_keys() },
        ),
        None => (
            field("sitekey"),
            field("secret"),
            submit_button(&translate("Save Changes"), "button-primary", "submit"),
        ),
    };
    format!(
        "<form method=\"post\" action=\"{action}\">\n{}<table class=\"form-table\">\n<tbody>\n<tr>\n\t<th scope=\"row\"><label for=\"sitekey\">{}</label></th>\n\t<td>{sitekey}</td>\n</tr>\n<tr>\n\t<th scope=\"row\"><label for=\"secret\">{}</label></th>\n\t<td>{secret}</td>\n</tr>\n</tbody>\n</table>\n{submit}</form>\n",
        nonce_field(site, here, &format!("wpcf7-{}-setup", service.name())),
        esc_html(&translate("Site Key")),
        esc_html(&translate("Secret Key")),
    )
}

/// A paragraph of `display()`'s.
fn paragraph(f: &mut Formatter, atts: &[(&str, Att)], text: &str) {
    f.start("p", atts);
    f.append_preformatted(text);
    f.end_tag("p");
}

/// Constant Contact's `display()`: the notice of its removal, and its
/// stored keys with a reset while it has any.
fn constant_contact(site: &dyn Site, here: &Here, keys: Option<&Keys>) -> String {
    let mut f = Formatter::with(kses::ACTION_FORM);
    let removed = link(
        "https://contactform7.com/2024/02/02/we-end-the-constant-contact-integration/",
        &translate("The Constant Contact integration has been removed."),
        None,
    );
    paragraph(&mut f, &[], &removed);
    if let Some(keys) = keys {
        let action = esc_url(&page_url(here, ConstantContact, &[("action", "setup")]));
        f.start(
            "form",
            &[("method", Att::text("post")), ("action", Att::Text(action))],
        );
        f.call(&nonce_field(site, here, "wpcf7-constant-contact-setup"));
        f.start("table", &[("class", Att::text("form-table"))]);
        f.start("tbody", &[]);
        let rows = [
            ("client_id", "API Key", esc_html(&keys.sitekey), "tr"),
            (
                "client_secret",
                "App Secret",
                esc_html(&mask_password(&keys.secret, 4, 4)),
                "table",
            ),
        ];
        for (id, label, value, end) in rows {
            f.start("tr", &[]);
            f.start("th", &[("scope", Att::text("row"))]);
            f.start("label", &[("for", Att::text(id))]);
            f.append_preformatted(&esc_html(&translate(label)));
            f.end_tag("th");
            f.start("td", &[]);
            f.append_preformatted(&value);
            f.end_tag(end);
        }
        f.call(&remove_keys());
    }
    f.print()
}

/// `display( $action )`.
fn display(
    site: &dyn Site,
    here: &Here,
    services: &Services,
    service: Service,
    action: &str,
) -> String {
    if service == ConstantContact {
        return constant_contact(site, here, services.constant_contact.as_ref());
    }
    let screen = match service {
        Akismet => &[],
        _ => kses::ACTION_FORM,
    };
    let mut f = Formatter::with(screen);
    let [text, url, anchor, active] = service.texts();
    paragraph(&mut f, &[], &esc_html(&translate(text)));
    f.start("p", &[]);
    f.start("strong", &[]);
    f.append_preformatted(&link(url, &translate(anchor), None));
    f.end_tag("p");
    if service.is_active(services) {
        let class = [("class", Att::text("dashicons-before dashicons-yes"))];
        paragraph(&mut f, &class, &esc_html(&translate(active)));
    }
    let keys = match service {
        Turnstile => Some(services.turnstile.as_ref()),
        Recaptcha => Some(services.recaptcha.as_ref()),
        _ => None,
    };
    let secure = site.origin().starts_with("https://");
    match (service, keys, action) {
        (Akismet, ..) => {}
        (_, Some(keys), "setup") => {
            let global = service == Recaptcha && services.recaptcha_global;
            f.call(&setup_form(site, here, service, keys, global));
        }
        (Stripe, ..) if !secure => {
            let class = [("class", Att::text("dashicons-before dashicons-warning"))];
            let text = "Stripe is not available on this site. It requires an HTTPS-enabled site.";
            paragraph(&mut f, &class, &esc_html(&translate(text)));
        }
        _ => {
            let href = esc_url(&page_url(here, service, &[("action", "setup")]));
            f.start("p", &[]);
            f.start(
                "a",
                &[("href", Att::Text(href)), ("class", Att::text("button"))],
            );
            f.append_preformatted(&esc_html(&translate("Setup integration")));
            f.end_tag("p");
        }
    }
    f.print()
}

/// `list_services()`' card of a service, its `display()` given the
/// action where it is the only one listed.
fn card(
    site: &dyn Site,
    here: &Here,
    services: &Services,
    service: Service,
    action: &str,
) -> String {
    let class = match service.is_active(services) {
        true => "card active",
        false => "card",
    };
    format!(
        "<div class=\"{class}\" id=\"{}\">\n<h2 class=\"title\">{}</h2>\n<div class=\"infobox\">\n{}<br />\n{}</div>\n<br class=\"clear\" />\n\n<div class=\"inside\">\n{}</div>\n</div>\n",
        esc_attr(service.name()),
        esc_html(&service.title()),
        esc_html(&service.category()),
        service.link(),
        display(site, here, services, service, action),
    )
}

/// The page; a request whose URL has an argument with brackets is refused.
pub fn page(site: &dyn Site) -> Result<String, String> {
    let here = Here::new(site)?;
    let mut f = Formatter::with(kses::ACTION_FORM);
    let atts = [
        ("class", Att::text("wrap")),
        ("id", Att::text("wpcf7-integration")),
    ];
    f.start("div", &atts);
    f.start("h1", &[]);
    f.append_preformatted(&esc_html(&translate("Integration with External API")));
    f.end_tag("h1");
    f.start("p", &[]);
    let text = translate(
        "You can expand the possibilities of your contact forms by integrating them with external services. For details, see <a href=\"%s\">Integration with external APIs</a>.",
    );
    f.append_preformatted(&text.replace(
        "%s",
        "https://contactform7.com/integration-with-external-apis/",
    ));
    f.end_tag("p");
    let action = request(site, "action");
    let services = site.services();
    let mut printed = notices(site, &here, SLUG, &action, None);
    match Service::named(&request(site, "service")) {
        Some(service) => {
            printed.push_str(&service.admin_notice(&request(site, "message")));
            printed.push_str(&card(site, &here, &services, service, &action));
        }
        None => {
            for service in SERVICES {
                printed.push_str(&card(site, &here, &services, service, ""));
            }
        }
    }
    f.call(&printed);
    Ok(f.print())
}

/// `wpcf7_superglobal_post( $name )` of a string.
fn posted(post: &Json, name: &str) -> String {
    match post.get(name) {
        Some(Json::Text(text)) => String::from(crate::text::strip_ws(&super::no_null(text))),
        _ => String::new(),
    }
}

/// `wpcf7_load_integration_page()`: the setup a service's form posts. The
/// setup of a service the port does not talk to ends the request.
pub(crate) fn load(site: &dyn Site) -> Result<Option<Plan>, String> {
    let Some(service) = Service::named(&request(site, "service")) else {
        return Ok(None);
    };
    if request(site, "action") != "setup" || service == Akismet {
        return Ok(None);
    }
    if [Brevo, Stripe, ConstantContact].contains(&service) {
        let text = translate("Setting up %s is not part of this port.");
        return Ok(Some(Plan::Die(text.replace("%s", &service.title()), 501)));
    }
    // The host does not serve `REQUEST_METHOD`: a request with fields
    // posted is taken as the POST the form sends.
    let post = Json::parse(&site.post()).unwrap_or_default();
    if post.items().is_empty() {
        return Ok(None);
    }
    let here = Here::new(site)?;
    let name = service.name();
    if let Some(die) = super::save::expired(site, &format!("wpcf7-{name}-setup")) {
        return Ok(Some(die));
    }
    // reCAPTCHA reads `$_POST['reset']` as it is posted.
    let reset = match service {
        Recaptcha => post.get("reset").is_some_and(Json::truthy),
        _ => crate::text::truthy(&posted(&post, "reset")),
    };
    let mut entries: Vec<(String, Json)> = Vec::new();
    let args: &[(&str, &str)] = if reset {
        entries.push((name.into(), Json::Null));
        &[("action", "setup")]
    } else {
        let (sitekey, secret) = (posted(&post, "sitekey"), posted(&post, "secret"));
        if crate::text::truthy(&sitekey) && crate::text::truthy(&secret) {
            let keys = Json::Map(Vec::from([(sitekey, Json::Text(secret))]));
            entries.push((name.into(), keys));
            &[("message", "success")]
        } else {
            &[("action", "setup"), ("message", "invalid")]
        }
    };
    if service == Recaptcha && site.services().v2v3 {
        entries.push(("recaptcha_v2_v3_warning".into(), Json::Bool(false)));
    }
    let redirect = Plan::Redirect(page_url(&here, service, args));
    Ok(Some(match entries.is_empty() {
        true => redirect,
        false => Plan::Update(entries, Box::new(redirect)),
    }))
}

/// `WPCF7::update_option()` of each entry: `array_merge()` of the stored
/// option and the entry, a key kept where it was.
pub(crate) fn update(option: Json, entries: Vec<(String, Json)>) -> Json {
    let mut held = match option {
        Json::Map(held) => held,
        _ => Vec::new(),
    };
    for (name, value) in entries {
        match held.iter_mut().find(|(key, _)| *key == name) {
            Some(entry) => entry.1 = value,
            None => held.push((name, value)),
        }
    }
    Json::Map(held)
}

#[cfg(test)]
mod tests;

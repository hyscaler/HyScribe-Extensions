// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WPCF7_ConfigValidator` (`includes/config-validator/`): the checks of a
//! form's template, mail, messages and additional settings, the errors
//! `_config_validation` keeps and their messages.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;

use crate::form::ContactForm;
use crate::form_tag::{Feature, FormTag, scan, supports};
use crate::json::Json;
use crate::mail::{replace_with, strip_newline};
use crate::submission::{Check, do_pipe, rules};
use crate::text::trim;

/// `WPCF7_ConfigValidator::error_codes`.
const CODES: [&str; 17] = [
    "maybe_empty",
    "invalid_mailbox_syntax",
    "email_not_in_site_domain",
    "html_in_message",
    "multiple_controls_in_label",
    "file_not_found",
    "unavailable_names",
    "invalid_mail_header",
    "deprecated_settings",
    "file_not_in_content_dir",
    "unavailable_html_elements",
    "attachments_overweight",
    "dots_in_names",
    "colons_in_names",
    "upload_filesize_overlimit",
    "unsafe_email_without_protection",
    "stripe_deviation",
];

/// The public query variables `detect_unavailable_names()` refuses.
const QUERY_VARS: [&str; 46] = [
    "m",
    "p",
    "posts",
    "w",
    "cat",
    "withcomments",
    "withoutcomments",
    "s",
    "search",
    "exact",
    "sentence",
    "calendar",
    "page",
    "paged",
    "more",
    "tb",
    "pb",
    "author",
    "order",
    "orderby",
    "year",
    "monthnum",
    "day",
    "hour",
    "minute",
    "second",
    "name",
    "category_name",
    "tag",
    "feed",
    "author_name",
    "static",
    "pagename",
    "page_id",
    "error",
    "attachment",
    "attachment_id",
    "subpost",
    "subpost_id",
    "preview",
    "robots",
    "taxonomy",
    "term",
    "cpage",
    "post_type",
    "embed",
];

/// What the checks read of the site.
pub(crate) struct Env<'a> {
    /// `get_bloginfo( 'admin_email', 'raw' )`.
    pub(crate) admin_email: &'a str,
    /// `home_url()`, also `network_home_url()` on a single site.
    pub(crate) home: &'a str,
    /// Whether the `wpcf7` option holds reCAPTCHA or Turnstile keys.
    pub(crate) captcha: bool,
    /// `wp_strip_all_tags( $text )`.
    pub(crate) strip_all_tags: &'a dyn Fn(&str) -> Result<String, String>,
}

/// The errors of each section, in the order they were added; each error
/// its code and arguments.
#[derive(Clone, Debug, Default, PartialEq)]
pub(crate) struct Errors(Vec<(String, Vec<(String, Json)>)>);

/// An array's entries, a list's keyed by position.
fn entries(json: &Json) -> Vec<(String, Json)> {
    match json {
        Json::Map(entries) => entries.clone(),
        Json::List(items) => items
            .iter()
            .cloned()
            .enumerate()
            .map(|(n, item)| (n.to_string(), item))
            .collect(),
        _ => Vec::new(),
    }
}

/// `get_doc_link( $code )`.
fn doc_link(code: &str) -> String {
    format!(
        "https://contactform7.com/configuration-errors/{}",
        code.replace('_', "-")
    )
}

/// `wp_parse_args( $args, $defaults )` of two maps.
fn parse_args(args: &Json, defaults: Vec<(String, Json)>) -> Vec<(String, Json)> {
    let mut out = defaults;
    if let Json::Map(given) = args {
        for (key, value) in given {
            match out.iter_mut().find(|(held, _)| held == key) {
                Some(entry) => entry.1 = value.clone(),
                None => out.push((key.clone(), value.clone())),
            }
        }
    }
    out
}

impl Errors {
    /// `add_error( $section, $code, $args )` with a code it knows.
    fn add(&mut self, section: &str, code: &str, args: &Json) {
        let defaults = Vec::from([
            ("message".to_string(), Json::text("")),
            ("params".to_string(), Json::List(Vec::new())),
        ]);
        let mut args = parse_args(args, defaults);
        let link = Json::Text(doc_link(code));
        match args.iter_mut().find(|(key, _)| key == "link") {
            Some((_, Json::Null)) | None => {
                args.retain(|(key, _)| key != "link");
                args.push(("link".into(), link));
            }
            Some(_) => {}
        }
        let error = (code.to_string(), Json::Map(args));
        match self.0.iter_mut().find(|(held, _)| held == section) {
            Some((_, errors)) => errors.push(error),
            None => self.0.push((section.into(), Vec::from([error]))),
        }
    }

    /// An error with its message and its parameters.
    fn error(&mut self, section: &str, code: &str, message: &str, params: Vec<(&str, String)>) {
        let params = match params.is_empty() {
            true => Json::List(Vec::new()),
            false => Json::map(
                params
                    .into_iter()
                    .map(|(k, v)| (k, Json::Text(v)))
                    .collect(),
            ),
        };
        let args = Json::map(Vec::from([
            ("message", Json::Text(translate(message))),
            ("params", params),
        ]));
        self.add(section, code, &args);
    }

    /// `has_error( $section, $code )`.
    fn has(&self, section: &str, code: &str) -> bool {
        self.0
            .iter()
            .any(|(held, errors)| held == section && errors.iter().any(|(c, _)| c == code))
    }

    /// `restore()`: the errors `_config_validation` keeps.
    pub(crate) fn restore(stored: &Json) -> Errors {
        let mut errors = Errors::default();
        for (section, kept) in &entries(stored) {
            for error in kept.items() {
                let code = error.get("code").map(Json::string).unwrap_or_default();
                if CODES.contains(&code.as_str()) {
                    let args = error.get("args").cloned().unwrap_or_default();
                    errors.add(section, &code, &args);
                }
            }
        }
        errors
    }

    /// `count_errors()`.
    pub(crate) fn count(&self) -> usize {
        self.0.iter().map(|(_, errors)| errors.len()).sum()
    }

    /// The value `save()` writes to `_config_validation`, none to delete it.
    pub(crate) fn stored(&self) -> Option<Json> {
        let sections = self.0.iter().map(|(section, errors)| {
            let errors = errors.iter().map(|(code, args)| {
                Json::map(Vec::from([
                    ("code", Json::Text(code.clone())),
                    ("args", args.clone()),
                ]))
            });
            (section.clone(), Json::List(errors.collect()))
        });
        let sections: Vec<(String, Json)> = sections.collect();
        (!sections.is_empty()).then_some(Json::Map(sections))
    }

    /// `collect_error_messages( array( 'decodes_html_entities' => true ) )`.
    pub(crate) fn messages(&self) -> Result<Json, String> {
        let mut out = Vec::new();
        for (section, errors) in &self.0 {
            let mut listed = Vec::new();
            for (code, args) in errors {
                let message = args.get("message").cloned().unwrap_or_default();
                let params = args.get("params").cloned().unwrap_or_default();
                let message = match (message.truthy(), params.truthy()) {
                    (false, _) => translate("Configuration error is detected."),
                    (true, false) => message.string(),
                    (true, true) => build_message(&message.string(), &params),
                };
                let link = args.get("link").map(Json::string).unwrap_or_default();
                if !link.is_empty() && link != doc_link(code) {
                    return Err(format!("the stored link {link:?} is not ported"));
                }
                listed.push(Json::map(Vec::from([
                    ("message", Json::Text(decode_entities(&message)?)),
                    ("link", Json::Text(link)),
                ])));
            }
            out.push((section.clone(), Json::List(listed)));
        }
        let listed = out
            .iter()
            .enumerate()
            .all(|(n, (key, _))| *key == n.to_string());
        Ok(match listed {
            true => Json::List(out.into_iter().map(|(_, errors)| errors).collect()),
            false => Json::Map(out),
        })
    }
}

/// `build_message( $message, $params )`: `%key%` in any case for each
/// parameter with a plain key.
fn build_message(message: &str, params: &Json) -> String {
    let mut message = String::from(message);
    let Json::Map(params) = params else {
        return message;
    };
    for (key, value) in params {
        let plain = !key.is_empty() && key.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'_');
        if plain {
            message = replace_ignoring_case(&message, &format!("%{key}%"), &value.string());
        }
    }
    message
}

/// `str_ireplace( $search, $replace, $subject )` of an ASCII search.
fn replace_ignoring_case(subject: &str, search: &str, replace: &str) -> String {
    let lower = subject.to_ascii_lowercase();
    let search = search.to_ascii_lowercase();
    let mut out = String::new();
    let mut at = 0;
    while let Some(found) = lower.get(at..).and_then(|rest| rest.find(&search)) {
        out.push_str(subject.get(at..at + found).unwrap_or_default());
        out.push_str(replace);
        at += found + search.len();
    }
    out.push_str(subject.get(at..).unwrap_or_default());
    out
}

/// `html_entity_decode( $text, ENT_HTML5 )` of the numeric entities and
/// `&amp;`, `&lt;` and `&gt;`; quotes stay encoded, as the flags ask.
fn decode_entities(text: &str) -> Result<String, String> {
    let mut out = String::new();
    let mut rest = text;
    while let Some(at) = rest.find('&') {
        out.push_str(rest.get(..at).unwrap_or_default());
        let from = rest.get(at..).unwrap_or_default();
        let entity = from.get(1..).and_then(|after| after.split_once(';'));
        let named =
            |name: &str| !name.is_empty() && name.bytes().all(|b| b.is_ascii_alphanumeric());
        let decoded = match entity {
            Some(("quot" | "apos", _)) => None,
            Some(("amp", _)) => Some('&'),
            Some(("lt", _)) => Some('<'),
            Some(("gt", _)) => Some('>'),
            Some((number, _)) if number.starts_with('#') => {
                let digits = number.get(1..).unwrap_or_default();
                let (digits, radix) = match digits.strip_prefix(['x', 'X']) {
                    Some(hex) => (hex, 16),
                    None => (digits, 10),
                };
                let code = digits
                    .chars()
                    .all(|c| c.is_digit(radix))
                    .then(|| u32::from_str_radix(digits, radix).ok())
                    .flatten();
                code.filter(|c| html5_allowed(*c)).and_then(char::from_u32)
            }
            Some((name, _)) if named(name) => {
                return Err(format!("html_entity_decode() of &{name}; is not ported"));
            }
            _ => None,
        };
        match (decoded, entity) {
            (Some(c), Some((_, after))) => {
                out.push(c);
                rest = after;
            }
            _ => {
                out.push('&');
                rest = from.get(1..).unwrap_or_default();
            }
        }
    }
    out.push_str(rest);
    Ok(out)
}

/// A code point HTML5 decodes from a numeric entity, quotes left out.
fn html5_allowed(c: u32) -> bool {
    let quote = [0x22, 0x27].contains(&c);
    let text = (0x20..=0x7e).contains(&c) || [0x09, 0x0a, 0x0c].contains(&c);
    let wide = (0xa0..=0xd7ff).contains(&c)
        || (0xe000..=0x10ffff).contains(&c)
            && (c & 0xffff) < 0xfffe
            && !(0xfdd0..=0xfdef).contains(&c);
    !quote && (text || wide)
}

/// The output a mail-tag of a field can give, as
/// `WPCF7_MailTag_OutputCalculator` sums the schema's rules up.
const EMAIL: u8 = 0b100;
const TEXT: u8 = 0b010;
const BLANK: u8 = 0b001;

/// The checks over one form.
struct Validator<'a> {
    form: &'a ContactForm,
    tags: Vec<FormTag>,
    env: &'a Env<'a>,
    errors: Errors,
}

/// `WPCF7_MailTag::field_name()` of a tag's name.
fn field_name(name: &str) -> String {
    let field = ["_raw_", "_format_"].iter().fold(name, |field, prefix| {
        match name.strip_prefix(prefix).filter(|rest| !rest.is_empty()) {
            Some(rest) => trim(rest),
            None => field,
        }
    });
    field.replace('.', "_")
}

/// `wpcf7_is_email()`: `is_email()` as WordPress checks an address.
fn is_email(text: &str) -> bool {
    let Some((local, domain)) = text.split_once('@').filter(|(local, _)| !local.is_empty()) else {
        return false;
    };
    let local_ok = |c: char| c.is_ascii_alphanumeric() || "!#$%&'*+/=?^_`{|}~.-".contains(c);
    let edges = |c: char| [' ', '\t', '\n', '\r', '\0', '\u{b}'].contains(&c);
    let subs: Vec<&str> = domain.split('.').collect();
    let sub_ok = |sub: &&str| {
        sub.trim_matches(|c: char| edges(c) || c == '-') == *sub
            && !sub.is_empty()
            && sub.chars().all(|c| c.is_ascii_alphanumeric() || c == '-')
    };
    text.len() >= 6
        && local.chars().all(local_ok)
        && !domain.contains("..")
        && domain.trim_matches(|c: char| edges(c) || c == '.') == domain
        && subs.len() >= 2
        && subs.iter().all(sub_ok)
}

/// `wpcf7_is_mailbox_list( $text )`: the addresses, none when one is not.
fn mailbox_list(text: &str) -> Option<Vec<String>> {
    let text = text
        .replace("\\\"", "esc-quote")
        .replace("\\'", "esc-quote");
    let mut quoted = String::new();
    let mut rest = text.as_str();
    while let Some(at) = rest.find(['"', '\'']) {
        let quote = rest.get(at..=at).unwrap_or_default();
        let after = rest.get(at + 1..).unwrap_or_default();
        let close = after.find(|c: char| c == '\n' || quote.starts_with(c));
        quoted.push_str(rest.get(..at).unwrap_or_default());
        match close.filter(|close| {
            after
                .get(*close..)
                .is_some_and(|tail| tail.starts_with(quote))
        }) {
            Some(close) => {
                quoted.push_str("quoted-string");
                rest = after.get(close + 1..).unwrap_or_default();
            }
            None => {
                quoted.push_str(quote);
                rest = after;
            }
        }
    }
    quoted.push_str(rest);
    let mut addresses = Vec::new();
    for mailbox in quoted.split(',').map(trim).filter(|m| !m.is_empty()) {
        let angle = mailbox
            .strip_suffix('>')
            .and_then(|body| body.find('<').map(|at| (at, body)))
            .and_then(|(at, body)| body.get(at + 1..).filter(|inner| !inner.is_empty()));
        let spec = angle.unwrap_or(mailbox);
        if !is_email(spec) {
            return None;
        }
        addresses.push(spec.to_string());
    }
    Some(addresses)
}

/// `! wpcf7_is_mailbox_list( $text )`: none, or an empty list.
fn not_mailboxes(text: &str) -> bool {
    mailbox_list(text).is_none_or(|list| list.is_empty())
}

/// `wpcf7_is_email_in_domain( $email, $domain )`.
fn in_domain(email: &str, domain: &str) -> bool {
    let Some(list) = mailbox_list(email) else {
        return false;
    };
    let domain = domain.to_ascii_lowercase();
    list.iter().all(|address| {
        let at = address.rfind('@').map_or(0, |at| at + 1);
        let email_domain = address.get(at..).unwrap_or_default().to_ascii_lowercase();
        let parts: Vec<&str> = domain.split('.').collect();
        (0..parts.len()).any(|from| parts.get(from..).unwrap_or_default().join(".") == email_domain)
    })
}

/// `wpcf7_is_email_in_site_domain( $email )`.
fn in_site_domain(email: &str, home: &str) -> bool {
    let host = crate::install::url_host(home).unwrap_or_default();
    let bare = host.trim_matches([' ', '[', ']']);
    let ip = bare.parse::<core::net::Ipv4Addr>().is_ok()
        || host.contains(':') && bare.parse::<core::net::Ipv6Addr>().is_ok();
    ["localhost", "127.0.0.1"].contains(&host.as_str()) || ip || in_domain(email, &host)
}

/// `%<label(?:[ \t\n]+.*?)?>(.+?)</label>%s`: what each label holds.
fn labels(text: &str) -> Vec<&str> {
    let mut found = Vec::new();
    let mut at = 0;
    while let Some(open) = text.get(at..).and_then(|rest| rest.find("<label")) {
        let after = at + open + 6;
        let rest = text.get(after..).unwrap_or_default();
        let gt = match rest.chars().next() {
            Some('>') => Some(0),
            Some(' ' | '\t' | '\n') => rest.find('>'),
            _ => None,
        };
        let inside = gt.and_then(|gt| {
            let start = after + gt + 1;
            let close = text.get(start + 1..)?.find("</label>")?;
            Some((start, start + 1 + close))
        });
        match inside {
            Some((start, end)) => {
                found.push(text.get(start..end).unwrap_or_default());
                at = end + 8;
            }
            None => at = after,
        }
    }
    found
}

impl Validator<'_> {
    /// The scanned form-tags of `kinds`, `type` or `basetype` as `base` says.
    fn tags_of<'t>(&'t self, base: bool, kinds: &'t [&str]) -> impl Iterator<Item = &'t FormTag> {
        self.tags.iter().filter(move |tag| {
            let kind = if base { &tag.basetype } else { &tag.kind };
            kinds.contains(&kind.as_str())
        })
    }

    /// The form-tags of a feature.
    fn featured(&self, feature: Feature) -> impl Iterator<Item = &FormTag> {
        self.tags
            .iter()
            .filter(move |tag| supports(&tag.kind, feature))
    }

    /// Adds `code` to `section` when `found`, as each check does.
    fn check(&mut self, section: &str, code: &str, found: bool, message: &str) {
        if found {
            self.errors.error(section, code, message, Vec::new());
        }
    }

    /// `validate_form()`.
    fn form(&mut self) -> Result<(), String> {
        let section = "form.body";
        let text = self.form.form.as_str();
        let multiple = labels(text).into_iter().any(|inside| {
            let mut fields = 0;
            scan(inside).iter().any(|tag| {
                if supports(&tag.kind, Feature::MultipleControls) {
                    fields += tag.values.len() + usize::from(tag.has_option("free_text"));
                } else if !supports(&tag.kind, Feature::ZeroControls) && !tag.name.is_empty() {
                    fields += 1;
                }
                fields > 1
            })
        });
        let message = "Multiple form controls are in a single label element.";
        self.check(section, "multiple_controls_in_label", multiple, message);
        let mut names: Vec<String> = Vec::new();
        for tag in self
            .tags
            .iter()
            .filter(|tag| QUERY_VARS.contains(&tag.name.as_str()))
        {
            let quoted = format!("\"{}\"", tag.name);
            if !names.contains(&quoted) {
                names.push(quoted);
            }
        }
        if !names.is_empty() {
            let message = "Unavailable names (%names%) are used for form controls.";
            let params = Vec::from([("names", names.join(", "))]);
            self.errors
                .error(section, "unavailable_names", message, params);
        }
        let message = "Unavailable HTML elements are used in the form template.";
        self.check(
            section,
            "unavailable_html_elements",
            has_form_element(text),
            message,
        );
        let named = |c: char| {
            self.featured(Feature::NameAttr)
                .any(|tag| tag.raw_name.contains(c))
        };
        let (dots, colons) = (named('.'), named(':'));
        self.check(
            section,
            "dots_in_names",
            dots,
            "Dots are used in form-tag names.",
        );
        self.check(
            section,
            "colons_in_names",
            colons,
            "Colons are used in form-tag names.",
        );
        if self.tags_of(true, &["file"]).next().is_some() {
            return Err("the upload_max_filesize check of file fields is not ported".into());
        }
        let stripe = self.tags_of(false, &["stripe"]).next().is_some()
            && (self.featured(Feature::NotForStripe).next().is_some()
                || !text.contains("inert-on-payment-required"));
        let message = "Stripe is used in a way that deviates from recommended practices.";
        self.check(section, "stripe_deviation", stripe, message);
        Ok(())
    }

    /// `calc_output()` of a mail-tag's field: each rule on it narrowing
    /// what the field can give.
    fn output(&self, field: &str, raw: bool) -> Result<u8, String> {
        let mut output = EMAIL | TEXT | BLANK;
        for rule in rules(&self.tags)?.iter().filter(|rule| rule.field == field) {
            output &= match &rule.check {
                Check::Required => !BLANK,
                Check::Email => EMAIL | BLANK,
                Check::Enum(accept) => {
                    let mut values: Vec<String> = Vec::new();
                    for value in accept.iter().filter(|v| crate::text::truthy(v)) {
                        let value = match raw {
                            true => value.clone(),
                            false => do_pipe(&self.tags, field, value)?,
                        };
                        if !values.contains(&value) {
                            values.push(value);
                        }
                    }
                    match values.iter().all(|value| !not_mailboxes(value)) {
                        true => EMAIL | BLANK,
                        false => EMAIL | TEXT | BLANK,
                    }
                }
                _ => EMAIL | TEXT | BLANK,
            };
        }
        Ok(output)
    }

    /// `replace_mail_tags_with_minimum_input_callback()` of a tag's name.
    fn minimum(&self, name: &str) -> Result<String, String> {
        let field = field_name(name);
        let subscribers = self.form.is_true("subscribers_only");
        let (email, text) = ("example@example.com", "example");
        let answer = match field.as_str() {
            "_site_admin_email" => self.env.admin_email,
            "_user_agent" => text,
            "_user_email" if subscribers => email,
            "_user_email" => "",
            user if user.starts_with("_user_") && subscribers => text,
            user if user.starts_with("_user_") => "",
            special if special.starts_with('_') && special.ends_with("_email") => email,
            special if special.starts_with('_') => text,
            _ => {
                let output = self.output(&field, name.starts_with("_raw_") && name.len() > 5)?;
                match output {
                    EMAIL => email,
                    output if output & BLANK == 0 => text,
                    _ => "",
                }
            }
        };
        Ok(answer.into())
    }

    /// `replace_mail_tags( $content )`, then `wpcf7_strip_newline()`.
    fn replaced(&self, content: &str) -> Result<String, String> {
        let replaced = replace_with(content, &mut |_, name| self.minimum(name))?;
        Ok(strip_newline(&replaced))
    }

    /// `detect_invalid_mailbox_syntax()`.
    fn invalid_mailbox(&self, content: &str) -> Result<bool, String> {
        Ok(not_mailboxes(&self.replaced(content)?))
    }

    /// `detect_unsafe_email_without_protection()`.
    fn unsafe_email(&self, content: &str) -> Result<bool, String> {
        if self.form.is_true("subscribers_only") {
            return Ok(false);
        }
        if self.env.captcha {
            return Err("reCAPTCHA and Turnstile are not ported".into());
        }
        let example = "user-specified@example.com";
        let emailed = replace_with(content, &mut |whole, name| {
            let field = field_name(name);
            let tag = self.tags.iter().find(|tag| tag.name == field);
            Ok(match tag.is_some_and(|tag| tag.basetype == "email") {
                true => example.into(),
                false => whole.into(),
            })
        })?;
        Ok(self.replaced(&emailed)?.contains(example))
    }

    /// `validate_mail( $template )`.
    fn mail(&mut self, template: &str, components: &Json) -> Result<(), String> {
        let skipped = self.form.is_true("demo_mode") || self.form.is_true("skip_mail");
        let inactive = template != "mail" && !components.get("active").is_some_and(Json::truthy);
        if skipped || !components.truthy() || inactive {
            return Ok(());
        }
        let part = |name: &str| components.get(name).map(Json::string).unwrap_or_default();
        let section = |name: &str| format!("{template}.{name}");
        let empty = "There is a possible empty field.";
        let invalid = "Invalid mailbox syntax is used.";
        let unsafe_email = "Unsafe email config is used without sufficient protection.";
        let found = self.replaced(&part("subject"))?.is_empty();
        self.check(&section("subject"), "maybe_empty", found, empty);
        let (sender, at) = (part("sender"), section("sender"));
        let found = self.invalid_mailbox(&sender)?;
        self.check(&at, "invalid_mailbox_syntax", found, invalid);
        if !found && !in_site_domain(&self.replaced(&sender)?, self.env.home) {
            let message = "Sender email address does not belong to the site domain.";
            self.check(&at, "email_not_in_site_domain", true, message);
        }
        let (recipient, at) = (part("recipient"), section("recipient"));
        let found = self.invalid_mailbox(&recipient)?;
        self.check(&at, "invalid_mailbox_syntax", found, invalid);
        let unsafe_found =
            !self.errors.has(&at, "invalid_mailbox_syntax") && self.unsafe_email(&recipient)?;
        self.check(
            &at,
            "unsafe_email_without_protection",
            unsafe_found,
            unsafe_email,
        );
        self.headers(&section("additional_headers"), &part("additional_headers"))?;
        let found = self.replaced(&part("body"))?.is_empty();
        self.check(&section("body"), "maybe_empty", found, empty);
        let attachments = part("attachments");
        let files = attachments.split('\n').map(trim);
        if files
            .into_iter()
            .any(|line| !line.is_empty() && !line.starts_with('['))
        {
            return Err("attachment files are not ported".into());
        }
        Ok(())
    }

    /// `validate_mail_additional_headers()`.
    fn headers(&mut self, section: &str, content: &str) -> Result<(), String> {
        let (mut invalid_headers, mut invalid_fields, mut unsafe_fields) =
            (false, Vec::new(), false);
        for header in content.split('\n').map(trim).filter(|h| !h.is_empty()) {
            let parsed = header.split_once(':').filter(|(name, _)| {
                !name.is_empty() && name.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'-')
            });
            let Some((name, value)) = parsed else {
                invalid_headers = true;
                continue;
            };
            let (lower, value) = (name.to_ascii_lowercase(), trim(value));
            let mailbox = ["reply-to", "cc", "bcc"].contains(&lower.as_str());
            if mailbox && !value.is_empty() && self.invalid_mailbox(value)? {
                invalid_fields.push(name.to_string());
                continue;
            }
            unsafe_fields |= ["cc", "bcc"].contains(&lower.as_str()) && self.unsafe_email(value)?;
        }
        let message = "There are invalid mail header fields.";
        self.check(section, "invalid_mail_header", invalid_headers, message);
        for name in invalid_fields {
            let message = "Invalid mailbox syntax is used in the %name% field.";
            let params = Vec::from([("name", name)]);
            self.errors
                .error(section, "invalid_mailbox_syntax", message, params);
        }
        let message = "Unsafe email config is used without sufficient protection.";
        self.check(
            section,
            "unsafe_email_without_protection",
            unsafe_fields,
            message,
        );
        Ok(())
    }

    /// `validate_messages()`, Really Simple CAPTCHA's message left out.
    fn messages(&mut self) -> Result<(), String> {
        let messages = &self.form.messages;
        if !matches!(messages, Json::Map(_) | Json::List(_)) && messages.truthy() {
            return Err("messages that are not an array are not ported".into());
        }
        for (key, message) in entries(messages)
            .iter()
            .filter(|(key, _)| key != "captcha_not_match")
        {
            let Json::Text(text) = message else {
                return Err(format!("the message {key} that is not text is not ported"));
            };
            let found = (self.env.strip_all_tags)(text)? != *text;
            let section = format!("messages.{key}");
            self.check(
                &section,
                "html_in_message",
                found,
                "HTML tags are used in a message.",
            );
        }
        Ok(())
    }
}

/// `%(?:<form[\s\t>]|</form>)%i`.
fn has_form_element(text: &str) -> bool {
    let lower = text.to_ascii_lowercase();
    let opened = lower.match_indices("<form").any(|(at, _)| {
        lower
            .as_bytes()
            .get(at + 5)
            .is_some_and(|b| matches!(b, b' ' | b'\t' | b'\n' | b'\x0b' | b'\x0c' | b'\r' | b'>'))
    });
    opened || lower.contains("</form>")
}

/// `validate()` of `form`: the errors `save()` writes.
pub(crate) fn validate(form: &ContactForm, env: &Env) -> Result<Errors, String> {
    let mut validator = Validator {
        form,
        tags: scan(&form.form),
        env,
        errors: Errors::default(),
    };
    validator.form()?;
    validator.mail("mail", &form.mail)?;
    validator.mail("mail_2", &form.mail_2)?;
    validator.messages()?;
    let deprecated = form.pref("on_sent_ok").is_some() || form.pref("on_submit").is_some();
    let section = "additional_settings.body";
    validator.check(
        section,
        "deprecated_settings",
        deprecated,
        "Deprecated settings are used.",
    );
    Ok(validator.errors)
}

/// [`validate`] of a form of `template` with `text` in every mail field,
/// message and the additional settings: how many errors it found.
pub fn validate_text(template: &str, text: &str) -> Result<usize, String> {
    let field = |name: &'static str| (name, Json::text(text));
    let mail = Json::map(
        [
            "subject",
            "sender",
            "recipient",
            "additional_headers",
            "body",
            "attachments",
        ]
        .map(field)
        .into(),
    );
    let form = ContactForm {
        form: template.into(),
        additional_settings: text.into(),
        mail,
        messages: Json::map(Vec::from([field("spam")])),
        ..ContactForm::default()
    };
    let strip = |text: &str| Ok(trim(text).into());
    let env = Env {
        admin_email: "admin@site.test",
        home: "http://site.test",
        captcha: false,
        strip_all_tags: &strip,
    };
    Ok(validate(&form, &env)?.count())
}

#[cfg(test)]
mod tests;

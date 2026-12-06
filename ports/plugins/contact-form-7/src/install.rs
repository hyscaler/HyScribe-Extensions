// SPDX-License-Identifier: AGPL-3.0-or-later

//! `wpcf7_install()` (`load.php`), the activation: the `wpcf7` option and
//! the first contact form, `WPCF7_ContactFormTemplate`'s
//! (`includes/contact-form-template.php`), saved as `save()` saves it.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::{translate, translate_with_context};
use hyscribe_sdk::{ObjectKind, Value, auth, clock, context, meta, options, posts, query};

use crate::form::{ContactForm, POST_TYPE};
use crate::json::Json;
use crate::{VERSION, why};

/// `wpcf7_messages()` with the modules' messages, as `messages()` keeps
/// their defaults.
pub(crate) const MESSAGES: [(&str, &str); 23] = [
    (
        "mail_sent_ok",
        "Thank you for your message. It has been sent.",
    ),
    (
        "mail_sent_ng",
        "There was an error trying to send your message. Please try again later.",
    ),
    (
        "validation_error",
        "One or more fields have an error. Please check and try again.",
    ),
    (
        "spam",
        "There was an error trying to send your message. Please try again later.",
    ),
    (
        "accept_terms",
        "You must accept the terms and conditions before sending your message.",
    ),
    ("invalid_required", "Please fill out this field."),
    ("invalid_too_long", "This field has a too long input."),
    ("invalid_too_short", "This field has a too short input."),
    (
        "upload_failed",
        "There was an unknown error uploading the file.",
    ),
    (
        "upload_file_type_invalid",
        "You are not allowed to upload files of this type.",
    ),
    ("upload_file_too_large", "The uploaded file is too large."),
    (
        "upload_failed_php_error",
        "There was an error uploading the file.",
    ),
    ("invalid_date", "Please enter a date in YYYY-MM-DD format."),
    ("date_too_early", "This field has a too early date."),
    ("date_too_late", "This field has a too late date."),
    ("invalid_number", "Please enter a number."),
    ("number_too_small", "This field has a too small number."),
    ("number_too_large", "This field has a too large number."),
    (
        "quiz_answer_not_correct",
        "The answer to the quiz is incorrect.",
    ),
    ("captcha_not_match", "Your entered code is incorrect."),
    ("invalid_email", "Please enter an email address."),
    ("invalid_url", "Please enter a URL."),
    ("invalid_tel", "Please enter a telephone number."),
];

/// `wp_parse_url( $url, PHP_URL_HOST )` of an absolute URL, in lower case.
pub(crate) fn url_host(url: &str) -> Option<String> {
    let (_, rest) = url.split_once("://")?;
    let authority = rest.split(['/', '?', '#']).next().unwrap_or_default();
    let host = authority
        .rsplit_once('@')
        .map_or(authority, |(_, host)| host);
    let host = match host.strip_prefix('[') {
        Some(_) => host.split_inclusive(']').next().unwrap_or(host),
        None => host.split(':').next().unwrap_or(host),
    };
    Some(host.to_ascii_lowercase())
}

/// `from_email()`: the admin's address when the site is local or mails
/// from its own domain, else `wordpress@` the site's domain.
fn from_email(admin_email: &str, home: &str) -> String {
    let host = url_host(home).unwrap_or_default();
    if ["localhost", "127.0.0.1"].contains(&host.as_str()) {
        return admin_email.into();
    }
    let site = host.strip_prefix("www.").unwrap_or(&host);
    match admin_email.find('@') {
        Some(at) if admin_email.get(at + 1..) == Some(site) => admin_email.into(),
        _ => format!("wordpress@{site}"),
    }
}

/// `sprintf()` of a translated template with its `%1$s`, `%2$s` and `%s`.
fn fill(template: &str, values: &[&str]) -> String {
    let mut out = template.to_string();
    for (n, value) in values.iter().enumerate() {
        out = out.replace(&format!("%{}$s", n + 1), value);
    }
    for value in values {
        out = out.replacen("%s", value, 1);
    }
    out
}

/// The mail templates, `mail()` and `mail_2()`.
fn mails(sender: &str) -> (Json, Json) {
    let subject = fill(
        &translate_with_context("%1$s \"%2$s\"", "mail subject"),
        &["[_site_title]", "[your-subject]"],
    );
    let notice = fill(
        &translate(
            "This is a notification that a contact form was submitted on your website (%1$s %2$s).",
        ),
        &["[_site_title]", "[_site_url]"],
    );
    let body = format!(
        "{}\n{}\n\n{}\n[your-message]\n\n-- \n{notice}",
        fill(&translate("From: %s"), &["[your-name] [your-email]"]),
        fill(&translate("Subject: %s"), &["[your-subject]"]),
        translate("Message Body:"),
    );
    let mail = template(
        None,
        &subject,
        sender,
        &body,
        ["[_site_admin_email]", "Reply-To: [your-email]"],
    );
    let receipt = fill(
        &translate(
            "This email is a receipt for your contact form submission on our website (%1$s %2$s) in which your email address was used. If that was not you, please ignore this message.",
        ),
        &["[_site_title]", "[_site_url]"],
    );
    let body = format!(
        "{}\n[your-message]\n\n-- \n{receipt}",
        translate("Message Body:")
    );
    let mail_2 = template(
        Some(false),
        &subject,
        sender,
        &body,
        ["[your-email]", "Reply-To: [_site_admin_email]"],
    );
    (mail, mail_2)
}

/// A mail template's array, with `active` for `mail_2`.
fn template(
    active: Option<bool>,
    subject: &str,
    sender: &str,
    body: &str,
    [recipient, headers]: [&str; 2],
) -> Json {
    let zero = || Json::Number("0".into());
    let mut entries = Vec::from([
        ("subject", Json::text(subject)),
        ("sender", Json::text(sender)),
        ("body", Json::text(body)),
        ("recipient", Json::text(recipient)),
        ("additional_headers", Json::text(headers)),
        ("attachments", Json::text("")),
        ("use_html", zero()),
        ("exclude_blank", zero()),
    ]);
    if let Some(active) = active {
        entries.insert(0, ("active", Json::Bool(active)));
    }
    Json::map(entries)
}

/// The template's `form()`.
pub(crate) fn default_form() -> String {
    let t = translate;
    format!(
        "<label> {}\n    [text* your-name autocomplete:name] </label>\n\n<label> {}\n    [email* your-email autocomplete:email] </label>\n\n<label> {}\n    [text* your-subject] </label>\n\n<label> {} {}\n    [textarea your-message] </label>\n\n[submit \"{}\"]",
        t("Your name"),
        t("Your email"),
        t("Subject"),
        t("Your message"),
        t("(optional)"),
        t("Submit"),
    )
}

/// `wp_slash()`: `addslashes()` of every string.
pub(crate) fn slash(value: &Json) -> Json {
    match value {
        Json::Text(text) => {
            let mut out = String::with_capacity(text.len());
            for c in text.chars() {
                match c {
                    '\\' | '\'' | '"' => out.push('\\'),
                    '\0' => {
                        out.push_str("\\0");
                        continue;
                    }
                    _ => {}
                }
                out.push(c);
            }
            Json::Text(out)
        }
        Json::List(items) => Json::List(items.iter().map(slash).collect()),
        Json::Map(entries) => {
            let entries = entries.iter().map(|(key, item)| (key.clone(), slash(item)));
            Json::Map(entries.collect())
        }
        other => other.clone(),
    }
}

/// `wpcf7_array_flatten( $value )`, each value as PHP prints it.
pub(crate) fn flatten(value: &Json, out: &mut Vec<String>) {
    match value {
        Json::List(_) | Json::Map(_) => value
            .items()
            .into_iter()
            .for_each(|item| flatten(item, out)),
        scalar => out.push(scalar.string()),
    }
}

/// `wpcf7_generate_contact_form_hash( $post_id )`.
fn contact_form_hash(user: u64, post: u64, time: i64, home: &str) -> String {
    let joined = format!("{user}|{post}|{time}|{home}");
    let digest = crate::sha256::digest(joined.as_bytes());
    digest.iter().map(|b| format!("{b:02x}")).collect()
}

/// `add_post_meta( $id, '_hash', wpcf7_generate_contact_form_hash( $id ),
/// true )` on a site of `home`: the time it was made at.
pub(crate) fn add_hash(id: u64, home: &str) -> Result<i64, String> {
    let now = clock::time().map_err(why)?;
    let hash = contact_form_hash(auth::current_user(), id, now, home);
    meta::add(ObjectKind::Post, id, "_hash", &Value::Text(hash), true).map_err(why)?;
    Ok(now)
}

/// PHP's truthiness of an option's value.
fn truthy(value: &Value) -> bool {
    match value {
        Value::Json(json) => !matches!(json.as_str(), "[]" | "{}"),
        Value::Text(text) => crate::text::truthy(text),
        Value::Null | Value::Bool(false) | Value::Int(0) => false,
        _ => true,
    }
}

/// `wpcf7_install()`: nothing when the option is set, the option alone
/// when a form exists, as `wpcf7_upgrade()` writes it first.
pub(crate) fn install() -> Result<(), String> {
    let names = ["wpcf7", "admin_email", "home"];
    let read: Result<Vec<Option<Value>>, _> = names.iter().map(|name| options::get(name)).collect();
    let mut read = read.map_err(why)?.into_iter();
    if read.next().flatten().is_some_and(|value| truthy(&value)) {
        return Ok(());
    }
    let mut text = || match read.next().flatten() {
        Some(Value::Text(text)) => text,
        _ => String::new(),
    };
    let site = [text(), text()];
    let existing = query::Query::new()
        .var("post_type", &hyscribe_sdk::json::string(POST_TYPE))
        .var("post_status", "\"publish\"")
        .var("posts_per_page", "5")
        .posts()
        .map_err(why)?;
    let mut option = Vec::from([("version", Json::text(VERSION))]);
    if existing.posts.is_empty() {
        option.push(("bulk_validate", save(site)?));
    }
    options::set("wpcf7", &Value::Json(Json::map(option).encode()), None).map_err(why)?;
    Ok(())
}

/// `WPCF7_ContactForm::get_template()` of a site of `admin_email` and
/// `home`, in `locale`.
pub(crate) fn get_template(admin_email: &str, home: &str, locale: &str) -> ContactForm {
    let sender = format!("[_site_title] <{}>", from_email(admin_email, home));
    let (mail, mail_2) = mails(&sender);
    let messages = MESSAGES
        .iter()
        .map(|(key, text)| (*key, Json::Text(translate(text))));
    ContactForm {
        id: 0,
        title: String::new(),
        locale: locale.into(),
        form: default_form(),
        additional_settings: String::new(),
        mail,
        mail_2,
        messages: Json::map(messages.collect()),
    }
}

/// The first form, `get_template()` then `save()`: the `bulk_validate`
/// entry of the option after it.
fn save([admin_email, home]: [String; 2]) -> Result<Json, String> {
    let locale = context::determine_locale().map_err(why)?;
    let form = get_template(&admin_email, &home, &locale);
    let props = [
        ("form", Json::Text(form.form)),
        ("mail", form.mail),
        ("mail_2", form.mail_2),
        ("messages", form.messages),
        ("additional_settings", Json::text("")),
    ];
    let mut flat = Vec::new();
    props
        .iter()
        .for_each(|(_, value)| flatten(value, &mut flat));
    let mut meta_input: Vec<(String, Json)> = props
        .iter()
        .map(|(key, value)| (format!("_{key}"), slash(value)))
        .collect();
    meta_input.push(("_locale".into(), Json::Text(form.locale)));
    let title = fill(&translate("Contact form %d").replace("%d", "%s"), &["1"]);
    let content = crate::text::trim(&flat.join("\n")).to_string();
    let postarr = Json::map(Vec::from([
        ("post_type", Json::text(POST_TYPE)),
        ("post_status", Json::text("publish")),
        ("post_title", slash(&Json::Text(title))),
        ("post_content", slash(&Json::Text(content))),
        ("meta_input", Json::Map(meta_input)),
    ]));
    let id = posts::insert(&postarr.encode()).map_err(why)?;
    let now = add_hash(id, &home)?;
    let number = |n: i64| Json::Number(n.to_string());
    Ok(Json::map(Vec::from([
        ("timestamp", number(now)),
        ("version", Json::text(VERSION)),
        ("count_valid", number(1)),
        ("count_invalid", number(0)),
    ])))
}

#[cfg(test)]
mod tests;

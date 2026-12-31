// SPDX-License-Identifier: AGPL-3.0-or-later

//! `wpcf7_load_contact_form_admin()`'s save, copy and delete, with their nonces and
//! capability checks, as a plan of what to write and where to go.

use alloc::boxed::Box;
use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;

use super::url::Url;
use super::{Kses, Site, no_null};
use crate::form::{ContactForm, admin_json, valid_locale};
use crate::install::{MESSAGES, flatten};
use crate::json::Json;
use crate::text::{strip_ws, trim};

/// A form to write: its post (none for a new one), title, content and the
/// meta `save()` updates, in order; `_hash` is added when missing.
#[derive(Debug, PartialEq)]
pub(crate) struct Write {
    /// The post updated, none for one inserted.
    pub(crate) id: Option<u64>,
    /// `post_title`.
    pub(crate) title: String,
    /// `post_content`.
    pub(crate) content: String,
    /// Each `_<property>` and `_locale`, unslashed, its value as JSON.
    pub(crate) meta: Vec<(String, String)>,
    /// The form as it is written, for the hooks fired once it is.
    pub(crate) form: ContactForm,
}

/// Where the browser goes once a form is written, on the contact form
/// list's URL.
#[derive(Debug, PartialEq)]
pub(crate) enum Then {
    /// A save: the tab the editor opens on, and whether it made a new form.
    Saved {
        list: Url,
        tab: String,
        created: bool,
    },
    /// A copy.
    Copied(Url),
}

/// What a request to the contact form screen does.
#[derive(Debug, PartialEq)]
pub(crate) enum Plan {
    /// `wp_die()` with its message and status.
    Die(String, u16),
    /// `wp_safe_redirect()`.
    Redirect(String),
    /// A form written, then [`redirect`].
    Write(Box<Write>, Then),
    /// The forms deleted, one after another, then what follows.
    Delete(Vec<u64>, Box<Plan>),
    /// `WPCF7::update_option( $name, $value )` of each entry in order, then
    /// what follows.
    Update(Vec<(String, Json)>, Box<Plan>),
}

/// `wpcf7_superglobal()`' reading of a value: whitespace and NUL bytes off
/// each string.
fn clean(value: &Json) -> Json {
    match value {
        Json::Text(text) => Json::Text(String::from(strip_ws(&no_null(text)))),
        Json::List(items) => Json::List(items.iter().map(clean).collect()),
        Json::Map(entries) => {
            Json::Map(entries.iter().map(|(k, v)| (k.clone(), clean(v))).collect())
        }
        other => other.clone(),
    }
}

/// `$_POST` or `$_GET`, as JSON, read.
fn read(json: &str) -> Json {
    Json::parse(json).unwrap_or_default()
}

/// `wpcf7_superglobal_post( $name )`.
fn posted(site: &dyn Site, name: &str) -> Option<Json> {
    read(&site.post()).get(name).map(clean)
}

/// A posted string.
fn text(value: Option<Json>) -> Option<String> {
    value.map(|value| value.string())
}

/// A posted form `wpcf7_save_contact_form()` reads without a fatal error:
/// strings where it trims strings, arrays where it reads arrays.
fn check(posted: &Json) -> Result<(), String> {
    let scalar = |value: Option<&Json>| !matches!(value, Some(Json::List(_) | Json::Map(_)));
    let array = |value: Option<&Json>| matches!(value, None | Some(Json::List(_) | Json::Map(_)));
    let fields = [
        "post_ID",
        "post_title",
        "wpcf7-locale",
        "wpcf7-form",
        "wpcf7-additional-settings",
        "active-tab",
    ];
    let keys = [
        "subject",
        "sender",
        "recipient",
        "body",
        "additional_headers",
        "attachments",
    ];
    let mails = ["wpcf7-mail", "wpcf7-mail-2"].iter().all(|name| {
        let mail = posted.get(name);
        array(mail)
            && keys
                .iter()
                .all(|key| scalar(mail.and_then(|mail| mail.get(key))))
    });
    let messages = posted.get("wpcf7-messages");
    let messages_ok = array(messages)
        && messages.is_none_or(|messages| messages.items().into_iter().all(|m| scalar(Some(m))));
    match fields.iter().all(|name| scalar(posted.get(name))) && mails && messages_ok {
        true => Ok(()),
        false => Err(String::from(
            "a posted form with arrays where strings are read is not ported",
        )),
    }
}

/// `wpcf7_normalize_newline_deep()`.
fn newlines(value: &Json) -> Json {
    match value {
        Json::Text(text) => Json::Text(text.replace("\r\n", "\n").replace('\r', "\n")),
        Json::List(items) => Json::List(items.iter().map(newlines).collect()),
        Json::Map(entries) => Json::Map(
            entries
                .iter()
                .map(|(k, v)| (k.clone(), newlines(v)))
                .collect(),
        ),
        other => other.clone(),
    }
}

/// PHP's `(bool)`.
fn boolean(value: Option<&Json>) -> Json {
    Json::Bool(value.is_some_and(Json::truthy))
}

/// `wpcf7_kses( $html, $context )`, for a user without `unfiltered_html`.
fn filtered(site: &dyn Site, html: &str, context: Kses) -> Result<String, String> {
    match site.can("unfiltered_html", None) {
        true => Ok(html.into()),
        false => site.kses(html, context),
    }
}

/// `wpcf7_sanitize_mail( $input )`.
fn sanitize_mail(site: &dyn Site, input: &Json, active: bool) -> Result<Json, String> {
    let field = |key: &str| text(input.get(key).cloned()).unwrap_or_default();
    let mut headers = String::new();
    for line in field("additional_headers")
        .replace("\r\n", "\n")
        .split('\n')
    {
        let line = trim(line);
        if !line.is_empty() {
            headers.push_str(line);
            headers.push('\n');
        }
    }
    let active = match active {
        true => Json::Bool(true),
        false => boolean(input.get("active")),
    };
    let trimmed = |key: &str| Json::Text(trim(&field(key)).into());
    let body = filtered(site, trim(&field("body")), Kses::Mail)?;
    Ok(Json::map(Vec::from([
        ("active", active),
        ("subject", trimmed("subject")),
        ("sender", trimmed("sender")),
        ("recipient", trimmed("recipient")),
        ("body", Json::Text(body)),
        ("additional_headers", Json::Text(trim(&headers).into())),
        ("attachments", trimmed("attachments")),
        ("use_html", boolean(input.get("use_html"))),
        ("exclude_blank", boolean(input.get("exclude_blank"))),
    ])))
}

/// `wpcf7_sanitize_messages( $input )`: the messages `wpcf7_messages()`
/// knows, in its order.
fn sanitize_messages(input: &Json) -> Json {
    let kept: Vec<(&str, Json)> = MESSAGES
        .iter()
        .filter_map(|(key, _)| {
            let value = text(input.get(key).cloned())?;
            Some((*key, Json::Text(trim(&value).into())))
        })
        .collect();
    match kept.is_empty() {
        true => Json::List(Vec::new()),
        false => Json::map(kept),
    }
}

/// `save()` of `form` as it stands: its title, content and meta.
fn write(id: Option<u64>, form: &ContactForm) -> Write {
    let props = [
        ("form", Json::Text(form.form.clone())),
        ("mail", form.mail.clone()),
        ("mail_2", form.mail_2.clone()),
        ("messages", form.messages.clone()),
        (
            "additional_settings",
            Json::Text(form.additional_settings.clone()),
        ),
    ];
    let mut flat = Vec::new();
    props
        .iter()
        .for_each(|(_, value)| flatten(value, &mut flat));
    let mut meta: Vec<(String, String)> = props
        .iter()
        .map(|(key, value)| (format!("_{key}"), newlines(value).encode()))
        .collect();
    if valid_locale(&form.locale) {
        meta.push(("_locale".into(), Json::Text(form.locale.clone()).encode()));
    }
    Write {
        id,
        title: form.title.clone(),
        content: trim(&flat.join("\n")).into(),
        meta,
        form: form.clone(),
    }
}

/// `wpcf7_save_contact_form()` of the posted form over `form`, the
/// template for a new one: none when an existing one is gone.
fn save_form(site: &dyn Site, id: i64, form: Option<ContactForm>) -> Result<Option<Write>, String> {
    let Some(mut form) = form else {
        return Ok(None);
    };
    if let Some(title) = text(posted(site, "post_title")) {
        let title = site.strip_all_tags(&title)?;
        form.title = match strip_ws(&title) {
            "" => translate("Untitled"),
            title => title.into(),
        };
    }
    if let Some(locale) = text(posted(site, "wpcf7-locale")) {
        let locale = trim(&locale);
        form.locale = if valid_locale(locale) {
            locale.into()
        } else {
            "en_US".into()
        };
    }
    let body = text(posted(site, "wpcf7-form")).unwrap_or_default();
    form.form = filtered(site, trim(&body), Kses::Form)?;
    let mail = |name: &str| posted(site, name).unwrap_or_default();
    form.mail = sanitize_mail(site, &mail("wpcf7-mail"), true)?;
    form.mail_2 = sanitize_mail(site, &mail("wpcf7-mail-2"), false)?;
    form.messages = sanitize_messages(&posted(site, "wpcf7-messages").unwrap_or_default());
    let settings = text(posted(site, "wpcf7-additional-settings")).unwrap_or_default();
    form.additional_settings = trim(&settings).into();
    Ok(Some(write(u64::try_from(id).ok(), &form)))
}

/// `check_admin_referer( $action )`'s refusal of a nonce that is not the
/// action's.
pub(crate) fn expired(site: &dyn Site, action: &str) -> Option<Plan> {
    let nonce = site.arg("_wpnonce").unwrap_or_default();
    match site.verify_nonce(&nonce, action) {
        true => None,
        false => Some(Plan::Die(
            translate("The link you followed has expired."),
            403,
        )),
    }
}

/// PHP's `absint()` of a posted ID.
fn absint(value: &str) -> u64 {
    let value = value.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let digits = value.strip_prefix(['-', '+']).unwrap_or(value);
    crate::post_id(digits)
}

/// PHP's `(int)` of a posted ID.
fn intval(value: &str) -> i64 {
    let value = value.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let (sign, digits) = match value.strip_prefix('-') {
        Some(digits) => (-1, digits),
        None => (1, value.strip_prefix('+').unwrap_or(value)),
    };
    sign * i64::try_from(crate::post_id(digits)).unwrap_or(i64::MAX)
}

/// The plan of a request with `action`, `find` reading a form by its ID;
/// none for an action the screen shows rather than runs.
pub(crate) fn plan(
    site: &dyn Site,
    action: &str,
    find: &dyn Fn(u64) -> Option<ContactForm>,
) -> Result<Option<Plan>, String> {
    let wpcf7 = Url::parse(&site.page_url("wpcf7"))?;
    let list = || Plan::Redirect(wpcf7.text());
    let not_allowed = |text: &str| Plan::Die(translate(text), 500);
    match action {
        "save" => {
            check(&read(&site.post()))?;
            let id = text(posted(site, "post_ID")).unwrap_or_else(|| "-1".into());
            if let Some(die) = expired(site, &format!("wpcf7-save-contact-form_{id}")) {
                return Ok(Some(die));
            }
            let number = intval(&id);
            let target = u64::try_from(number).ok();
            if !site.can("wpcf7_edit_contact_form", target) {
                return Ok(Some(not_allowed("You are not allowed to edit this item.")));
            }
            let form = match number {
                -1 => {
                    let mut form = crate::install::get_template("", "", &site.locale());
                    form.title = translate("Untitled");
                    Some(form)
                }
                n => u64::try_from(n).ok().and_then(find),
            };
            let tab = posted(site, "active-tab").map(|tab| canonicalize_name(&tab.string()));
            let tab = tab.unwrap_or_default();
            let created = number == -1;
            Ok(Some(match save_form(site, number, form)? {
                Some(write) => Plan::Write(
                    Box::new(write),
                    Then::Saved {
                        list: wpcf7.clone(),
                        tab,
                        created,
                    },
                ),
                None => {
                    let url =
                        wpcf7.with(&[("post", "0"), ("active-tab", &tab), ("message", "failed")]);
                    Plan::Redirect(url.text())
                }
            }))
        }
        "copy" => {
            let id = posted(site, "post_ID").or_else(|| site.arg("post").map(Json::Text));
            let id = absint(&id.map(|id| id.string()).unwrap_or_default());
            if let Some(die) = expired(site, &format!("wpcf7-copy-contact-form_{id}")) {
                return Ok(Some(die));
            }
            if !site.can("wpcf7_edit_contact_form", Some(id)) {
                return Ok(Some(not_allowed("You are not allowed to edit this item.")));
            }
            Ok(Some(match find(id) {
                Some(original) => {
                    let copy = copied(site, &original);
                    Plan::Write(Box::new(write(None, &copy)), Then::Copied(wpcf7.clone()))
                }
                None => list(),
            }))
        }
        "delete" => {
            let single = posted(site, "post_ID").filter(Json::truthy);
            let (post, get) = (read(&site.post()), read(&site.get()));
            let request = post.get("post").or(get.get("post")).map(clean);
            let (ids, nonce) = match (single, request) {
                (Some(id), _) | (None, Some(id @ (Json::Text(_) | Json::Number(_)))) => {
                    let action = format!("wpcf7-delete-contact-form_{}", id.string());
                    (Vec::from([id]), action)
                }
                (None, Some(Json::List(ids))) => (ids, String::from("bulk-posts")),
                (None, _) => (Vec::new(), String::from("wpcf7-delete-contact-form_")),
            };
            if let Some(die) = expired(site, &nonce) {
                return Ok(Some(die));
            }
            let mut deleted = Vec::new();
            for id in ids.iter().filter(|id| id.truthy()) {
                // One asked for twice is gone by its second turn.
                let form = find(absint(&id.string()));
                let Some(form) = form.filter(|form| !deleted.contains(&form.id)) else {
                    continue;
                };
                if !site.can("wpcf7_delete_contact_form", Some(form.id)) {
                    let die = not_allowed("You are not allowed to delete this item.");
                    return Ok(Some(Plan::Delete(deleted, alloc::boxed::Box::new(die))));
                }
                deleted.push(form.id);
            }
            let then = match deleted.is_empty() {
                true => list(),
                false => Plan::Redirect(wpcf7.with(&[("message", "deleted")]).text()),
            };
            Ok(Some(Plan::Delete(deleted, alloc::boxed::Box::new(then))))
        }
        // The validation page's form, whose checks are not ported.
        "validate" if posted(site, "action").is_some() => {
            Err("Contact Form 7's configuration validation is not ported".into())
        }
        _ => Ok(None),
    }
}

/// `copy()`: a new form of the original's title with `_copy`, its locale
/// and properties, through `wpcf7_copy`. The answer's `title` and `locale`
/// are taken when they are strings and its `properties` as
/// `set_properties()` takes them; an answer that is no form changes nothing.
fn copied(site: &dyn Site, original: &ContactForm) -> ContactForm {
    let mut copy = original.clone();
    copy.id = 0;
    copy.title = format!("{}_copy", original.title);
    let given = admin_json(&copy).encode();
    let answer = read(&site.copy(given, admin_json(original).encode()));
    if let Some(Json::Text(title)) = answer.get("title") {
        copy.title = title.clone();
    }
    if let Some(Json::Text(locale)) = answer.get("locale") {
        copy.locale = locale.clone();
    }
    if let Some(properties @ Json::Map(_)) = answer.get("properties") {
        copy.set_properties(properties);
    }
    copy
}

/// The actions `save()` fires once a form is written: `wpcf7_after_create`
/// for a new one, `wpcf7_after_update` for one that was there, then
/// `wpcf7_after_save`.
pub(crate) fn after(then: &Then) -> [&'static str; 2] {
    let first = match then {
        Then::Saved { created: false, .. } => "wpcf7_after_update",
        _ => "wpcf7_after_create",
    };
    [first, "wpcf7_after_save"]
}

/// `wpcf7_canonicalize_name( $text )`: each run of other characters than
/// ASCII letters and digits as one `-`.
fn canonicalize_name(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut run = false;
    for c in text.chars() {
        let kept = c.is_ascii_alphanumeric();
        if kept {
            out.push(c);
        } else if !run {
            out.push('-');
        }
        run = !kept;
    }
    out
}

/// Where a written form sends the browser: the form `id` it was written to.
pub(crate) fn redirect(then: &Then, id: u64) -> String {
    let id = id.to_string();
    let url = match then {
        Then::Saved { list, tab, created } => {
            let message = if *created { "created" } else { "saved" };
            list.with(&[("post", &id), ("active-tab", tab), ("message", message)])
        }
        Then::Copied(list) => list.with(&[("post", &id), ("message", "created")]),
    };
    url.text()
}

#[cfg(test)]
mod tests;

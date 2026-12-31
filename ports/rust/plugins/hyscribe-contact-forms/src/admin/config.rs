// SPDX-License-Identifier: AGPL-3.0-or-later

//! The configuration errors a form keeps (`includes/config-validator/`):
//! `WPCF7_ConfigValidator::restore()` of its `_config_validation` meta and
//! `collect_error_messages( array( 'decodes_html_entities' => true ) )`,
//! as the editor's script and the REST route's dry run read them. The
//! validator's checks are not ported, so the errors are those last stored.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{ObjectKind, Value, hooks, meta};

use crate::ContactForm7;
use crate::escape::esc_url;
use crate::json::Json;

/// `WPCF7_ConfigValidator::get_doc_link()`, `esc_url()` leaving it as it is.
pub(crate) const DOC_URL: &str = "https://contactform7.com/configuration-errors/";

/// `WPCF7_ConfigValidator::error_codes`.
const ERROR_CODES: [&str; 17] = [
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

/// `wpcf7_validate_configuration()`: `wpcf7_validate_configuration` of
/// `WPCF7_VALIDATE_CONFIGURATION`, true.
pub(crate) fn validates() -> bool {
    let answer =
        hooks::filter::<ContactForm7>("wpcf7_validate_configuration", Value::Bool(true), &[]);
    crate::assets::truthy(&answer)
}

/// `get_post_meta( $id, '_config_validation', true )`, null for none.
pub(crate) fn stored(id: u64) -> Json {
    let values = meta::get(ObjectKind::Post, id, "_config_validation").unwrap_or_default();
    match values.into_iter().next() {
        Some(Value::Json(json)) => Json::parse(&json).unwrap_or(Json::Null),
        _ => Json::Null,
    }
}

/// A JSON array's entries by key, as PHP's `foreach` over `(array)` walks
/// them: a list's by index, a scalar none here.
fn entries(value: &Json) -> Vec<(String, &Json)> {
    match value {
        Json::Map(entries) => entries
            .iter()
            .map(|(key, item)| (key.clone(), item))
            .collect(),
        Json::List(items) => items
            .iter()
            .enumerate()
            .map(|(at, item)| (at.to_string(), item))
            .collect(),
        _ => Vec::new(),
    }
}

/// `wpcf7_config_validator_available_error_codes` of the codes with the
/// form as JSON, its answer read as `(array)` reads it.
fn available(form: &Json) -> Vec<Json> {
    let codes = Json::List(ERROR_CODES.iter().map(|code| Json::text(code)).collect());
    let answer = hooks::filter::<ContactForm7>(
        "wpcf7_config_validator_available_error_codes",
        Value::Json(codes.encode()),
        &[Value::Json(form.encode())],
    );
    let codes = match answer {
        Value::Json(json) => Json::parse(&json).unwrap_or(Json::Null),
        Value::Text(text) => Json::Text(text),
        _ => Json::Null,
    };
    match codes {
        Json::List(_) | Json::Map(_) => entries(&codes)
            .into_iter()
            .map(|(_, code)| code.clone())
            .collect(),
        Json::Null => Vec::new(),
        code => Vec::from([code]),
    }
}

/// `get_doc_link( $code )`.
fn doc_link(code: &str) -> String {
    format!(
        "{}/{}",
        DOC_URL.trim_end_matches('/'),
        code.replace('_', "-")
    )
}

/// `restore()`, then `collect_error_messages()` with HTML entities
/// decoded: each section's errors as `{message, link}`. `form` is the form as JSON, for the codes' filter.
pub(crate) fn messages(stored: &Json, form: &Json) -> Json {
    let mut sections: Vec<(String, Vec<Json>)> = Vec::new();
    for (section, errors) in entries(stored) {
        if !errors.truthy() {
            continue;
        }
        for (_, error) in entries(errors) {
            // `in_array( $code, $codes, true )`: the same type and value.
            let code = match error.get("code") {
                Some(code) if code.truthy() && available(form).contains(code) => code,
                _ => continue,
            };
            let code = code.string();
            let args = error.get("args").cloned().unwrap_or(Json::Null);
            // `add_error()` sets a link only where none is set, and
            // `collect_error_messages()` keeps one that is not empty.
            let link = match args.get("link") {
                None | Some(Json::Null) => doc_link(&code),
                Some(link) if link.truthy() => link.string(),
                Some(_) => String::new(),
            };
            let entry = Json::map(Vec::from([
                ("message", Json::Text(decode_entities(&message(&args)))),
                ("link", Json::Text(esc_url(&link))),
            ]));
            match sections.iter_mut().find(|(name, _)| *name == section) {
                Some((_, list)) => list.push(entry),
                None => sections.push((section.clone(), Vec::from([entry]))),
            }
        }
    }
    // An array keyed 0, 1 and on is a JSON list, as `json_encode()` writes
    // it, none at all included.
    let listed = sections
        .iter()
        .enumerate()
        .all(|(at, (name, _))| *name == at.to_string());
    let sections = sections
        .into_iter()
        .map(|(name, list)| (name, Json::List(list)));
    match listed {
        true => Json::List(sections.map(|(_, list)| list).collect()),
        false => Json::Map(sections.collect()),
    }
}

/// An error's message: the default one for none, else its `params` put in
/// as `build_message()` puts them.
fn message(args: &Json) -> String {
    let given = args.get("message").filter(|message| message.truthy());
    let Some(message) = given else {
        return translate("Configuration error is detected.");
    };
    let mut message = message.string();
    let params = args.get("params").cloned().unwrap_or(Json::Null);
    if !params.truthy() {
        return message;
    }
    for (key, value) in entries(&params) {
        let valid = key.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'_');
        if key.is_empty() || !valid {
            continue;
        }
        message = replace_ignoring_case(&message, &format!("%{key}%"), &value.string());
    }
    message
}

/// `str_ireplace( $search, $replace, $subject )`, ASCII letters matched
/// in either case.
fn replace_ignoring_case(subject: &str, search: &str, replace: &str) -> String {
    let lower = subject.to_ascii_lowercase();
    let wanted = search.to_ascii_lowercase();
    let mut out = String::with_capacity(subject.len());
    let mut at = 0;
    while let Some(found) = lower.get(at..).and_then(|rest| rest.find(&wanted)) {
        out.push_str(subject.get(at..at + found).unwrap_or_default());
        out.push_str(replace);
        at += found + wanted.len();
    }
    out.push_str(subject.get(at..).unwrap_or_default());
    out
}

/// The named entities decoded, of HTML5's: those CF7's messages and the
/// text they quote may hold. Others stay as written.
const NAMED: [(&str, char); 27] = [
    ("amp", '&'),
    ("AMP", '&'),
    ("lt", '<'),
    ("LT", '<'),
    ("gt", '>'),
    ("GT", '>'),
    ("nbsp", '\u{a0}'),
    ("hellip", '\u{2026}'),
    ("ndash", '\u{2013}'),
    ("mdash", '\u{2014}'),
    ("lsquo", '\u{2018}'),
    ("rsquo", '\u{2019}'),
    ("sbquo", '\u{201a}'),
    ("ldquo", '\u{201c}'),
    ("rdquo", '\u{201d}'),
    ("bdquo", '\u{201e}'),
    ("laquo", '\u{ab}'),
    ("raquo", '\u{bb}'),
    ("copy", '\u{a9}'),
    ("COPY", '\u{a9}'),
    ("reg", '\u{ae}'),
    ("REG", '\u{ae}'),
    ("trade", '\u{2122}'),
    ("bull", '\u{2022}'),
    ("middot", '\u{b7}'),
    ("times", '\u{d7}'),
    ("divide", '\u{f7}'),
];

/// Whether HTML5 lets a numeric entity stand for `cp`, as PHP's
/// `unicode_cp_is_allowed()` answers, quotes left out as `ENT_HTML5`
/// alone leaves them.
fn numeric_allowed(cp: u32) -> bool {
    matches!(cp, 0x09 | 0x0a | 0x0c | 0x20..=0x21 | 0x23..=0x26 | 0x28..=0x7e | 0xa0..=0xd7ff)
        || (0xe000..=0x10ffff).contains(&cp)
            && (cp & 0xffff) < 0xfffe
            && !(0xfdd0..=0xfdef).contains(&cp)
}

/// `html_entity_decode( $text, ENT_HTML5 )`: numeric entities and the
/// named ones of [`NAMED`], each ended by `;`; quotes stay encoded.
pub(crate) fn decode_entities(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find('&') {
        out.push_str(rest.get(..at).unwrap_or_default());
        let after = rest.get(at + 1..).unwrap_or_default();
        let decoded = after.split_once(';').and_then(|(name, tail)| {
            let c = match name.strip_prefix('#') {
                Some(number) => {
                    let (digits, radix) = match number.strip_prefix(['x', 'X']) {
                        Some(hex) => (hex, 16),
                        None => (number, 10),
                    };
                    let all = digits.chars().all(|c| c.is_digit(radix));
                    // Past `u32`, as past U+10FFFF, it is no character.
                    let cp = u32::from_str_radix(digits, radix).ok().filter(|_| all)?;
                    numeric_allowed(cp).then(|| char::from_u32(cp)).flatten()?
                }
                None => NAMED.iter().find(|(known, _)| *known == name)?.1,
            };
            Some((c, tail))
        });
        match decoded {
            Some((c, tail)) => {
                out.push(c);
                rest = tail;
            }
            None => {
                out.push('&');
                rest = after;
            }
        }
    }
    out.push_str(rest);
    out
}

#[cfg(test)]
mod tests;

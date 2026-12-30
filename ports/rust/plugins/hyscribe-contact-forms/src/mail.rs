// SPDX-License-Identifier: AGPL-3.0-or-later

//! Mail-tags and mail (`includes/mail.php`, `includes/mail-tag.php`,
//! `includes/special-mail-tags.php`): a template's components with their
//! tags replaced, composed for `wp_mail()`, through the filters other
//! extensions change them with.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::mail::Message;
use hyscribe_sdk::{Value, hooks, options};

use crate::json::Json;
use crate::submission::{Submission, flat_join};
use crate::text::strip_ws;
use crate::{ContactForm7, why};

/// How tags are replaced: whether a line whose tags all came out blank
/// is dropped, as `exclude_blank` drops it from a body, and whether the
/// filters stay unfired, for a check that the mail can be composed.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub(crate) struct Mail {
    pub(crate) exclude_blank: bool,
    pub(crate) dry: bool,
}

/// A match of `WPCF7_MailTaggedText::replace_tags()`'s regex: where it
/// ends, its name and whether it is a doubled `[[...]]`.
struct Tagged<'a> {
    end: usize,
    name: &'a str,
    escaped: bool,
}

/// A name's first character and the rest, `[a-zA-Z_][0-9a-zA-Z:._-]*`.
fn name_end(text: &str) -> usize {
    let first = text
        .chars()
        .next()
        .filter(|c| c.is_ascii_alphabetic() || *c == '_');
    if first.is_none() {
        return 0;
    }
    let rest = |c: char| c.is_ascii_alphanumeric() || ":._-".contains(c);
    text.find(|c: char| !rest(c)).unwrap_or(text.len())
}

/// `[\t ]*` from `at`.
fn blanks(text: &str, at: usize) -> usize {
    let rest = text.get(at..).unwrap_or_default();
    at + rest.len() - rest.trim_start_matches(['\t', ' ']).len()
}

/// `((?:[\t ]+"[^"]*"|[\t ]+'[^']*')*)` from `at`: where the values end.
fn values_end(text: &str, mut at: usize) -> usize {
    loop {
        let after = blanks(text, at);
        let rest = text.get(after..).unwrap_or_default();
        let quote = rest.chars().next().filter(|c| *c == '"' || *c == '\'');
        let closed = quote.and_then(|q| rest.get(1..).and_then(|r| r.find(q)));
        match (after > at, closed) {
            (true, Some(close)) => at = after + close + 2,
            _ => return at,
        }
    }
}

/// The tag at `start`, where `text` has a `[`: the regex with its
/// optional first `[` tried first.
fn tag_at(text: &str, start: usize) -> Option<Tagged<'_>> {
    let doubled = text.get(start..).is_some_and(|rest| rest.starts_with("[["));
    let tries: &[bool] = if doubled { &[true, false] } else { &[false] };
    tries.iter().copied().find_map(|outer| {
        let open = start + usize::from(outer);
        let at = blanks(text, open + 1);
        let name_len = name_end(text.get(at..).unwrap_or_default());
        if name_len == 0 {
            return None;
        }
        let name = text.get(at..at + name_len).unwrap_or_default();
        let close = blanks(text, values_end(text, at + name_len));
        let after = text.get(close..).unwrap_or_default().strip_prefix(']')?;
        let inner = after.starts_with(']');
        let end = close + 1 + usize::from(inner);
        Some(Tagged {
            end,
            name,
            escaped: outer && inner,
        })
    })
}

/// `wp_specialchars_decode( $text, ENT_QUOTES )`.
fn specialchars_decode(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find('&') {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        let body = from.get(1..).and_then(|after| after.split_once(';'));
        let decoded = body.and_then(|(entity, after)| {
            let numeric = |digits: &str, radix: u32| {
                let kept = digits.trim_start_matches('0');
                u32::from_str_radix(kept, radix)
                    .ok()
                    .filter(|_| !digits.is_empty())
            };
            let c = match entity {
                "lt" => '<',
                "gt" => '>',
                "amp" => '&',
                "quot" => '"',
                _ => match entity.strip_prefix('#') {
                    Some(hex) if hex.starts_with(['x', 'X']) => {
                        match numeric(hex.get(1..).unwrap_or_default(), 16)? {
                            0x26 => '&',
                            0x22 => '"',
                            0x27 => '\'',
                            _ => return None,
                        }
                    }
                    Some(decimal) => match numeric(decimal, 10)? {
                        60 => '<',
                        62 => '>',
                        38 => '&',
                        34 => '"',
                        39 => '\'',
                        _ => return None,
                    },
                    None => return None,
                },
            };
            Some((c, after))
        });
        match decoded {
            Some((c, after)) => {
                out.push(c);
                rest = after;
            }
            None => {
                out.push('&');
                rest = from.get(1..).unwrap_or_default();
            }
        }
    }
    out.push_str(rest);
    out
}

/// An option's text.
fn option(name: &str) -> Result<String, String> {
    match options::get(name).map_err(why)? {
        Some(Value::Text(text)) => Ok(text),
        Some(Value::Int(n)) => Ok(n.to_string()),
        _ => Ok(String::new()),
    }
}

/// `wpcf7_special_mail_tags`' answer for `name`, as the plugin's own
/// callbacks give it, the first of them also taking `wpcf7.` for `_`;
/// none for a name they do not know.
fn special(submission: &Submission<'_>, name: &str) -> Result<Option<String>, String> {
    let meta = &submission.meta;
    let first = match name.strip_prefix("wpcf7.") {
        Some(rest) => format!("_{rest}"),
        None => name.into(),
    };
    let answer = match first.as_str() {
        "_remote_ip" => Some(meta.remote_ip.clone()),
        "_user_agent" => Some(meta.user_agent.clone()),
        "_invalid_fields" => Some(submission.invalid.len().to_string()),
        "_contact_form_title" => Some(submission.form.title.clone()),
        "_url" | "_date" | "_time" => return Err(format!("[{name}] is not ported")),
        _ => None,
    };
    if answer.is_some() {
        return Ok(answer);
    }
    let answer = match name {
        "_site_title" => specialchars_decode(&option("blogname")?),
        "_site_description" => specialchars_decode(&option("blogdescription")?),
        "_site_url" => option("home")?,
        "_site_domain" => {
            let host = crate::install::url_host(&option("home")?).unwrap_or_default();
            host.strip_prefix("www.").unwrap_or(&host).into()
        }
        "_site_admin_email" => option("admin_email")?,
        post if post.starts_with("_post_") && meta.container_post != 0 => {
            return Err(format!("[{post}] of a post is not ported"));
        }
        post if post.starts_with("_post_") => String::new(),
        user if is_user_tag(user) && meta.user != 0 => {
            return Err(format!("[{user}] of a logged in user is not ported"));
        }
        user if is_user_tag(user) => String::new(),
        _ => return Ok(None),
    };
    Ok(Some(answer))
}

/// The special mail-tags `special()` answers, in Contact Form 7's order.
const SPECIAL: [&str; 22] = [
    "_remote_ip",
    "_user_agent",
    "_invalid_fields",
    "_contact_form_title",
    "_site_title",
    "_site_description",
    "_site_url",
    "_site_domain",
    "_site_admin_email",
    "_post_id",
    "_post_name",
    "_post_title",
    "_post_url",
    "_post_author",
    "_post_author_email",
    "_user_login",
    "_user_email",
    "_user_url",
    "_user_first_name",
    "_user_last_name",
    "_user_nickname",
    "_user_display_name",
];

/// What `wpcf7_special_mail_tags` answers for each of `SPECIAL`, by name, for
/// extensions; the post and user tags only where `special()` ports them.
pub(crate) fn special_tags(submission: &Submission<'_>) -> Result<Json, String> {
    let meta = &submission.meta;
    let mut tags = Vec::new();
    for name in SPECIAL {
        let unported = match name.starts_with("_post_") {
            true => meta.container_post != 0,
            false => is_user_tag(name) && meta.user != 0,
        };
        if unported {
            continue;
        }
        let value = special(submission, name)?.unwrap_or_default();
        tags.push((name.into(), Json::Text(value)));
    }
    Ok(Json::Map(tags))
}

/// A tag of `wpcf7_user_related_smt()`.
fn is_user_tag(name: &str) -> bool {
    let names = [
        "login",
        "email",
        "url",
        "first_name",
        "last_name",
        "nickname",
        "display_name",
    ];
    name.strip_prefix("_user_")
        .is_some_and(|rest| names.contains(&rest))
}

/// A value of the filters as PHP's `trim()` reads it: none for `null`,
/// an error for an array.
fn scalar(value: Value) -> Result<Option<String>, String> {
    match value {
        Value::Null => Ok(None),
        Value::Bool(b) => Ok(Some(if b { "1" } else { "" }.into())),
        Value::Int(n) => Ok(Some(n.to_string())),
        Value::Float(f) => Ok(Some(format!("{f}"))),
        Value::Text(text) => Ok(Some(text)),
        Value::Json(_) => Err("a mail-tag replaced by an array".into()),
    }
}

/// A posted value as it crosses to other extensions.
fn crossing(value: Option<&Json>) -> Value {
    match value {
        None => Value::Null,
        Some(Json::Text(text)) => Value::Text(text.clone()),
        Some(other) => Value::Json(other.encode()),
    }
}

/// `replace_tags_callback()` for the tag named `name`: its text, and
/// whether it was replaced. `wpcf7_mail_tag_replaced` fires with the
/// replacement, the submitted value, `false` for `$html` and the mail-tag
/// as JSON, its `tag_name()` and `field_name()`.
fn replaced(submission: &Submission<'_>, name: &str, mail: Mail) -> Result<Option<String>, String> {
    if name.starts_with("_format_") {
        return Err("[_format_*] mail-tags are not ported".into());
    }
    let (field, raw) = match name.strip_prefix("_raw_") {
        Some(rest) => (crate::text::trim(rest), true),
        None => (name, false),
    };
    let field = field.replace('.', "_");
    let submitted = match raw {
        true => Some(
            submission
                .post
                .get(&field)
                .map_or(Json::text(""), crate::submission::sanitize),
        ),
        false => submission
            .posted
            .iter()
            .find(|(key, _)| *key == field)
            .map(|(_, value)| value.clone()),
    };
    // Lists join with `wp_get_list_item_separator()`, `, ` untranslated.
    let mut replaced = submitted.as_ref().map(|value| flat_join(value, ", "));
    if !mail.dry {
        let tag = Json::map(Vec::from([
            ("tag_name", Json::text(name)),
            ("field_name", Json::text(&field)),
        ]));
        let given = replaced.map_or(Value::Null, Value::Text);
        let args = [
            crossing(submitted.as_ref()),
            Value::Bool(false),
            Value::Json(tag.encode()),
        ];
        let answer = hooks::filter::<ContactForm7>("wpcf7_mail_tag_replaced", given, &args);
        replaced = scalar(answer)?;
    }
    if let Some(text) = replaced {
        return Ok(Some(crate::text::trim(&text).into()));
    }
    special(submission, name)
}

/// `wpcf7_mail_replace_tags( $content )`, line by line.
pub(crate) fn replace_tags(
    submission: &Submission<'_>,
    content: &str,
    mail: Mail,
) -> Result<String, String> {
    let mut lines = Vec::new();
    for line in content.split('\n') {
        let mut out = String::with_capacity(line.len());
        let mut tags: Vec<String> = Vec::new();
        let mut at = 0;
        while let Some(found) = line.get(at..).and_then(|rest| rest.find('[')) {
            let start = at + found;
            let Some(tag) = tag_at(line, start) else {
                out.push_str(line.get(at..=start).unwrap_or_default());
                at = start + 1;
                continue;
            };
            out.push_str(line.get(at..start).unwrap_or_default());
            let whole = line.get(start..tag.end).unwrap_or_default();
            match tag.escaped {
                true => out.push_str(whole.get(1..whole.len() - 1).unwrap_or_default()),
                false => match replaced(submission, tag.name, mail)? {
                    Some(text) => {
                        out.push_str(&text);
                        tags.push(text);
                    }
                    None => out.push_str(whole),
                },
            }
            at = tag.end;
        }
        out.push_str(line.get(at..).unwrap_or_default());
        let blank = !tags.is_empty() && tags.iter().all(String::is_empty);
        if !(mail.exclude_blank && blank) {
            lines.push(out);
        }
    }
    Ok(lines.join("\n"))
}

/// `wpcf7_strip_newline( $text )`.
fn strip_newline(text: &str) -> String {
    strip_ws(&text.replace(['\r', '\n'], "")).into()
}

/// A component of the `wpcf7_mail_components` answer, as PHP reads it.
fn component(components: &Json, name: &str) -> String {
    components.get(name).map(Json::string).unwrap_or_default()
}

/// `WPCF7_Mail::compose()` of the template named `name`: what `wp_mail()`
/// is given. `wpcf7_mail_components` fires with the components, the form
/// as JSON and the mail as JSON, its `name`.
pub(crate) fn compose(
    submission: &Submission<'_>,
    (name, template): (&str, &Json),
    dry: bool,
) -> Result<Message, String> {
    let part = |name: &str| template.get(name).map(Json::string).unwrap_or_default();
    if template.get("use_html").is_some_and(Json::truthy) {
        return Err("HTML mail is not ported".into());
    }
    let files = part("attachments");
    let mut files = files.split('\n').map(crate::text::trim);
    if files.any(|line| !line.is_empty() && !line.starts_with('[')) {
        return Err("mail attachments are not ported".into());
    }
    let plain = Mail {
        dry,
        ..Mail::default()
    };
    let body = Mail {
        exclude_blank: template.get("exclude_blank").is_some_and(Json::truthy),
        dry,
    };
    let parts = [
        ("subject", plain),
        ("sender", plain),
        ("body", body),
        ("recipient", plain),
    ];
    let mut components = Vec::new();
    for (key, mail) in parts {
        components.push((key, Json::Text(replace_tags(submission, &part(key), mail)?)));
    }
    let mut additional = Vec::new();
    for line in part("additional_headers")
        .split('\n')
        .filter(|line| line.contains(':'))
    {
        let line = replace_tags(submission, line, plain)?.replace("\r\n", "\n");
        additional.push(line.split('\n').next().unwrap_or_default().to_string());
    }
    components.push(("additional_headers", Json::Text(additional.join("\n"))));
    components.push(("attachments", Json::List(Vec::new())));
    let mut components = Json::map(components);
    if !dry {
        let form = crate::form::form_json(submission.form, submission.tags());
        let mail = Json::map(Vec::from([("name", Json::text(name))]));
        let args = [Value::Json(form.encode()), Value::Json(mail.encode())];
        let given = Value::Json(components.encode());
        let answer = hooks::filter::<ContactForm7>("wpcf7_mail_components", given, &args);
        if let Value::Json(json) = answer {
            components = Json::parse(&json).unwrap_or(Json::Null);
        }
    }
    if !components
        .get("attachments")
        .map_or(Vec::new(), Json::items)
        .is_empty()
    {
        return Err("mail attachments are not ported".into());
    }
    let additional = component(&components, "additional_headers").replace("\r\n", "\n");
    let mut headers = Vec::from([
        format!("From: {}", strip_newline(&component(&components, "sender"))),
        "X-WPCF7-Content-Type: text/plain".into(),
    ]);
    headers.extend(
        additional
            .split('\n')
            .map(|header| crate::text::trim(header).to_string()),
    );
    let recipient = strip_newline(&component(&components, "recipient"));
    Ok(Message {
        to: recipient.split(',').map(String::from).collect(),
        subject: strip_newline(&component(&components, "subject")),
        body: component(&components, "body"),
        headers,
        attachments: Vec::new(),
    })
}

#[cfg(test)]
mod tests;

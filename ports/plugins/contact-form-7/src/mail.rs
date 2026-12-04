// SPDX-License-Identifier: AGPL-3.0-or-later

//! Mail-tags and mail (`includes/mail.php`, `includes/mail-tag.php`,
//! `includes/special-mail-tags.php`): a template's components with their
//! tags replaced, composed for `wp_mail()`.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::mail::Message;
use hyscribe_sdk::{Value, options};

use crate::json::Json;
use crate::submission::{Submission, flat_join};
use crate::text::strip_ws;
use crate::why;

/// How tags are replaced: whether a line whose tags all came out blank
/// is dropped, as `exclude_blank` drops it from a body.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub(crate) struct Mail {
    pub(crate) exclude_blank: bool,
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

/// `replace_tags_callback()` for the tag named `name`: its text, and
/// whether it was replaced.
fn replaced(submission: &Submission<'_>, name: &str) -> Result<Option<String>, String> {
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
    if let Some(value) = submitted {
        return Ok(Some(crate::text::trim(&flat_join(&value, ", ")).into()));
    }
    special(submission, name)
}

/// `WPCF7_MailTaggedText::replace_tags()` with `callback`, which answers
/// a tag's text from the whole tag and its name; `[[...]]` loses a bracket.
pub(crate) fn replace_with(
    text: &str,
    callback: &mut dyn FnMut(&str, &str) -> Result<String, String>,
) -> Result<String, String> {
    let mut out = String::with_capacity(text.len());
    let mut at = 0;
    while let Some(found) = text.get(at..).and_then(|rest| rest.find('[')) {
        let start = at + found;
        let Some(tag) = tag_at(text, start) else {
            out.push_str(text.get(at..=start).unwrap_or_default());
            at = start + 1;
            continue;
        };
        out.push_str(text.get(at..start).unwrap_or_default());
        let whole = text.get(start..tag.end).unwrap_or_default();
        match tag.escaped {
            true => out.push_str(whole.get(1..whole.len() - 1).unwrap_or_default()),
            false => out.push_str(&callback(whole, tag.name)?),
        }
        at = tag.end;
    }
    out.push_str(text.get(at..).unwrap_or_default());
    Ok(out)
}

/// `wpcf7_mail_replace_tags( $content )`, line by line.
pub(crate) fn replace_tags(
    submission: &Submission<'_>,
    content: &str,
    mail: Mail,
) -> Result<String, String> {
    let mut lines = Vec::new();
    for line in content.split('\n') {
        let mut tags: Vec<String> = Vec::new();
        let out = replace_with(line, &mut |whole, name| {
            Ok(match replaced(submission, name)? {
                Some(text) => {
                    tags.push(text.clone());
                    text
                }
                None => whole.into(),
            })
        })?;
        let blank = !tags.is_empty() && tags.iter().all(String::is_empty);
        if !(mail.exclude_blank && blank) {
            lines.push(out);
        }
    }
    Ok(lines.join("\n"))
}

/// `wpcf7_strip_newline( $text )`.
pub(crate) fn strip_newline(text: &str) -> String {
    strip_ws(&text.replace(['\r', '\n'], "")).into()
}

/// `WPCF7_Mail::compose()` of `template`: what `wp_mail()` is given.
pub(crate) fn compose(submission: &Submission<'_>, template: &Json) -> Result<Message, String> {
    let part = |name: &str| template.get(name).map(Json::string).unwrap_or_default();
    if template.get("use_html").is_some_and(Json::truthy) {
        return Err("HTML mail is not ported".into());
    }
    let files = part("attachments");
    let mut files = files.split('\n').map(crate::text::trim);
    if files.any(|line| !line.is_empty() && !line.starts_with('[')) {
        return Err("mail attachments are not ported".into());
    }
    let plain = Mail::default();
    let body = Mail {
        exclude_blank: template.get("exclude_blank").is_some_and(Json::truthy),
    };
    let parts = [
        ("subject", plain),
        ("sender", plain),
        ("body", body),
        ("recipient", plain),
    ];
    let parts = parts.map(|(name, mail)| replace_tags(submission, &part(name), mail));
    let parts: Vec<String> = parts.into_iter().collect::<Result<_, _>>()?;
    let mut parts = parts.into_iter();
    let mut next = || parts.next().unwrap_or_default();
    let (subject, sender) = (strip_newline(&next()), strip_newline(&next()));
    let (message, recipient) = (next(), strip_newline(&next()));
    let mut additional = Vec::new();
    for line in part("additional_headers")
        .split('\n')
        .filter(|line| line.contains(':'))
    {
        let line = replace_tags(submission, line, plain)?.replace("\r\n", "\n");
        additional.push(line.split('\n').next().unwrap_or_default().to_string());
    }
    let mut headers = Vec::from([
        format!("From: {sender}"),
        "X-WPCF7-Content-Type: text/plain".into(),
    ]);
    let additional = additional.join("\n");
    headers.extend(
        additional
            .split('\n')
            .map(|header| crate::text::trim(header).to_string()),
    );
    Ok(Message {
        to: recipient.split(',').map(String::from).collect(),
        subject,
        body: message,
        headers,
        attachments: Vec::new(),
    })
}

#[cfg(test)]
mod tests;

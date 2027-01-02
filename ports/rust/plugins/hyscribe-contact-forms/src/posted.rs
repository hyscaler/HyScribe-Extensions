// SPDX-License-Identifier: AGPL-3.0-or-later

//! A submission without JavaScript (`includes/controller.php`): a form
//! posted to a page is submitted on `parse_request`, and the page shows
//! the form as `WPCF7_ContactForm::is_posted()` finds it, with its status,
//! response, tips and the values posted.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;
use core::sync::atomic::{AtomicU8, AtomicUsize, Ordering};

use hyscribe_sdk::{Value, rewrite, superglobals};

use crate::form::ContactForm;
use crate::json::Json;
use crate::submission::{Invalid, sanitize};
use crate::{Answer, post_id, why};

/// The bytes a request keeps of its submission: an instance serves one
/// request, so what `parse_request` keeps the form's shortcode reads.
pub(crate) struct Held<const N: usize> {
    len: AtomicUsize,
    bytes: [AtomicU8; N],
}

impl<const N: usize> Held<N> {
    /// Nothing held.
    pub(crate) const fn new() -> Held<N> {
        Held {
            len: AtomicUsize::new(0),
            bytes: [const { AtomicU8::new(0) }; N],
        }
    }

    /// Holds `text`, or answers why it does not fit.
    pub(crate) fn put(&self, text: &str) -> Result<(), String> {
        if text.len() > N {
            return Err(format!("a submission of {} bytes is not held", text.len()));
        }
        for (cell, byte) in self.bytes.iter().zip(text.bytes()) {
            cell.store(byte, Ordering::Relaxed);
        }
        self.len.store(text.len(), Ordering::Relaxed);
        Ok(())
    }

    /// Nothing held.
    pub(crate) fn clear(&self) {
        self.len.store(0, Ordering::Relaxed);
    }

    /// The text held.
    pub(crate) fn get(&self) -> String {
        let len = self.len.load(Ordering::Relaxed);
        let bytes = self.bytes.iter().take(len);
        let bytes: Vec<u8> = bytes.map(|cell| cell.load(Ordering::Relaxed)).collect();
        String::from_utf8(bytes).unwrap_or_default()
    }
}

/// The room kept for a submission's status, response and tips.
const ROOM: usize = 1 << 16;

#[cfg(not(test))]
static HELD: Held<ROOM> = Held::new();

#[cfg(not(test))]
fn held<R>(read: impl FnOnce(&Held<ROOM>) -> R) -> R {
    read(&HELD)
}

// Tests run in threads of one process: each keeps its own.
#[cfg(test)]
std::thread_local! {
    static HELD: Held<ROOM> = const { Held::new() };
}

#[cfg(test)]
fn held<R>(read: impl FnOnce(&Held<ROOM>) -> R) -> R {
    HELD.with(read)
}

/// `$_POST` as `wpcf7_superglobal_post()` reads it.
fn post() -> Result<Json, String> {
    let post = superglobals::post().map_err(why)?;
    Ok(sanitize(&Json::parse(&post).unwrap_or(Json::Null)))
}

/// `wpcf7_control_init()`, on `parse_request` at 20: the form `_wpcf7`
/// names submitted. A submission the port cannot finish as PHP would
/// answers 501 before it sends anything.
pub(crate) fn control(_: Vec<Value>) -> Answer {
    held(Held::clear);
    let post = post()?;
    let id = post_id(&post.get("_wpcf7").map(Json::string).unwrap_or_default());
    let Some(form) = (id != 0)
        .then(|| ContactForm::find(id))
        .transpose()?
        .flatten()
    else {
        return Ok(Value::Null);
    };
    let Ok(result) = crate::rest::submit(&form) else {
        let text = "text/plain; charset=UTF-8";
        let body = b"This Contact Form 7 submission is not ported yet.";
        rewrite::respond(501, &[("Content-Type", text)], body).map_err(why)?;
        return Ok(Value::Null);
    };
    let field = |name: &str| result.iter().find(|(key, _)| key == name).map(|e| &e.1);
    let status = field("status").map(Json::string).unwrap_or_default();
    // A form for subscribers only makes no submission.
    if status == "error" {
        return Ok(Value::Null);
    }
    let fields = match field("invalid_fields") {
        Some(Json::Map(fields)) => fields.as_slice(),
        _ => &[],
    };
    let invalid = fields.iter().map(|(name, field)| {
        let part = |key: &str| field.get(key).cloned().unwrap_or_default();
        Json::List(Vec::from([Json::text(name), part("reason"), part("idref")]))
    });
    let unit_tag = post.get("_wpcf7_unit_tag").cloned().unwrap_or_default();
    let kept = Json::map(Vec::from([
        ("unit_tag", unit_tag),
        ("status", Json::Text(status)),
        ("response", field("message").cloned().unwrap_or_default()),
        ("invalid", Json::List(invalid.collect())),
    ]));
    held(|held| held.put(&kept.encode()))?;
    Ok(Value::Null)
}

/// The submission of the request, as a form of `unit_tag` shows it.
#[derive(Debug, Default)]
pub(crate) struct Posted {
    /// The form's `unit_tag()`.
    pub(crate) unit_tag: String,
    /// `get_status()`.
    pub(crate) status: String,
    /// `get_response()`.
    pub(crate) response: String,
    /// `get_invalid_fields()`, in order.
    pub(crate) invalid: Vec<Invalid>,
    /// `$_POST`.
    pub(crate) post: Json,
}

impl Posted {
    /// The request's submission when it is of the form `unit_tag` names,
    /// as `is_posted()` compares the posted unit tag.
    pub(crate) fn of(unit_tag: &str) -> Result<Option<Posted>, String> {
        let Some(kept) = Json::parse(&held(Held::get)) else {
            return Ok(None);
        };
        if kept
            .get("unit_tag")
            .is_none_or(|tag| tag.string() != unit_tag)
        {
            return Ok(None);
        }
        let text = |name: &str| kept.get(name).map(Json::string).unwrap_or_default();
        let fields = kept.get("invalid").map(Json::items).unwrap_or_default();
        let invalid = fields.into_iter().map(|field| {
            let parts = field.items();
            let part = |n: usize| parts.get(n).map(|part| Json::string(part));
            let idref = parts.get(2).filter(|idref| ***idref != Json::Null);
            let text = |n: usize| part(n).unwrap_or_default();
            (text(0), text(1), idref.map(|idref| idref.string()))
        });
        Ok(Some(Posted {
            unit_tag: unit_tag.into(),
            status: text("status"),
            response: text("response"),
            invalid: invalid.collect(),
            post: post()?,
        }))
    }

    /// `form_status_class_name( $status )`.
    pub(crate) fn status_class(&self) -> String {
        let class = match self.status.as_str() {
            "init" => "init",
            "validation_failed" => "invalid",
            "acceptance_missing" => "unaccepted",
            "spam" => "spam",
            "aborted" => "aborted",
            "mail_sent" => "sent",
            "mail_failed" => "failed",
            other => return format!("custom-{}", dashes(other)),
        };
        class.into()
    }

    /// `wpcf7_superglobal_post( $name )`: none when it is not posted.
    pub(crate) fn value(&self, name: &str) -> Option<&Json> {
        self.post.get(name)
    }

    /// `wpcf7_get_hangover( $name )`: what was posted, unless the mail was
    /// sent.
    pub(crate) fn hangover(&self, name: &str) -> Option<&Json> {
        self.value(name).filter(|_| self.status != "mail_sent")
    }
}

/// `preg_replace( '/[^0-9a-z]+/i', '-', $text )`.
fn dashes(text: &str) -> String {
    let mut out = String::new();
    let mut run = false;
    for c in text.chars() {
        let kept = c.is_ascii_alphanumeric();
        if kept || !run {
            out.push(if kept { c } else { '-' });
        }
        run = !kept;
    }
    out
}

#[cfg(test)]
mod tests;

// SPDX-License-Identifier: AGPL-3.0-or-later

//! The spam check (`honeypot4cf7_spam_check_legacy()` of
//! `legacy-honeypot/includes/honeypot4cf7.php`) on `wpcf7_spam`, and the
//! silent answer to the spam it catches
//! (`honeypot4cf7_silent_spam_response()` of `honeypot-refill.php`) on
//! `wpcf7_feedback_response`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::format::wp_strip_all_tags;
use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{ObjectKind, Value, hooks, meta, superglobals};

use crate::config::{self, now};
use crate::php::{Val, trim};
use crate::tag::{self, Tag};
use crate::{Answer, Honeypot, arg, why};

/// Whether this request's submission was caught by the honeypot, which
/// Contact Forms' spam log would tell PHP. An instance serves one request
/// at a time, and the spam check runs before the answer.
#[cfg(not(test))]
mod caught {
    use core::sync::atomic::{AtomicBool, Ordering};

    static CAUGHT: AtomicBool = AtomicBool::new(false);

    pub fn set(caught: bool) {
        CAUGHT.store(caught, Ordering::Relaxed);
    }

    pub fn get() -> bool {
        CAUGHT.load(Ordering::Relaxed)
    }
}

#[cfg(test)]
mod caught {
    use core::cell::Cell;

    std::thread_local! {
        static CAUGHT: Cell<bool> = const { Cell::new(false) };
    }

    pub fn set(caught: bool) {
        CAUGHT.with(|cell| cell.set(caught));
    }

    pub fn get() -> bool {
        CAUGHT.with(Cell::get)
    }
}

/// Why the honeypot caught a submission, as its spam log entry reads.
#[derive(Debug, PartialEq)]
pub enum Caught {
    /// Sent sooner than the time check allows: the seconds it took, the
    /// field and the seconds it needs.
    TooFast(i128, String, i64),
    /// The field filled in.
    Stuck(String),
}

impl Caught {
    /// The spam log's `reason`.
    pub fn reason(&self) -> String {
        match self {
            Caught::TooFast(took, field, needs) => translate(
                "Honeypot detected form submitted too fast (%1$s seconds, required: %3$s seconds). Field ID = %2$s",
            )
            .replace("%1$s", &format!("{took}"))
            .replace("%3$s", &format!("{needs}"))
            .replace("%2$s", field),
            Caught::Stuck(field) => {
                translate("Something is stuck in the honey. Field ID = %s").replace("%s", field)
            }
        }
    }
}

/// The check of each `honeypot` form-tag of `form` against the fields
/// `post` holds, in order: the first that catches the submission.
pub fn check(form: &Val, post: &Val, config: &Val, time: i64) -> Option<Caught> {
    let tags = form
        .at("form_tags")
        .entries()
        .iter()
        .map(|(_, tag)| Tag::of(tag));
    for tag in tags.filter(|tag| tag.kind == tag::TYPE) {
        let field = |suffix: &str| {
            post.get(&format!("{}{suffix}", tag.name))
                .filter(|value| **value != Val::Null)
        };
        let value = field("").map(Val::text).unwrap_or_default();
        let start = field("-time-start").map_or(0, Val::int);
        if start != 0 && tag::timecheck_live(&tag, config) {
            let mut needs = field("-time-check").map_or(0, Val::int);
            if needs <= 0 {
                needs = config
                    .get("timecheck_value")
                    .filter(|value| **value != Val::Null)
                    .map_or(4, Val::int);
            }
            let took = i128::from(time) - i128::from(start);
            if took < i128::from(needs) {
                return Some(Caught::TooFast(took, tag.name, needs));
            }
        }
        if !trim(&value).is_empty() {
            return Some(Caught::Stuck(tag.name));
        }
    }
    None
}

/// `honeypot4cf7_spam_check()` on `wpcf7_spam` at 10: spam already, or
/// the app off, answers as it came; else a submission the honeypot
/// catches is spam, and counted.
pub fn on_spam(args: Vec<Value>) -> Answer {
    caught::set(false);
    let spam = args.first().cloned().unwrap_or(Value::Bool(false));
    let settings = config::option(config::SETTINGS)?;
    if crate::truthy(&spam) || !config::enabled(&settings) {
        return Ok(spam);
    }
    let form = arg(&args, 2);
    if !form
        .at("form_tags")
        .entries()
        .iter()
        .any(|(_, tag)| tag.at("type").text() == tag::TYPE)
    {
        return Ok(spam);
    }
    let config = config::config(&settings)?;
    let post = Val::parse_json(&superglobals::post().map_err(why)?).unwrap_or(Val::Null);
    match check(&form, &post, &config, now()?) {
        Some(_caught) => {
            caught::set(true);
            config::record(&config, &settings)?;
            Ok(Value::Bool(true))
        }
        None => Ok(spam),
    }
}

/// `$contact_form->message( 'mail_sent_ok' )`: the form's message through
/// `wpcf7_display_message`, its tags taken out.
fn sent_message(form: &Val) -> Result<String, String> {
    let id = u64::try_from(form.at("id").int()).unwrap_or_default();
    let messages = meta::get(ObjectKind::Post, id, "_messages").map_err(why)?;
    let messages = messages.first().map_or(Val::Null, Val::of);
    let message = messages.at("mail_sent_ok").text();
    let args = [Value::Text("mail_sent_ok".into())];
    let shown = hooks::filter::<Honeypot>("wpcf7_display_message", Value::Text(message), &args);
    wp_strip_all_tags(&Val::of(&shown).text(), false).map_err(why)
}

/// `honeypot4cf7_silent_spam_response()` on `wpcf7_feedback_response` at
/// 20: where the honeypot caught the spam and the settings ask for it,
/// the answer says the mail was sent.
pub fn on_silent(args: Vec<Value>) -> Answer {
    let unchanged = || Ok(args.first().cloned().unwrap_or(Value::Null));
    let Val::Arr(entries) = arg(&args, 0) else {
        return unchanged();
    };
    let result = arg(&args, 1);
    if !result.is_array() || *result.at("status") != Val::str("spam") {
        return unchanged();
    }
    let [settings, legacy] = config::options([config::SETTINGS, config::LEGACY])?;
    let silent = |set: &Val| set.is_array() && set.at("silent_spam_response").truthy();
    let silent = silent(settings.at("honeypot")) || silent(&legacy);
    let form = arg(&args, 2);
    if !silent || !caught::get() || !form.is_array() {
        return unchanged();
    }
    let kept = entries
        .into_iter()
        .filter(|(key, _)| key.text() != "honeypot");
    let mut items = Val::Arr(kept.collect());
    items.set("status", Val::str("mail_sent"));
    items.set("message", Val::str(&sent_message(&form)?));
    Ok(items.value())
}

#[cfg(test)]
mod tests;

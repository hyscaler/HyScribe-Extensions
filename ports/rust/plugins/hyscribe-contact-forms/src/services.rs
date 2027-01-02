// SPDX-License-Identifier: AGPL-3.0-or-later

//! The services of the Integration page (`includes/integration.php`) as the
//! `wpcf7` option keeps them, and the two this port talks to: reCAPTCHA v3
//! (`modules/recaptcha/`) and Cloudflare Turnstile (`modules/turnstile/`),
//! their scripts, the token field and widget they add to a form, and the
//! check of a submission's token against their `siteverify` endpoints on
//! `wpcf7_spam`. Brevo, Stripe, Constant Contact and Akismet are read only
//! for their cards and warnings; nothing of theirs talks to their services.
//! A secret key is read where a request needs it and is never printed.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{Value, hooks, http, options};

use crate::form_tag::{FormTag, Pattern};
use crate::json::Json;
use crate::text::{Att, format_atts};
use crate::{Answer, ContactForm7, VERSION, why};

/// A service's keys: its site key and its secret key.
#[derive(Clone, Default, PartialEq)]
pub struct Keys {
    pub(crate) sitekey: String,
    pub(crate) secret: String,
}

/// The keys print as their site key only.
impl core::fmt::Debug for Keys {
    fn fmt(&self, f: &mut core::fmt::Formatter<'_>) -> core::fmt::Result {
        f.debug_struct("Keys")
            .field("sitekey", &self.sitekey)
            .finish_non_exhaustive()
    }
}

/// What each service's instance reads when it is made.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Services {
    /// reCAPTCHA's site key and secret, from the filters when both answer
    /// one, else the first stored; none when either is empty.
    pub(crate) recaptcha: Option<Keys>,
    /// Both of reCAPTCHA's global keys are set, so its form offers no reset.
    pub(crate) recaptcha_global: bool,
    /// Turnstile's site key and secret, through their filters.
    pub(crate) turnstile: Option<Keys>,
    /// Brevo has an API key.
    pub(crate) brevo: bool,
    /// Stripe has both its keys.
    pub(crate) stripe: bool,
    /// Constant Contact's client ID and secret, when either is set.
    pub(crate) constant_contact: Option<Keys>,
    /// `recaptcha_v2_v3_warning`.
    pub(crate) v2v3: bool,
}

/// PHP's `(string)` of a float, as far as a key or threshold needs it.
fn float_text(f: f64) -> String {
    format!("{f}")
}

/// PHP's `(string)` of a scalar a filter answered.
fn text_of(value: &Value) -> String {
    match value {
        Value::Text(text) => text.clone(),
        Value::Int(n) => n.to_string(),
        Value::Float(f) => float_text(*f),
        Value::Bool(true) => "1".into(),
        _ => String::new(),
    }
}

/// A stored value as a filter hands it on.
pub(crate) fn value_of(json: &Json) -> Value {
    match json {
        Json::Null => Value::Null,
        Json::Bool(b) => Value::Bool(*b),
        Json::Number(n) => match n.parse::<i64>() {
            Ok(n) => Value::Int(n),
            Err(_) => Value::Float(n.parse().unwrap_or(0.0)),
        },
        Json::Text(text) => Value::Text(text.clone()),
        other => Value::Json(other.encode()),
    }
}

/// An array key as PHP holds it: an integer for a decimal integer's text.
fn key_value(key: &str) -> Value {
    match key.parse::<i64>() {
        Ok(n) if n.to_string() == key => Value::Int(n),
        _ => Value::Text(key.into()),
    }
}

/// `(array) $value`'s entries.
fn entries(value: Option<&Json>) -> Vec<(String, Json)> {
    match value {
        None | Some(Json::Null) => Vec::new(),
        Some(Json::Map(entries)) => entries.clone(),
        Some(Json::List(items)) => items
            .iter()
            .enumerate()
            .map(|(n, item)| (n.to_string(), item.clone()))
            .collect(),
        Some(scalar) => Vec::from([("0".into(), scalar.clone())]),
    }
}

/// `$array[ $key ]`, the last of a key written twice.
fn lookup<'a>(entries: &'a [(String, Json)], key: &str) -> Option<&'a Json> {
    entries
        .iter()
        .rev()
        .find(|(held, _)| held == key)
        .map(|(_, value)| value)
}

/// Both keys set, as `$sitekey && $secret` reads them.
fn active(sitekey: String, secret: String) -> Option<Keys> {
    let set = crate::text::truthy(&sitekey) && crate::text::truthy(&secret);
    set.then_some(Keys { sitekey, secret })
}

impl Services {
    /// The services of the `wpcf7` option, `filter` answering each key
    /// filter as `apply_filters()` does.
    pub(crate) fn of(option: &Json, filter: &mut dyn FnMut(&str, Value) -> Value) -> Services {
        let empty = || Value::Text(String::new());
        let global = [
            text_of(&filter("wpcf7_recaptcha_sitekey", empty())),
            text_of(&filter("wpcf7_recaptcha_secret", empty())),
        ];
        let recaptcha_global = global.iter().all(|key| crate::text::truthy(key));
        let recaptcha = match (recaptcha_global, option.get("recaptcha")) {
            (true, _) => {
                let [sitekey, secret] = global;
                active(sitekey, secret)
            }
            (false, Some(keys @ (Json::Map(_) | Json::List(_)))) => {
                let keys = entries(Some(keys));
                let first = keys.first().map(|(key, _)| key.clone()).unwrap_or_default();
                let secret = lookup(&keys, &first).map(Json::string).unwrap_or_default();
                active(first, secret)
            }
            _ => None,
        };
        let keys = entries(option.get("turnstile"));
        let first = keys.first().map_or_else(empty, |(key, _)| key_value(key));
        let sitekey = text_of(&filter("wpcf7_turnstile_sitekey", first));
        let secret = lookup(&keys, &sitekey).map_or_else(empty, value_of);
        let secret = text_of(&filter("wpcf7_turnstile_secret", secret));
        let set = |service: &str, key: &str| {
            let value = option.get(service).and_then(|held| held.get(key));
            value.filter(|value| **value != Json::Null)
        };
        let stripe = set("stripe", "api_keys");
        let stripe = ["publishable", "secret"].iter().all(|key| {
            stripe
                .and_then(|keys| keys.get(key))
                .is_some_and(|key| *key != Json::Null)
        });
        let contact = |key: &str| {
            set("constant_contact", key)
                .map(Json::string)
                .unwrap_or_default()
        };
        let constant_contact = Keys {
            sitekey: contact("client_id"),
            secret: contact("client_secret"),
        };
        let either = [&constant_contact.sitekey, &constant_contact.secret];
        Services {
            recaptcha,
            recaptcha_global,
            turnstile: active(sitekey, secret),
            brevo: set("sendinblue", "api_key").is_some_and(Json::truthy),
            stripe,
            constant_contact: either
                .iter()
                .any(|key| crate::text::truthy(key))
                .then_some(constant_contact),
            v2v3: option
                .get("recaptcha_v2_v3_warning")
                .is_some_and(Json::truthy),
        }
    }

    /// The services of the site's `wpcf7` option, through the key filters
    /// other extensions answer.
    pub(crate) fn read() -> Result<Services, String> {
        Ok(Services::filtered(&option()?))
    }

    /// The services of `option`, through the key filters.
    pub(crate) fn filtered(option: &Json) -> Services {
        Services::of(option, &mut |hook, value| {
            hooks::filter::<ContactForm7>(hook, value, &[])
        })
    }
}

/// The `wpcf7` option, an empty array when it is none.
pub(crate) fn option() -> Result<Json, String> {
    Ok(match options::get("wpcf7").map_err(why)? {
        Some(Value::Json(json)) => Json::parse(&json).unwrap_or_default(),
        _ => Json::default(),
    })
}

/// `wpcf7_mask_password( $text, $right, $left )`.
pub(crate) fn mask_password(text: &str, right: usize, left: usize) -> String {
    let bytes = text.as_bytes();
    let length = bytes.len();
    let (right, left) = match length < right + left {
        true => (0, 0),
        false => (right, left),
    };
    let stars = match (length <= 48, right + left < 48) {
        (true, _) => "*".repeat(length - (right + left)),
        (false, true) => "*".repeat(48 - (right + left)),
        (false, false) => "****".into(),
    };
    let left = bytes.get(..left).unwrap_or_default();
    let right = bytes.get(length - right..).unwrap_or_default();
    let mut out = Vec::from(left);
    out.extend_from_slice(stars.as_bytes());
    out.extend_from_slice(right);
    String::from_utf8_lossy(&out).into_owned()
}

/// reCAPTCHA's `siteverify`.
pub(crate) const RECAPTCHA_VERIFY: &str = "https://www.google.com/recaptcha/api/siteverify";

/// Turnstile's `siteverify`.
pub(crate) const TURNSTILE_VERIFY: &str =
    "https://challenges.cloudflare.com/turnstile/v0/siteverify";

/// reCAPTCHA's API script.
const RECAPTCHA_API: &str = "https://www.google.com/recaptcha/api.js";

/// Turnstile's API script.
const TURNSTILE_API: &str = "https://challenges.cloudflare.com/turnstile/v0/api.js";

/// The inline script after Turnstile's.
const TURNSTILE_RESET: &str = "document.addEventListener( 'wpcf7submit', e => turnstile.reset() );";

/// `wp_remote_post( $url, array( 'body' => array( 'secret' => $secret,
/// 'response' => $token ) ) )`: its status and body, none where the
/// request failed.
fn post_token(url: &str, keys: &Keys, token: &str) -> Option<(u16, Vec<u8>)> {
    use crate::admin::url::urlencode;
    let body = format!(
        "secret={}&response={}",
        urlencode(&keys.secret),
        urlencode(token)
    );
    let headers = [(
        "Content-Type",
        "application/x-www-form-urlencoded; charset=UTF-8",
    )];
    let sent = http::send("POST", url, &headers, body.as_bytes(), 5);
    sent.ok().map(|(status, _, body)| (status, body))
}

/// A verify answer as `json_decode( $body, true )` reads it, none for a
/// request that failed or answered other than 200.
fn verify_answer(answer: Option<(u16, Vec<u8>)>) -> Option<Json> {
    let (_, body) = answer.filter(|(status, _)| *status == 200)?;
    let body = core::str::from_utf8(&body).ok();
    Some(body.and_then(Json::parse).unwrap_or(Json::Null))
}

/// reCAPTCHA's reading of an answer: its score, zero where it has none,
/// and whether `threshold` is below it.
fn score_of(body: &Json, threshold: &Php) -> (bool, Php) {
    let given = body.get("score").filter(|score| **score != Json::Null);
    let score = given.map_or(Php::Number(0.0), Php::of_json);
    (less(threshold, &score), score)
}

/// Turnstile's reading of an answer: its `success`.
fn passes(body: &Json) -> bool {
    body.get("success").is_some_and(Json::truthy)
}

/// What each service makes of an answer of `status` and `body`, at the
/// default threshold and without the filters: reCAPTCHA's verdict and
/// Turnstile's, for the fuzz target.
pub fn verdicts(status: u16, body: &[u8]) -> (bool, bool) {
    match verify_answer(Some((status, body.to_vec()))) {
        Some(body) => (score_of(&body, &Php::Number(0.5)).0, passes(&body)),
        None => (false, false),
    }
}

/// A value as PHP 8 compares it.
#[derive(Clone, Debug, PartialEq)]
enum Php {
    Null,
    Bool(bool),
    Number(f64),
    Text(String),
    Array,
}

impl Php {
    fn of_json(json: &Json) -> Php {
        match json {
            Json::Null => Php::Null,
            Json::Bool(b) => Php::Bool(*b),
            Json::Number(n) => Php::Number(n.parse().unwrap_or(0.0)),
            Json::Text(text) => Php::Text(text.clone()),
            Json::List(_) | Json::Map(_) => Php::Array,
        }
    }

    fn of_value(value: &Value) -> Php {
        match value {
            Value::Null => Php::Null,
            Value::Bool(b) => Php::Bool(*b),
            Value::Int(n) => Php::Number(*n as f64),
            Value::Float(f) => Php::Number(*f),
            Value::Text(text) => Php::Text(text.clone()),
            Value::Json(json) => Php::of_json(&Json::parse(json).unwrap_or(Json::Null)),
        }
    }

    fn truthy(&self) -> bool {
        match self {
            Php::Null => false,
            Php::Bool(b) => *b,
            Php::Number(n) => *n != 0.0,
            Php::Text(text) => crate::text::truthy(text),
            Php::Array => true,
        }
    }

    /// `(float) $value`, as `sprintf( '%f' )` takes it.
    fn float(&self) -> f64 {
        match self {
            Php::Null | Php::Array => 0.0,
            Php::Bool(b) => f64::from(u8::from(*b)),
            Php::Number(n) => *n,
            Php::Text(text) => leading_number(text),
        }
    }
}

/// The whitespace PHP allows around a numeric string.
fn numeric_ws(c: char) -> bool {
    matches!(c, ' ' | '\t' | '\n' | '\r' | '\u{b}' | '\u{c}')
}

/// The decimal number at the start of `text`, after whitespace: its
/// length in bytes, none when there is none.
fn number_prefix(text: &str) -> Option<usize> {
    let bytes = text.as_bytes();
    let mut at = usize::from(matches!(bytes.first(), Some(b'+' | b'-')));
    let digits = |at: &mut usize| {
        let start = *at;
        while bytes.get(*at).is_some_and(u8::is_ascii_digit) {
            *at += 1;
        }
        *at > start
    };
    let whole = digits(&mut at);
    let mut part = false;
    if bytes.get(at) == Some(&b'.') {
        let mut after = at + 1;
        part = digits(&mut after);
        if whole || part {
            at = after;
        }
    }
    if !whole && !part {
        return None;
    }
    if matches!(bytes.get(at), Some(b'e' | b'E')) {
        let mut after = at + 1 + usize::from(matches!(bytes.get(at + 1), Some(b'+' | b'-')));
        if digits(&mut after) {
            at = after;
        }
    }
    Some(at)
}

/// A numeric string's number, none for a string that is not one.
fn numeric(text: &str) -> Option<f64> {
    let trimmed = text.trim_matches(numeric_ws);
    let end = number_prefix(trimmed)?;
    (end == trimmed.len())
        .then(|| trimmed.parse().ok())
        .flatten()
}

/// `(float) $text`: its leading number, zero for none.
fn leading_number(text: &str) -> f64 {
    let text = text.trim_start_matches(numeric_ws);
    let end = number_prefix(text).unwrap_or(0);
    text.get(..end).and_then(|n| n.parse().ok()).unwrap_or(0.0)
}

/// PHP 8's `$a < $b` of the values a threshold and a score can be.
fn less(a: &Php, b: &Php) -> bool {
    match (a, b) {
        (Php::Array, Php::Array) => false,
        (Php::Array, _) => false,
        (_, Php::Array) => true,
        (Php::Null, Php::Text(text)) => !text.is_empty(),
        (Php::Text(_), Php::Null) => false,
        (Php::Bool(_) | Php::Null, _) | (_, Php::Bool(_) | Php::Null) => !a.truthy() && b.truthy(),
        (Php::Number(a), Php::Number(b)) => a < b,
        (Php::Number(n), Php::Text(text)) => match numeric(text) {
            Some(b) => *n < b,
            None => float_text(*n).as_str() < text.as_str(),
        },
        (Php::Text(text), Php::Number(n)) => match numeric(text) {
            Some(a) => a < *n,
            None => text.as_str() < float_text(*n).as_str(),
        },
        (Php::Text(a), Php::Text(b)) => match (numeric(a), numeric(b)) {
            (Some(a), Some(b)) => a < b,
            _ => a < b,
        },
    }
}

/// `get_threshold()`: `wpcf7_recaptcha_threshold` of 0.50.
fn threshold() -> Value {
    hooks::filter::<ContactForm7>("wpcf7_recaptcha_threshold", Value::Float(0.5), &[])
}

/// What a check adds to the spam log, when it marks the submission spam.
fn log(agent: &str, reason: String) -> Json {
    Json::map(Vec::from([
        ("agent", Json::text(agent)),
        ("reason", Json::Text(reason)),
    ]))
}

/// `wpcf7_recaptcha_verify_response()` on `wpcf7_spam` at 9: the spam log's
/// entry of a token that does not pass, none for one that does.
pub(crate) fn recaptcha_spam(keys: &Keys, token: &str) -> Option<Json> {
    let mut score = None;
    let human = crate::text::truthy(token) && {
        let answer = verify_answer(post_token(RECAPTCHA_VERIFY, keys, token));
        answer.is_some_and(|body| {
            let (human, last) = score_of(&body, &Php::of_value(&threshold()));
            score = Some(last);
            let args = [value_of(&body)];
            let answer = hooks::filter::<ContactForm7>(
                "wpcf7_recaptcha_verify_response",
                Value::Bool(human),
                &args,
            );
            crate::assets::truthy(&answer)
        })
    };
    if human {
        return None;
    }
    let reason = match token {
        "" => translate("reCAPTCHA response token is empty."),
        _ => {
            let score = score.as_ref().map_or(0.0, Php::float);
            let threshold = Php::of_value(&threshold()).float();
            translate("reCAPTCHA score (%1$.2f) is lower than the threshold (%2$.2f).")
                .replace("%1$.2f", &format!("{score:.2}"))
                .replace("%2$.2f", &format!("{threshold:.2}"))
        }
    };
    Some(log("recaptcha", reason))
}

/// `wpcf7_turnstile_verify_response()` on `wpcf7_spam` at 9.
pub(crate) fn turnstile_spam(keys: &Keys, token: &str) -> Option<Json> {
    let human = crate::text::truthy(token) && {
        let answer = verify_answer(post_token(TURNSTILE_VERIFY, keys, token));
        answer.is_some_and(|body| passes(&body))
    };
    let reason = match (human, token) {
        (true, _) => return None,
        (false, "") => translate("Turnstile token is empty."),
        (false, _) => translate("Turnstile validation failed."),
    };
    Some(log("turnstile", reason))
}

/// `add_query_arg( array( 'render' => $sitekey ), $url )`, which writes the
/// value as it is.
fn render_url(sitekey: &str) -> String {
    format!("{RECAPTCHA_API}?render={sitekey}")
}

/// `wpcf7_recaptcha_enqueue_scripts()` on `wp_enqueue_scripts` at 20: the
/// module's script, after reCAPTCHA's, with the settings it reads. The
/// host registers only files of the package, so `google-recaptcha` is an
/// alias here and its tag is printed on `wp_footer` ([`footer`]).
pub(crate) fn enqueue_recaptcha(_: Vec<Value>) -> Answer {
    let Some(keys) = Services::read()?.recaptcha else {
        return Ok(Value::Null);
    };
    let script = |handle: &str, src: &str, deps: &[&str], version: &str| Asset {
        kind: AssetKind::Script,
        handle: handle.into(),
        src: src.into(),
        deps: deps.iter().map(|dep| String::from(*dep)).collect(),
        version: Some(version.into()),
        placement: "true".into(),
    };
    let registered = [
        script("google-recaptcha", "", &[], "3.0"),
        script(
            "wpcf7-recaptcha",
            "modules/recaptcha/index.js",
            &["google-recaptcha", "wp-polyfill"],
            VERSION,
        ),
    ];
    for asset in &registered {
        assets::register(asset).map_err(why)?;
    }
    assets::enqueue(AssetKind::Script, "wpcf7-recaptcha").map_err(why)?;
    let actions = Json::map(Vec::from([
        ("homepage", Json::text("homepage")),
        ("contactform", Json::text("contactform")),
    ]));
    let actions = hooks::filter::<ContactForm7>(
        "wpcf7_recaptcha_actions",
        Value::Json(actions.encode()),
        &[],
    );
    let settings = Json::map(Vec::from([
        ("sitekey", Json::Text(keys.sitekey)),
        ("actions", json_of(&actions)),
    ]));
    let inline = format!(
        "var wpcf7_recaptcha = {};",
        crate::admin::scripts::pretty(&settings)
    );
    assets::add_inline(AssetKind::Script, "wpcf7-recaptcha", &inline, true).map_err(why)?;
    Ok(Value::Null)
}

/// A filter's answer as JSON.
fn json_of(value: &Value) -> Json {
    match value {
        Value::Null => Json::Null,
        Value::Bool(b) => Json::Bool(*b),
        Value::Int(n) => Json::Number(n.to_string()),
        Value::Float(f) => Json::Number(float_text(*f)),
        Value::Text(text) => Json::Text(text.clone()),
        Value::Json(json) => Json::parse(json).unwrap_or(Json::Null),
    }
}

/// The script tags PHP prints in the footer for the services' scripts on
/// other hosts: Turnstile's, which `wpcf7_turnstile_enqueue_scripts()`
/// enqueues, with its inline script after it, and reCAPTCHA's API script
/// where the module's script is enqueued.
pub(crate) fn footer_tags(services: &Services, recaptcha_enqueued: bool) -> Result<String, String> {
    let mut out = String::new();
    if services.turnstile.is_some() {
        out.push_str(&format!(
            "<script data-wp-strategy=\"async\" id=\"cloudflare-turnstile-js\" src=\"{TURNSTILE_API}\"></script>\n<script id=\"cloudflare-turnstile-js-after\">\n{TURNSTILE_RESET}\n//# sourceURL=cloudflare-turnstile-js-after\n</script>\n"
        ));
    }
    if let (Some(keys), true) = (&services.recaptcha, recaptcha_enqueued) {
        let src = format!("{}&ver=3.0", render_url(&keys.sitekey));
        let src = hyscribe_sdk::format::esc_url(&src, None).map_err(why)?;
        out.push_str(&format!(
            "<script id=\"google-recaptcha-js\" src=\"{src}\"></script>\n"
        ));
    }
    Ok(out)
}

/// The services' tags on `wp_footer` at 19, before the host prints the
/// scripts it registered at 20.
pub(crate) fn footer(_: Vec<Value>) -> Answer {
    let services = Services::read()?;
    let enqueued = assets::is(AssetKind::Script, "wpcf7-recaptcha", "enqueued").map_err(why)?;
    footer_tags(&services, enqueued).map(Value::Text)
}

/// `get_option( $name, $pattern, true )` of a pattern `ok` matches, the
/// first option it matches.
fn tag_option(tag: &FormTag, name: &str, ok: impl Fn(&str) -> bool) -> Att {
    let found = tag.get_options(name, Pattern::Any).into_iter();
    Att::of(found.into_iter().find(|value| ok(value)))
}

/// `(always|execute|interaction-only)` and the like, matched without case.
fn among(values: &'static [&'static str]) -> impl Fn(&str) -> bool {
    move |value| values.iter().any(|v| v.eq_ignore_ascii_case(value))
}

/// `[<chars>]{min,max}`, matched without case: `chars` ASCII letters, digits
/// or the others it names.
fn run_of(
    letters: bool,
    digits: bool,
    others: &'static str,
    min: usize,
    max: usize,
) -> impl Fn(&str) -> bool {
    move |value| {
        let kept = |c: char| {
            letters && c.is_ascii_alphabetic() || digits && c.is_ascii_digit() || others.contains(c)
        };
        (min..=max).contains(&value.len()) && value.chars().all(kept)
    }
}

/// `wpcf7_turnstile_form_tag_handler()`: the widget.
pub(crate) fn turnstile_widget(keys: &Keys, tag: &FormTag) -> String {
    let atts = [
        ("class", Att::text("wpcf7-turnstile cf-turnstile")),
        ("data-sitekey", Att::text(&keys.sitekey)),
        (
            "data-response-field-name",
            Att::text("_wpcf7_turnstile_response"),
        ),
        (
            "data-action",
            tag_option(tag, "action", run_of(true, true, "-_", 1, 32)),
        ),
        (
            "data-appearance",
            tag_option(
                tag,
                "appearance",
                among(&["always", "execute", "interaction-only"]),
            ),
        ),
        (
            "data-size",
            tag_option(tag, "size", among(&["normal", "flexible", "compact"])),
        ),
        (
            "data-theme",
            tag_option(tag, "theme", among(&["light", "dark", "auto"])),
        ),
        (
            "data-language",
            tag_option(tag, "language", run_of(true, false, "-", 2, 5)),
        ),
        (
            "data-tabindex",
            Att::of(tag.get_option("tabindex", Pattern::SignedInt)),
        ),
    ];
    format!("<div {}></div>", format_atts(&atts))
}

#[cfg(test)]
mod tests;

// SPDX-License-Identifier: AGPL-3.0-or-later

//! A submission, `WPCF7_Submission` (`includes/submission.php`): the
//! posted data, the schema's validation (`includes/swv`, the rules of
//! `modules/`), the acceptance and spam checks and the mail, for the
//! form-tags the port takes.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::{Value, auth, clock, format::wp_hash_scheme, hooks, options, superglobals};

use crate::file::{Upload, acceptable_filetypes, accepts, sent, uploads, within};
use crate::form::{ContactForm, full_form_json};
use crate::form_tag::{Feature, FormTag, Pattern, is_builtin, scan, supports};
use crate::install::MESSAGES;
use crate::json::Json;
use crate::mail::{self, Mail};
use crate::text::{canonicalize, strip_ws};
use crate::{ContactForm7, why};

/// The base types whose submissions are ported.
const PORTED: [&str; 20] = [
    "text",
    "email",
    "url",
    "tel",
    "number",
    "range",
    "textarea",
    "select",
    "checkbox",
    "radio",
    "acceptance",
    "submit",
    "response",
    "hidden",
    "turnstile",
    "quiz",
    "count",
    "reflection",
    "output",
    "file",
];

/// What `setup_meta_data()` keeps of the request.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub(crate) struct Meta {
    pub(crate) remote_ip: String,
    pub(crate) user_agent: String,
    pub(crate) unit_tag: String,
    pub(crate) container_post: u64,
    pub(crate) user: u64,
}

/// A field `validate()` found invalid: its name, reason and `idref`.
pub(crate) type Invalid = (String, String, Option<String>);

/// A submission of a contact form.
pub(crate) struct Submission<'a> {
    pub(crate) form: &'a ContactForm,
    tags: Vec<FormTag>,
    /// `wp_unslash( $_POST )`.
    pub(crate) post: Json,
    /// `$_FILES`, read for a form with a file uploading field.
    files: Json,
    /// `get_posted_data()`, in its order.
    pub(crate) posted: Vec<(String, Json)>,
    pub(crate) meta: Meta,
    pub(crate) invalid: Vec<Invalid>,
    /// `get_posted_data_hash()`.
    pub(crate) posted_data_hash: String,
}

/// `wp_kses_no_null()` and `wpcf7_strip_whitespaces()` of a value, as
/// `wpcf7_superglobal()` and `sanitize_posted_data()` clean one.
pub(crate) fn sanitize(value: &Json) -> Json {
    match value {
        Json::List(items) => Json::List(items.iter().map(sanitize).collect()),
        Json::Map(entries) => {
            let entries = entries
                .iter()
                .map(|(key, item)| (key.clone(), sanitize(item)));
            Json::Map(entries.collect())
        }
        scalar => Json::Text(strip_ws(&no_null(&scalar.string())).into()),
    }
}

/// `wp_kses_no_null()`: control characters but tab and line breaks
/// removed, then each run of backslashes before zeros.
fn no_null(text: &str) -> String {
    let kept: String = text
        .chars()
        .filter(|c| !matches!(c, '\0'..='\u{8}' | '\u{b}' | '\u{c}' | '\u{e}'..='\u{1f}'))
        .collect();
    let mut out = String::with_capacity(kept.len());
    let mut rest = kept.as_str();
    while let Some(at) = rest.find('\\') {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        let after = from.trim_start_matches('\\');
        let zeros = after.trim_start_matches('0');
        if zeros.len() == after.len() {
            out.push_str(from.get(..from.len() - after.len()).unwrap_or_default());
        }
        rest = zeros;
    }
    out.push_str(rest);
    out
}

/// `wpcf7_superglobal_server( $name )`: the client's header, cleaned.
fn server(name: &str) -> Result<String, String> {
    let value = superglobals::server(name).map_err(why)?.unwrap_or_default();
    let text = String::from_utf8_lossy(&value);
    Ok(sanitize(&Json::Text(text.into())).string())
}

/// The `idref` `invalidate()` gives a form-tag's field: its `id` option,
/// unless that is no name or starts with `wpcf7`.
pub(crate) fn idref(tag: &FormTag) -> Option<String> {
    let id = tag.get_option("id", Pattern::Id);
    id.filter(|id| crate::form_tag::is_name(id) && !id.starts_with("wpcf7"))
}

/// `wpcf7_sanitize_unit_tag( $tag )`.
pub(crate) fn sanitize_unit_tag(tag: &str) -> String {
    let ok = |c: &char| c.is_ascii_alphanumeric() || *c == '_' || *c == '-';
    tag.chars().filter(ok).collect()
}

/// PHP's `absint()` of a posted text.
fn absint(text: &str) -> u64 {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\u{b}', '\u{c}']);
    let unsigned = text.strip_prefix(['-', '+']).unwrap_or(text);
    let digits = unsigned
        .find(|c: char| !c.is_ascii_digit())
        .unwrap_or(unsigned.len());
    unsigned
        .get(..digits)
        .and_then(|d| d.parse().ok())
        .unwrap_or(0)
}

/// `wpcf7_flat_join( $value, $separator )`.
pub(crate) fn flat_join(value: &Json, separator: &str) -> String {
    let mut flat = Vec::new();
    crate::install::flatten(value, &mut flat);
    let kept: Vec<&str> = flat.iter().map(|text| crate::text::trim(text)).collect();
    kept.join(separator)
}

/// The values `FormDataTree::getAll( $name )` gives: the posted value's
/// texts, whitespace stripped and blanks left out.
fn get_all(post: &Json, name: &str) -> Vec<String> {
    let mut flat = Vec::new();
    if let Some(value) = post.get(name) {
        crate::install::flatten(value, &mut flat);
    }
    let stripped = flat.iter().map(|text| strip_ws(text).to_string());
    stripped.filter(|text| !text.is_empty()).collect()
}

/// `count_code_units()`: UTF-16 code units, `\r\n` and `\r` as one.
fn code_units(text: &str) -> usize {
    let text = text.replace("\r\n", "\n").replace('\r', "\n");
    text.encode_utf16().count()
}

/// `EmailRule::isEmail()`.
fn is_email(value: &str) -> bool {
    let Some((local, domain)) = value.split_once('@') else {
        return false;
    };
    let local_ok = |c: char| c.is_ascii_alphanumeric() || "!#$%&'*+/=?^_`{|}~.-".contains(c);
    // An empty part stands for the dots and blanks PHP trims or refuses.
    let subs: Vec<&str> = domain.split('.').collect();
    let sub_ok = |sub: &&str| {
        let inner = |c: char| c.is_ascii_alphanumeric() || c == '-';
        !sub.is_empty() && !sub.starts_with('-') && !sub.ends_with('-') && sub.chars().all(inner)
    };
    value.len() >= 6
        && !local.is_empty()
        && local.chars().all(local_ok)
        && subs.len() >= 2
        && subs.iter().all(sub_ok)
}

/// `UrlRule::isUrl()`: `parse_url()`'s scheme is `http` or `https`; one
/// to five digits after the colon, up to a `/`, are a port instead.
fn is_url(value: &str) -> bool {
    let Some((scheme, rest)) = value.split_once(':') else {
        return false;
    };
    let port = rest.split('/').next().unwrap_or_default();
    let only_port = (1..6).contains(&port.len()) && port.bytes().all(|b| b.is_ascii_digit());
    !only_port && ["http", "https"].contains(&scheme)
}

/// `TelRule::isTel()`.
fn is_tel(value: &str) -> bool {
    let value = value.split(['#', '*']).next().unwrap_or_default();
    let separator = |c: char| "()/.*#-".contains(c) || c.is_whitespace() && c.is_ascii();
    let value: String = value.chars().filter(|c| !separator(*c)).collect();
    let international = value.starts_with('+') || value.starts_with("00");
    let value = match international {
        true => format!("+{}", value.trim_start_matches(['+', '0'])),
        false => value,
    };
    let digits = value.strip_prefix('+').unwrap_or(&value);
    !digits.is_empty()
        && digits.bytes().all(|b| b.is_ascii_digit())
        && (6..16).contains(&value.len())
}

/// `NumberRule::isNumber()`: an optional `-`, digits, or a point and
/// digits after them, then an optional exponent.
fn is_number(value: &str) -> bool {
    let digits = |text: &str| !text.is_empty() && text.bytes().all(|b| b.is_ascii_digit());
    let (base, exponent) = match value.split_once(['e', 'E']) {
        Some((base, exponent)) => (base, Some(exponent)),
        None => (value, None),
    };
    let base = base.strip_prefix('-').unwrap_or(base);
    let base_ok = match base.split_once('.') {
        Some((whole, part)) => (whole.is_empty() || digits(whole)) && digits(part),
        None => digits(base),
    };
    let signed = |text: &str| digits(text.strip_prefix(['+', '-']).unwrap_or(text));
    base_ok && exponent.is_none_or(signed)
}

/// PHP's `(float)` of a number's text.
fn float(value: &str) -> f64 {
    value.parse().unwrap_or_default()
}

/// A schema rule: its field, its check and its error.
struct Rule {
    field: String,
    check: Check,
    error: Error,
}

/// A rule's error: a message of the form's by status, or a text of the
/// plugin's, filtered when the rule fails.
#[derive(Clone, Copy)]
enum Error {
    Message(&'static str),
    Text(&'static str),
}

/// What a rule checks.
enum Check {
    Required,
    Email,
    Url,
    Tel,
    Number,
    MinNumber(String),
    MaxNumber(String),
    MinLength(usize),
    MaxLength(usize),
    MaxItems(usize),
    Enum(Vec<String>),
    RequiredFile,
    File(Vec<String>),
    MaxFileSize(u64),
}

impl Check {
    /// Whether `values` and `files`, the field's, pass.
    fn passes(&self, values: &[String], files: &[Upload]) -> bool {
        let total = || values.iter().map(|v| code_units(v)).sum::<usize>();
        let newline = |text: &str| text.replace("\r\n", "\n").replace('\r', "\n");
        let numbers = || values.iter().filter(|v| is_number(v)).map(|v| float(v));
        match self {
            Check::Required => !values.is_empty(),
            Check::Email => values.iter().all(|v| is_email(v)),
            Check::Url => values.iter().all(|v| is_url(v)),
            Check::Tel => values.iter().all(|v| is_tel(v)),
            Check::Number => values.iter().all(|v| is_number(v)),
            Check::MinNumber(min) => numbers().all(|n| float(min) <= n),
            Check::MaxNumber(max) => numbers().all(|n| n <= float(max)),
            Check::MinLength(min) => values.is_empty() || *min <= total(),
            Check::MaxLength(max) => total() <= *max,
            Check::MaxItems(max) => values.len() <= *max,
            Check::Enum(accept) => {
                let accept: Vec<String> = accept.iter().map(|a| newline(a)).collect();
                values.iter().all(|v| accept.contains(&newline(v)))
            }
            Check::RequiredFile => !files.is_empty(),
            Check::File(accept) => accepts(accept, files),
            Check::MaxFileSize(max) => within(files, *max),
        }
    }
}

impl Rule {
    /// The rule as its `toArray()` gives it, with its error.
    fn into_json(self, error: String) -> Json {
        // SWV keeps a threshold as a string.
        let bound = |name, bound: String| (name, Some(("threshold", Json::Text(bound))));
        let threshold = |name, n: usize| bound(name, n.to_string());
        let (name, extra) = match self.check {
            Check::Required => ("required", None),
            Check::Email => ("email", None),
            Check::Url => ("url", None),
            Check::Tel => ("tel", None),
            Check::Number => ("number", None),
            Check::MinNumber(min) => bound("minnumber", min),
            Check::MaxNumber(max) => bound("maxnumber", max),
            Check::MinLength(n) => threshold("minlength", n),
            Check::MaxLength(n) => threshold("maxlength", n),
            Check::MaxItems(n) => threshold("maxitems", n),
            Check::RequiredFile => ("requiredfile", None),
            Check::File(accept) => {
                let accept = accept.into_iter().map(Json::Text).collect();
                ("file", Some(("accept", Json::List(accept))))
            }
            Check::MaxFileSize(max) => bound("maxfilesize", max.to_string()),
            Check::Enum(values) => {
                // `array_values( array_filter( array_unique( $values ) ) )`.
                let mut accept: Vec<Json> = Vec::new();
                for value in values.into_iter().filter(|value| !value.is_empty()) {
                    let value = Json::Text(value);
                    if !accept.contains(&value) {
                        accept.push(value);
                    }
                }
                ("enum", Some(("accept", Json::List(accept))))
            }
        };
        let mut entries = Vec::from([
            ("rule", Json::text(name)),
            ("field", Json::Text(self.field)),
            ("error", Json::Text(error)),
        ]);
        entries.extend(extra);
        Json::map(entries)
    }
}

/// `scan_form_tags()` of a form whose form-tags are all ported: of
/// Contact Form 7's types those of `PORTED`, of the types other extensions
/// add those that upload no file.
fn ported_tags(form: &ContactForm) -> Result<Vec<FormTag>, String> {
    let tags = scan(&form.form);
    let unported = |tag: &&FormTag| match is_builtin(&tag.kind) {
        true => !PORTED.contains(&tag.basetype.as_str()),
        false => supports(&tag.kind, Feature::FileUploading),
    };
    match tags.iter().find(unported) {
        Some(tag) => Err(format!("submissions of [{}] are not ported", tag.kind)),
        None => Ok(tags),
    }
}

/// `get_schema()->toArray()`, which the front end script checks a field
/// against as it is filled in: the rules a submission checks, their
/// errors filtered with no posted data, as PHP makes the schema with no
/// submission, so a field's mail-tag stays as it is written.
pub(crate) fn schema(form: &ContactForm) -> Result<Json, String> {
    let submission = Submission {
        form,
        tags: ported_tags(form)?,
        post: Json::Map(Vec::new()),
        files: Json::Map(Vec::new()),
        posted: Vec::new(),
        meta: Meta::default(),
        invalid: Vec::new(),
        posted_data_hash: String::new(),
    };
    let mut rules = Vec::new();
    for rule in submission.rules()? {
        let error = submission.error(rule.error)?;
        rules.push(rule.into_json(error));
    }
    Ok(Json::map(Vec::from([
        ("version", Json::text("SWV Core 2026-09-20")),
        ("locale", Json::text(&form.locale)),
        ("rules", Json::List(rules)),
    ])))
}

/// A length option's threshold, as `absint()` takes it.
fn threshold(option: Option<String>) -> Option<usize> {
    let option = option.filter(|text| crate::text::truthy(text))?;
    Some(absint(&option) as usize)
}

impl<'a> Submission<'a> {
    /// The submission of `form` with the request's `$_POST` and client.
    pub(crate) fn new(form: &'a ContactForm) -> Result<Submission<'a>, String> {
        let tags = ported_tags(form)?;
        if form.is_true("acceptance_as_validation") {
            return Err("acceptance_as_validation is not ported".into());
        }
        let post = superglobals::post().map_err(why)?;
        let post = Json::parse(&post).unwrap_or(Json::Map(Vec::new()));
        let uploading = |tag: &FormTag| supports(&tag.kind, Feature::FileUploading);
        let files = match tags.iter().any(uploading) {
            true => Json::parse(&superglobals::files().map_err(why)?),
            false => None,
        };
        let field = |name: &str| post.get(name).map(|value| sanitize(value).string());
        let remote_ip = server("REMOTE_ADDR")?;
        let ip = remote_ip.parse::<core::net::IpAddr>().is_ok();
        let meta = Meta {
            remote_ip: if ip { remote_ip } else { String::new() },
            user_agent: server("HTTP_USER_AGENT")?,
            unit_tag: sanitize_unit_tag(&field("_wpcf7_unit_tag").unwrap_or_default()),
            container_post: absint(&field("_wpcf7_container_post").unwrap_or_default()),
            user: auth::current_user(),
        };
        let mut submission = Submission {
            form,
            tags,
            post,
            files: files.unwrap_or(Json::Map(Vec::new())),
            posted: Vec::new(),
            meta,
            invalid: Vec::new(),
            posted_data_hash: String::new(),
        };
        submission.setup_posted_data()?;
        submission.posted_data_hash = submission.create_posted_data_hash()?;
        Ok(submission)
    }

    /// `scan_form_tags()` of the form.
    pub(crate) fn tags(&self) -> &[FormTag] {
        &self.tags
    }

    /// The first form-tag named `name`.
    pub(crate) fn tag(&self, name: &str) -> Option<&FormTag> {
        self.tags.iter().find(|tag| tag.name == name)
    }

    /// `setup_posted_data()`, its data through `wpcf7_posted_data` with the
    /// form as JSON, as PHP's filters read the current form; an answer
    /// that is no array keeps the data, where PHP keeps what it answers.
    fn setup_posted_data(&mut self) -> Result<(), String> {
        let entries = match &self.post {
            Json::Map(entries) => entries.clone(),
            _ => Vec::new(),
        };
        let mut posted: Vec<(String, Json)> = entries
            .iter()
            .filter(|(key, _)| !key.starts_with('_'))
            .map(|(key, value)| (key.clone(), sanitize(value)))
            .collect();
        let mut named: Vec<&FormTag> = Vec::new();
        for tag in &self.tags {
            let kept =
                supports(&tag.kind, Feature::NameAttr) && !supports(&tag.kind, Feature::NotForMail);
            if kept && !named.iter().any(|t| t.name == tag.name) {
                named.push(tag);
            }
        }
        for tag in named {
            let held = posted.iter().find(|(key, _)| *key == tag.name);
            let mut value = held.map_or(Json::text(""), |(_, value)| value.clone());
            if supports(&tag.kind, Feature::SelectableValues) {
                let items = match value {
                    Json::Text(text) if text.is_empty() => Vec::new(),
                    Json::List(_) | Json::Map(_) => value.items().into_iter().cloned().collect(),
                    scalar => Vec::from([scalar]),
                };
                let piped: Result<Vec<Json>, String> = items
                    .iter()
                    .map(|item| self.pipe(&tag.name, item))
                    .collect();
                value = Json::List(piped?);
                // Contact Form 7's own `wpcf7_posted_data_{$type}` filters.
                let own = is_builtin(&tag.kind) && tag.basetype != "select";
                if own && tag.has_option("free_text") {
                    value = self.free_text(&tag.name, value);
                }
            }
            match posted.iter_mut().find(|(key, _)| *key == tag.name) {
                Some(entry) => entry.1 = value,
                None => posted.push((tag.name.clone(), value)),
            }
        }
        let form = Value::Json(full_form_json(self.form, &self.tags).encode());
        let given = Value::Json(Json::Map(posted.clone()).encode());
        let answer = hooks::filter::<ContactForm7>("wpcf7_posted_data", given, &[form]);
        self.posted = match answer {
            Value::Json(json) => match Json::parse(&json) {
                Some(Json::Map(entries)) => entries,
                Some(Json::List(items)) => {
                    let keyed = items.into_iter().enumerate();
                    keyed.map(|(n, item)| (n.to_string(), item)).collect()
                }
                _ => posted,
            },
            _ => posted,
        };
        Ok(())
    }

    /// `get_pipes( $name )->do_pipe( $value )`.
    fn pipe(&self, name: &str, value: &Json) -> Result<Json, String> {
        let Json::Text(text) = value else {
            return Ok(value.clone());
        };
        let unported = || format!("the value {text:?} needs PHP's canonicalization");
        let given = canonicalize(text, false, false).ok_or_else(unported)?;
        let tags = self.tags.iter().filter(|tag| tag.name == name);
        for (before, after) in tags.flat_map(|tag| tag.pipes.iter().flatten()) {
            if canonicalize(before, false, false).ok_or_else(unported)? == given {
                return Ok(Json::text(after));
            }
        }
        Ok(value.clone())
    }

    /// `wpcf7_posted_data_checkbox()`: the free text after the last value.
    fn free_text(&self, name: &str, value: Json) -> Json {
        let mut items: Vec<Json> = value.items().into_iter().cloned().collect();
        let text = self.post.get(&format!("_wpcf7_free_text_{name}"));
        let text = text.map(|text| sanitize(text).string()).unwrap_or_default();
        if let Some(last) = items.pop() {
            let joined = format!("{} {text}", last.string());
            items.push(Json::Text(crate::text::trim(&joined).into()));
        }
        Json::List(items)
    }

    /// `message( $status )`, filtered: an old form's missing message is
    /// its default, as `upgrade()` fills it.
    pub(crate) fn message(&self, status: &str) -> Result<String, String> {
        let message = match (&self.form.messages, self.form.messages.get(status)) {
            (_, Some(message)) => message.string(),
            (Json::Map(_), None) => {
                let default = MESSAGES.iter().find(|(key, _)| *key == status);
                default.map(|(_, text)| translate(text)).unwrap_or_default()
            }
            _ => String::new(),
        };
        self.filter_message(&message)
    }

    /// `filter_message( $message )`: mail-tags replaced, then
    /// `wp_strip_all_tags()`, the host's when there are tags to strip.
    pub(crate) fn filter_message(&self, message: &str) -> Result<String, String> {
        let replaced = mail::replace_tags(self, message, Mail::default())?;
        if replaced.contains(['<', '\0']) {
            return hyscribe_sdk::format::wp_strip_all_tags(&replaced, false).map_err(why);
        }
        Ok(crate::text::trim(&replaced).into())
    }

    /// The schema's rules, as the modules add them: the checkbox, number,
    /// select, text and textarea rules, then the checkbox and select values.
    fn rules(&self) -> Result<Vec<Rule>, String> {
        let required = Error::Message("invalid_required");
        let mut rules = Vec::new();
        let rule = |field: &str, check: Check, error: Error| Rule {
            field: field.into(),
            check,
            error,
        };
        let too_many = Error::Text("Too many items are selected.");
        for tag in self.of(&["checkbox", "radio"]) {
            if tag.is_required() || tag.kind == "radio" {
                rules.push(rule(&tag.name, Check::Required, required));
            }
            if tag.kind == "radio" || tag.has_option("exclusive") {
                rules.push(rule(&tag.name, Check::MaxItems(1), too_many));
            }
        }
        for tag in self.of(&["file"]) {
            if tag.is_required() {
                rules.push(rule(&tag.name, Check::RequiredFile, required));
            }
            let options = tag.get_options("filetypes", Pattern::Any);
            let accept = acceptable_filetypes(&options);
            let accept = accept.split(',').map(String::from).collect();
            let error = Error::Message("upload_file_type_invalid");
            rules.push(rule(&tag.name, Check::File(accept), error));
            let limit = tag
                .get_limit_option()
                .ok_or("a file size limit past PHP's integers")?;
            let error = Error::Message("upload_file_too_large");
            rules.push(rule(&tag.name, Check::MaxFileSize(limit), error));
        }
        for tag in self.of(&["number", "range"]) {
            if tag.is_required() {
                rules.push(rule(&tag.name, Check::Required, required));
            }
            let message = Error::Message;
            rules.push(rule(&tag.name, Check::Number, message("invalid_number")));
            let bound = |name: &str, range: &str| {
                let given = tag.get_option(name, Pattern::SignedNum);
                given.or_else(|| (tag.basetype == "range").then(|| range.into()))
            };
            if let Some(min) = bound("min", "0") {
                let error = message("number_too_small");
                rules.push(rule(&tag.name, Check::MinNumber(min), error));
            }
            if let Some(max) = bound("max", "100") {
                let error = message("number_too_large");
                rules.push(rule(&tag.name, Check::MaxNumber(max), error));
            }
        }
        for tag in self.tags.iter().filter(|tag| tag.kind == "select*") {
            rules.push(rule(&tag.name, Check::Required, required));
        }
        let text = self.of(&["text", "email", "url", "tel"]);
        for tag in text.chain(self.of(&["textarea"])) {
            if tag.is_required() {
                rules.push(rule(&tag.name, Check::Required, required));
            }
            let format = match tag.basetype.as_str() {
                "email" => Some((Check::Email, "invalid_email")),
                "url" => Some((Check::Url, "invalid_url")),
                "tel" => Some((Check::Tel, "invalid_tel")),
                _ => None,
            };
            if let Some((check, status)) = format {
                rules.push(rule(&tag.name, check, Error::Message(status)));
            }
            if let Some(min) = threshold(tag.get_minlength_option()) {
                let error = Error::Message("invalid_too_short");
                rules.push(rule(&tag.name, Check::MinLength(min), error));
            }
            let default = if tag.basetype == "textarea" {
                "2000"
            } else {
                "400"
            };
            let max = threshold(tag.get_maxlength_option(Some(default)));
            let error = Error::Message("invalid_too_long");
            rules.extend(max.map(|max| rule(&tag.name, Check::MaxLength(max), error)));
        }
        let undefined = Error::Text("Undefined value was submitted through this field.");
        for kinds in [&["checkbox", "radio"][..], &["select"][..]] {
            for (field, accept) in self.accepted_values(kinds)? {
                rules.push(rule(&field, Check::Enum(accept), undefined));
            }
        }
        Ok(rules)
    }

    /// A failed rule's error, as `wpcf7_get_message()` or
    /// `filter_message( __( $text ) )` gives it.
    fn error(&self, error: Error) -> Result<String, String> {
        match error {
            Error::Message(status) => self.message(status),
            Error::Text(text) => self.filter_message(&translate(text)),
        }
    }

    /// The form-tags of these base types, in order.
    fn of<'b>(&'b self, kinds: &'b [&str]) -> impl Iterator<Item = &'b FormTag> {
        self.tags
            .iter()
            .filter(move |tag| kinds.contains(&tag.basetype.as_str()))
    }

    /// The enum rules' accepted values by field, a field with free text
    /// left out.
    fn accepted_values(&self, kinds: &[&str]) -> Result<Vec<(String, Vec<String>)>, String> {
        let mut fields: Vec<(String, Option<Vec<String>>)> = Vec::new();
        for tag in self.of(kinds) {
            if tag.get_option("data", Pattern::Any).is_some() {
                return Err("data: options are not ported".into());
            }
            if !fields.iter().any(|(name, _)| *name == tag.name) {
                fields.push((tag.name.clone(), Some(Vec::new())));
            }
            for (_, field) in fields.iter_mut().filter(|(name, _)| *name == tag.name) {
                if tag.has_option("free_text") && tag.basetype != "select" {
                    *field = None;
                }
                let skip =
                    usize::from(tag.basetype == "select" && tag.has_option("first_as_label"));
                if let Some(values) = field {
                    values.extend(tag.values.iter().skip(skip).cloned());
                }
            }
        }
        // PHP drops blanks and repeats, which no posted value can match.
        let mut accepted = Vec::new();
        for (name, values) in fields {
            let Some(values) = values else { continue };
            if let Some(value) = values.iter().find(|value| value.contains('&')) {
                return Err(format!("the value {value:?} needs PHP's entity decoding"));
            }
            accepted.push((name, values));
        }
        Ok(accepted)
    }

    /// `validate()`: each rule over the raw `$_POST`, the first error of a
    /// field kept.
    pub(crate) fn validate(&mut self) -> Result<(), String> {
        for rule in self.rules()? {
            let known = self.invalid.iter().any(|(name, ..)| *name == rule.field);
            let (values, files) = (
                get_all(&self.post, &rule.field),
                sent(&self.files, &rule.field),
            );
            if known || rule.check.passes(&values, &files) {
                continue;
            }
            let id = self.tag(&rule.field).and_then(idref);
            let reason = self.error(rule.error)?;
            self.invalid.push((rule.field, reason, id));
        }
        Ok(())
    }

    /// `invalidate( $tag, $reason )`: the first reason of a field kept.
    fn invalidate(&mut self, tag: &FormTag, reason: String) {
        if !self.invalid.iter().any(|(name, ..)| *name == tag.name) {
            self.invalid.push((tag.name.clone(), reason, idref(tag)));
        }
    }

    /// `wpcf7_quiz_validation_filter()`: the answer's hash against the one
    /// the form was printed with.
    pub(crate) fn quiz(&mut self, tag: &FormTag) -> Result<(), String> {
        let posted = |name: &str| match self.post.get(name).map(sanitize) {
            None => Ok(String::new()),
            Some(Json::Text(text)) => Ok(text),
            Some(_) => Err(format!("an array posted as {name}")),
        };
        let answer = posted(&tag.name)?;
        let expected = posted(&format!("_wpcf7_quiz_answer_{}", tag.name))?;
        if expected != crate::tags::quiz_hash(&answer)? {
            let reason = self.message("quiz_answer_not_correct")?;
            self.invalidate(tag, reason);
        }
        Ok(())
    }

    /// `unship_uploaded_files()`, whether a field is invalid: a file field
    /// whose upload PHP failed is, with `upload_failed_php_error`. A file
    /// that came, which PHP would keep in its temporary folder and the mail
    /// may attach, is not ported: the host's mail sends no attachment.
    pub(crate) fn unship(&mut self) -> Result<bool, String> {
        let mut kept = false;
        let tags: Vec<FormTag> = self.tags.to_vec();
        for tag in tags
            .iter()
            .filter(|tag| supports(&tag.kind, Feature::FileUploading))
        {
            let known = self.invalid.iter().any(|(name, ..)| *name == tag.name);
            if known || !self.files.get(&tag.name).is_some_and(Json::truthy) {
                continue;
            }
            let uploads = uploads(&self.files, &tag.name);
            if uploads.iter().any(|file| ![0, 4].contains(&file.error)) {
                let reason = self.message("upload_failed_php_error")?;
                self.invalidate(tag, reason);
            } else if uploads.iter().any(|file| !file.tmp_name.is_empty()) {
                kept = true;
            }
        }
        match kept && self.invalid.is_empty() {
            true => Err("uploaded files, kept and attached to mail, are not ported".into()),
            false => Ok(!self.invalid.is_empty()),
        }
    }

    /// `wpcf7_acceptance_filter()`: every acceptance not optional checked,
    /// or unchecked where inverted.
    pub(crate) fn accepted(&self) -> bool {
        let tags = self.tags.iter().filter(|tag| tag.kind == "acceptance");
        tags.filter(|tag| !tag.name.is_empty() && !tag.has_option("optional"))
            .all(|tag| {
                let value = self
                    .post
                    .get(&tag.name)
                    .map(sanitize)
                    .is_some_and(|v| v.truthy());
                value != tag.has_option("invert")
            })
    }

    /// `wpcf7_disallowed_list()`: a word of the disallowed list in the
    /// posted data or the client's details.
    pub(crate) fn disallowed(&self) -> Result<bool, String> {
        let keys = match options::get("disallowed_keys").map_err(why)? {
            Some(Value::Text(text)) => text,
            Some(Value::Int(n)) => n.to_string(),
            _ => String::new(),
        };
        let mut target = Vec::new();
        self.posted
            .iter()
            .for_each(|(_, value)| crate::install::flatten(value, &mut target));
        target.push(self.meta.remote_ip.clone());
        target.push(self.meta.user_agent.clone());
        let target = target.join("\n").to_ascii_lowercase();
        let words = keys.split('\n').map(crate::text::trim);
        let mut words = words.filter(|word| (2..=256).contains(&word.len()));
        Ok(words.any(|word| target.contains(&word.to_ascii_lowercase())))
    }

    /// `create_posted_data_hash()`: `wp_hash()` with the scheme
    /// `wpcf7_submission`, of the half hour, the client and the data.
    fn create_posted_data_hash(&self) -> Result<String, String> {
        let now = u64::try_from(clock::time().map_err(why)?).unwrap_or(0);
        let tick = now.div_ceil(1800);
        let mut parts = Vec::from([
            Json::Number(tick.to_string()),
            Json::Text(self.meta.remote_ip.clone()),
            Json::Text(self.meta.unit_tag.clone()),
        ]);
        parts.extend(self.posted.iter().map(|(_, value)| value.clone()));
        let data = flat_join(&Json::List(parts), ", ");
        wp_hash_scheme(&data, "wpcf7_submission").map_err(why)
    }
}

#[cfg(test)]
mod tests;

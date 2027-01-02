// SPDX-License-Identifier: AGPL-3.0-or-later

//! The form-tags of a form's template: `WPCF7_FormTagsManager`'s scanner
//! (`includes/form-tags-manager.php`), its regular expressions written out
//! as PCRE runs them, and `WPCF7_FormTag`'s option readers
//! (`includes/form-tag.php`).

use alloc::boxed::Box;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::json::Json;
use crate::text::{is_ws, sanitize_html_class, strip_ws, trim, truthy};

/// A feature a form-tag type is registered with, as
/// `wpcf7_add_form_tag()` takes its `$features`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Feature {
    /// `name-attr`: its first option is its name.
    NameAttr,
    /// `display-block` or `display-hidden`: a block placeholder in autop.
    Block,
    /// `singular`: only the first of its base type counts.
    Singular,
    /// `selectable-values`: its posted value is a list, through its pipes.
    SelectableValues,
    /// `multiple-controls-container`, which only the configuration
    /// validator reads.
    MultipleControls,
    /// `zero-controls-container`, which only the configuration validator
    /// and a mail-tag's form-tag read.
    ZeroControls,
    /// `not-for-mail`: no mail-tag, and its posted value kept as posted.
    NotForMail,
    /// `do-not-store`, which only Flamingo reads.
    DoNotStore,
    /// `file-uploading`: an uploaded file.
    FileUploading,
}

impl Feature {
    /// The feature `name` names, none for one Contact Form 7 does not know.
    fn named(name: &str) -> Option<Feature> {
        Some(match name {
            "name-attr" => Feature::NameAttr,
            "display-block" | "display-hidden" => Feature::Block,
            "singular" => Feature::Singular,
            "selectable-values" => Feature::SelectableValues,
            "multiple-controls-container" => Feature::MultipleControls,
            "zero-controls-container" => Feature::ZeroControls,
            "not-for-mail" => Feature::NotForMail,
            "do-not-store" => Feature::DoNotStore,
            "file-uploading" => Feature::FileUploading,
            _ => return None,
        })
    }

    /// The feature's bit.
    fn bit(self) -> u16 {
        1 << (self as u16)
    }
}

/// The form-tag types Contact Form 7 6.2.6 registers, in order, with their
/// features.
pub const TYPES: [(&str, &[Feature]); 35] = {
    use Feature::{
        Block, DoNotStore, FileUploading, MultipleControls, NameAttr, NotForMail,
        SelectableValues as Selectable, Singular, ZeroControls,
    };
    [
        ("acceptance", &[NameAttr, Selectable]),
        ("checkbox", &[NameAttr, Selectable, MultipleControls]),
        ("checkbox*", &[NameAttr, Selectable, MultipleControls]),
        ("radio", &[NameAttr, Selectable, MultipleControls]),
        ("count", &[NameAttr, ZeroControls, NotForMail]),
        ("date", &[NameAttr]),
        ("date*", &[NameAttr]),
        ("file", &[NameAttr, FileUploading]),
        ("file*", &[NameAttr, FileUploading]),
        ("hidden", &[NameAttr, Block]),
        ("number", &[NameAttr]),
        ("number*", &[NameAttr]),
        ("range", &[NameAttr]),
        ("range*", &[NameAttr]),
        ("quiz", &[NameAttr, NotForMail, DoNotStore]),
        ("captchac", &[NameAttr, ZeroControls, NotForMail]),
        ("captchar", &[NameAttr, NotForMail, DoNotStore]),
        ("reflection", &[NameAttr, Block, NotForMail]),
        ("output", &[NameAttr, NotForMail]),
        ("response", &[Block]),
        ("select", &[NameAttr, Selectable]),
        ("select*", &[NameAttr, Selectable]),
        ("stripe", &[Block, Singular]),
        ("submit", &[]),
        ("text", &[NameAttr]),
        ("text*", &[NameAttr]),
        ("email", &[NameAttr]),
        ("email*", &[NameAttr]),
        ("url", &[NameAttr]),
        ("url*", &[NameAttr]),
        ("tel", &[NameAttr]),
        ("tel*", &[NameAttr]),
        ("textarea", &[NameAttr]),
        ("textarea*", &[NameAttr]),
        ("turnstile", &[Block]),
    ]
};

/// Whether `kind` is one of Contact Form 7's own types.
pub(crate) fn is_builtin(kind: &str) -> bool {
    TYPES.iter().any(|(known, _)| *known == kind)
}

/// The form-tag types other extensions add, after Contact Form 7's: each
/// one's name and its features' bits.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub(crate) struct Added(Vec<(String, u16)>);

/// The most types other extensions add in a request.
const MOST_ADDED: usize = 64;

/// The room the request's added types are kept in, as `Added::encode()`
/// writes them.
const ADDED_ROOM: usize = 4096;

#[cfg(not(test))]
static ADDED: crate::posted::Held<ADDED_ROOM> = crate::posted::Held::new();

#[cfg(not(test))]
fn added_held<R>(read: impl FnOnce(&crate::posted::Held<ADDED_ROOM>) -> R) -> R {
    read(&ADDED)
}

// Tests run in threads of one process: each keeps its own.
#[cfg(test)]
std::thread_local! {
    static ADDED: crate::posted::Held<ADDED_ROOM> = const { crate::posted::Held::new() };
}

#[cfg(test)]
fn added_held<R>(read: impl FnOnce(&crate::posted::Held<ADDED_ROOM>) -> R) -> R {
    ADDED.with(read)
}

/// The types added are asked for again, as a new request asks.
#[cfg(test)]
pub(crate) fn forget_added() {
    added_held(crate::posted::Held::clear);
}

/// `WPCF7_FormTagsManager::sanitize_tag_type( $tag_type )`.
fn sanitize_tag_type(kind: &str) -> String {
    let mut out = String::with_capacity(kind.len());
    let mut run = false;
    for c in kind.chars() {
        let kept = c.is_ascii_alphanumeric() || c == '_' || c == '*';
        match (kept, run) {
            (true, _) => out.push(c),
            (false, false) => out.push('_'),
            (false, true) => {}
        }
        run = !kept;
    }
    out.trim_end_matches('_').to_ascii_lowercase()
}

impl Added {
    /// The types of `hyscribe_wpcf7_form_tag_types`' answer, `{type:
    /// {feature: on}}`, `true` standing for `name-attr` as it does for
    /// `wpcf7_add_form_tag()`: each name sanitized as Contact Form 7
    /// sanitizes it, a feature on when PHP's `array_filter()` keeps it,
    /// and a name Contact Form 7 or an earlier entry has left out.
    pub(crate) fn of(answer: &Json) -> Added {
        let Json::Map(entries) = answer else {
            return Added::default();
        };
        let mut types: Vec<(String, u16)> = Vec::new();
        for (name, features) in entries {
            let name = sanitize_tag_type(name);
            let taken = is_builtin(&name) || types.iter().any(|(held, _)| *held == name);
            if name.is_empty() || taken || types.len() == MOST_ADDED {
                continue;
            }
            let bits = match features {
                Json::Bool(true) => Feature::NameAttr.bit(),
                Json::Map(features) => features
                    .iter()
                    .filter(|(_, on)| on.truthy())
                    .filter_map(|(feature, _)| Feature::named(feature))
                    .fold(0, |bits, feature| bits | feature.bit()),
                _ => 0,
            };
            types.push((name, bits));
        }
        Added(types)
    }

    /// The types as they are kept: a line of each name and bits.
    fn encode(&self) -> String {
        let mut out = String::from("+");
        for (name, bits) in &self.0 {
            let line = alloc::format!("\n{name}\t{bits}");
            if out.len() + line.len() > ADDED_ROOM {
                break;
            }
            out.push_str(&line);
        }
        out
    }

    /// The types `encode()` kept, none when nothing is kept.
    fn decode(kept: &str) -> Option<Added> {
        let lines = kept.strip_prefix('+')?.split('\n').skip(1);
        let types = lines.filter_map(|line| {
            let (name, bits) = line.split_once('\t')?;
            Some((String::from(name), bits.parse().ok()?))
        });
        Some(Added(types.collect()))
    }

    /// The request's types: `hyscribe_wpcf7_form_tag_types` asked once,
    /// where `wpcf7_init` lets other plugins add theirs, from an empty
    /// object. Other extensions cannot hand Contact Form 7 a callback, so
    /// the types are named here and printed through
    /// `hyscribe_wpcf7_form_tag_html`.
    pub(crate) fn request() -> Added {
        if let Some(added) = added_held(|held| Added::decode(&held.get())) {
            return added;
        }
        let empty = hyscribe_sdk::Value::Json("{}".into());
        let answer = hyscribe_sdk::hooks::filter::<crate::ContactForm7>(
            "hyscribe_wpcf7_form_tag_types",
            empty,
            &[],
        );
        let answer = match answer {
            hyscribe_sdk::Value::Json(json) => Json::parse(&json).unwrap_or_default(),
            _ => Json::Null,
        };
        let mut added = Added::of(&answer);
        added.serve(&crate::services::Services::read().unwrap_or_default());
        let kept = added.encode();
        // `encode()` keeps within the room.
        let _kept = added_held(|held| held.put(&kept));
        Added::decode(&kept).unwrap_or_default()
    }

    /// The types the services register at `wpcf7_init`: `recaptcha`, a
    /// block, while reCAPTCHA is active, ahead of another extension's, and
    /// `turnstile` singular while Turnstile is.
    fn serve(&mut self, services: &crate::services::Services) {
        if services.recaptcha.is_some() {
            self.0.retain(|(name, _)| name != "recaptcha");
            self.0.insert(0, ("recaptcha".into(), Feature::Block.bit()));
        }
        if services.turnstile.is_some() {
            self.0.push(("turnstile".into(), Feature::Singular.bit()));
        }
    }

    /// `tag_type_supports( $type, $feature )` of a type this adds.
    fn supports(&self, kind: &str, feature: Feature) -> bool {
        let bits = self.0.iter().find(|(name, _)| name == kind);
        bits.is_some_and(|(_, bits)| bits & feature.bit() != 0)
    }

    /// Every type's name the scanner matches: Contact Form 7's, then these.
    fn kinds(&self) -> Vec<&str> {
        let own = TYPES.iter().map(|(kind, _)| *kind);
        let added = self.0.iter().map(|(name, _)| name.as_str());
        own.chain(added.filter(|name| !is_builtin(name))).collect()
    }
}

/// `wpcf7_form_tag_supports( $type, $feature )`, over Contact Form 7's
/// types and those the request adds.
pub fn supports(kind: &str, feature: Feature) -> bool {
    supported(kind, feature, &Added::request())
}

fn supported(kind: &str, feature: Feature, added: &Added) -> bool {
    let own = TYPES.iter().find(|(known, _)| *known == kind);
    own.is_some_and(|(_, features)| features.contains(&feature)) || added.supports(kind, feature)
}

/// A `WPCF7_FormTag`.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct FormTag {
    /// `type`, as `text*`.
    pub kind: String,
    /// `basetype`, as `text`.
    pub basetype: String,
    /// `raw_name`.
    pub raw_name: String,
    /// `name`: the raw name with `.` as `_`.
    pub name: String,
    /// `options`.
    pub options: Vec<String>,
    /// `raw_values`: the quoted values.
    pub raw_values: Vec<String>,
    /// `values`: each value's part before a `|`.
    pub values: Vec<String>,
    /// `pipes`, each value's part before and after a `|`; none when the
    /// attributes did not parse.
    pub pipes: Option<Vec<(String, String)>>,
    /// `labels`.
    pub labels: Vec<String>,
    /// `attr`: the attributes when they did not parse.
    pub attr: String,
    /// `content`: what an enclosing form-tag encloses.
    pub content: String,
}

/// A match of `tag_regex()`, by byte offsets of the text.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
struct Found<'a> {
    start: usize,
    end: usize,
    opened: bool,
    kind: &'a str,
    attr: &'a str,
    content: &'a str,
    closed: bool,
}

/// The character at byte `at` of `text`.
fn char_at(text: &str, at: usize) -> Option<char> {
    text.get(at..).and_then(|rest| rest.chars().next())
}

/// The end of the run of whitespace starting at `at`.
fn ws_end(text: &str, mut at: usize) -> usize {
    while let Some(c) = char_at(text, at).filter(|c| is_ws(*c)) {
        at += c.len_utf8();
    }
    at
}

/// `(?:[ws]+(\/))?\]` at `at`: the end of what it matched.
fn tail(text: &str, at: usize) -> Option<usize> {
    let spaces = ws_end(text, at);
    if spaces > at
        && text
            .get(spaces..)
            .is_some_and(|rest| rest.starts_with("/]"))
    {
        return Some(spaces + 2);
    }
    text.get(at..)
        .is_some_and(|rest| rest.starts_with(']'))
        .then_some(at + 1)
}

/// The rest of `tag_regex()` after its type, from `at`: the attributes and
/// the end of the closing bracket.
fn after_type(text: &str, at: usize) -> Option<(&str, usize)> {
    let from = ws_end(text, at);
    if from == at {
        return tail(text, at).map(|end| ("", end));
    }
    let mut x = from;
    loop {
        if let Some(end) = tail(text, x) {
            return Some((text.get(from..x).unwrap_or_default(), end));
        }
        x += char_at(text, x)?.len_utf8();
    }
}

/// `tag_regex()` of the types `kinds` tried at `start` with its leading
/// `\[?` taken or not.
fn match_at<'a>(text: &'a str, start: usize, opened: bool, kinds: &[&str]) -> Option<Found<'a>> {
    let open = start + usize::from(opened);
    let after = text.get(open..)?;
    let after = after.strip_prefix('[')?;
    if opened && text.as_bytes().get(start) != Some(&b'[') {
        return None;
    }
    let (kind, (attr, end)) = kinds.iter().find_map(|kind| {
        let at = open + 1 + kind.len();
        let matched = after.strip_prefix(kind).and(text.get(open + 1..at))?;
        after_type(text, at).map(|rest| (matched, rest))
    })?;
    let mut end = end;
    let mut content = "";
    let rest = text.get(end..).unwrap_or_default();
    if let Some(bracket) = rest.find('[') {
        let closing = rest
            .get(bracket..)
            .and_then(|from| from.strip_prefix("[/"))
            .and_then(|from| from.strip_prefix(kind))
            .is_some_and(|from| from.starts_with(']'));
        if closing {
            content = rest.get(..bracket).unwrap_or_default();
            end += bracket + 3 + kind.len();
        }
    }
    let closed = text.get(end..).is_some_and(|rest| rest.starts_with(']'));
    Some(Found {
        start,
        end: end + usize::from(closed),
        opened,
        kind,
        attr,
        content,
        closed,
    })
}

/// Every match of `tag_regex()` of Contact Form 7's types and those
/// `added` in `text`, left to right, as `preg_replace_callback()` finds
/// them.
fn find_all<'a>(text: &'a str, added: &Added) -> Vec<Found<'a>> {
    let kinds = added.kinds();
    let mut found = Vec::new();
    let mut at = 0;
    while let Some(c) = char_at(text, at) {
        let here = match_at(text, at, true, &kinds).or_else(|| match_at(text, at, false, &kinds));
        match here {
            Some(hit) => {
                at = hit.end;
                found.push(hit);
            }
            None => at += c.len_utf8(),
        }
    }
    found
}

/// A piece of a form's template: text, or a form-tag the scanner took.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Piece<'a> {
    /// Text, printed as it is.
    Text(&'a str),
    /// A form-tag, printed between the brackets around it.
    Tag {
        /// `[` before it, from `[[`.
        before: &'a str,
        /// The form-tag.
        tag: Box<FormTag>,
        /// `]` after it.
        after: &'a str,
    },
}

/// `WPCF7_FormTagsManager::scan( $content, true )`'s pieces: the text
/// between the form-tags, `[[...]]` unwrapped and an invalid form-tag
/// kept as text.
pub fn pieces(text: &str) -> Vec<Piece<'_>> {
    let added = Added::request();
    let mut pieces = Vec::new();
    let mut taken: Vec<FormTag> = Vec::new();
    let mut at = 0;
    for found in find_all(text, &added) {
        pieces.push(Piece::Text(text.get(at..found.start).unwrap_or_default()));
        at = found.end;
        let whole = text.get(found.start..found.end).unwrap_or_default();
        if found.opened && found.closed {
            let inner = text.get(found.start + 1..found.end - 1).unwrap_or_default();
            pieces.push(Piece::Text(inner));
            continue;
        }
        let singular = supported(found.kind, Feature::Singular, &added);
        let basetype = found.kind.trim_matches('*');
        if singular && taken.iter().any(|tag| tag.basetype == basetype) {
            pieces.push(Piece::Text(whole));
            continue;
        }
        match scanned(&found, &added) {
            Some(tag) => {
                taken.push(tag.clone());
                pieces.push(Piece::Tag {
                    before: if found.opened { "[" } else { "" },
                    tag: Box::new(tag),
                    after: if found.closed { "]" } else { "" },
                });
            }
            None => pieces.push(Piece::Text(whole)),
        }
    }
    pieces.push(Piece::Text(text.get(at..).unwrap_or_default()));
    pieces.retain(|piece| *piece != Piece::Text(""));
    pieces
}

/// What `replace_with_placeholders()` puts placeholders for: the text
/// between matches with no placeholder, each match with whether its type
/// is a block's, and `[[...]]` kept as text.
pub(crate) fn matches(text: &str) -> Vec<(&str, Option<bool>)> {
    let added = Added::request();
    let mut out = Vec::new();
    let mut at = 0;
    for found in find_all(text, &added) {
        out.push((text.get(at..found.start).unwrap_or_default(), None));
        let whole = text.get(found.start..found.end).unwrap_or_default();
        let block = supported(found.kind, Feature::Block, &added);
        out.push((whole, (!(found.opened && found.closed)).then_some(block)));
        at = found.end;
    }
    out.push((text.get(at..).unwrap_or_default(), None));
    out
}

/// `WPCF7_FormTagsManager::scan( $content )`: the form-tags.
pub fn scan(text: &str) -> Vec<FormTag> {
    let tags = pieces(text).into_iter().filter_map(|piece| match piece {
        Piece::Tag { tag, .. } => Some(*tag),
        Piece::Text(_) => None,
    });
    tags.collect()
}

/// `scan_callback()`'s form-tag, none for an invalid one.
fn scanned(found: &Found<'_>, added: &Added) -> Option<FormTag> {
    let mut tag = FormTag {
        kind: found.kind.into(),
        basetype: found.kind.trim_matches('*').into(),
        ..FormTag::default()
    };
    let attr = parse_atts(found.attr);
    let named = supported(found.kind, Feature::NameAttr, added);
    if named {
        let (options, _) = attr.as_ref().ok()?;
        let raw_name = options.first().cloned().unwrap_or_default();
        if !is_name(&raw_name) {
            return None;
        }
        tag.name = raw_name.replace('.', "_");
        tag.raw_name = raw_name;
    }
    match attr {
        Ok((mut options, raw_values)) => {
            if named {
                options.remove(0);
            }
            let pipes: Vec<(String, String)> = raw_values.iter().map(|text| pipe(text)).collect();
            tag.values = pipes
                .iter()
                .map(|(before, _)| trim(before).into())
                .collect();
            tag.labels = tag.values.clone();
            tag.options = options;
            tag.raw_values = raw_values;
            tag.pipes = Some(pipes);
        }
        Err(text) => tag.attr = text,
    }
    tag.content = strip_line_breaks(trim(found.content));
    Some(tag)
}

/// `preg_replace( "/<br[\r\n\t ]*\/?>$/m", '', $content )`: a `<br>` at the
/// end of a line dropped.
fn strip_line_breaks(content: &str) -> String {
    let mut out = String::with_capacity(content.len());
    let mut rest = content;
    while let Some(at) = rest.find("<br") {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        let after = from.get(3..).unwrap_or_default();
        let after = after.trim_start_matches(['\r', '\n', '\t', ' ']);
        let after = after.strip_prefix('/').unwrap_or(after);
        match after.strip_prefix('>') {
            Some(next) if next.is_empty() || next.starts_with('\n') => rest = next,
            _ => {
                out.push('<');
                rest = from.get(1..).unwrap_or_default();
            }
        }
    }
    out.push_str(rest);
    out
}

/// `wpcf7_is_name( $text )`.
pub(crate) fn is_name(text: &str) -> bool {
    let mut bytes = text.bytes();
    bytes.next().is_some_and(|b| b.is_ascii_alphabetic())
        && bytes.all(|b| b.is_ascii_alphanumeric() || matches!(b, b'-' | b'_' | b':' | b'.'))
}

/// A character of `parse_atts()`'s options: `[-+*=0-9a-zA-Z:.!?#$&@_/|%]`
/// or whitespace.
fn option_char(c: char) -> bool {
    c.is_ascii_alphanumeric() || "-+*=:.!?#$&@_/|%".contains(c) || is_ws(c)
}

/// The quoted values `parse_atts()` takes from `text`, each with its
/// quotes, when `text` is nothing but quoted values and whitespace.
fn quoted(text: &str) -> Option<Vec<&str>> {
    let mut values = Vec::new();
    let mut rest = text;
    loop {
        rest = rest.trim_start_matches(is_ws);
        let Some(quote) = rest.chars().next() else {
            return Some(values);
        };
        if quote != '"' && quote != '\'' {
            return None;
        }
        let body = rest.get(1..).unwrap_or_default();
        let close = body.find(quote)?;
        values.push(rest.get(..close + 2).unwrap_or_default());
        rest = body.get(close + 1..).unwrap_or_default();
    }
}

/// `parse_atts( $text )`: the options and the quoted values, or the text
/// when it does not parse.
fn parse_atts(text: &str) -> Result<(Vec<String>, Vec<String>), String> {
    let text = no_breaks(text);
    let text = strip_ws(&text).to_string();
    let first_quote = text.find(['"', '\'']).unwrap_or(text.len());
    let head = text.get(..first_quote).unwrap_or_default();
    let tail = text.get(first_quote..).unwrap_or_default();
    let values = match (head.chars().all(option_char), quoted(tail)) {
        (true, Some(values)) => values,
        _ => return Err(text),
    };
    let head = head.trim_end_matches(is_ws);
    let options = match head {
        "" | "0" => Vec::new(),
        options => options
            .split(is_ws)
            .filter(|o| !o.is_empty())
            .map(String::from)
            .collect(),
    };
    let values = values.into_iter().map(strip_quote).collect();
    Ok((options, values))
}

/// `preg_replace( '/[\x{00a0}\x{200b}]+/u', ' ', $text )`.
fn no_breaks(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut run = false;
    for c in text.chars() {
        let space = matches!(c, '\u{a0}' | '\u{200b}');
        match (space, run) {
            (true, true) => {}
            (true, false) => out.push(' '),
            (false, _) => out.push(c),
        }
        run = space;
    }
    out
}

/// `wpcf7_strip_quote( $text )`.
fn strip_quote(text: &str) -> String {
    let text = strip_ws(text);
    let inner = ['"', '\''].iter().find_map(|quote| {
        text.strip_prefix(*quote)
            .and_then(|rest| rest.strip_suffix(*quote))
    });
    inner.unwrap_or(text).into()
}

/// `new WPCF7_Pipe( $text )`: before and after its first `|`.
fn pipe(text: &str) -> (String, String) {
    match text.split_once('|') {
        Some((before, after)) => (strip_ws(before).into(), strip_ws(after).into()),
        None => (strip_ws(text).into(), strip_ws(text).into()),
    }
}

/// A pattern of `get_option()`'s, after `<name>:`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum Pattern {
    /// `.+`.
    Any,
    /// `id` and `class`: `[-0-9a-zA-Z_]+`.
    Id,
    /// `int`: `[0-9]+`.
    Int,
    /// `signed_int`: `[-]?[0-9]+`.
    SignedInt,
    /// `num`: `(?:[0-9]+|(?:[0-9]+)?[.][0-9]+)`.
    Num,
    /// `signed_num`.
    SignedNum,
    /// The autocomplete option's `[-0-9a-zA-Z|]+`.
    Autocomplete,
    /// The file field's `capture` option, `(user|environment)` without case.
    Capture,
}

fn digits(text: &str) -> bool {
    !text.is_empty() && text.bytes().all(|b| b.is_ascii_digit())
}

impl Pattern {
    fn matches(self, text: &str) -> bool {
        let unsigned = |text: &str| text.strip_prefix('-').unwrap_or(text).to_string();
        match self {
            Pattern::Any => !text.is_empty(),
            Pattern::Id => {
                let id = |b: u8| b.is_ascii_alphanumeric() || b == b'-' || b == b'_';
                !text.is_empty() && text.bytes().all(id)
            }
            Pattern::Int => digits(text),
            Pattern::SignedInt => digits(&unsigned(text)),
            Pattern::Num => match text.split_once('.') {
                Some((whole, part)) => (whole.is_empty() || digits(whole)) && digits(part),
                None => digits(text),
            },
            Pattern::SignedNum => Pattern::Num.matches(&unsigned(text)),
            Pattern::Autocomplete => {
                // An empty one gives no token, as no match gives none.
                let ok = |b: u8| b.is_ascii_alphanumeric() || b == b'-' || b == b'|';
                text.bytes().all(ok)
            }
            Pattern::Capture => {
                text.eq_ignore_ascii_case("user") || text.eq_ignore_ascii_case("environment")
            }
        }
    }
}

/// `$option` after `<name>:`, its name matched without case.
fn after_name<'a>(option: &'a str, name: &str) -> Option<&'a str> {
    let head = option.get(..name.len())?;
    head.eq_ignore_ascii_case(name)
        .then(|| option.get(name.len()..))
        .flatten()
        .and_then(|rest| rest.strip_prefix(':'))
}

/// The number a run of digits is, as PHP compares numeric strings.
fn numeric_cmp(a: &str, b: &str) -> core::cmp::Ordering {
    let (a, b) = (a.trim_start_matches('0'), b.trim_start_matches('0'));
    a.len().cmp(&b.len()).then_with(|| a.cmp(b))
}

impl FormTag {
    /// `is_required()`.
    pub fn is_required(&self) -> bool {
        self.kind.ends_with('*')
    }

    /// `has_option( $name )`.
    pub fn has_option(&self, name: &str) -> bool {
        self.options.iter().any(|option| {
            option.len() == name.len() && option.eq_ignore_ascii_case(name)
                || after_name(option, name).is_some_and(|rest| !rest.is_empty())
        })
    }

    /// `get_option( $name, $pattern )`: every match.
    pub(crate) fn get_options(&self, name: &str, pattern: Pattern) -> Vec<String> {
        let found = self
            .options
            .iter()
            .filter_map(|option| after_name(option, name).filter(|rest| pattern.matches(rest)));
        found.map(String::from).collect()
    }

    /// `get_option( $name, $pattern, true )`.
    pub(crate) fn get_option(&self, name: &str, pattern: Pattern) -> Option<String> {
        self.get_options(name, pattern).into_iter().next()
    }

    /// `get_option( $name, $pattern, true )` when PHP's `if` takes it.
    fn truthy_option(&self, name: &str, pattern: Pattern) -> Option<String> {
        self.get_option(name, pattern).filter(|value| truthy(value))
    }

    /// `get_class_option( $default_classes )`.
    pub(crate) fn get_class_option(&self, default_classes: &str) -> Option<String> {
        let given = default_classes.split(' ').map(String::from);
        let all = given.chain(self.get_options("class", Pattern::Any));
        let mut classes: Vec<String> = Vec::new();
        for class in all.map(|class| sanitize_html_class(&class)) {
            if truthy(&class) && !classes.contains(&class) {
                classes.push(class);
            }
        }
        (!classes.is_empty()).then(|| classes.join(" "))
    }

    /// `get_autocomplete_option()`.
    pub(crate) fn get_autocomplete_option(&self) -> Option<String> {
        let mut found: Vec<String> = Vec::new();
        for option in self.get_options("autocomplete", Pattern::Autocomplete) {
            for item in option.split('|').map(|item| item.to_ascii_lowercase()) {
                if autocomplete_token(&item) && !found.contains(&item) {
                    found.push(item);
                }
            }
        }
        if found.is_empty() {
            None
        } else if found.iter().any(|item| item == "off") {
            Some("off".into())
        } else if found.iter().any(|item| item == "on") {
            Some("on".into())
        } else {
            Some(found.join(" "))
        }
    }

    /// The group `group` of the first option `parse` matches with that
    /// group not empty, as `get_all_match_options()` finds them.
    fn sized(&self, parse: fn(&str) -> Option<[&str; 2]>, group: usize) -> Option<String> {
        self.options.iter().find_map(|option| {
            parse(option)
                .and_then(|groups| groups.get(group).copied())
                .filter(|found| !found.is_empty())
                .map(String::from)
        })
    }

    /// `get_size_option( $default )`.
    pub(crate) fn get_size_option(&self, default: Option<&str>) -> Option<String> {
        self.truthy_option("size", Pattern::Int)
            .or_else(|| self.sized(size_slash, 0))
            .or_else(|| default.map(String::from))
    }

    /// `get_maxlength_option( $default )`.
    pub(crate) fn get_maxlength_option(&self, default: Option<&str>) -> Option<String> {
        self.truthy_option("maxlength", Pattern::Int)
            .or_else(|| self.sized(slash_max, 0))
            .or_else(|| default.map(String::from))
    }

    /// `get_minlength_option()`.
    pub(crate) fn get_minlength_option(&self) -> Option<String> {
        self.truthy_option("minlength", Pattern::Int)
    }

    /// `get_cols_option( $default )`.
    pub(crate) fn get_cols_option(&self, default: &str) -> String {
        self.truthy_option("cols", Pattern::Int)
            .or_else(|| self.sized(cols_rows, 0))
            .unwrap_or_else(|| default.into())
    }

    /// `get_rows_option( $default )`.
    pub(crate) fn get_rows_option(&self, default: &str) -> String {
        self.truthy_option("rows", Pattern::Int)
            .or_else(|| self.sized(cols_rows, 1))
            .unwrap_or_else(|| default.into())
    }

    /// `get_limit_option()`: the first `limit:` option in bytes, `kb` and
    /// `mb` as 1024 and 1048576 of them, 1048576 without one; none past
    /// PHP's integers, where it makes a float.
    pub(crate) fn get_limit_option(&self) -> Option<u64> {
        let Some((digits, unit)) = self.options.iter().find_map(|option| limit(option)) else {
            return Some(1_048_576);
        };
        let size: u64 = digits.parse().unwrap_or(u64::MAX).min(i64::MAX as u64);
        let factor = match unit.to_ascii_lowercase().as_str() {
            "kb" => 1024,
            "mb" => 1_048_576,
            _ => 1,
        };
        size.checked_mul(factor)
            .filter(|size| *size <= i64::MAX as u64)
    }

    /// The `maxlength` and `minlength` attributes, both left out when the
    /// first is smaller.
    pub(crate) fn lengths(&self, max_default: Option<&str>) -> (Option<String>, Option<String>) {
        let (max, min) = (
            self.get_maxlength_option(max_default),
            self.get_minlength_option(),
        );
        match (&max, &min) {
            (Some(max), Some(min)) if truthy(max) && numeric_cmp(max, min).is_lt() => (None, None),
            _ => (max, min),
        }
    }
}

/// `/^limit:([1-9][0-9]*)([kKmM]?[bB])?$/`: the size and its unit.
fn limit(option: &str) -> Option<(&str, &str)> {
    let rest = option.strip_prefix("limit:")?;
    let end = rest
        .find(|c: char| !c.is_ascii_digit())
        .unwrap_or(rest.len());
    let (digits, unit) = rest.split_at(end);
    let unit_ok = matches!(
        unit.as_bytes(),
        [] | [b'b' | b'B'] | [b'k' | b'K' | b'm' | b'M', b'b' | b'B']
    );
    (digits.starts_with(|c: char| ('1'..='9').contains(&c)) && unit_ok).then_some((digits, unit))
}

/// `/^[a-z]+(?:-[0-9a-z]+)*$/`.
fn autocomplete_token(item: &str) -> bool {
    let mut parts = item.split('-');
    let first = parts.next().unwrap_or_default();
    !first.is_empty()
        && first.bytes().all(|b| b.is_ascii_lowercase())
        && parts.all(|part| {
            !part.is_empty()
                && part
                    .bytes()
                    .all(|b| b.is_ascii_lowercase() || b.is_ascii_digit())
        })
}

fn all_digits(text: &str) -> bool {
    text.bytes().all(|b| b.is_ascii_digit())
}

/// `%^([0-9]*)/[0-9]*$%`.
fn size_slash(option: &str) -> Option<[&str; 2]> {
    let (size, max) = option.split_once('/')?;
    (all_digits(size) && all_digits(max)).then_some([size, ""])
}

/// `%^(?:[0-9]*x?[0-9]*)?/([0-9]+)$%`.
fn slash_max(option: &str) -> Option<[&str; 2]> {
    let (size, max) = option.split_once('/')?;
    let (cols, rows) = size.split_once('x').unwrap_or((size, ""));
    (all_digits(cols) && all_digits(rows) && digits(max)).then_some([max, ""])
}

/// `%^([0-9]*)x([0-9]*)(?:/[0-9]+)?$%`.
fn cols_rows(option: &str) -> Option<[&str; 2]> {
    let (size, max) = option.split_once('/').unwrap_or((option, "0"));
    let (cols, rows) = size.split_once('x')?;
    (all_digits(cols) && all_digits(rows) && digits(max)).then_some([cols, rows])
}

#[cfg(test)]
mod tests;

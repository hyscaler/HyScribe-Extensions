// SPDX-License-Identifier: AGPL-3.0-or-later

//! The redirect decision: `Red_Item` from a `redirection_items` row, its
//! `get_match()` and the front end's loop over the rows a request finds.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use serde_json::{Map, Value};

use crate::Unsupported;
use crate::php;
use crate::regex::RedRegex;
use crate::url::{self, Flags, Request};

/// A `redirection_items` row as `$wpdb` gives it: text or `NULL`.
#[derive(Clone, Debug, Default)]
pub struct Row {
    /// `id`.
    pub id: Option<Vec<u8>>,
    /// `url`, the source.
    pub url: Option<Vec<u8>>,
    /// `match_data`, JSON of the source flags and options.
    pub match_data: Option<Vec<u8>>,
    /// `regex`, `1` for a regex source.
    pub regex: Option<Vec<u8>>,
    /// `position` in the order redirects are tried.
    pub position: Option<Vec<u8>>,
    /// `status`, `enabled` or `disabled`.
    pub status: Option<Vec<u8>>,
    /// `action_type`.
    pub action_type: Option<Vec<u8>>,
    /// `action_code`, the HTTP status.
    pub action_code: Option<Vec<u8>>,
    /// `action_data`, the target of a URL match.
    pub action_data: Option<Vec<u8>>,
    /// `match_type`.
    pub match_type: Option<Vec<u8>>,
}

/// `Red_Action`'s kinds.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Action {
    /// `wp_redirect()` to the target with the code.
    Url,
    /// The 404 template with the code as status.
    Error,
    /// Nothing, and no 404 log for the request.
    Nothing,
    /// A redirect to a random published post.
    Random,
    /// The target served in place of the request.
    Pass,
}

impl Action {
    fn of(name: &[u8]) -> Option<Action> {
        match name {
            b"url" => Some(Action::Url),
            b"error" => Some(Action::Error),
            b"nothing" => Some(Action::Nothing),
            b"random" => Some(Action::Random),
            b"pass" => Some(Action::Pass),
            _ => None,
        }
    }

    /// `needs_target()`: the actions that take the target and log a visit.
    pub fn needs_target(self) -> bool {
        matches!(self, Action::Url | Action::Pass)
    }
}

/// What a matched redirect does.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Decision {
    /// The redirect's id.
    pub id: i64,
    /// What it does.
    pub action: Action,
    /// Its HTTP status.
    pub code: i64,
    /// The target, for the actions that need one.
    pub target: Option<Vec<u8>>,
}

/// `Red_Item` as the front end reads it.
pub struct Item {
    id: i64,
    url: Vec<u8>,
    position: i64,
    enabled: bool,
    url_match: Option<bool>,
    action: Option<Action>,
    code: i64,
    target: Vec<u8>,
    flags: Flags,
}

/// The match types Redirection knows; only `url` is served here.
const MATCHES: [&[u8]; 12] = [
    b"url",
    b"referrer",
    b"agent",
    b"login",
    b"header",
    b"custom",
    b"cookie",
    b"role",
    b"server",
    b"ip",
    b"page",
    b"language",
];

impl Item {
    /// `load_from_data()` of a row under the site's Redirection options,
    /// as `Red_Options::get()` answers them.
    pub fn new(row: &Row, options: &Map<String, Value>) -> Result<Item, Unsupported> {
        let text = |field: &Option<Vec<u8>>| field.clone().unwrap_or_default();
        let match_type = row.match_type.clone().filter(|kind| !kind.is_empty());
        let match_type = match_type
            .unwrap_or_else(|| b"url".to_vec())
            .to_ascii_lowercase();
        let action_type = row.action_type.clone().filter(|kind| !kind.is_empty());
        let action_type = action_type.unwrap_or_else(|| b"nothing".to_vec());
        let regex = row
            .regex
            .as_ref()
            .is_some_and(|value| !matches!(value.as_slice(), b"" | b"0"));
        let mut merged = options.clone();
        merged.insert("flag_regex".into(), Value::Bool(regex));
        let mut flags = Flags::default();
        flags.set(&merged);
        let match_data = text(&row.match_data);
        if !match_data.is_empty() {
            let json = match serde_json::from_slice::<Value>(&match_data) {
                Ok(json) => Some(json),
                Err(error) if error.to_string().starts_with("recursion limit") => {
                    return Err(Unsupported);
                }
                Err(_) => None,
            };
            match json.as_ref().and_then(|json| json.get("source")) {
                Some(Value::Object(source)) => {
                    let mut merged = options.clone();
                    merged.extend(
                        source
                            .iter()
                            .map(|(key, value)| (key.clone(), value.clone())),
                    );
                    flags.set(&merged);
                }
                Some(Value::Array(_)) => flags.set(options),
                _ => {}
            }
        }
        let url_match = MATCHES
            .contains(&match_type.as_slice())
            .then(|| match_type == b"url");
        Ok(Item {
            id: php::intval(&text(&row.id)),
            url: text(&row.url),
            position: php::intval(&text(&row.position)),
            enabled: row.status.as_deref() == Some(b"enabled"),
            url_match,
            action: Action::of(&action_type),
            code: php::intval(&text(&row.action_code)),
            target: text(&row.action_data),
            flags,
        })
    }

    /// `get_match( $requested_url, $original_url )`.
    pub fn get_match(
        &self,
        requested: &[u8],
        original: &[u8],
    ) -> Result<Option<Decision>, Unsupported> {
        let (Some(url_match), Some(action)) = (self.url_match, self.action) else {
            return Ok(None);
        };
        if !self.enabled {
            return Ok(None);
        }
        // Red_Url keeps the source with spaces as %20, which Red_Regex decodes.
        let source = url::replace_all(&self.url, b" ", b"%20");
        let regex = if self.flags.regex {
            let regex = RedRegex::new(&source, self.flags.case)?;
            if !regex.is_match(requested) {
                return Ok(None);
            }
            Some(regex)
        } else if url::is_match(&self.url, requested, &self.flags) {
            None
        } else {
            return Ok(None);
        };
        if !url_match {
            return Err(Unsupported);
        }
        let mut target = None;
        if action.needs_target() {
            let mut found = self.target.clone();
            if let Some(regex) = regex {
                let replaced = regex.replace(&found, original);
                found = keep_relative(&found, replaced);
            }
            let found = url::add_to_target(&found, original, &self.flags)?;
            if matches!(found.as_slice(), b"" | b"0") {
                return Ok(None);
            }
            target = Some(found);
        }
        Ok(Some(Decision {
            id: self.id,
            action,
            code: self.code,
            target,
        }))
    }
}

/// `keep_target_relative()`: a target written from the site's root stays
/// on the site whatever the groups put in.
fn keep_relative(target: &[u8], replaced: Vec<u8>) -> Vec<u8> {
    if !target.starts_with(b"/") || target.starts_with(b"//") {
        return replaced;
    }
    let blank = |b: u8| b <= 0x20 || b == 0x7f;
    let check: Vec<u8> = replaced
        .iter()
        .map(|&b| if b == b'\\' { b'/' } else { b })
        .filter(|&b| !blank(b))
        .collect();
    if !check.starts_with(b"//") {
        return replaced;
    }
    let lead = replaced
        .iter()
        .take_while(|&&b| b == b'/' || b == b'\\' || blank(b))
        .count();
    let mut out = Vec::from(&b"/"[..]);
    out.extend_from_slice(replaced.get(lead..).unwrap_or_default());
    out
}

/// `WordPress_Module::init()`'s loop: the first of the rows, by position
/// then id, that matches the request. `rest_url` is `get_rest_url()`.
pub fn decide(
    request_url: &[u8],
    rest_url: &[u8],
    rows: &[Row],
    options: &Map<String, Value>,
) -> Result<Option<Decision>, Unsupported> {
    let request = Request::new(request_url);
    if !request.is_valid() || request.is_protected(rest_url) {
        return Ok(None);
    }
    let mut items = rows
        .iter()
        .map(|row| Item::new(row, options))
        .collect::<Result<Vec<_>, _>>()?;
    items.sort_by_key(|item| (item.position, item.id));
    for item in &items {
        if let Some(decision) = item.get_match(&request.decoded, &request.original)? {
            return Ok(Some(decision));
        }
    }
    Ok(None)
}

#[cfg(test)]
mod tests;

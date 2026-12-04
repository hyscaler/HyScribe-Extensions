// SPDX-License-Identifier: AGPL-3.0-or-later

//! Redirection's URL models (`models/url/`): a source compared with a request
//! under its flags, the `match_url` and the query a pass through keeps.

use alloc::string::String;
use alloc::vec::Vec;

use serde_json::{Map, Value};

use crate::Unsupported;
use crate::php::{self, Array, Key, Val};

/// `Red_Source_Flags`' query modes.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum QueryMode {
    /// `exact`: the query matches exactly, in any order.
    Exact,
    /// `ignore`: the request may add values.
    Ignore,
    /// `pass`: as `ignore`, the request's values passed to the target.
    Pass,
    /// `exactorder`: as `exact`; the match URL keeps the query.
    ExactOrder,
}

/// `Red_Source_Flags`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Flags {
    /// `flag_query`.
    pub query: QueryMode,
    /// `flag_case`: case ignored.
    pub case: bool,
    /// `flag_trailing`: a trailing slash ignored.
    pub trailing: bool,
    /// `flag_regex`: the source is a regex.
    pub regex: bool,
}

impl Default for Flags {
    fn default() -> Flags {
        Flags {
            query: QueryMode::Exact,
            case: false,
            trailing: false,
            regex: false,
        }
    }
}

impl Flags {
    /// `set_flags( $json )`: each flag taken only when it has its type.
    pub fn set(&mut self, json: &Map<String, Value>) {
        if let Some(Value::String(mode)) = json.get("flag_query") {
            match mode.as_str() {
                "exact" => self.query = QueryMode::Exact,
                "ignore" => self.query = QueryMode::Ignore,
                "pass" => self.query = QueryMode::Pass,
                "exactorder" => self.query = QueryMode::ExactOrder,
                _ => {}
            }
        }
        if let Some(Value::Bool(case)) = json.get("flag_case") {
            self.case = *case;
        }
        if let Some(Value::Bool(trailing)) = json.get("flag_trailing") {
            self.trailing = *trailing;
        }
        if let Some(Value::Bool(regex)) = json.get("flag_regex") {
            self.regex = *regex;
            if *regex {
                self.query = QueryMode::Exact;
            }
        }
    }

    fn ignores_query(&self) -> bool {
        matches!(self.query, QueryMode::Ignore | QueryMode::Pass)
    }
}

fn to_lower(bytes: &[u8]) -> Vec<u8> {
    php::mb_strtolower(bytes)
}

fn find(haystack: &[u8], needle: &[u8]) -> Option<usize> {
    haystack
        .windows(needle.len())
        .position(|window| window == needle)
}

/// `str_replace( $search, $replace, $subject )`.
pub(crate) fn replace_all(subject: &[u8], search: &[u8], replace: &[u8]) -> Vec<u8> {
    let mut out = Vec::with_capacity(subject.len());
    let mut rest = subject;
    while let Some(at) = find(rest, search) {
        out.extend_from_slice(rest.get(..at).unwrap_or_default());
        out.extend_from_slice(replace);
        rest = rest.get(at + search.len()..).unwrap_or_default();
    }
    out.extend_from_slice(rest);
    out
}

/// Where the query starts: after the first `?`, or after `\?` when that
/// first `?` is escaped.
fn query_start(url: &[u8]) -> Option<(usize, usize)> {
    let at = url.iter().position(|&b| b == b'?')?;
    let escaped = at > 0 && url.get(at - 1) == Some(&b'\\');
    Some(if escaped {
        (at - 1, at + 1)
    } else {
        (at, at + 1)
    })
}

/// `Red_Url_Path`.
pub struct Path(Vec<u8>);

impl Path {
    /// `new Red_Url_Path( $url )`: the path before any query, URL decoded.
    pub fn new(url: &[u8]) -> Path {
        let mut path = url;
        let owned;
        if url.starts_with(b"http://") || url.starts_with(b"https://") {
            // explode( '://' ) then the part after its first `/`.
            let second = url
                .windows(3)
                .position(|w| w == b"://")
                .map(|at| at + 3)
                .unwrap_or_default();
            let part = url.get(second..).unwrap_or_default();
            let part = part
                .get(..find(part, b"://").unwrap_or(part.len()))
                .unwrap_or_default();
            let mut rebuilt = Vec::from(&b"/"[..]);
            if let Some(slash) = part.iter().position(|&b| b == b'/') {
                rebuilt.extend_from_slice(part.get(slash + 1..).unwrap_or_default());
            }
            owned = rebuilt;
            path = &owned;
        }
        let before = query_start(path).map_or(path, |(end, _)| path.get(..end).unwrap_or_default());
        Path(php::urldecode(before))
    }

    /// `get()`.
    pub fn get(&self) -> &[u8] {
        &self.0
    }

    /// The path without its last `/`, which `/$/` also finds before a
    /// final newline; `/` itself is kept.
    pub fn without_trailing_slash(&self) -> Vec<u8> {
        let path = &self.0;
        if path.as_slice() == b"/" {
            return path.clone();
        }
        let mut out = path.clone();
        if out.ends_with(b"/") {
            out.pop();
        } else if out.ends_with(b"/\n") {
            out.remove(out.len() - 2);
        }
        out
    }

    /// `is_match()`: the paths equal under the case and slash flags.
    pub fn is_match(&self, url: &[u8], flags: &Flags) -> bool {
        let target = Path::new(url);
        let (mut source, mut target) = if flags.trailing {
            (
                self.without_trailing_slash(),
                target.without_trailing_slash(),
            )
        } else {
            (self.0.clone(), target.0)
        };
        if flags.case {
            source = to_lower(&source);
            target = to_lower(&target);
        }
        source == target
    }
}

/// `Red_Url_Query`.
pub struct Query {
    original: Array,
    matching: Array,
    exact: Option<Vec<u8>>,
}

/// `get_query_after()`.
pub fn query_after(url: &[u8]) -> &[u8] {
    query_start(url).map_or(&[][..], |(_, from)| url.get(from..).unwrap_or_default())
}

impl Query {
    /// `new Red_Url_Query( $url, $flags )`.
    pub fn new(url: &[u8], flags: &Flags) -> Query {
        let mut query = Query {
            original: Array::default(),
            matching: Array::default(),
            exact: None,
        };
        query.original = query.parse(url);
        query.matching = if flags.case {
            query.parse(&to_lower(url))
        } else {
            query.original.clone()
        };
        query
    }

    /// The query as parsed, not lower cased.
    pub fn original(&self) -> &Array {
        &self.original
    }

    /// `get_url_query()`: `wp_parse_str()` with Redirection's corrections
    /// for keys without a value and for names `parse_str()` rewrites.
    fn parse(&mut self, url: &[u8]) -> Array {
        let query = query_after(url);
        // wp_parse_str( $query ? $query : '' ): "0" is false to PHP.
        let mut params = if query == b"0" {
            Array::default()
        } else {
            php::parse_str(query)
        };
        for (key, value) in &mut params.entries {
            if matches!(value, Val::Str(text) if text.is_empty()) {
                let mut search = key.bytes();
                search.push(b'=');
                if find(url, &search).is_none() {
                    *value = Val::Null;
                }
            }
        }
        for part in query.split(|&b| b == b'&').filter(|_| !query.is_empty()) {
            let name = part.split(|&b| b == b'=').next().unwrap_or_default();
            let mut name = replace_all(name, b"+", b" ");
            for search in [&b"["[..], b"]", b"%5B", b"%5D"] {
                name = replace_all(&name, search, b"");
            }
            let parsed = php::parse_str(part);
            let parsed = parsed
                .entries
                .first()
                .map(|(key, _)| key.bytes())
                .unwrap_or_default();
            if parsed != name {
                let found = params
                    .entries
                    .iter()
                    .find(|(key, _)| *key == Key::Str(parsed.clone()));
                if let Some((key, value)) = found.cloned() {
                    params.remove(&key);
                    params.set(Key::of(&name), value);
                }
            }
        }
        if params.is_empty() && url.contains(&b'?') {
            self.exact = Some(query.to_vec());
        }
        params
    }

    /// `is_match()`: the source's values all in the request, and with an exact query no others.
    pub fn is_match(&self, url: &[u8], flags: &Flags) -> bool {
        let lowered;
        let url = if flags.case {
            lowered = to_lower(url);
            &lowered[..]
        } else {
            url
        };
        if let Some(exact) = &self.exact {
            let after = query_after(url);
            return if flags.case {
                to_lower(after) == to_lower(exact)
            } else {
                after == exact.as_slice()
            };
        }
        let mut scratch = Query {
            original: Array::default(),
            matching: Array::default(),
            exact: None,
        };
        let target = scratch.parse(url);
        let same = same(&self.matching, &target, flags.case, 0);
        if same.len() != self.matching.len() {
            return false;
        }
        if flags.ignores_query() {
            return true;
        }
        diff(&self.matching, &target).is_empty() && diff(&target, &self.matching).is_empty()
    }
}

/// Queries nest at most this deep in Redirection's comparisons.
const RECURSION_LIMIT: usize = 10;

/// `get_query_case()`: each lower cased key once, to its last original.
fn case_keys(query: &Array) -> Vec<(Key, Key)> {
    let mut keys: Vec<(Key, Key)> = Vec::new();
    for (key, _) in &query.entries {
        let lower = Key::of(&to_lower(&key.bytes()));
        match keys.iter_mut().find(|(seen, _)| *seen == lower) {
            Some(entry) => entry.1 = key.clone(),
            None => keys.push((lower, key.clone())),
        }
    }
    keys
}

/// `get_query_same()`.
fn same(source: &Array, target: &Array, case: bool, depth: usize) -> Array {
    let mut same = Array::default();
    if depth > RECURSION_LIMIT {
        return same;
    }
    let target_keys = case_keys(target);
    for (lower, original) in case_keys(source) {
        let Some((_, target_key)) = target_keys.iter().find(|(key, _)| *key == lower) else {
            continue;
        };
        let source_value = source.get(&original).unwrap_or(&Val::Null);
        let target_value = target.get(target_key).unwrap_or(&Val::Null);
        let add = match (source_value, target_value) {
            (Val::Arr(source_inner), Val::Arr(target_inner)) => {
                let add = self::same(source_inner, target_inner, case, depth + 1);
                (add.len() == source_inner.len() && !add.is_empty()).then_some(Val::Arr(add))
            }
            (Val::Str(first), Val::Str(second)) => {
                let equal = if case {
                    to_lower(first) == to_lower(second)
                } else {
                    first == second
                };
                equal.then(|| source_value.clone())
            }
            (Val::Null, Val::Null) => Some(Val::Null),
            _ => None,
        };
        if let Some(add) = add {
            same.set(original, add);
        }
    }
    same
}

/// `get_query_diff()`, its depth limit left out: `same()` refuses deeper
/// queries first, and `add_to_target()` drops nested differences.
pub(crate) fn diff(source: &Array, target: &Array) -> Array {
    let mut diff = Array::default();
    for (key, value) in &source.entries {
        match (value, target.get(key)) {
            (Val::Arr(inner), Some(Val::Arr(other))) => {
                let add = self::diff(inner, other);
                if !add.is_empty() {
                    diff.set(key.clone(), Val::Arr(add));
                }
            }
            (Val::Str(_) | Val::Null, Some(other @ (Val::Str(_) | Val::Null)))
                if other == value => {}
            _ => diff.set(key.clone(), value.clone()),
        }
    }
    diff
}

/// `Red_Url_Query::add_to_target()`: a pass through redirect keeps the
/// request's other query values.
pub fn add_to_target(
    target: &[u8],
    requested: &[u8],
    flags: &Flags,
) -> Result<Vec<u8>, Unsupported> {
    if flags.query != QueryMode::Pass || target.is_empty() {
        return Ok(target.to_vec());
    }
    let source = Query::new(target, flags);
    let request = Query::new(requested, flags);
    let mut query = diff(&source.original, &request.original);
    for (key, value) in diff(&request.original, &source.original).entries {
        query.set(key, value);
    }
    let keys: Vec<Key> = query.entries.iter().map(|(key, _)| key.clone()).collect();
    for key in keys {
        // isset(): a key the target sets to null does not block.
        if matches!(source.original.get(&key), Some(Val::Str(_) | Val::Arr(_))) {
            query.remove(&key);
        }
    }
    build_url(target, &query)
}

/// `Red_Url_Query::build_url()`.
pub fn build_url(url: &[u8], query: &Array) -> Result<Vec<u8>, Unsupported> {
    let mut built = Array::default();
    for (key, value) in &query.entries {
        let value = if *value == Val::Null {
            Val::Str(Vec::new())
        } else {
            value.clone()
        };
        built.set(key.clone(), value);
    }
    let mut text = brackets(&php::http_build_query(&built));
    for (key, value) in &query.entries {
        if *value == Val::Null {
            let name = replace_all(&php::rawurlencode(&key.bytes()), b"%20", b"+");
            let mut search = name.clone();
            search.push(b'=');
            text = replace_all(&text, &search, &name);
        }
    }
    text = replace_all(&text, b"%252B", b"+");
    if text.is_empty() {
        return Ok(url.to_vec());
    }
    let mut url = url.to_vec();
    if let Some(fragment) = fragment(&url)? {
        let mut search = Vec::from(&b"#"[..]);
        search.extend_from_slice(&fragment);
        url = replace_all(&url, &search, b"");
        text.push(b'#');
        text.extend(fragment);
    }
    url.push(if url.contains(&b'?') { b'&' } else { b'?' });
    url.extend(text);
    Ok(url)
}

/// `preg_replace( '@%5B\d*%5D@', '[]', $query )`.
fn brackets(query: &[u8]) -> Vec<u8> {
    let mut out = Vec::with_capacity(query.len());
    let mut at = 0;
    while let Some(rest) = query.get(at..).filter(|rest| !rest.is_empty()) {
        if let Some(inside) = rest.strip_prefix(b"%5B") {
            let digits = inside.iter().take_while(|b| b.is_ascii_digit()).count();
            if inside
                .get(digits..)
                .is_some_and(|tail| tail.starts_with(b"%5D"))
            {
                out.extend_from_slice(b"[]");
                at += 6 + digits;
                continue;
            }
        }
        out.extend(rest.first());
        at += 1;
    }
    out
}

/// `wp_parse_url( $url, PHP_URL_FRAGMENT )` where it surely parses: a root
/// path, or an `http(s)` URL whose host is letters, digits, dots and dashes.
fn fragment(url: &[u8]) -> Result<Option<Vec<u8>>, Unsupported> {
    let Some(hash) = url.iter().position(|&b| b == b'#') else {
        return Ok(None);
    };
    let before = url.get(..hash).unwrap_or_default();
    let rooted = before.starts_with(b"/") && !before.starts_with(b"//");
    let rest = before
        .strip_prefix(b"http://")
        .or_else(|| before.strip_prefix(b"https://"))
        .unwrap_or_default();
    let host = rest
        .iter()
        .take_while(|&&b| !matches!(b, b'/' | b'?'))
        .count();
    let named = rest.get(..host).unwrap_or_default();
    let plain = !named.is_empty()
        && named
            .iter()
            .all(|&b| b.is_ascii_alphanumeric() || b == b'.' || b == b'-');
    if !rooted && !plain {
        return Err(Unsupported);
    }
    // parse_url() replaces control characters in the fragment.
    let after = url.get(hash + 1..).unwrap_or_default();
    Ok(Some(
        after
            .iter()
            .map(|&b| if b < 0x20 || b == 0x7f { b'_' } else { b })
            .collect(),
    ))
}

/// `Red_Url::is_match()` of a source that is not a regex.
pub fn is_match(source: &[u8], requested: &[u8], flags: &Flags) -> bool {
    let source = replace_all(source, b" ", b"%20");
    Path::new(&source).is_match(requested, flags)
        && Query::new(&source, flags).is_match(requested, flags)
}

/// `Red_Url_Match::get_url()`: the path a redirect is stored and found by.
pub fn match_url(url: &[u8]) -> Vec<u8> {
    let path = php::rawurlencode(&Path::new(url).without_trailing_slash());
    let mut path = path;
    for byte in *b"/:[]@~,();" {
        path = replace_all(&path, &php::rawurlencode(&[byte]), &[byte]);
    }
    let path = to_lower(&path);
    if path.is_empty() {
        Vec::from(&b"/"[..])
    } else {
        path
    }
}

/// `Red_Url_Match::get_url_with_params()`.
pub fn match_url_with_params(url: &[u8]) -> Result<Vec<u8>, Unsupported> {
    build_url(
        &match_url(url),
        Query::new(url, &Flags::default()).original(),
    )
}

/// `Red_Url_Request`: the request's URL decoded, and its original with
/// the decoded path before the original query.
pub struct Request {
    /// `get_original_url()`.
    pub original: Vec<u8>,
    /// `get_decoded_url()`.
    pub decoded: Vec<u8>,
}

impl Request {
    /// `new Red_Url_Request( $url )`.
    pub fn new(url: &[u8]) -> Request {
        let decoded = php::rawurldecode(url);
        let mut original = decoded.clone();
        let mut halves = decoded.split(|&b| b == b'?');
        let path = halves.next().unwrap_or_default();
        if halves.next().is_some()
            && let Some(query) = url.split(|&b| b == b'?').nth(1)
        {
            original = path.to_vec();
            original.push(b'?');
            original.extend_from_slice(query);
        }
        Request { original, decoded }
    }

    /// `is_valid()`: a decoded URL that is not empty.
    pub fn is_valid(&self) -> bool {
        !self.decoded.is_empty()
    }

    /// `is_protected_url()`: the REST API's path, and query when it has
    /// one, starting the decoded URL. `rest_url` is `get_rest_url()`.
    pub fn is_protected(&self, rest_url: &[u8]) -> bool {
        let after = rest_url
            .strip_prefix(b"http://")
            .or_else(|| rest_url.strip_prefix(b"https://"))
            .unwrap_or(rest_url);
        let Some(slash) = after.iter().position(|&b| b == b'/') else {
            return false;
        };
        let path = after.get(slash..).unwrap_or_default();
        let path = path
            .get(..path.iter().position(|&b| b == b'#').unwrap_or(path.len()))
            .unwrap_or_default();
        self.decoded.starts_with(path)
    }
}

#[cfg(test)]
mod tests;

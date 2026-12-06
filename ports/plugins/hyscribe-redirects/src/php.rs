// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP 8.4 functions Redirection's code calls, over bytes: the URL
//! codings, `intval()`, `parse_str()`, `http_build_query()`, `mb_strtolower()`.

use alloc::string::String;
use alloc::vec::Vec;

/// An array key, numeric strings taken as integers as PHP takes them.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Key {
    /// An integer key.
    Int(i64),
    /// A string key.
    Str(Vec<u8>),
}

impl Key {
    /// The key PHP's arrays store for these bytes.
    pub fn of(bytes: &[u8]) -> Key {
        numeric(bytes).map_or_else(|| Key::Str(bytes.to_vec()), Key::Int)
    }

    /// The key as a PHP string.
    pub fn bytes(&self) -> Vec<u8> {
        match self {
            Key::Int(number) => alloc::format!("{number}").into_bytes(),
            Key::Str(bytes) => bytes.clone(),
        }
    }
}

/// `ZEND_HANDLE_NUMERIC_STR`: a decimal integer without leading zeros or
/// a plus sign, within 64 bits, and not `-0`.
fn numeric(bytes: &[u8]) -> Option<i64> {
    let digits = bytes.strip_prefix(b"-").unwrap_or(bytes);
    let canonical = match digits {
        [b'0'] => bytes.len() == 1,
        [b'1'..=b'9', rest @ ..] => rest.iter().all(u8::is_ascii_digit),
        _ => false,
    };
    if !canonical {
        return None;
    }
    let negative = bytes.len() != digits.len();
    let mut value: i64 = 0;
    for &digit in digits {
        let digit = i64::from(digit - b'0');
        value = value.checked_mul(10)?;
        value = if negative {
            value.checked_sub(digit)?
        } else {
            value.checked_add(digit)?
        };
    }
    Some(value)
}

/// A PHP value as `parse_str()` and Redirection's queries hold them.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Val {
    /// `null`.
    Null,
    /// A string.
    Str(Vec<u8>),
    /// An array.
    Arr(Array),
}

/// A PHP array: ordered entries and the next integer key.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct Array {
    /// The keys and values, in order.
    pub entries: Vec<(Key, Val)>,
    next: Option<i64>,
}

impl Array {
    /// The number of entries.
    pub fn len(&self) -> usize {
        self.entries.len()
    }

    /// Whether the array has no entries.
    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }

    /// The value under `key`.
    pub fn get(&self, key: &Key) -> Option<&Val> {
        self.entries.iter().find(|(k, _)| k == key).map(|(_, v)| v)
    }

    fn position(&self, key: &Key) -> Option<usize> {
        self.entries.iter().position(|(k, _)| k == key)
    }

    /// `$array[ $key ] = $value`.
    pub fn set(&mut self, key: Key, value: Val) {
        match self.entries.iter_mut().find(|(k, _)| *k == key) {
            Some(entry) => entry.1 = value,
            None => {
                if let Key::Int(number) = key {
                    let after = number.saturating_add(1);
                    self.next = Some(self.next.map_or(after, |next| next.max(after)));
                }
                self.entries.push((key, value));
            }
        }
    }

    /// `unset( $array[ $key ] )`.
    pub fn remove(&mut self, key: &Key) {
        self.entries.retain(|(k, _)| k != key);
    }

    /// `$array[] = $value`; false once the largest integer key is taken.
    fn push(&mut self, value: Val) -> bool {
        let key = Key::Int(self.next.unwrap_or(0));
        if self.get(&key).is_some() {
            return false;
        }
        self.set(key, value);
        true
    }
}

/// PHP's `max_input_vars` and `max_input_nesting_level`.
const MAX_VARS: usize = 1000;
const MAX_NESTING: usize = 64;

fn hex(digit: u8) -> Option<u8> {
    match digit {
        b'0'..=b'9' => Some(digit - b'0'),
        b'a'..=b'f' => Some(digit - b'a' + 10),
        b'A'..=b'F' => Some(digit - b'A' + 10),
        _ => None,
    }
}

fn decode(bytes: &[u8], plus: bool) -> Vec<u8> {
    let mut out = Vec::with_capacity(bytes.len());
    let mut at = 0;
    while let Some(&byte) = bytes.get(at) {
        let pair = (
            bytes.get(at + 1).and_then(|&b| hex(b)),
            bytes.get(at + 2).and_then(|&b| hex(b)),
        );
        match (byte, pair) {
            (b'%', (Some(high), Some(low))) => {
                out.push((high << 4) + low);
                at += 3;
                continue;
            }
            (b'+', _) if plus => out.push(b' '),
            _ => out.push(byte),
        }
        at += 1;
    }
    out
}

/// `rawurldecode()`.
pub fn rawurldecode(bytes: &[u8]) -> Vec<u8> {
    decode(bytes, false)
}

/// `urldecode()`.
pub fn urldecode(bytes: &[u8]) -> Vec<u8> {
    decode(bytes, true)
}

fn encode(bytes: &[u8], raw: bool) -> Vec<u8> {
    const DIGITS: &[u8; 16] = b"0123456789ABCDEF";
    let mut out = Vec::with_capacity(bytes.len());
    for &byte in bytes {
        if byte.is_ascii_alphanumeric()
            || matches!(byte, b'-' | b'_' | b'.')
            || (raw && byte == b'~')
        {
            out.push(byte);
        } else if byte == b' ' && !raw {
            out.push(b'+');
        } else {
            out.push(b'%');
            out.push(DIGITS.get(usize::from(byte >> 4)).copied().unwrap_or(b'0'));
            out.push(DIGITS.get(usize::from(byte & 15)).copied().unwrap_or(b'0'));
        }
    }
    out
}

/// `rawurlencode()`.
pub fn rawurlencode(bytes: &[u8]) -> Vec<u8> {
    encode(bytes, true)
}

/// `urlencode()`.
pub fn urlencode(bytes: &[u8]) -> Vec<u8> {
    encode(bytes, false)
}

/// `intval( $text, 10 )` and `(int) $text`: the numeric prefix after leading
/// whitespace, a float's truncated and capped as `zend_dval_to_lval_cap()`.
pub fn intval(text: &[u8]) -> i64 {
    let start = text
        .iter()
        .take_while(|b| matches!(b, b' ' | b'\t' | b'\n' | b'\r' | 0x0b | 0x0c))
        .count();
    let text = text.get(start..).unwrap_or_default();
    let digits = |from: usize| {
        let rest = text.get(from..).unwrap_or_default();
        rest.iter().take_while(|b| b.is_ascii_digit()).count()
    };
    let sign = usize::from(matches!(text.first(), Some(b'-' | b'+')));
    let mut end = sign + digits(sign);
    let mut float = false;
    // A prefix with no digit, such as `.` or `-.e5`, parses as neither: 0.
    if text.get(end) == Some(&b'.') {
        end += 1 + digits(end + 1);
        float = true;
    }
    if matches!(text.get(end), Some(b'e' | b'E')) {
        let signed = usize::from(matches!(text.get(end + 1), Some(b'-' | b'+')));
        let exponent = digits(end + 1 + signed);
        if exponent > 0 {
            end += 1 + signed + exponent;
            float = true;
        }
    }
    let number = core::str::from_utf8(text.get(..end).unwrap_or_default()).unwrap_or_default();
    if !float && let Ok(value) = number.parse::<i64>() {
        return value;
    }
    // Rust's cast saturates past 64 bits as the cap does.
    let value: f64 = number.parse().unwrap_or_default();
    if value.is_finite() { value as i64 } else { 0 }
}

fn until_nul(bytes: &[u8]) -> &[u8] {
    bytes.split(|&b| b == 0).next().unwrap_or_default()
}

/// `parse_str( $query, $result )`, as PHP 8.4's `php_default_treat_data()`
/// and `php_register_variable_ex()` read a query string.
pub fn parse_str(query: &[u8]) -> Array {
    let mut result = Array::default();
    let pairs = until_nul(query)
        .split(|&b| b == b'&')
        .filter(|pair| !pair.is_empty());
    for (count, pair) in pairs.enumerate() {
        if count >= MAX_VARS {
            break;
        }
        let (name, value) = match pair.iter().position(|&b| b == b'=') {
            Some(at) => (
                pair.get(..at).unwrap_or_default(),
                urldecode(pair.get(at + 1..).unwrap_or_default()),
            ),
            None => (pair, Vec::new()),
        };
        register(&mut result, &urldecode(name), Val::Str(value));
    }
    result
}

fn register(result: &mut Array, name: &[u8], value: Val) {
    let name = until_nul(name);
    let spaces = name.iter().take_while(|&&b| b == b' ').count();
    let mut var = name.get(spaces..).unwrap_or_default().to_vec();
    let mut bracket = None;
    for (at, byte) in var.iter_mut().enumerate() {
        match *byte {
            b' ' | b'.' => *byte = b'_',
            b'[' => {
                bracket = Some(at);
                break;
            }
            _ => {}
        }
    }
    let base = var
        .get(..bracket.unwrap_or(var.len()))
        .unwrap_or_default()
        .to_vec();
    if base.is_empty() {
        return;
    }
    let Some(first) = bracket else {
        return insert(
            result,
            &[],
            Some(base),
            value,
            name.get(spaces..).unwrap_or_default(),
        );
    };
    if too_deep(&var, first) {
        // PHP builds the levels, then deletes the whole variable.
        result.remove(&Key::of(&base));
        return;
    }
    let mut path = Vec::new();
    let mut index = Some(base.clone());
    let mut open = first;
    loop {
        let from = open + 1;
        let (close, empty) = match close(&var, from) {
            Some(found) => found,
            None => {
                // Not an index: the `[` and the rest belong to the name.
                if path.is_empty() {
                    let mut whole = base;
                    whole.push(b'_');
                    let rest = var.get(from..).unwrap_or_default().iter();
                    whole.extend(rest.map(|&b| {
                        if matches!(b, b' ' | b'.' | b'[') {
                            b'_'
                        } else {
                            b
                        }
                    }));
                    index = Some(whole);
                }
                break;
            }
        };
        path.push(index);
        index = if empty {
            None
        } else {
            var.get(from..close).map(<[u8]>::to_vec)
        };
        open = close + 1;
        if var.get(open) != Some(&b'[') {
            break;
        }
    }
    insert(
        result,
        &path,
        index,
        value,
        name.get(spaces..).unwrap_or_default(),
    );
}

/// The `]` closing the index after `from`, PHP skipping one whitespace
/// character first, and whether the index is empty; none without a `]`.
fn close(var: &[u8], from: usize) -> Option<(usize, bool)> {
    let space = var
        .get(from)
        .is_some_and(|&b| matches!(b, b' ' | b'\t' | b'\n' | b'\r' | 0x0b | 0x0c));
    let start = from + usize::from(space);
    if var.get(start) == Some(&b']') {
        return Some((start, true));
    }
    let length = var
        .get(start..)
        .unwrap_or_default()
        .iter()
        .position(|&b| b == b']')?;
    Some((start + length, false))
}

/// `php_is_forbidden_variable_name()`: a name mangled into `__Host-` or
/// `__Secure-` that was not one before.
fn forbidden(index: &[u8], original: &[u8]) -> bool {
    [&b"__Host-"[..], b"__Secure-"]
        .iter()
        .any(|prefix| index.starts_with(prefix) && !original.starts_with(prefix))
}

/// Sets `last` under the arrays `path` names, made as PHP makes them.
fn insert(
    table: &mut Array,
    path: &[Option<Vec<u8>>],
    last: Option<Vec<u8>>,
    value: Val,
    original: &[u8],
) {
    let Some((key, rest)) = path.split_first() else {
        if last
            .as_deref()
            .is_some_and(|name| forbidden(name, original))
        {
            return;
        }
        return assign(table, last, value);
    };
    let at = match key {
        Some(name) => {
            if forbidden(name, original) {
                return;
            }
            let key = Key::of(name);
            table.position(&key).unwrap_or_else(|| {
                table.set(key, Val::Null);
                table.entries.len() - 1
            })
        }
        None => {
            if !table.push(Val::Null) {
                return;
            }
            table.entries.len() - 1
        }
    };
    let (key, old) = table.entries.remove(at);
    let mut child = match old {
        Val::Arr(child) => child,
        _ => Array::default(),
    };
    insert(&mut child, rest, last, value, original);
    table.entries.insert(at, (key, Val::Arr(child)));
}

/// Whether the brackets after `open` nest past `max_input_nesting_level`.
fn too_deep(var: &[u8], mut open: usize) -> bool {
    for _ in 0..MAX_NESTING {
        let rest = var.get(open..).unwrap_or_default();
        let Some(close) = rest.iter().position(|&b| b == b']') else {
            return false;
        };
        open += close + 1;
        if var.get(open) != Some(&b'[') {
            return false;
        }
    }
    true
}

/// The `plain_var` assignment: a push without a key.
fn assign(table: &mut Array, index: Option<Vec<u8>>, value: Val) {
    match index {
        Some(name) => table.set(Key::of(&name), value),
        None => {
            table.push(value);
        }
    }
}

/// `http_build_query( $data )` of strings and arrays: keys and values
/// through `urlencode()`, nested keys in encoded brackets, `&` between.
pub fn http_build_query(data: &Array) -> Vec<u8> {
    let mut out = Vec::new();
    build(data, None, &mut out);
    out
}

fn build(data: &Array, prefix: Option<&[u8]>, out: &mut Vec<u8>) {
    for (key, value) in &data.entries {
        let mut name = match prefix {
            Some(prefix) => {
                let mut name = prefix.to_vec();
                name.extend_from_slice(b"%5B");
                name.extend(urlencode(&key.bytes()));
                name.extend_from_slice(b"%5D");
                name
            }
            None => urlencode(&key.bytes()),
        };
        match value {
            Val::Arr(inner) => build(inner, Some(&name), out),
            Val::Null => {}
            Val::Str(text) => {
                if !out.is_empty() {
                    out.push(b'&');
                }
                name.push(b'=');
                out.extend(name);
                out.extend(urlencode(text));
            }
        }
    }
}

/// `mb_strtolower( $text, 'UTF-8' )`: Unicode's full lower case with the
/// final sigma rule; each maximal invalid sequence becomes `?`.
pub fn mb_strtolower(bytes: &[u8]) -> Vec<u8> {
    if bytes.is_ascii() {
        return bytes.to_ascii_lowercase();
    }
    let mut text = String::with_capacity(bytes.len());
    for chunk in bytes.utf8_chunks() {
        text.push_str(chunk.valid());
        if !chunk.invalid().is_empty() {
            text.push('?');
        }
    }
    text.to_lowercase().into_bytes()
}

#[cfg(test)]
mod tests;

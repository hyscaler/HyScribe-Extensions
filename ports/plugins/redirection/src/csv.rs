// SPDX-License-Identifier: AGPL-3.0-or-later

//! The CSV import as a dry run reads a file: `fgetcsv()`, `parse_row()` and
//! the separators `Csv::load()` tries. Nothing is saved here.

use alloc::vec::Vec;

use crate::php;

/// `fgetcsv()`'s line length: longer lines are read as several rows.
const LENGTH: usize = 5000;

/// `CsvSanitizer::ESCAPE_PREFIX`.
const PREFIX: &[u8] = b"[FORMULA] ";

/// A redirect read from a CSV row.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Item {
    /// The source URL.
    pub url: Vec<u8>,
    /// The target, `action_data`'s `url`.
    pub target: Vec<u8>,
    /// Whether the source is a regex.
    pub regex: bool,
    /// `error` for a code above 400 and below 500, else `url`.
    pub action_type: &'static str,
    /// The HTTP status.
    pub action_code: i64,
}

/// A file read line by line as a PHP stream reads it, lines ending at `\n`.
struct Lines<'a> {
    file: &'a [u8],
    at: usize,
}

impl Lines<'_> {
    /// `php_stream_get_line()`: at most `limit` bytes, none at the end.
    fn next(&mut self, limit: usize) -> Option<Vec<u8>> {
        let rest = self.file.get(self.at..).filter(|rest| !rest.is_empty())?;
        let line = rest
            .iter()
            .position(|&b| b == b'\n')
            .map_or(rest.len(), |at| at + 1);
        let line = rest.get(..line.min(limit)).unwrap_or_default();
        self.at += line.len();
        Some(line.to_vec())
    }
}

/// `mblen()` under glibc's `C.UTF-8`, PHP's locale: up to six bytes, none
/// for an invalid, overlong or surrogate sequence.
fn char_len(lead: u8, tail: &[u8]) -> Option<usize> {
    let (length, least, bits) = match lead {
        0x00..=0x7f => return Some(1),
        0xc0..=0xdf => (2, 0x80, lead & 0x1f),
        0xe0..=0xef => (3, 0x800, lead & 0x0f),
        0xf0..=0xf7 => (4, 0x1_0000, lead & 0x07),
        0xf8..=0xfb => (5, 0x20_0000, lead & 0x03),
        0xfc..=0xfd => (6, 0x400_0000, lead & 0x01),
        _ => return None,
    };
    let mut value = u32::from(bits);
    for &byte in tail.get(..length - 1)? {
        if byte & 0xc0 != 0x80 {
            return None;
        }
        value = (value << 6) + u32::from(byte & 0x3f);
    }
    (value >= least && !(0xd800..=0xdfff).contains(&value)).then_some(length)
}

/// `php_fgetcsv_lookup_trailing_spaces()`: one or two bytes off the end when
/// the last characters read are `\r\n`, `\n` or `\r`, invalid bytes skipped.
fn line_end(bytes: &[u8]) -> usize {
    let mut last = [0, 0];
    let mut at = 0;
    while let Some(&first) = bytes.get(at) {
        match char_len(first, bytes.get(at + 1..).unwrap_or_default()) {
            Some(length) => {
                last = [last[1], first];
                at += length;
            }
            None => at += 1,
        }
    }
    match last {
        [b'\r', b'\n'] => bytes.len() - 2,
        [_, b'\n' | b'\r'] => bytes.len() - 1,
        _ => bytes.len(),
    }
}

fn is_space(byte: u8) -> bool {
    matches!(byte, b' ' | b'\t' | b'\n' | b'\r' | 0x0b | 0x0c)
}

/// One `fgetcsv( $handle, 5000, $delimiter, '"', '' )`: none at the end of
/// the file, `[null]` (here one empty field) for a blank line.
fn row(lines: &mut Lines<'_>, delimiter: u8) -> Option<Vec<Vec<u8>>> {
    let mut buf = lines.next(LENGTH)?;
    let mut limit = line_end(&buf);
    // Bytes past the line read as the C string's terminating NUL.
    let at = |buf: &[u8], i: usize| buf.get(i).copied().unwrap_or(0);
    let mut values = Vec::new();
    let mut bptr = 0;
    // From `limit` on lie only line end bytes, invalid bytes and the NUL: no
    // quote, so the bounds checks before reading one are left out.
    loop {
        let mut tmp = bptr;
        while at(&buf, tmp) != delimiter && is_space(at(&buf, tmp)) {
            tmp += 1;
        }
        if at(&buf, tmp) == b'"' {
            bptr = tmp;
        }
        if values.is_empty() && bptr == limit {
            return Some(Vec::from([Vec::new()]));
        }
        let mut field = Vec::new();
        let mut hunk = bptr;
        let next = if at(&buf, bptr) == b'"' {
            bptr += 1;
            hunk = bptr;
            let mut closed = false;
            loop {
                if bptr != limit {
                    if closed {
                        if at(&buf, bptr) != b'"' {
                            field.extend(buf.get(hunk..bptr - 1).unwrap_or_default());
                            hunk = bptr;
                            break;
                        }
                        field.extend(buf.get(hunk..bptr).unwrap_or_default());
                        hunk = bptr + 1;
                        closed = false;
                    } else {
                        closed = at(&buf, bptr) == b'"';
                    }
                    bptr += 1;
                    continue;
                }
                if closed {
                    field.extend(buf.get(hunk..bptr - 1).unwrap_or_default());
                    hunk = bptr;
                    break;
                }
                // An open enclosure takes the line end and the next line.
                field.extend(buf.get(hunk..).unwrap_or_default());
                let Some(line) = lines.next(usize::MAX) else {
                    hunk = bptr;
                    break;
                };
                buf = line;
                limit = line_end(&buf);
                bptr = 0;
                hunk = 0;
            }
            while bptr < limit && at(&buf, bptr) != delimiter {
                bptr += 1;
            }
            field.extend(buf.get(hunk..bptr).unwrap_or_default());
            bptr < limit
        } else {
            while bptr < limit && at(&buf, bptr) != delimiter {
                bptr += 1;
            }
            field.extend(buf.get(hunk..bptr).unwrap_or_default());
            field.truncate(line_end(&field));
            bptr < limit
        };
        bptr += 1;
        values.push(field);
        if !next {
            return Some(values);
        }
    }
}

/// PHP's `trim()`.
fn trim(bytes: &[u8]) -> &[u8] {
    let blank = |b: &u8| matches!(b, b' ' | b'\t' | b'\n' | b'\r' | 0 | 0x0b);
    let start = bytes.iter().position(|b| !blank(b)).unwrap_or(bytes.len());
    let end = bytes
        .iter()
        .rposition(|b| !blank(b))
        .map_or(start, |at| at + 1);
    bytes.get(start..end).unwrap_or_default()
}

/// `CsvSanitizer::is_dangerous()`: the first byte past spaces and control
/// bytes starts a formula.
fn is_dangerous(value: &[u8]) -> bool {
    let Some(at) = value.iter().position(|&b| b > 31 && b != b' ') else {
        return false;
    };
    let rest = value.get(at..).unwrap_or_default();
    matches!(rest.first(), Some(b'=' | b'+' | b'-' | b'@'))
        || ["\u{ff1d}", "\u{ff0b}", "\u{ff0d}", "\u{ff20}"]
            .iter()
            .any(|prefix| rest.starts_with(prefix.as_bytes()))
}

/// `CsvSanitizer::unescape()`: the prefix export adds taken off.
fn unescape(value: &[u8]) -> &[u8] {
    match value.strip_prefix(PREFIX) {
        Some(rest) if rest.starts_with(PREFIX) || is_dangerous(rest) => rest,
        _ => value,
    }
}

fn normalize(value: &[u8]) -> Vec<u8> {
    trim(unescape(trim(value))).to_vec()
}

/// `get_status_header_desc()`'s codes.
const CODES: [u64; 61] = [
    100, 101, 102, 103, 200, 201, 202, 203, 204, 205, 206, 207, 226, 300, 301, 302, 303, 304, 305,
    306, 307, 308, 400, 401, 402, 403, 404, 405, 406, 407, 408, 409, 410, 411, 412, 413, 414, 415,
    416, 417, 418, 421, 422, 423, 424, 425, 426, 428, 429, 431, 451, 500, 501, 502, 503, 504, 505,
    506, 507, 510, 511,
];

/// `CsvParser::parse_row()`: none for a row of one field or the header.
pub fn parse_row(csv: &[Vec<u8>]) -> Option<Item> {
    let [source, target, rest @ ..] = csv else {
        return None;
    };
    let header = |value: &[u8], names: [&[u8]; 2]| {
        names.contains(&trim(value).to_ascii_lowercase().as_slice())
    };
    if header(source, [b"source", b"source url"]) && header(target, [b"target", b"target url"]) {
        return None;
    }
    let action_code = match rest.get(1) {
        Some(code) if CODES.contains(&php::intval(code).unsigned_abs()) => php::intval(code),
        _ => 301,
    };
    let url = normalize(source);
    let regex = match rest.first() {
        Some(regex) => php::intval(regex) == 1,
        None => url.iter().any(|b| b"()[]$^*".contains(b)),
    };
    Some(Item {
        target: normalize(target),
        url,
        regex,
        action_type: if action_code > 400 && action_code < 500 {
            "error"
        } else {
            "url"
        },
        action_code,
    })
}

/// `Csv::item_is_valid()`: a source, and a target that is not the source.
fn is_valid(item: &Item) -> bool {
    !item.url.is_empty() && item.target != item.url
}

/// The rows `fgetcsv()` reads from `file` with this delimiter.
pub fn rows(file: &[u8], delimiter: u8) -> Vec<Vec<Vec<u8>>> {
    let mut lines = Lines { file, at: 0 };
    core::iter::from_fn(|| row(&mut lines, delimiter)).collect()
}

/// `Csv::load()` in a dry run: the valid redirects of the first of `,`,
/// `;` and `|` that reads any.
pub fn import(file: &[u8]) -> Vec<Item> {
    b",;|"
        .iter()
        .map(|&delimiter| {
            let rows = rows(file, delimiter);
            rows.iter()
                .filter_map(|row| parse_row(row))
                .filter(is_valid)
                .collect::<Vec<_>>()
        })
        .find(|items| !items.is_empty())
        .unwrap_or_default()
}

#[cfg(test)]
mod tests;

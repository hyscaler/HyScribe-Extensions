// SPDX-License-Identifier: AGPL-3.0-or-later

//! What `Sanitizer::sanitize()` does to the raw bytes before libxml2 reads
//! them: PHP tags and DOCTYPEs stripped, then the encoding and attribute
//! count checks of `findProblemBeforeParsing()`.

use crate::Refusal;

/// `MAX_ATTRIBUTES_PER_ELEMENT`.
const MAX_ATTRIBUTES: usize = 4096;

/// `stripPhpTags()`: removes `<?php ... ?>` and `<?= ... ?>` blocks on one
/// line, including ones that removing another reveals.
pub(crate) fn strip_php_tags(dirty: &[u8]) -> Vec<u8> {
    if find_ci(dirty, b"<?php", 0).is_none() && find(dirty, b"<?=", 0).is_none() {
        return dirty.to_vec();
    }
    let mut buffer: Vec<u8> = Vec::with_capacity(dirty.len());
    let mut open: Option<(usize, usize)> = None;
    for &byte in dirty {
        buffer.push(byte);
        let size = buffer.len();
        if byte == b'\n' {
            open = None;
        } else if byte == b'>' {
            if let Some((at, content)) = open
                && size > content + 2
                && buffer.get(size - 2) == Some(&b'?')
            {
                buffer.truncate(at);
                open = None;
            }
        } else if open.is_none() {
            if (byte == b'p' || byte == b'P')
                && size >= 5
                && buffer
                    .get(size - 5..)
                    .is_some_and(|tail| tail.eq_ignore_ascii_case(b"<?php"))
            {
                open = Some((size - 5, size));
            } else if byte == b'=' && size >= 3 && buffer.get(size - 3..size - 1) == Some(b"<?") {
                open = Some((size - 3, size));
            }
        }
    }
    buffer
}

/// `removeDoctype()`: every DOCTYPE with its internal subset, or `None`
/// when one is left after removal (a nested DOCTYPE).
pub(crate) fn remove_doctype(dirty: &[u8]) -> Option<Vec<u8>> {
    let lower = dirty.to_ascii_lowercase();
    if find(&lower, b"<!doctype", 0).is_none() {
        return Some(dirty.to_vec());
    }
    let length = dirty.len();
    let mut output = Vec::with_capacity(length);
    let mut offset = 0;
    while let Some(start) = find(&lower, b"<!doctype", offset) {
        output.extend_from_slice(dirty.get(offset..start).unwrap_or_default());
        let mut i = start + 9;
        let mut depth = 0usize;
        while let Some(&byte) = dirty.get(i) {
            if byte == b'<' && dirty.get(i..i + 4) == Some(b"<!--") {
                i = find_end(dirty, b"-->", i + 4).unwrap_or(length);
                continue;
            }
            if byte == b'"' || byte == b'\'' {
                match find(dirty, &[byte], i + 1) {
                    Some(end) => i = end + 1,
                    None => i = length,
                }
                continue;
            }
            if byte == b'[' {
                depth += 1;
            } else if byte == b']' {
                depth = depth.saturating_sub(1);
            } else if byte == b'>' && depth == 0 {
                i += 1;
                break;
            }
            i += 1;
        }
        offset = i;
    }
    output.extend_from_slice(dirty.get(offset..).unwrap_or_default());
    find_ci(&output, b"<!doctype", 0)
        .is_none()
        .then_some(output)
}

/// `findProblemBeforeParsing()`, then the one refusal of this port's own:
/// documents in UTF-16 or UTF-32, which libxml2 would decode.
pub(crate) fn check(dirty: &[u8]) -> Result<(), Refusal> {
    let (text, decoded) = read_markup(dirty).ok_or(Refusal::Rejected)?;
    if decoded && has_internal_dtd_subset(&text) {
        return Err(Refusal::Rejected);
    }
    if has_element_with_too_many_attributes(&text) {
        return Err(Refusal::Rejected);
    }
    if decoded {
        return Err(Refusal::Unsupported("UTF-16 or UTF-32 document"));
    }
    Ok(())
}

/// `readMarkupBeforeParsing()`: the markup as ASCII bytes (other code units
/// as `x`), and whether it was decoded from UTF-16 or UTF-32; `None` for an
/// encoding whose markup cannot be checked.
fn read_markup(dirty: &[u8]) -> Option<(Vec<u8>, bool)> {
    const SIGNATURES: [(&[u8], usize, usize, bool); 8] = [
        (b"\x00\x00\xFE\xFF", 4, 4, true),
        (b"\xFF\xFE\x00\x00", 4, 4, false),
        (b"\xFE\xFF", 2, 2, true),
        (b"\xFF\xFE", 2, 2, false),
        (b"\x00\x00\x00\x3C", 0, 4, true),
        (b"\x3C\x00\x00\x00", 0, 4, false),
        (b"\x00\x3C\x00\x3F", 0, 2, true),
        (b"\x3C\x00\x3F\x00", 0, 2, false),
    ];
    let Some(&(_, start, unit, big_endian)) = SIGNATURES
        .iter()
        .find(|signature| dirty.starts_with(signature.0))
    else {
        if dirty.starts_with(b"\x4C\x6F\xA7\x94") {
            return None;
        }
        if let Some(declared) = declared_encoding(dirty)
            && !ascii_compatible(&declared)
        {
            return None;
        }
        return Some((dirty.to_vec(), false));
    };
    let text: Vec<u8> = dirty
        .get(start..)
        .unwrap_or_default()
        .chunks_exact(unit)
        .map(|bytes| {
            let value = if big_endian {
                bytes
                    .iter()
                    .fold(0u32, |value, &byte| (value << 8) + u32::from(byte))
            } else {
                bytes
                    .iter()
                    .rev()
                    .fold(0u32, |value, &byte| (value << 8) + u32::from(byte))
            };
            u8::try_from(value)
                .ok()
                .filter(|byte| *byte < 0x80)
                .unwrap_or(b'x')
        })
        .collect();
    if let Some(declared) = declared_encoding(&text)
        && !unicode_encoding(&declared)
    {
        return None;
    }
    Some((text, true))
}

/// `findDeclaredEncoding()`: the `encoding` of an XML declaration.
fn declared_encoding(markup: &[u8]) -> Option<Vec<u8>> {
    let trimmed = markup
        .iter()
        .position(|byte| !matches!(byte, 0xEF | 0xBB | 0xBF))
        .unwrap_or(markup.len());
    if !markup
        .get(trimmed..)
        .unwrap_or_default()
        .starts_with(b"<?xml")
    {
        return None;
    }
    let end = find(markup, b"?>", 0).unwrap_or(200);
    let declaration = markup.get(..end).unwrap_or(markup);
    let mut from = 0;
    while let Some(at) = find(declaration, b"encoding", from) {
        from = at + 1;
        if at
            .checked_sub(1)
            .is_some_and(|before| is_word(self::at(declaration, before)))
        {
            continue;
        }
        let mut i = skip_space(declaration, at + 8);
        if self::at(declaration, i) != b'=' {
            continue;
        }
        i = skip_space(declaration, i + 1);
        let quote = self::at(declaration, i);
        if quote != b'"' && quote != b'\'' {
            continue;
        }
        let value_start = i + 1;
        let value_end = value_start
            + declaration
                .get(value_start..)
                .unwrap_or_default()
                .iter()
                .take_while(|byte| **byte != b'"' && **byte != b'\'')
                .count();
        if self::at(declaration, value_end) == quote {
            return declaration.get(value_start..value_end).map(<[u8]>::to_vec);
        }
    }
    None
}

/// `isAsciiCompatibleEncoding()`.
fn ascii_compatible(encoding: &[u8]) -> bool {
    let name = whole(encoding);
    let digits = |rest: &[u8]| !rest.is_empty() && rest.iter().all(u8::is_ascii_digit);
    fn separator(rest: &[u8]) -> &[u8] {
        rest.strip_prefix(b"-")
            .or_else(|| rest.strip_prefix(b"_"))
            .unwrap_or(rest)
    }
    if let Some(rest) = name.strip_prefix(b"utf") {
        return rest == b"8" || rest == b"-8";
    }
    if name == b"ascii" || name == b"us-ascii" || name == b"sjis" || name == b"windows-31j" {
        return true;
    }
    if let Some(rest) = name.strip_prefix(b"iso") {
        let rest = separator(rest);
        if let Some(rest) = rest.strip_prefix(b"8859") {
            return digits(separator(rest));
        }
        if let Some(rest) = rest.strip_prefix(b"646") {
            return rest.iter().all(|byte| *byte == b'-' || is_word(*byte));
        }
        return false;
    }
    if let Some(rest) = name.strip_prefix(b"latin") {
        return digits(rest.strip_prefix(b"-").unwrap_or(rest));
    }
    if let Some(rest) = name.strip_prefix(b"l") {
        return rest.len() == 1 && digits(rest);
    }
    if let Some(rest) = name
        .strip_prefix(b"windows")
        .or_else(|| name.strip_prefix(b"cp"))
    {
        let rest = rest.strip_prefix(b"-").unwrap_or(rest);
        return matches!(rest, b"874" | b"932" | b"936" | b"949" | b"950")
            || (rest.len() == 4 && rest.starts_with(b"125") && digits(rest));
    }
    if let Some(rest) = name.strip_prefix(b"koi8") {
        return matches!(rest, b"r" | b"u" | b"-r" | b"-u");
    }
    if let Some(rest) = name.strip_prefix(b"shift") {
        return separator(rest) == b"jis";
    }
    if let Some(rest) = name.strip_prefix(b"euc") {
        return matches!(
            rest.strip_prefix(b"-").unwrap_or(rest),
            b"jp" | b"kr" | b"cn" | b"tw"
        );
    }
    if let Some(rest) = name.strip_prefix(b"tis") {
        return rest.strip_prefix(b"-").unwrap_or(rest) == b"620";
    }
    matches!(
        name.as_slice(),
        b"gb2312" | b"gbk" | b"gb18030" | b"big5" | b"big5-hkscs"
    )
}

/// The UTF-16 and UTF-32 names `readMarkupBeforeParsing()` accepts.
fn unicode_encoding(encoding: &[u8]) -> bool {
    let name = whole(encoding);
    if let Some(rest) = name.strip_prefix(b"utf") {
        let rest = rest.strip_prefix(b"-").unwrap_or(rest);
        let Some(rest) = rest
            .strip_prefix(b"16")
            .or_else(|| rest.strip_prefix(b"32"))
        else {
            return false;
        };
        return matches!(rest, b"" | b"be" | b"le");
    }
    if let Some(rest) = name.strip_prefix(b"ucs") {
        return matches!(rest.strip_prefix(b"-").unwrap_or(rest), b"2" | b"4");
    }
    matches!(name.as_slice(), b"iso-10646-ucs-2" | b"iso-10646-ucs-4")
}

/// An encoding name lower-cased, less the one line break PCRE's `$` allows
/// before the end.
fn whole(encoding: &[u8]) -> Vec<u8> {
    encoding
        .strip_suffix(b"\n")
        .unwrap_or(encoding)
        .to_ascii_lowercase()
}

/// `hasInternalDtdSubset()`, also true where its next `strpos()` would
/// throw for an offset past the end, which fails the upload in PHP.
fn has_internal_dtd_subset(markup: &[u8]) -> bool {
    let lower = markup.to_ascii_lowercase();
    let length = markup.len();
    let mut offset = 0;
    while let Some(start) = find(&lower, b"<!doctype", offset) {
        let mut i = start + 9;
        loop {
            i += cspan(markup, i, b"\"'[>");
            match at(markup, i) {
                _ if i >= length => break,
                b'[' => return true,
                b'>' => break,
                quote => match find_end(markup, &[quote], i + 1) {
                    Some(close) => i = close,
                    None => return false,
                },
            }
        }
        if i >= length {
            return true;
        }
        offset = i;
    }
    false
}

/// `hasElementWithTooManyAttributes()`: an element with more than 4096
/// `=` outside quotes, or a tag left open at the end, where PHP's next
/// `strpos()` throws.
fn has_element_with_too_many_attributes(markup: &[u8]) -> bool {
    let length = markup.len();
    let mut offset = 0;
    while let Some(start) = find(markup, b"<", offset) {
        let next = start + 1;
        let skip_to: Option<&[u8]> = if markup.get(next..next + 3) == Some(b"!--") {
            Some(b"-->")
        } else if markup.get(next..next + 8) == Some(b"![CDATA[") {
            Some(b"]]>")
        } else if at(markup, next) == b'?' {
            Some(b"?>")
        } else if matches!(at(markup, next), b'!' | b'/') {
            Some(b">")
        } else {
            None
        };
        if let Some(skip_to) = skip_to {
            match find_end(markup, skip_to, next) {
                Some(end) => offset = end,
                None => return false,
            }
            continue;
        }
        let mut attributes = 0;
        let mut i = next;
        loop {
            i += cspan(markup, i, b"\"'=>");
            match at(markup, i) {
                _ if i >= length => break,
                b'>' => break,
                b'=' => {
                    attributes += 1;
                    if attributes > MAX_ATTRIBUTES {
                        return true;
                    }
                    i += 1;
                }
                quote => match find_end(markup, &[quote], i + 1) {
                    Some(close) => i = close,
                    None => return false,
                },
            }
        }
        if i >= length {
            return true;
        }
        offset = i;
    }
    false
}

/// PHP's `trim()` left nothing.
pub(crate) fn is_blank(bytes: &[u8]) -> bool {
    bytes
        .iter()
        .all(|byte| matches!(byte, b' ' | b'\t' | b'\n' | b'\r' | b'\0' | 0x0B))
}

fn at(bytes: &[u8], i: usize) -> u8 {
    bytes.get(i).copied().unwrap_or(0)
}

fn is_word(byte: u8) -> bool {
    byte.is_ascii_alphanumeric() || byte == b'_'
}

fn skip_space(bytes: &[u8], mut i: usize) -> usize {
    while matches!(at(bytes, i), b' ' | b'\t' | b'\n' | 0x0B | 0x0C | b'\r') {
        i += 1;
    }
    i
}

/// `strcspn()` from `from`.
fn cspan(bytes: &[u8], from: usize, stop: &[u8]) -> usize {
    bytes
        .get(from..)
        .unwrap_or_default()
        .iter()
        .take_while(|byte| !stop.contains(byte))
        .count()
}

/// `strpos()` from `from`.
pub(crate) fn find(haystack: &[u8], needle: &[u8], from: usize) -> Option<usize> {
    haystack
        .get(from..)
        .and_then(|rest| {
            rest.windows(needle.len())
                .position(|window| window == needle)
        })
        .map(|at| at + from)
}

/// The position just past `needle`'s first match from `from`.
fn find_end(haystack: &[u8], needle: &[u8], from: usize) -> Option<usize> {
    find(haystack, needle, from).map(|at| at + needle.len())
}

/// `stripos()` from `from`, ASCII case folded.
pub(crate) fn find_ci(haystack: &[u8], needle: &[u8], from: usize) -> Option<usize> {
    haystack
        .get(from..)
        .and_then(|rest| {
            rest.windows(needle.len())
                .position(|window| window.eq_ignore_ascii_case(needle))
        })
        .map(|at| at + from)
}

#[cfg(test)]
mod tests;

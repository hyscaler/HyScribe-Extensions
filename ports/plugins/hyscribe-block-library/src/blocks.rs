// SPDX-License-Identifier: AGPL-3.0-or-later

//! `parse_blocks()` as `WP_Block_Parser` reads a post's content: the block
//! comment delimiters tokenized as its one regular expression matches them,
//! and the tree built the way its `proceed()` builds it. Only what the
//! stylesheets need is kept: each named block's name, attributes and inner
//! blocks (the HTML between them and the freeform blocks are left out).

use alloc::string::String;
use alloc::vec::Vec;

use serde_json::{Map, Value};

use crate::php::Refused;

/// A block with a name, as `parse_blocks()` gives it.
#[derive(Clone, Debug, PartialEq)]
pub struct Block {
    /// `blockName`, with `core/` for a name without a namespace.
    pub name: String,
    /// `attrs`: a JSON object, `None` where `json_decode()` gave `null`.
    pub attrs: Option<Value>,
    /// `innerBlocks`.
    pub inner: Vec<Block>,
}

/// What the tokenizer found at a delimiter.
enum Token {
    /// `<!-- wp:name {...} /-->`.
    Void(Block),
    /// `<!-- wp:name {...} -->`.
    Opener(Block),
    /// `<!-- /wp:name -->`.
    Closer,
}

/// PCRE's `[ \t\f\r\n]`.
fn is_space(b: u8) -> bool {
    matches!(b, b' ' | b'\t' | 0x0c | b'\r' | b'\n')
}

/// The position after the white space that starts at `at`, if any is there.
fn spaces(bytes: &[u8], at: usize) -> Option<usize> {
    let run = bytes
        .get(at..)
        .unwrap_or_default()
        .iter()
        .take_while(|b| is_space(**b))
        .count();
    (run > 0).then_some(at + run)
}

/// `[a-z][a-z0-9_-]*` from `at`: where it ends.
fn word(bytes: &[u8], at: usize) -> Option<usize> {
    if !bytes.get(at).is_some_and(u8::is_ascii_lowercase) {
        return None;
    }
    let rest = bytes.get(at + 1..).unwrap_or_default();
    let more = rest
        .iter()
        .take_while(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || matches!(b, b'_' | b'-'))
        .count();
    Some(at + 1 + more)
}

/// The end of the attributes that start with `{` at `at`: the first `}`
/// followed by white space and `-->` or `/-->`, with where that white space
/// ends. The pattern's possessive group stops there, so once a search finds
/// none (`gave_up` is set) no later one can, and the span is not searched again.
fn attrs_end(bytes: &[u8], at: usize, gave_up: &mut bool) -> Option<(usize, usize)> {
    if *gave_up {
        return None;
    }
    let found = bytes.iter().enumerate().skip(at).find_map(|(i, byte)| {
        if *byte != b'}' {
            return None;
        }
        let after = spaces(bytes, i + 1)?;
        let rest = bytes.get(after..).unwrap_or_default();
        (rest.starts_with(b"-->") || rest.starts_with(b"/-->")).then_some((i, after))
    });
    *gave_up = found.is_none();
    found
}

/// One delimiter at `at`, with where it ends.
fn delimiter(bytes: &[u8], at: usize, gave_up: &mut bool) -> Option<(Token, usize)> {
    let mut i = at + 4;
    i = spaces(bytes, i)?;
    let closer = bytes.get(i) == Some(&b'/');
    if closer {
        i += 1;
    }
    if !bytes.get(i..).is_some_and(|rest| rest.starts_with(b"wp:")) {
        return None;
    }
    i += 3;
    let first = word(bytes, i)?;
    let (namespace, name_at) = if bytes.get(first) == Some(&b'/') {
        (bytes.get(i..=first).unwrap_or_default(), first + 1)
    } else {
        (b"core/".as_slice(), i)
    };
    let name_end = word(bytes, name_at)?;
    let name = [namespace, bytes.get(name_at..name_end).unwrap_or_default()].concat();
    i = spaces(bytes, name_end)?;
    let mut attrs = None;
    if bytes.get(i) == Some(&b'{')
        && let Some((end, after)) = attrs_end(bytes, i, gave_up)
    {
        let json = core::str::from_utf8(bytes.get(i..=end).unwrap_or_default());
        attrs = Some(serde_json::from_str::<Value>(json.unwrap_or_default()).ok());
        i = after;
    }
    let void = bytes.get(i) == Some(&b'/');
    if void {
        i += 1;
    }
    if !bytes.get(i..).is_some_and(|rest| rest.starts_with(b"-->")) {
        return None;
    }
    let end = i + 3;
    let name = String::from_utf8_lossy(&name).into_owned();
    let block = Block {
        name,
        attrs: attrs.unwrap_or_else(|| Some(Value::Object(Map::new()))),
        inner: Vec::new(),
    };
    let token = if void {
        Token::Void(block)
    } else if closer {
        Token::Closer
    } else {
        Token::Opener(block)
    };
    Some((token, end))
}

/// The next delimiter at or after `from`, with where it ends. `gave_up` is
/// set once attributes were found that never close.
fn next_token(bytes: &[u8], from: usize, gave_up: &mut bool) -> Option<(Token, usize)> {
    bytes
        .windows(4)
        .enumerate()
        .skip(from)
        .filter(|(_, window)| *window == b"<!--")
        .find_map(|(start, _)| delimiter(bytes, start, gave_up))
}

/// The deepest nesting a page may have before the port refuses it.
const DEPTH: usize = 64;

/// `parse_blocks( $content )`: the top level's named blocks, in order.
pub fn parse(content: &str) -> Result<Vec<Block>, Refused> {
    let bytes = content.as_bytes();
    let mut output = Vec::new();
    let mut stack: Vec<Block> = Vec::new();
    let mut offset = 0;
    let mut gave_up = false;
    while let Some((token, end)) = next_token(bytes, offset, &mut gave_up) {
        offset = end;
        match token {
            Token::Void(block) => match stack.last_mut() {
                Some(parent) => parent.inner.push(block),
                None => output.push(block),
            },
            Token::Opener(block) => {
                if stack.len() >= DEPTH {
                    return Err(Refused::new("blocks nested past the port's depth"));
                }
                stack.push(block);
            }
            Token::Closer => {
                let Some(top) = stack.pop() else {
                    return Ok(output);
                };
                match stack.last_mut() {
                    Some(parent) => parent.inner.push(top),
                    None => output.push(top),
                }
            }
        }
    }
    while let Some(top) = stack.pop() {
        output.push(top);
    }
    Ok(output)
}

#[cfg(test)]
mod tests;

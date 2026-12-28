// SPDX-License-Identifier: AGPL-3.0-or-later

//! The elements at the top of rendered content, each a block's markup.

use alloc::vec::Vec;

/// The elements that never close.
const VOID: [&str; 8] = [
    "br", "hr", "img", "input", "source", "track", "wbr", "embed",
];

/// The elements of `html` that no other holds, each from its tag to the one
/// that closes it; what never closes is left out with all after it.
pub(crate) fn roots(html: &str) -> Vec<&str> {
    let mut roots = Vec::new();
    let (mut depth, mut start, mut at) = (0_usize, 0, 0);
    while let Some((tag, begins, ends)) = next_tag(html, at) {
        at = ends;
        let closing = tag.starts_with('/');
        if closing && depth == 0 {
            continue;
        }
        if closing {
            depth -= 1;
        }
        if !closing && depth == 0 {
            start = begins;
        }
        let void = tag.ends_with('/') || VOID.contains(&name(tag));
        if !closing && !void {
            depth += 1;
        }
        if depth == 0 {
            roots.extend(html.get(start..ends));
        }
    }
    roots
}

/// The next tag of `html` after `at`, without its brackets, and where it
/// begins and ends; comments are passed over.
fn next_tag(html: &str, mut at: usize) -> Option<(&str, usize, usize)> {
    loop {
        let ahead = html.get(at..).unwrap_or_default();
        let (before, rest) = ahead.split_once('<')?;
        let begins = at + before.len();
        if let Some(comment) = rest.strip_prefix("!--") {
            at = begins + 4 + comment.find("-->")? + 3;
            continue;
        }
        let length = tag_length(rest)?;
        let (tag, _) = rest.split_at(length);
        return Some((tag, begins, begins + length + 2));
    }
}

/// Where the tag `rest` starts with ends: at the first `>` out of quotes.
fn tag_length(rest: &str) -> Option<usize> {
    let mut quote = None;
    rest.char_indices().find_map(|(at, c)| {
        match (quote, c) {
            (None, '>') => return Some(at),
            (None, '"' | '\'') => quote = Some(c),
            (Some(open), c) if open == c => quote = None,
            _ => {}
        }
        None
    })
}

/// A tag's name.
fn name(tag: &str) -> &str {
    tag.split([' ', '\t', '\n', '/']).next().unwrap_or_default()
}

/// Whether the element `root` is the core block `block`: a paragraph by its
/// tag, any other by its class, an embed also by its provider's.
pub(crate) fn is_block(root: &str, block: &str) -> bool {
    let tag = next_tag(root, 0).map_or("", |(tag, ..)| tag);
    if block == "paragraph" {
        return name(tag) == "p";
    }
    tag.split(['"', ' ']).any(|class| {
        let rest = class.strip_prefix("wp-block-");
        rest.and_then(|rest| rest.strip_prefix(block))
            .is_some_and(|rest| rest.is_empty() || block == "embed")
    })
}

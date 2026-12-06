// SPDX-License-Identifier: AGPL-3.0-or-later

//! The block parser against `WP_Block_Parser`'s way of reading comments.

use serde_json::json;

use super::*;

fn names(blocks: &[Block]) -> Vec<&str> {
    blocks.iter().map(|b| b.name.as_str()).collect()
}

#[test]
fn a_block_has_its_name_attributes_and_inner_blocks() {
    let blocks =
        parse("<!-- wp:a/b {\"x\":1} --><!-- wp:c --><!-- wp:d /--><!-- /wp:c --><!-- /wp:a/b -->")
            .unwrap();
    assert_eq!(names(&blocks), ["a/b"]);
    assert_eq!(blocks[0].attrs, Some(json!({"x": 1})));
    assert_eq!(names(&blocks[0].inner), ["core/c"]);
    assert_eq!(blocks[0].inner[0].attrs, Some(json!({})));
    assert_eq!(names(&blocks[0].inner[0].inner), ["core/d"]);
}

#[test]
fn freeform_text_and_other_comments_are_not_blocks() {
    assert!(parse("").unwrap().is_empty());
    assert!(
        parse("plain <!-- a comment --> text <!--")
            .unwrap()
            .is_empty()
    );
    assert!(parse("<!--wp:a-->").unwrap().is_empty());
    assert!(parse("<!-- wp:A -->").unwrap().is_empty());
    assert!(parse("<!-- wp:-a -->").unwrap().is_empty());
    assert!(parse("<!-- wp:a/ -->").unwrap().is_empty());
    assert!(parse("<!-- wp:a/B -->").unwrap().is_empty());
    assert!(parse("<!-- wp:a").unwrap().is_empty());
    assert!(parse("<!-- wp:a x -->").unwrap().is_empty());
    assert!(parse("<!-- w:a -->").unwrap().is_empty());
    assert!(parse("<!-- /").unwrap().is_empty());
    assert!(parse("<!-- ").unwrap().is_empty());
    assert!(parse("<!-- \u{e9}wp:a -->").unwrap().is_empty());
}

#[test]
fn white_space_is_the_pattern_s() {
    let blocks = parse("<!--\t\n wp:a\n\t{\"x\":2}\r\n/-->").unwrap();
    assert_eq!(blocks[0].attrs, Some(json!({"x": 2})));
    assert!(parse("<!-- wp:a{\"x\":2} -->").unwrap().is_empty());
    assert!(parse("<!-- wp:a {\"x\":2}-->").unwrap().is_empty());
    assert_eq!(parse("<!-- wp:a {\"x\":2} /-->").unwrap().len(), 1);
}

#[test]
fn attributes_end_at_the_first_brace_before_a_closing_comment() {
    let blocks = parse("<!-- wp:a {\"s\":\"}} -->\"} -->").unwrap();
    assert_eq!(blocks[0].attrs, None);
    let blocks = parse("<!-- wp:a {\"s\":\"a}b\"} -->").unwrap();
    assert_eq!(blocks[0].attrs, Some(json!({"s": "a}b"})));
    let blocks = parse("<!-- wp:a {\"o\":{\"p\":1}} -->").unwrap();
    assert_eq!(blocks[0].attrs, Some(json!({"o": {"p": 1}})));
}

#[test]
fn attributes_that_never_close_make_no_block() {
    assert!(parse("<!-- wp:a {\"x\":1 -->").unwrap().is_empty());
    assert!(parse("<!-- wp:a {\"x\":1} nope -->").unwrap().is_empty());
    let text = "<!-- wp:a {\"x\":1 -->".repeat(50) + "<!-- wp:b -->";
    let blocks = parse(&text).unwrap();
    assert_eq!(names(&blocks), ["core/b"]);
}

#[test]
fn invalid_json_is_null_attributes() {
    let blocks = parse("<!-- wp:a {\"x\":} -->").unwrap();
    assert_eq!(blocks[0].attrs, None);
    let blocks = parse("<!-- wp:a {} /-->").unwrap();
    assert_eq!(blocks[0].attrs, Some(json!({})));
}

#[test]
fn closers_pop_whatever_is_open() {
    let blocks = parse("<!-- wp:a --><!-- wp:b --><!-- /wp:a --><!-- /wp:b -->").unwrap();
    assert_eq!(names(&blocks), ["core/a"]);
    assert_eq!(names(&blocks[0].inner), ["core/b"]);
}

#[test]
fn a_closer_with_nothing_open_ends_the_parse() {
    let blocks = parse("<!-- wp:a /--><!-- /wp:x --><!-- wp:b /-->").unwrap();
    assert_eq!(names(&blocks), ["core/a"]);
}

#[test]
fn blocks_left_open_are_each_a_top_level_block_innermost_first() {
    let blocks = parse("<!-- wp:a --><!-- wp:b --><!-- wp:c /--><!-- wp:d -->").unwrap();
    assert_eq!(names(&blocks), ["core/d", "core/b", "core/a"]);
    assert!(
        blocks
            .iter()
            .all(|b| b.inner.is_empty() || b.name == "core/b")
    );
    assert_eq!(names(&blocks[1].inner), ["core/c"]);
    let one = parse("<!-- wp:a -->").unwrap();
    assert_eq!(names(&one), ["core/a"]);
}

#[test]
fn nesting_past_the_depth_is_refused() {
    let deep = "<!-- wp:a -->".repeat(DEPTH);
    assert_eq!(parse(&deep).unwrap().len(), DEPTH);
    let deeper = "<!-- wp:a -->".repeat(DEPTH + 1);
    assert!(parse(&deeper).is_err());
}

#[test]
fn a_comment_is_found_after_text_that_looks_like_one() {
    let blocks = parse("<!-<!--<!-- wp:a -->").unwrap();
    assert_eq!(names(&blocks), ["core/a"]);
}

#[test]
fn a_delimiter_ends_after_its_arrow() {
    let mut gave_up = false;
    for text in ["<!-- wp:a -->", "<!-- wp:a /-->", "<!-- wp:a {\"k\":1} -->"] {
        let found = delimiter(text.as_bytes(), 0, &mut gave_up).unwrap();
        assert_eq!(found.1, text.len(), "{text}");
    }
    let text = "<!-- wp:a {\"k\":1}   /-->x";
    let (_, end) = delimiter(text.as_bytes(), 0, &mut gave_up).unwrap();
    assert_eq!(text.get(end..), Some("x"));
    assert!(!gave_up);
}

#[test]
fn attributes_end_at_the_first_closing_brace_before_an_arrow() {
    let mut gave_up = false;
    let text = b"{\"a\":{\"b\":1} }  --> {\"c\":1} -->";
    assert_eq!(attrs_end(text, 0, &mut gave_up), Some((13, 16)));
    assert_eq!(attrs_end(b"{\"a\":1}", 0, &mut gave_up), None);
    assert!(gave_up);
    assert_eq!(attrs_end(text, 0, &mut gave_up), None);
}

#[test]
fn a_delimiter_search_starts_at_the_position_given() {
    let text = "<!-- wp:a /--><!-- wp:b /-->";
    let mut gave_up = false;
    let (token, end) = next_token(text.as_bytes(), 1, &mut gave_up).unwrap();
    assert!(matches!(token, Token::Void(b) if b.name == "core/b"));
    assert_eq!(end, text.len());
}

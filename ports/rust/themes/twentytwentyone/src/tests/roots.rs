// SPDX-License-Identifier: AGPL-3.0-or-later

//! The elements at the top of rendered content, and the members of the
//! host's JSON.

use hyscribe_sdk::Value;

use crate::members::{lists, member, number, number_of, with_member};
use crate::templates::first::{is_block, roots};

#[test]
fn the_roots_are_the_elements_no_other_holds() {
    let content = "text<p>a <b>b</b><br>c</p>\n<!-- <p>no</p> --><hr/>x</i>\
        <div title=\"a > b\" lang='>'><div>in</div><img src=x></div><p>left open";
    assert_eq!(
        roots(content),
        [
            "<p>a <b>b</b><br>c</p>",
            "<hr/>",
            "<div title=\"a > b\" lang='>'><div>in</div><img src=x></div>"
        ]
    );
    assert_eq!(roots("<!-- a <b --><i>x</i>"), ["<i>x</i>"]);
    for broken in [
        "",
        "no tag",
        "<p",
        "<p title=\"never closed>",
        "<!-- <p>a</p>",
    ] {
        assert!(roots(broken).is_empty(), "{broken}");
    }
    assert_eq!(roots("é<p title='é'>é</p>é"), ["<p title='é'>é</p>"]);
}

#[test]
fn a_block_is_known_by_its_tag_or_its_class() {
    let figure = "<figure class=\"alignwide wp-block-image size-full\"><p>x</p></figure>";
    assert!(is_block(figure, "image"));
    assert!(!is_block(figure, "paragraph") && !is_block(figure, "imag"));
    assert!(is_block("<p>x</p>", "paragraph") && is_block("<p\nid=1>x</p>", "paragraph"));
    assert!(!is_block("<pre class=\"wp-block-code\">", "paragraph"));
    // The class of the tag itself, and an embed's by its start.
    assert!(!is_block(
        "<div><p class=\"wp-block-image\"></p></div>",
        "image"
    ));
    assert!(is_block(
        "<figure class=\"wp-block-embed-youtube\">",
        "embed"
    ));
    assert!(!is_block("<div class=\"wp-block-image-x\">", "image"));
    assert!(!is_block("", "image"));
}

#[test]
fn a_member_is_read_and_replaced_as_json() {
    let json = r#"{"a":"x\"\\\/\n\r\t\u00e9\ud83d\ude00","n":12,"s":"34","e":""}"#;
    assert_eq!(member(json, "a"), "x\"\\/\n\r\té\u{1f600}");
    assert_eq!(
        (member(json, "e"), member(json, "z")),
        ("".into(), "".into())
    );
    assert_eq!(member(r#"{"a":"cut\"#, "a"), "cut\\");
    assert_eq!(
        with_member(r#"{"a":"1","b":"2","c":"3"}"#, "b", "new \"2\""),
        r#"{"a":"1","b":"new \"2\"","c":"3"}"#
    );
    assert_eq!(
        with_member(r#"{"a":"1"}"#, "b", "2"),
        r#"{"a":"1","b":"2"}"#
    );
    assert_eq!(with_member("{}", "b", "2"), r#"{"b":"2"}"#);
    assert_eq!(with_member("[]", "b", "2"), r#"{"b":"2"}"#);
    assert_eq!((number(json, "n"), number(json, "s")), (12, 34));
    assert_eq!((number(json, "z"), number(r#"{"n":-1}"#, "n")), (0, 0));
    assert!(lists("[4,15]", 15) && lists(r#"{"0":"4"}"#, 4));
    assert!(!lists("[4,15]", 5) && !lists("[]", 0));
    let numbers = [Value::Int(3), Value::Text("4".into()), Value::Null];
    assert_eq!(numbers.map(|value| number_of(&value)), [3, 4, 0]);
}

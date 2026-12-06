// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json;
use crate::tests::TestWp;

#[test]
fn custom_attributes_are_parsed_as_elementor_does() {
    let parsed = custom_attributes(
        "Data-A|1,ONCLICK|x,href|y,***|z,a b|c, rel| r ,no-value,7|n,data-a|2,%x!|w",
    );
    assert_eq!(
        json::encode(&parsed).unwrap(),
        r#"{"data-a":"2","a":"c","rel":"r","no-value":"","7":"n","x":"w"}"#
    );
}

#[test]
fn links_print_their_attributes_in_order() {
    let mut attributes = Attributes::default();
    let url = json::decode(r#"{"url":"https://x.test/?a=1&b","is_external":"on","nofollow":"on","custom_attributes":"target|_self,3|three"}"#).unwrap();
    attributes.link(&url, &TestWp).unwrap();
    assert_eq!(
        attributes.render(&TestWp),
        r#"href="https://x.test/?a=1&#038;b" target="_self" rel="nofollow" 0="three""#
    );
    let mut none = Attributes::default();
    none.link(&json::decode(r#"{"url":""}"#).unwrap(), &TestWp)
        .unwrap();
    assert_eq!(none, Attributes::default());
    let bad = json::decode(r#"{"url":"x","custom_attributes":["a"]}"#).unwrap();
    assert_eq!(
        Attributes::default().link(&bad, &TestWp).unwrap_err().0,
        "custom link attributes that are not text"
    );
}

#[test]
fn values_join_and_tags_validate() {
    let mut attributes = Attributes::default();
    attributes.add("class", ["a", "b"]);
    attributes.add("id", ["\"x\""]);
    attributes.add("class", ["c"]);
    attributes.add::<&str>("data-e", []);
    assert_eq!(
        attributes.render(&TestWp),
        r#"class="a b c" id="&quot;x&quot;" data-e="""#
    );
    for (tag, valid) in [
        ("H2", "H2"),
        ("section", "section"),
        ("blink", "div"),
        ("", "div"),
        ("0", "div"),
        ("script", "div"),
    ] {
        assert_eq!(html_tag(&Value::from(tag)), valid);
    }
    assert_eq!(html_tag(&Value::Null), "div");
}

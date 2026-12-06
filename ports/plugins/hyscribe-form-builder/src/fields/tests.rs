// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the port leaves out of a field; what it prints is the golden's.

use super::*;

fn render_json(json: &str) -> Option<String> {
    let ctx = Ctx {
        form: "1".into(),
        modern: false,
    };
    render(&ctx, &Json::parse(json).unwrap())
}

#[test]
fn plain_text_has_nothing_to_rewrite() {
    assert!(plain("Hello world"));
    for text in ["a<b", "a>b", "a&b", "{a}", "[a]", "a\\b"] {
        assert!(!plain(text), "{text}");
    }
}

#[test]
fn a_field_with_a_feature_the_port_lacks_is_left_out() {
    let choice = r#""choices":{"1":{"label":"A","value":""}}"#;
    for json in [
        r#"{"id":"1","type":"payment-single"}"#.to_string(),
        r#"{"id":"1","type":"email","filter_type":"allowlist"}"#.to_string(),
        format!(r#"{{"id":"1","type":"select",{choice},"dynamic_choices":"post_type"}}"#),
        format!(r#"{{"id":"1","type":"radio",{choice},"choices_images":"1"}}"#),
        format!(r#"{{"id":"1","type":"radio",{choice},"choices_icons":"1"}}"#),
        format!(r#"{{"id":"1","type":"checkbox",{choice},"disclaimer_format":"1"}}"#),
        r#"{"id":"1","type":"radio","choices":{"1":{"label":"A","other":"1"}}}"#.to_string(),
        r#"{"id":"1","type":"radio","choices":{"1":{"label":"<b>A</b>"}}}"#.to_string(),
        r#"{"id":"1","type":"radio","choices":{"x":{"label":"A"}}}"#.to_string(),
        r#"{"id":"1","type":"textarea","default_value":"&eacute;"}"#.to_string(),
        r#"{"id":"1","type":"number-slider","value_display":"a \"q\" {value}"}"#.to_string(),
        r#"{"id":"1","type":"number-slider","value_display":"<b>{value}</b>"}"#.to_string(),
        r#"{"id":"1","type":"name","format":"first-middle-last","middle_default":"{x}"}"#
            .to_string(),
        r#"{"id":"1","type":"name","format":"first-last","last_default":"{x}"}"#.to_string(),
    ] {
        assert_eq!(render_json(&json), None, "{json}");
    }
    for kind in ["text", "textarea", "email", "number", "number-slider"] {
        let json = format!(r#"{{"id":"1","type":"{kind}","default_value":"{{field_id}}"}}"#);
        assert_eq!(render_json(&json), None, "{kind}");
    }
    for part in ["simple", "first"] {
        let format = if part == "simple" {
            "simple"
        } else {
            "first-last"
        };
        let json =
            format!(r#"{{"id":"1","type":"name","format":"{format}","{part}_default":"{{x}}"}}"#);
        assert_eq!(render_json(&json), None, "{part}");
    }
    assert!(render_json(r#"{"id":"1","type":"text","label":"L"}"#).is_some());
}

#[test]
fn a_description_that_kses_would_rewrite_is_left_out() {
    let out = render_json(r#"{"id":"1","type":"text","description":"a & b"}"#).unwrap();
    assert!(!out.contains("description"));
}

// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin against the SDK's test host.

use hyscribe_sdk::test::Host;

use super::*;

/// A golden's hex field as text.
pub(crate) fn unhex(hex: &str) -> String {
    let bytes: Vec<u8> = (0..hex.len() / 2)
        .map(|at| u8::from_str_radix(hex.get(at * 2..at * 2 + 2).unwrap(), 16).unwrap())
        .collect();
    String::from_utf8(bytes).unwrap()
}

/// PHP's form-tag types and their features, `reference/types-golden.php`.
const TYPES_GOLDEN: &str = include_str!("../tests/golden/types.tsv");

#[test]
fn init_registers_the_post_type_and_shortcode() {
    let host = Host::<ContactForm7>::new();
    host.init().unwrap();
    host.state(|state| {
        let (name, args) = &state.post_types[0];
        assert_eq!(name, "wpcf7_contact_form");
        let args: serde_json::Value = serde_json::from_str(args).unwrap();
        assert_eq!(args["labels"]["singular_name"], "Contact Form");
        assert_eq!(
            args["capabilities"]["read_private_posts"],
            "wpcf7_edit_contact_forms"
        );
        assert_eq!(args["public"], false);
        assert_eq!(
            state.shortcodes,
            [("contact-form-7".into(), Cb::Shortcode as u32)]
        );
        let route = &state.routes[0];
        let path = (route.namespace.as_str(), route.path.as_str());
        assert_eq!(
            path,
            ("contact-form-7/v1", "/contact-forms/(?P<id>\\d+)/feedback")
        );
        assert_eq!(route.methods, ["POST"]);
        assert_eq!(
            (route.callback, route.permission),
            (Cb::Feedback as u32, Cb::Anyone as u32)
        );
    });
    assert_eq!((host.activate(), host.deactivate()), (Ok(()), Ok(())));
    let host = Host::<ContactForm7>::new();
    host.state(|state| state.fails.insert("shortcodes.add"));
    let failed = "SdkError::Failed(\"shortcodes.add failed in the test host\")";
    assert_eq!(host.init(), Err(failed.into()));
    assert!(ContactForm7::invoke(99, Vec::new()).is_err());
}

#[test]
fn types_are_php_s() {
    let lines: Vec<&str> = TYPES_GOLDEN.lines().collect();
    assert_eq!(lines.len(), form_tag::TYPES.len());
    for (line, (kind, features)) in lines.iter().zip(form_tag::TYPES) {
        let (name, php) = line.split_once('\t').unwrap();
        assert_eq!(name, kind);
        let php: Vec<&str> = php.split(',').collect();
        let block = php.contains(&"display-block") || php.contains(&"display-hidden");
        let expected = [
            (form_tag::Feature::NameAttr, php.contains(&"name-attr")),
            (form_tag::Feature::Block, block),
            (form_tag::Feature::Singular, php.contains(&"singular")),
        ];
        for (feature, has) in expected {
            assert_eq!(features.contains(&feature), has, "{kind} {feature:?}");
            assert_eq!(form_tag::supports(kind, feature), has);
        }
    }
    assert!(!form_tag::supports("unknown", form_tag::Feature::NameAttr));
}

fn shortcode_with(atts: &str) -> Answer {
    let given = if atts.is_empty() {
        Value::Text(String::new())
    } else {
        Value::Json(atts.into())
    };
    ContactForm7::invoke(
        Cb::Shortcode as u32,
        vec![given, Value::Null, "contact-form-7".into()],
    )
}

#[test]
fn shortcodes_look_the_form_up() {
    let host = Host::<ContactForm7>::new();
    let missing = "<p class=\"wpcf7-contact-form-not-found\"><strong>Error:</strong> Contact form not found.</p>";
    assert_eq!(shortcode_with(""), Ok(Value::Text(missing.into())));
    assert_eq!(
        shortcode_with(r#"{"id":" 12x ","title":"none"}"#),
        Ok(Value::Text(missing.into()))
    );
    host.state(|state| {
        state.posts = vec![hyscribe_sdk::query::Post {
            id: 12,
            post_type: "wpcf7_contact_form".into(),
            ..Default::default()
        }];
    });
    assert!(shortcode_with(r#"{"id":"12x"}"#).is_err());
    let found = hyscribe_sdk::query::Found {
        posts: host.state(|state| state.posts.clone()),
        total: 1,
        max_pages: 1,
    };
    host.state(|state| state.found = found);
    assert!(
        shortcode_with(r#"{"id":"1234567"}"#).is_err(),
        "found by its hash"
    );
    host.state(|state| state.found = Default::default());
    assert!(shortcode_with(r#"{"id":12}"#).is_err());
    assert_eq!(
        shortcode_with(r#"{"id":"0"}"#),
        Ok(Value::Text(missing.into()))
    );
    host.state(|state| state.fails.insert("query.get-post"));
    assert!(shortcode_with(r#"{"id":"12"}"#).is_err());
    host.state(|state| state.fails.insert("query.posts"));
    assert!(shortcode_with(r#"{"id":"abcdef1"}"#).is_err());
    assert!(shortcode_with(r#"{"title":"x"}"#).is_err());
    assert_eq!(post_id("007"), 7);
    assert_eq!(post_id("99999999999999999999999"), 0);
    let atts = shortcode_atts(&Value::Json(
        r#"{"0":"x","html_class":"c","output":null}"#.into(),
    ));
    assert_eq!(
        (
            atts["html_class"].as_str(),
            atts["output"].as_str(),
            atts["id"].as_str()
        ),
        ("c", "null", "")
    );
    assert_eq!(shortcode_atts(&Value::Json("[".into()))["output"], "form");
}

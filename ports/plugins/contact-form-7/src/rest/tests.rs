// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::Host;

use super::*;
use crate::ContactForm7;

/// PHP's answers, `reference/feedback-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/feedback.tsv");

fn request(content_type: &str, id: u64, unit_tag: &str) -> Vec<Value> {
    let request = serde_json::json!({
        "method": "POST",
        "route": format!("/contact-form-7/v1/contact-forms/{id}/feedback"),
        "params": { "id": id.to_string(), "_wpcf7_unit_tag": unit_tag },
        "content_type": content_type,
        "body": "",
    });
    vec![Value::Json(request.to_string())]
}

fn host() -> Host<ContactForm7> {
    let host = Host::<ContactForm7>::new();
    let post = |id: u64, post_type: &str| Post {
        id,
        post_type: post_type.into(),
        ..Post::default()
    };
    host.state(|state| state.posts = vec![post(5, "wpcf7_contact_form"), post(1, "post")]);
    host
}

#[test]
fn refusals_answer_as_php_s() {
    let _host = host();
    for line in GOLDEN.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let id = match f[1] {
            "form" => 5,
            "post" => 1,
            _ => 999_999,
        };
        let Ok(Value::Json(got)) = create_feedback(request(f[0], id, f[2])) else {
            panic!("{line}: not an error");
        };
        let got: Json = serde_json::from_str(&got).unwrap();
        let expected: Json = serde_json::from_str(f[4]).unwrap();
        assert_eq!(got, expected, "{line}");
        assert_eq!(got["data"]["status"].to_string(), f[3]);
    }
    assert_eq!(GOLDEN.lines().count(), 7);
}

#[test]
fn submissions_past_the_checks_are_not_ported() {
    let host = host();
    let Ok(Value::Json(got)) = create_feedback(request("multipart/form-data", 5, "wpcf7-f5-o1"))
    else {
        panic!("not an error");
    };
    assert!(got.contains("\"status\":501"));
    let numeric = serde_json::json!({"content_type": "multipart/form-data", "params": {"id": 5}});
    let Ok(Value::Json(got)) = create_feedback(vec![Value::Json(numeric.to_string())]) else {
        panic!("not an error");
    };
    assert!(got.contains("wpcf7_unit_tag_not_found"));
    let Ok(Value::Json(got)) = create_feedback(Vec::new()) else {
        panic!("not an error");
    };
    assert!(got.contains("wpcf7_unsupported_media_type"));
    let zero = request("multipart/form-data", 0, "x");
    assert!(
        matches!(create_feedback(zero), Ok(Value::Json(got)) if got.contains("wpcf7_not_found"))
    );
    host.state(|state| state.fails.insert("query.get-post"));
    assert!(create_feedback(request("multipart/form-data", 5, "x")).is_err());
    assert_eq!(anyone(Vec::new()), Ok(Value::Bool(true)));
    assert_eq!(sanitize_unit_tag("wpcf7-f1_o2!é"), "wpcf7-f1_o2");
}

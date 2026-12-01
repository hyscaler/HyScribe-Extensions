// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::ObjectKind;
use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::Host;

use super::*;
use crate::ContactForm7;
use crate::tests::unhex;

/// PHP's answers, `reference/feedback-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/feedback.tsv");

/// PHP's submissions, `reference/submit-golden.php`.
const SUBMIT: &str = include_str!("../../tests/golden/submit.tsv");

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

fn post(id: u64, post_type: &str) -> Post {
    Post {
        id,
        post_type: post_type.into(),
        ..Post::default()
    }
}

fn host() -> Host<ContactForm7> {
    let host = Host::<ContactForm7>::new();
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
        let got: serde_json::Value = serde_json::from_str(&got).unwrap();
        let expected: serde_json::Value = serde_json::from_str(f[4]).unwrap();
        assert_eq!(got, expected, "{line}");
        assert_eq!(got["data"]["status"].to_string(), f[3]);
    }
    assert_eq!(GOLDEN.lines().count(), 7);
}

/// `$_POST` as the host gives it, in the order sent: `name[n]` fields as
/// lists, every value a string.
fn posted(flat: &Json) -> Json {
    let mut entries: Vec<(String, Json)> = Vec::new();
    let Json::Map(fields) = flat else {
        panic!("not a map: {flat:?}")
    };
    for (key, value) in fields {
        let text = value.string();
        match key.split_once('[') {
            Some((name, _)) => match entries.iter_mut().find(|(held, _)| held == name) {
                Some((_, Json::List(items))) => items.push(Json::Text(text)),
                _ => entries.push((name.into(), Json::List(vec![Json::Text(text)]))),
            },
            None => entries.push((key.clone(), Json::Text(text))),
        }
    }
    Json::Map(entries)
}

/// The site and forms of the golden, on the test host.
fn site(host: &Host<ContactForm7>) -> Vec<(String, u64)> {
    let mut forms = Vec::new();
    for line in SUBMIT.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        match f[0] {
            "form" => {
                let id: u64 = f[2].parse().unwrap();
                let props: serde_json::Value = serde_json::from_str(&unhex(f[3])).unwrap();
                host.state(|state| {
                    let mut form = post(id, "wpcf7_contact_form");
                    form.title = props["title"].as_str().unwrap().into();
                    state.posts.push(form);
                    for key in ["form", "additional_settings", "mail", "mail_2", "messages"] {
                        let value = match &props[key] {
                            serde_json::Value::String(text) => Value::Text(text.clone()),
                            other => Value::Json(other.to_string()),
                        };
                        state
                            .meta
                            .insert((ObjectKind::Post, id, format!("_{key}")), vec![value]);
                    }
                    let locale = vec![Value::Text("en_US".into())];
                    state
                        .meta
                        .insert((ObjectKind::Post, id, "_locale".into()), locale);
                });
                forms.push((f[1].to_string(), id));
            }
            "option" => host.state(|state| {
                state.options.insert(f[1].into(), Value::Text(unhex(f[2])));
            }),
            _ => {}
        }
    }
    host.state(|state| {
        state
            .values
            .insert("wp_hash".into(), Value::Text("%hash%".into()));
        state.now = 1_764_500_000;
    });
    forms
}

#[test]
fn submissions_answer_and_mail_as_php_s() {
    let host = Host::<ContactForm7>::new();
    let forms = site(&host);
    let mut cases = 0;
    for line in SUBMIT.lines().filter(|line| line.starts_with("case\t")) {
        let f: Vec<&str> = line.split('\t').collect();
        let id = forms.iter().find(|(key, _)| key == f[1]).unwrap().1;
        let flat = Json::parse(&unhex(f[3])).unwrap();
        let unit_tag = flat.get("_wpcf7_unit_tag").unwrap().string();
        let answer: serde_json::Value = serde_json::from_str(&unhex(f[5])).unwrap();
        let signed: Vec<String> = serde_json::from_str(&unhex(f[7])).unwrap();
        host.state(|state| {
            state.values.clear();
            for data in &signed {
                let tick: i64 = data.split(", ").next().unwrap().parse().unwrap();
                state.now = tick * 1800;
                let key = format!(
                    "wp_hash{:?}",
                    [Value::from(data.as_str()), Value::from("wpcf7_submission")]
                );
                let hash = answer["posted_data_hash"].as_str().unwrap();
                let hash = if hash.is_empty() { "unshown" } else { hash };
                state.values.insert(key, Value::Text(hash.into()));
            }
            state.post = posted(&flat).encode();
            state.server = [
                ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
                ("HTTP_USER_AGENT".into(), Some(unhex(f[2]).into_bytes())),
            ]
            .into();
            state.mails.clear();
        });
        let answer = create_feedback(request("multipart/form-data; boundary=x", id, &unit_tag));
        assert_eq!(
            answer,
            Ok(Value::Json(unhex(f[5]))),
            "{}: {}",
            f[1],
            unhex(f[3])
        );
        let expected: Vec<serde_json::Value> = serde_json::from_str(&unhex(f[6])).unwrap();
        let mails = host.state(|state| state.mails.clone());
        assert_eq!(mails.len(), expected.len(), "{}", unhex(f[3]));
        for (got, php) in mails.iter().zip(&expected) {
            assert_eq!(got.to.join(","), php["to"].as_str().unwrap());
            assert_eq!(got.subject, php["subject"].as_str().unwrap());
            assert_eq!(got.body, php["message"].as_str().unwrap());
            let headers = php["headers"].as_array().unwrap().iter();
            let headers: Vec<&str> = headers.map(|h| h.as_str().unwrap()).collect();
            assert_eq!(got.headers, headers);
            assert!(got.attachments.is_empty() && php["attachments"] == serde_json::json!([]));
        }
        cases += 1;
    }
    assert_eq!(cases, 18);
}

#[test]
fn what_cannot_finish_as_php_answers_501() {
    let host = Host::<ContactForm7>::new();
    let forms = site(&host);
    let id = forms[0].1;
    let fields = serde_json::json!({
        "your-name": "Ann", "your-email": "ann@example.com", "your-subject": "Hi",
        "_wpcf7_unit_tag": "u",
    });
    host.state(|state| {
        state.post = fields.to_string();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"bogus".to_vec())),
            ("HTTP_USER_AGENT".into(), None),
        ]
        .into();
        state.values.clear();
    });
    let not_ported =
        |answer: Answer| matches!(answer, Ok(Value::Json(got)) if got.contains("\"status\":501"));
    let submit = || create_feedback(request("multipart/form-data", id, "u"));
    assert!(not_ported(submit()), "wp_hash with the submission's scheme");
    host.state(|state| {
        state.values.insert("wp_hash".into(), Value::Int(1));
    });
    assert!(not_ported(submit()), "a hash that is not text");
    host.state(|state| {
        state
            .values
            .insert("wp_hash".into(), Value::Text("h".into()));
    });
    assert!(matches!(submit(), Ok(Value::Json(got)) if got.contains("\"status\":\"spam\"")));
    host.state(|state| {
        state
            .server
            .insert("HTTP_USER_AGENT".into(), Some(b"agent".to_vec()));
        state.fails.insert("mail.send");
    });
    assert!(not_ported(submit()));
    let set = |key: &str, json: &str| {
        let value = vec![Value::Json(json.into())];
        host.state(|state| state.meta.insert((ObjectKind::Post, id, key.into()), value));
    };
    host.state(|state| state.fails.clear());
    set("_mail", r#"{"recipient":"a@b.c","use_html":1}"#);
    assert!(not_ported(submit()), "HTML mail");
    set(
        "_mail",
        r#"{"recipient":"a@b.c","attachments":"[your-file]\n"}"#,
    );
    set(
        "_mail_2",
        r#"{"active":true,"attachments":"uploads/x.pdf"}"#,
    );
    assert!(not_ported(submit()), "an attachment of mail_2");
    set("_mail_2", r#"{"active":true,"recipient":"[your-name]"}"#);
    host.state(|state| state.fails.insert("mail.send"));
    assert!(not_ported(submit()));
    host.state(|state| {
        state.fails.clear();
        let text = vec![Value::Text("x".into())];
        state
            .meta
            .insert((ObjectKind::Post, id, "_messages".into()), text);
    });
    let Ok(Value::Json(got)) = submit() else {
        panic!("no answer")
    };
    assert!(
        got.contains(r#""status":"mail_sent","message":"""#),
        "{got}"
    );
    let mails = host.state(|state| state.mails.clone());
    assert_eq!(mails.len(), 2);
    assert_eq!(mails[1].to, ["Ann"]);
    host.state(|state| {
        let text = vec![Value::Text("[file f]".into())];
        state
            .meta
            .insert((ObjectKind::Post, id, "_form".into()), text);
    });
    assert!(not_ported(submit()), "a file field");
    host.state(|state| state.fails.insert("query.get-post"));
    assert!(create_feedback(request("multipart/form-data", id, "u")).is_err());
}

#[test]
fn early_refusals_check_in_php_s_order() {
    let host = host();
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
}

#[test]
fn unsent_mail_fails_the_submission() {
    assert_eq!(mail_status(false), ("mail_failed", "mail_sent_ng"));
}

#[test]
fn a_message_the_port_cannot_replace_answers_501() {
    let host = Host::<ContactForm7>::new();
    let forms = site(&host);
    let id = forms[0].1;
    let valid = r#"{"your-name":"A","your-email":"a@example.com","your-subject":"S"}"#;
    let server = |state: &mut hyscribe_sdk::test::State| {
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(b"agent".to_vec())),
        ]
        .into();
    };
    for (status, post) in [
        ("invalid_required", "{}"),
        ("validation_error", "{}"),
        ("mail_sent_ok", valid),
    ] {
        let messages = format!("{{\"{status}\":\"[_url]\"}}");
        host.state(|state| {
            let key = (ObjectKind::Post, id, "_messages".into());
            state.meta.insert(key, vec![Value::Json(messages)]);
            state.post = post.into();
            server(state);
        });
        let answer = create_feedback(request("multipart/form-data", id, "u"));
        assert!(
            matches!(answer, Ok(Value::Json(got)) if got.contains("\"status\":501")),
            "{status}"
        );
    }
    host.state(|state| {
        state
            .meta
            .remove(&(ObjectKind::Post, id, "_messages".into()));
        state.post = valid.into();
        state.fails.insert("options.get");
    });
    let answer = create_feedback(request("multipart/form-data", id, "u"));
    assert!(
        matches!(answer, Ok(Value::Json(got)) if got.contains("\"status\":501")),
        "spam"
    );
}

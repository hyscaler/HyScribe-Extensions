// SPDX-License-Identifier: AGPL-3.0-or-later

use std::cell::RefCell;
use std::rc::Rc;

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
pub(crate) fn posted(flat: &Json) -> Json {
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

/// The site and forms of the submissions' golden, on the test host.
fn site(host: &Host<ContactForm7>) -> Vec<(String, u64)> {
    let forms = forms_of(host, SUBMIT);
    host.state(|state| {
        state
            .values
            .insert("wp_hash".into(), Value::Text("%hash%".into()));
        state.now = 1_764_500_000;
    });
    forms
}

/// The forms and options a golden lists, on the test host.
pub(crate) fn forms_of(host: &Host<ContactForm7>, golden: &str) -> Vec<(String, u64)> {
    let mut forms = Vec::new();
    for line in golden.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        match f[0] {
            "form" => {
                let id: u64 = f[2].parse().unwrap();
                // In the stored order, as the properties filter passes them.
                let props = Json::parse(&unhex(f[3])).unwrap();
                host.state(|state| {
                    let mut form = post(id, "wpcf7_contact_form");
                    form.title = props.get("title").unwrap().string();
                    state.posts.push(form);
                    for key in ["form", "additional_settings", "mail", "mail_2", "messages"] {
                        let value = match props.get(key).unwrap() {
                            Json::Text(text) => Value::Text(text.clone()),
                            other => Value::Json(other.encode()),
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
    forms
}

/// PHP's schema and refill answers, `reference/schema-golden.php`.
const SCHEMA: &str = include_str!("../../tests/golden/schema.tsv");

#[test]
fn schemas_and_refills_answer_as_php_s() {
    let host = host();
    let forms = forms_of(&host, SCHEMA);
    host.state(|state| {
        // The host's answer for the one message with markup.
        let stripped = Value::Text("Fill [your-name] in at HyScribe Default Install.".into());
        state.values.insert("wp_strip_all_tags".into(), stripped);
    });
    let mut checked = 0;
    for line in SCHEMA.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let callback: fn(Vec<Value>) -> crate::Answer = match f[0] {
            "feedback/schema" => get_schema,
            "refill" => get_refill,
            _ => continue,
        };
        let id = match forms.iter().find(|(name, _)| name == f[1]) {
            Some((_, id)) => *id,
            None if f[1] == "post" => 1,
            None => 999_999,
        };
        let request = serde_json::json!({
            "method": "GET",
            "route": format!("/contact-form-7/v1/contact-forms/{id}/{}", f[0]),
            "params": { "id": id.to_string() },
        });
        let Ok(Value::Json(got)) = callback(vec![Value::Json(request.to_string())]) else {
            panic!("{line}: no JSON");
        };
        let got: serde_json::Value = serde_json::from_str(&got).unwrap();
        checked += 1;
        let expected: serde_json::Value = serde_json::from_str(f[3]).unwrap();
        assert_eq!(got, expected, "{line}");
        let status = got["data"]["status"].as_u64().unwrap_or(200);
        assert_eq!(status.to_string(), f[2], "{line}");
    }
    assert_eq!(checked, 12);
}

#[test]
fn a_failing_read_fails_the_schema_and_refill() {
    let host = host();
    host.state(|state| state.fails.insert("query.get-post"));
    let request = || vec![Value::Json(r#"{"params":{"id":"5"}}"#.into())];
    assert!(get_schema(request()).is_err());
    assert!(get_refill(request()).is_err());
    assert!(get_schema(vec![Value::Null]).is_ok());
}

#[test]
fn schemas_the_port_cannot_make_answer_501() {
    let host = host();
    host.state(|state| {
        state.posts.push(post(7, "wpcf7_contact_form"));
        state.posts.push(post(8, "wpcf7_contact_form"));
        let key = |id: u64, key: &str| (ObjectKind::Post, id, String::from(key));
        let text = |text: &str| vec![Value::Text(text.into())];
        state
            .meta
            .insert(key(7, "_form"), text("[select s data:x]"));
        state.meta.insert(key(8, "_form"), text("[text* t]"));
        let messages = r#"{"invalid_required":"<b>Fill it in.</b>"}"#;
        state
            .meta
            .insert(key(8, "_messages"), vec![Value::Json(messages.into())]);
    });
    for id in [7, 8] {
        let request = vec![Value::Json(format!(r#"{{"params":{{"id":"{id}"}}}}"#))];
        let Ok(Value::Json(answer)) = get_schema(request) else {
            panic!("{id}")
        };
        assert!(answer.contains("wpcf7_not_ported"), "{answer}");
    }
}

/// A hook's arguments as the add-on logs them: the hook's name, then each
/// argument as JSON.
fn logged(hook: &str, args: &[Value]) -> String {
    let args = args.iter().map(|arg| match arg {
        Value::Null => Json::Null,
        Value::Bool(b) => Json::Bool(*b),
        Value::Text(text) => Json::text(text),
        Value::Json(json) => Json::parse(json).unwrap(),
        other => panic!("{hook}: {other:?}"),
    });
    let entry = core::iter::once(Json::text(hook)).chain(args);
    Json::List(entry.collect()).encode()
}

pub(crate) type Log = Rc<RefCell<Vec<String>>>;

fn json(value: &Value) -> &str {
    match value {
        Value::Json(json) => json,
        other => panic!("not JSON: {other:?}"),
    }
}

/// `$array[$key] = $value` of a PHP array held as an object.
fn set(array: &mut Json, key: &str, value: Json) {
    let Json::Map(entries) = array else {
        panic!("not an array: {array:?}")
    };
    match entries.iter_mut().find(|(held, _)| held == key) {
        Some(entry) => entry.1 = value,
        None => entries.push((key.into(), value)),
    }
}

/// `$array[$key] .= $more`.
fn append(array: &mut Json, key: &str, more: &str) {
    let text = array.get(key).map(Json::string).unwrap_or_default();
    set(array, key, Json::Text(text + more));
}

/// The test add-on of `reference/oracle.php` on the hooks Contact Form 7
/// fires for other plugins, logging into `log`, changing the submission as
/// `your-subject` asks and the form titled "Golden addon".
pub(crate) fn add_on(host: &Host<ContactForm7>, asked: &Rc<RefCell<String>>, log: &Log) {
    let current = Rc::new(RefCell::new(String::new()));
    let (title, logging) = (current.clone(), log.clone());
    host.add("wpcf7_contact_form_properties", 10, move |args| {
        let entry = logged("wpcf7_contact_form_properties", &args);
        logging.borrow_mut().push(entry);
        let form = Json::parse(json(&args[1])).unwrap();
        *title.borrow_mut() = form.get("title").unwrap().string();
        if *title.borrow() != "Golden addon" {
            return args[0].clone();
        }
        let mut properties = Json::parse(json(&args[0])).unwrap();
        append(&mut properties, "form", "\n[text extra]");
        let mut mail = properties.get("mail").unwrap().clone();
        append(&mut mail, "body", "\nExtra: [extra]");
        set(&mut properties, "mail", mail);
        let mut messages = properties.get("messages").unwrap().clone();
        set(&mut messages, "mail_sent_ok", Json::text("Add-on: sent."));
        set(&mut properties, "messages", messages);
        Value::Json(properties.encode())
    });
    let (title, logging) = (current.clone(), log.clone());
    host.add("wpcf7_form_hidden_fields", 10, move |args| {
        logging
            .borrow_mut()
            .push(logged("wpcf7_form_hidden_fields", &args));
        if *title.borrow() != "Golden addon" {
            return args[0].clone();
        }
        let added = r#"{"_addon":" x ","_wpcf7":"kept out","_addon_on":true,"_addon_off":false,"_addon_num":7,"_addon_list":["a"],"_addon_null":null}"#;
        Value::Json(added.into())
    });
    let (asking, logging) = (asked.clone(), log.clone());
    host.add("wpcf7_mail_tag_replaced", 10, move |args| {
        logging
            .borrow_mut()
            .push(logged("wpcf7_mail_tag_replaced", &args));
        let tag = Json::parse(json(&args[3])).unwrap();
        let name = |key: &str| tag.get(key).unwrap().string();
        match (
            asking.borrow().as_str(),
            name("field_name"),
            name("tag_name"),
        ) {
            ("addon-blank", field, _) if field == "your-name" => Value::Text(String::new()),
            ("addon-blank", _, tag) if tag == "_site_title" => Value::Text(" Add-on site ".into()),
            _ => args[0].clone(),
        }
    });
    let (asking, logging) = (asked.clone(), log.clone());
    host.add("wpcf7_mail_components", 10, move |args| {
        logging
            .borrow_mut()
            .push(logged("wpcf7_mail_components", &args));
        if *asking.borrow() != "addon-components" {
            return args[0].clone();
        }
        let mut components = Json::parse(json(&args[0])).unwrap();
        let subject = components.get("subject").unwrap().string();
        set(
            &mut components,
            "subject",
            Json::Text(format!("[Add-on] {subject}")),
        );
        append(&mut components, "body", "\n-- add-on");
        append(&mut components, "additional_headers", "\nX-Addon: yes");
        Value::Json(components.encode())
    });
    let (asking, logging) = (asked.clone(), log.clone());
    host.add("wpcf7_validate", 10, move |args| {
        logging.borrow_mut().push(logged("wpcf7_validate", &args));
        let Some(Json::Map(mut fields)) = Json::parse(json(&args[0])) else {
            panic!("{args:?}")
        };
        let field = |reason: &str| Json::map(vec![("reason", Json::text(reason))]);
        match asking.borrow().as_str() {
            "addon-invalid" => {
                fields.push(("your-message".into(), field("Add-on: tell us more.")));
                fields.push((" your-message ".into(), field("Add-on: twice.")));
                fields.push(("".into(), field("Add-on: no name, so the first field.")));
                fields.push(("your-name".into(), field("Add-on: a name.")));
                fields.push(("nope".into(), field("Add-on: no such field.")));
                Value::Json(Json::Map(fields).encode())
            }
            // An extension's empty PHP array.
            "addon-valid" => Value::Json("[]".into()),
            _ => args[0].clone(),
        }
    });
    let (asking, logging) = (asked.clone(), log.clone());
    host.add("wpcf7_skip_mail", 10, move |args| {
        logging.borrow_mut().push(logged("wpcf7_skip_mail", &args));
        match asking.borrow().as_str() {
            "addon-skip" => Value::Bool(true),
            "addon-send" => Value::Bool(false),
            _ => args[0].clone(),
        }
    });
    for hook in ["wpcf7_mail_sent", "wpcf7_mail_failed"] {
        let logging = log.clone();
        host.add(hook, 10, move |args| {
            logging.borrow_mut().push(logged(hook, &args));
            Value::Null
        });
    }
    let (asking, logging) = (asked.clone(), log.clone());
    host.add("wpcf7_submission_result", 10, move |args| {
        let submission = Json::parse(json(&args[1])).unwrap();
        let kept = Json::map(vec![
            ("status", submission.get("status").unwrap().clone()),
            ("response", submission.get("response").unwrap().clone()),
        ]);
        let shown = [args[0].clone(), Value::Json(kept.encode())];
        logging
            .borrow_mut()
            .push(logged("wpcf7_submission_result", &shown));
        if *asking.borrow() != "addon-result" {
            return args[0].clone();
        }
        let Some(Json::Map(given)) = Json::parse(json(&args[0])) else {
            panic!("{args:?}")
        };
        let mut result = Json::parse(
            r#"{"contact_form_id":0,"addon":1,"status":"mail_failed","demo_mode":false}"#,
        )
        .unwrap();
        for (key, value) in given {
            if result.get(&key).is_none() {
                set(&mut result, &key, value);
            }
        }
        set(
            &mut result,
            "message",
            Json::text("Add-on: the webhook failed."),
        );
        Value::Json(result.encode())
    });
    let logging = log.clone();
    host.add("wpcf7_submit", 10, move |args| {
        logging.borrow_mut().push(logged("wpcf7_submit", &args));
        Value::Null
    });
    let (asking, logging) = (asked.clone(), log.clone());
    host.add("wpcf7_feedback_response", 10, move |args| {
        logging
            .borrow_mut()
            .push(logged("wpcf7_feedback_response", &args[..2]));
        let asked = asking.borrow();
        if !asked.starts_with("addon-") {
            return args[0].clone();
        }
        let mut response = Json::parse(json(&args[0])).unwrap();
        let seen = Json::map(vec![("seen", Json::text(&asked))]);
        set(&mut response, "addon", seen);
        Value::Json(response.encode())
    });
    types_add_on(host, log);
}

/// What the test add-on of `reference/oracle.php` registers on
/// `wpcf7_init` with `wpcf7_add_form_tag()`, as an extension names it.
pub(crate) const ADDED_TYPES: &str = r#"{"golden":{"name-attr":true},"golden*":{"name-attr":true},"golden_list":{"name-attr":true,"selectable-values":true},"golden_note":{"name-attr":true,"not-for-mail":true},"golden_block":{"display-block":true,"name-attr":0},"golden_one":{"singular":1},"Golden Odd!":true,"golden_odd":{},"text":{}}"#;

/// Whether a form as JSON is the one the types add-on hooks.
fn types_form(form: &Value) -> bool {
    let form = Json::parse(json(form)).unwrap();
    form.get("title").unwrap().string() == "Golden types"
}

/// The form-tag types of the test add-on of `reference/oracle.php` and its
/// hooks on the form titled "Golden types", logging into `log`.
fn types_add_on(host: &Host<ContactForm7>, log: &Log) {
    host.add("hyscribe_wpcf7_form_tag_types", 10, |_| {
        Value::Json(ADDED_TYPES.into())
    });
    host.add("hyscribe_wpcf7_form_tag_html", 10, |args| {
        let tip = match &args[3] {
            Value::Text(tip) => tip.clone(),
            other => panic!("{other:?}"),
        };
        let tag = hyscribe_sdk::format::esc_attr(json(&args[1]));
        Value::Text(format!(
            "<span class=\"golden\" data-tag=\"{tag}\">{tip}</span>"
        ))
    });
    // The posted data as the add-on leaves it, which its other hooks read.
    let data = Rc::new(RefCell::new(Json::Null));
    let (held, logging) = (data.clone(), log.clone());
    host.add("wpcf7_posted_data", 10, move |args| {
        if !types_form(&args[1]) {
            return args[0].clone();
        }
        logging
            .borrow_mut()
            .push(logged("wpcf7_posted_data", &args[..1]));
        let mut posted = Json::parse(json(&args[0])).unwrap();
        if posted.get("g").map(Json::string).as_deref() == Some("change") {
            set(&mut posted, "g", Json::text("changed"));
            set(&mut posted, "added", Json::text("by the add-on"));
        }
        *held.borrow_mut() = posted.clone();
        Value::Json(posted.encode())
    });
    for kind in ["golden", "golden*"] {
        let (held, logging) = (data.clone(), log.clone());
        let hook = format!("wpcf7_validate_{kind}");
        host.add(&hook.clone(), 10, move |args| {
            logging.borrow_mut().push(logged(&hook, &args));
            let tag = Json::parse(json(&args[1])).unwrap();
            let name = tag.get("name").unwrap().string();
            let posted = held.borrow();
            let value = posted.get(&name).map(Json::string).unwrap_or_default();
            let reason = match value.as_str() {
                "bad" => "Golden: not that.",
                "" if kind == "golden*" => "Golden: required.",
                _ => return args[0].clone(),
            };
            let mut invalid = Json::parse(json(&args[0])).unwrap();
            if invalid == Json::List(Vec::new()) {
                invalid = Json::Map(Vec::new());
            }
            set(
                &mut invalid,
                &name,
                Json::map(vec![("reason", Json::text(reason))]),
            );
            Value::Json(invalid.encode())
        });
    }
    let (held, logging) = (data, log.clone());
    host.add("wpcf7_spam", 10, move |args| {
        if !types_form(&args[2]) {
            return args[0].clone();
        }
        let submission = Json::parse(json(&args[1])).unwrap();
        let entry = Json::List(vec![
            Json::text("wpcf7_spam"),
            match args[0] {
                Value::Bool(spam) => Json::Bool(spam),
                ref other => panic!("{other:?}"),
            },
            submission.get("status").unwrap().clone(),
            submission.get("spam_log").unwrap().clone(),
        ]);
        logging.borrow_mut().push(entry.encode());
        match held.borrow().get("g").map(Json::string).as_deref() {
            Some("spam") => Value::Bool(true),
            Some("ham") => Value::Bool(false),
            _ => args[0].clone(),
        }
    });
}

#[test]
fn submissions_answer_and_mail_as_php_s() {
    let host = Host::<ContactForm7>::new();
    let forms = site(&host);
    let fired = Rc::new(RefCell::new(Vec::new()));
    let held = fired.clone();
    host.add("wpcf7_before_send_mail", 10, move |args| {
        held.borrow_mut().push(args);
        Value::Null
    });
    let (asked, log) = (Rc::new(RefCell::new(String::new())), Log::default());
    add_on(&host, &asked, &log);
    let mut cases = 0;
    for line in SUBMIT.lines().filter(|line| line.starts_with("case\t")) {
        let f: Vec<&str> = line.split('\t').collect();
        let id = forms.iter().find(|(key, _)| key == f[1]).unwrap().1;
        let flat = Json::parse(&unhex(f[3])).unwrap();
        let unit_tag = flat.get("_wpcf7_unit_tag").unwrap().string();
        // A form for subscribers only makes no submission: the add-on
        // reads no subject.
        let subject = flat.get("your-subject").filter(|_| f[1] != "subscribers");
        *asked.borrow_mut() = subject.map(Json::string).unwrap_or_default();
        let php: serde_json::Value = serde_json::from_str(&unhex(f[5])).unwrap();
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
                let hash = php["posted_data_hash"].as_str().unwrap();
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
        let fired = fired.take();
        let status = php["status"].as_str().unwrap();
        let mailed = ["mail_sent", "mail_failed"].contains(&status);
        assert_eq!(fired.len(), usize::from(mailed), "{line}");
        if let [args] = fired.as_slice() {
            let Value::Json(form) = &args[0] else {
                panic!()
            };
            let form: serde_json::Value = serde_json::from_str(form).unwrap();
            assert_eq!(form["id"], id);
            assert_eq!(args[1], Value::Bool(false));
            let Value::Json(submission) = &args[2] else {
                panic!()
            };
            let submission: serde_json::Value = serde_json::from_str(submission).unwrap();
            assert_eq!(submission["posted_data_hash"], php["posted_data_hash"]);
            assert_eq!(submission["uploaded_files"], serde_json::json!({}));
            let posted = submission["posted_data"].as_object().unwrap();
            assert!(posted.keys().all(|key| !key.starts_with('_')), "{line}");
            assert!(form["form_tags"].as_array().unwrap().len() > 1);
        }
        let hooks = unhex(f[8]);
        let php: Vec<&str> = hooks.lines().collect();
        assert_eq!(log.take(), php, "{line}");
        cases += 1;
    }
    assert_eq!(cases, 39);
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
    set("_messages", r#"{"mail_sent_ng":"[_url]"}"#);
    assert!(
        not_ported(submit()),
        "a failure message the crossing cannot fill"
    );
    host.state(|state| {
        let text = vec![Value::Text("[file f]".into())];
        state
            .meta
            .insert((ObjectKind::Post, id, "_form".into()), text);
        state.files = serde_json::json!({"f": {
            "name": "a.jpg", "full_path": "a.jpg", "type": "image/jpeg",
            "tmp_name": "/tmp/phpA", "error": 0, "size": 3,
        }})
        .to_string();
    });
    assert!(not_ported(submit()), "an uploaded file");
    host.state(|state| state.fails.insert("query.get-post"));
    assert!(create_feedback(request("multipart/form-data", id, "u")).is_err());
}

#[test]
fn the_hook_fires_before_the_mail_even_when_none_is_sent() {
    let host = Host::<ContactForm7>::new();
    let forms = site(&host);
    let id = forms[0].1;
    let order = std::rc::Rc::new(std::cell::RefCell::new(Vec::new()));
    let held = order.clone();
    host.add("wpcf7_before_send_mail", 10, move |args| {
        let Value::Json(form) = &args[0] else {
            panic!()
        };
        held.borrow_mut().push(form.clone());
        Value::Null
    });
    let fields = serde_json::json!({
        "your-name": "Ann", "your-email": "ann@example.com", "your-subject": "Hi",
        "your-message": "Hello", "_wpcf7_unit_tag": "u",
    });
    host.state(|state| {
        state.post = fields.to_string();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(b"agent".to_vec())),
        ]
        .into();
        state
            .values
            .insert("wp_hash".into(), Value::Text("h".into()));
        let demo = vec![Value::Text("demo_mode: on".into())];
        state
            .meta
            .insert((ObjectKind::Post, id, "_additional_settings".into()), demo);
    });
    let answer = create_feedback(request("multipart/form-data", id, "u"));
    assert!(matches!(answer, Ok(Value::Json(got)) if got.contains("\"demo_mode\":true")));
    assert!(host.state(|state| state.mails.is_empty()));
    let fired = order.take();
    assert_eq!(fired.len(), 1);
    let form: serde_json::Value = serde_json::from_str(&fired[0]).unwrap();
    assert_eq!(form["locale"], "en_US");
    assert_eq!(form["form_tags"][0]["basetype"], "text");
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

#[test]
fn other_extensions_answers_are_read_as_invalidate_reads_them() {
    let host = Host::<ContactForm7>::new();
    let forms = site(&host);
    let id = forms[0].1;
    let set = |key: &str, value: Value| {
        host.state(|state| {
            state
                .meta
                .insert((ObjectKind::Post, id, key.into()), vec![value])
        });
    };
    host.state(|state| {
        state.post = r#"{"a":"x","b":"y"}"#.into();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(b"agent".to_vec())),
        ]
        .into();
        state
            .values
            .insert("wp_hash".into(), Value::Text("h".into()));
    });
    set(
        "_form",
        Value::Text("[submit] [text a] [text b id:bee]".into()),
    );
    let answer = Rc::new(RefCell::new(Value::Null));
    let given = answer.clone();
    host.add("wpcf7_validate", 10, move |_| given.borrow().clone());
    let submit = || match create_feedback(request("multipart/form-data", id, "u")) {
        Ok(Value::Json(got)) => serde_json::from_str::<serde_json::Value>(&got).unwrap(),
        other => panic!("{other:?}"),
    };
    for kept in [
        Value::Null,
        Value::Json("true".into()),
        Value::Json("[1]".into()),
    ] {
        *answer.borrow_mut() = kept;
        assert_eq!(submit()["status"], "mail_sent");
    }
    *answer.borrow_mut() = Value::Json(r#"{"":{"reason":"r"},"0 ":{},"b":{"reason":7}}"#.into());
    let got = submit();
    assert_eq!(got["status"], "validation_failed");
    let expected = serde_json::json!([{
        "field": "b", "message": "7", "idref": "bee", "error_id": "u-ve-b",
    }]);
    assert_eq!(got["invalid_fields"], expected);

    *answer.borrow_mut() = Value::Null;
    set("_additional_settings", Value::Text("demo_mode: on".into()));
    set(
        "_mail",
        Value::Json(r#"{"recipient":"a@b.c","use_html":1}"#.into()),
    );
    assert_eq!(
        submit()["demo_mode"],
        true,
        "a mail skipped need not compose"
    );
    host.add("wpcf7_skip_mail", 10, |_| Value::Int(0));
    assert_eq!(submit()["data"]["status"], 501, "nor one sent after all");
}

#[test]
fn an_attachment_another_extension_adds_answers_501() {
    let host = Host::<ContactForm7>::new();
    let id = site(&host)[0].1;
    let valid = r#"{"your-name":"A","your-email":"a@example.com","your-subject":"S"}"#;
    host.state(|state| {
        state.post = valid.into();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(b"agent".to_vec())),
        ]
        .into();
        state
            .values
            .insert("wp_hash".into(), Value::Text("h".into()));
        let mail_2 = vec![Value::Json(r#"{"active":true,"recipient":"a@b.c"}"#.into())];
        state
            .meta
            .insert((ObjectKind::Post, id, "_mail_2".into()), mail_2);
    });
    let attached = Rc::new(RefCell::new(String::from("mail")));
    let which = attached.clone();
    host.add("wpcf7_mail_components", 10, move |args| {
        let mail = Json::parse(json(&args[2])).unwrap();
        if mail.get("name").unwrap().string() != *which.borrow() {
            return args[0].clone();
        }
        let mut components = Json::parse(json(&args[0])).unwrap();
        set(
            &mut components,
            "attachments",
            Json::List(vec![Json::text("/x.pdf")]),
        );
        Value::Json(components.encode())
    });
    let not_ported = |name: &str| {
        *attached.borrow_mut() = name.into();
        let answer = create_feedback(request("multipart/form-data", id, "u"));
        matches!(answer, Ok(Value::Json(got)) if got.contains("\"status\":501"))
    };
    assert!(not_ported("mail"));
    assert!(host.state(|state| state.mails.is_empty()));
    assert!(not_ported("mail_2"));
    assert_eq!(host.state(|state| state.mails.len()), 1, "the mail went");
}

#[test]
fn a_result_filter_answer_that_is_no_array_keeps_the_result() {
    // Leaked, so that a callback can change the site mid submission.
    let host: &'static Host<ContactForm7> = Box::leak(Box::new(Host::new()));
    let id = site(host)[0].1;
    host.add("wpcf7_submission_result", 10, |_| Value::Text("no".into()));
    host.state(|state| {
        state.post = r#"{"your-name":"A","your-email":"a@example.com","your-subject":"S","your-message":"M"}"#.into();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(b"agent".to_vec())),
        ]
        .into();
        state.values.insert("wp_hash".into(), Value::Text("h".into()));
    });
    let answer = create_feedback(request("multipart/form-data", id, "u"));
    assert!(
        matches!(&answer, Ok(Value::Json(got)) if got.contains("\"status\":\"mail_sent\"")),
        "{answer:?}"
    );
    // Once the mail is composed, the special mail-tags cannot be read.
    host.add("wpcf7_mail_components", 10, |args| {
        host.state(|state| state.fails.insert("options.get"));
        args[0].clone()
    });
    let answer = create_feedback(request("multipart/form-data", id, "u"));
    assert!(
        matches!(&answer, Ok(Value::Json(got)) if got.contains("wpcf7_not_ported")),
        "{answer:?}"
    );
    assert_eq!(host.state(|state| state.mails.len()), 2);
}

/// A request to `/contact-forms/<id>` as the host hands it to the
/// callbacks: the route's `id` with the body's params.
fn form_request(method: &str, id: &str, params: &str) -> Vec<Value> {
    let mut params: serde_json::Value = serde_json::from_str(params).unwrap();
    if params.is_array() {
        params = serde_json::json!({});
    }
    params["id"] = id.into();
    let request = serde_json::json!({
        "method": method,
        "route": format!("/contact-form-7/v1/contact-forms/{id}"),
        "params": params,
        "content_type": "multipart/form-data",
        "body": "",
    });
    vec![Value::Json(request.to_string())]
}

#[test]
fn the_editor_s_dry_run_answers_as_php_s() {
    let cases = crate::admin::golden::scripts_rows("rest");
    assert_eq!(cases.len(), 11);
    for f in cases {
        let host = Host::<ContactForm7>::new();
        host.init().unwrap();
        host.state(|state| crate::admin::golden::seed_scripts(state, f[1].parse().unwrap()));
        if f[0] == "dry-run-unvalidated" {
            host.add("wpcf7_validate_configuration", 10, |_| Value::Bool(false));
        }
        let request = form_request(f[2], f[3], &unhex(f[4]));
        let php: serde_json::Value = serde_json::from_str(&unhex(f[6])).unwrap();
        let answer = match can_edit(request.clone()).unwrap() {
            Value::Bool(true) => update_contact_form(request).unwrap(),
            refused => refused,
        };
        let Value::Json(got) = answer else {
            panic!("{}: {answer:?}", f[0]);
        };
        let got: serde_json::Value = serde_json::from_str(&got).unwrap();
        let mut php = php;
        // The form's properties as the dry run sets them are left out.
        if f[5] == "200" {
            assert!(php.as_object_mut().unwrap().remove("properties").is_some());
        }
        assert_eq!(got, php, "{}", f[0]);
    }
}

#[test]
fn a_save_through_the_route_is_not_ported() {
    let host = Host::<ContactForm7>::new();
    host.state(|state| crate::admin::golden::seed_scripts(state, 1));
    let id = crate::admin::golden::scripts_forms()[0].form.id.to_string();
    let answer = update_contact_form(form_request("POST", &id, r#"{"context":"save"}"#));
    let Ok(Value::Json(got)) = answer else {
        panic!("{answer:?}");
    };
    assert!(got.contains("\"status\":501"), "{got}");
    host.state(|state| state.fails.insert("query.get-post"));
    assert!(update_contact_form(form_request("POST", &id, "{}")).is_err());
}

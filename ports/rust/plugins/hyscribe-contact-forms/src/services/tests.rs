// SPDX-License-Identifier: AGPL-3.0-or-later

use std::cell::RefCell;
use std::rc::Rc;

use hyscribe_sdk::Plugin;
use hyscribe_sdk::test::Host;

use super::*;
use crate::Cb;
use crate::tests::unhex;

/// PHP's front end and submissions with each service on,
/// `reference/services-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/services.tsv");

/// The rows of a kind, split at their tabs.
fn rows(kind: &str) -> Vec<Vec<&'static str>> {
    let rows = GOLDEN
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>());
    rows.filter(|f| f[0] == kind).collect()
}

/// The `wpcf7` option of a state.
fn option_of(name: &str) -> String {
    let found = rows("state").into_iter().find(|f| f[1] == name);
    unhex(found.unwrap()[2])
}

/// The answer other extensions give the filters of a variant.
fn filters(variant: &str) -> Vec<(&'static str, Value)> {
    let text = |text: &str| Value::Text(text.into());
    let actions = r#"{"homepage":"home/page","contactform":"contact","extra":[1,true,null]}"#;
    match variant {
        "actions" => Vec::from([("wpcf7_recaptcha_actions", Value::Json(actions.into()))]),
        "global" => Vec::from([
            ("wpcf7_recaptcha_sitekey", text("test-global-site-key")),
            ("wpcf7_recaptcha_secret", text("test-global-secret")),
        ]),
        "global-half" => Vec::from([("wpcf7_recaptcha_sitekey", text("test-global-site-key"))]),
        "turnstile-filtered" => Vec::from([
            ("wpcf7_turnstile_sitekey", text("test-filtered-site-key")),
            ("wpcf7_turnstile_secret", text("test-filtered-secret")),
        ]),
        "turnstile-no-secret" => Vec::from([("wpcf7_turnstile_secret", text(""))]),
        "no-js" => Vec::from([("wpcf7_load_js", Value::Bool(false))]),
        _ => Vec::new(),
    }
}

/// A host over a state with a variant's filters.
fn host(name: &str, variant: &str) -> Host<ContactForm7> {
    let host = Host::<ContactForm7>::new();
    let option = Value::Json(option_of(name));
    host.state(|state| state.options.insert("wpcf7".into(), option));
    for (hook, value) in filters(variant) {
        host.add(hook, 99, move |_| value.clone());
    }
    crate::form_tag::forget_added();
    host
}

#[test]
fn scripts_are_php_s_in_each_state() {
    let mut seen = 0;
    for f in rows("scripts") {
        let php = Json::parse(&unhex(f[3])).unwrap();
        let registered = php.get("registered").unwrap();
        let host = host(f[1], f[2]);
        let case = format!("{} {}", f[1], f[2]);
        let php_footer = php.get("footer").unwrap().string();
        // The host's `esc_url()` of the API script's URL, as PHP printed it.
        if let Some(google) = registered.get("google-recaptcha") {
            let given = format!("{}&ver=3.0", google.get("src").unwrap().string());
            let tag = php_footer
                .split("<script id=\"google-recaptcha-js\" src=\"")
                .nth(1);
            let shown = tag.unwrap().split('"').next().unwrap();
            let key = format!("esc_url{:?}", [Value::Text(given)]);
            host.state(|state| state.values.insert(key, Value::Text(shown.into())));
        }
        ContactForm7::invoke(Cb::RecaptchaScripts as u32, Vec::new()).unwrap();
        let footer = ContactForm7::invoke(Cb::ServiceTags as u32, Vec::new()).unwrap();
        let Value::Text(footer) = footer else {
            panic!("{case}")
        };
        let module = registered.get("wpcf7-recaptcha");
        host.state(|state| {
            let ours = state.assets.iter().find(|a| a.handle == "wpcf7-recaptcha");
            assert_eq!(ours.is_some(), module.is_some(), "{case}");
            if let (Some(ours), Some(module)) = (ours, module) {
                let src = module.get("src").unwrap().string();
                assert!(src.ends_with(&ours.src), "{case}");
                let deps = module.get("deps").unwrap().items();
                let deps: Vec<String> = deps.iter().map(|dep| dep.string()).collect();
                assert_eq!(ours.deps, deps, "{case}");
                assert_eq!(ours.version.as_deref(), Some(VERSION));
                assert_eq!(ours.placement, "true");
                let alias = state.assets.iter().find(|a| a.handle == "google-recaptcha");
                let alias = alias.unwrap();
                let alias = (alias.src.as_str(), alias.version.as_deref());
                assert_eq!(alias, ("", Some("3.0")));
                let inline = state.inline.first().unwrap();
                let before = php.get("inline").unwrap().get("wpcf7-recaptcha-before");
                let before = before.unwrap().string();
                assert_eq!((inline.2.clone(), inline.3), (before, true), "{case}");
            }
            let enqueued: Vec<&str> = state.enqueued.iter().map(|(_, h)| h.as_str()).collect();
            let php_enqueued = php.get("enqueued").unwrap().items();
            let module_enqueued = php_enqueued.iter().any(|h| h.string() == "wpcf7-recaptcha");
            assert_eq!(enqueued == ["wpcf7-recaptcha"], module_enqueued, "{case}");
        });
        let rest = php_footer.strip_prefix(&footer);
        let rest = rest.unwrap_or_else(|| panic!("{case}: {footer}"));
        let host_s =
            rest.is_empty() || rest.starts_with("<script id=\"wpcf7-recaptcha-js-before\">");
        assert!(host_s, "{case}");
        assert_eq!(php.get("head").unwrap().string(), "");
        seen += 1;
    }
    assert_eq!(seen, 35);
}

#[test]
fn forms_carry_the_services_as_php_s() {
    let mut seen = 0;
    for name in ["none", "recaptcha", "turnstile", "both", "odd"] {
        for variant in ["default", "global", "turnstile-filtered"] {
            let host = host(name, variant);
            let forms = crate::rest::tests::forms_of(&host, GOLDEN);
            crate::found_items(|found| *found = 0);
            let pages = rows("page").into_iter();
            let pages = pages.filter(|f| f[1] == name && f[2] == variant);
            for f in pages {
                let id = forms.iter().find(|(key, _)| key == f[3]).unwrap().1;
                crate::tests::page_of_the_golden(&host, false);
                host.state(|state| {
                    let post = state.posts.iter().find(|post| post.id == id).cloned();
                    state.found.posts = post.into_iter().collect();
                });
                let given = Value::Json(format!("{{\"id\":\"{id}\"}}"));
                let answer = ContactForm7::invoke(Cb::Shortcode as u32, vec![given]);
                let case = format!("{name} {variant} {}", f[3]);
                let Ok(Value::Text(printed)) = answer else {
                    panic!("{case}: {answer:?}")
                };
                crate::admin::golden::same(&printed, &unhex(f[4]), &case);
                seen += 1;
            }
        }
    }
    assert_eq!(seen, 90);
}

/// What the services add-on of `reference/oracle.php` logs, as JSON, and
/// the subject it reads.
#[derive(Clone, Default)]
struct Log {
    entries: Rc<RefCell<Vec<serde_json::Value>>>,
    subject: Rc<RefCell<String>>,
}

fn json_value(value: &Value) -> serde_json::Value {
    match value {
        Value::Null => serde_json::Value::Null,
        Value::Bool(b) => serde_json::Value::Bool(*b),
        Value::Int(n) => serde_json::json!(n),
        Value::Float(f) => serde_json::json!(f),
        Value::Text(text) => serde_json::Value::String(text.clone()),
        Value::Json(json) => serde_json::from_str(json).unwrap(),
    }
}

/// The services add-on: its log, a threshold of 0.95 for the subject
/// `addon-threshold` and a human for `addon-human`.
fn add_on(host: &Host<ContactForm7>, log: &Log) {
    let (entries, subject) = (log.entries.clone(), log.subject.clone());
    host.add("wpcf7_recaptcha_threshold", 10, move |args| {
        let logged = serde_json::json!(["wpcf7_recaptcha_threshold", json_value(&args[0])]);
        entries.borrow_mut().push(logged);
        match subject.borrow().as_str() {
            "addon-threshold" => Value::Float(0.95),
            _ => args[0].clone(),
        }
    });
    let (entries, subject) = (log.entries.clone(), log.subject.clone());
    host.add("wpcf7_recaptcha_verify_response", 10, move |args| {
        let (given, body) = (json_value(&args[0]), json_value(&args[1]));
        let logged = serde_json::json!(["wpcf7_recaptcha_verify_response", given, body]);
        entries.borrow_mut().push(logged);
        match subject.borrow().as_str() {
            "addon-human" => Value::Bool(true),
            _ => args[0].clone(),
        }
    });
    let subject = log.subject.clone();
    host.add("wpcf7_feedback_response", 10, move |args| {
        let asked = subject.borrow();
        let Value::Json(response) = &args[0] else {
            panic!("{args:?}")
        };
        let mut response: serde_json::Value = serde_json::from_str(response).unwrap();
        if asked.starts_with("addon-") {
            response["addon"] = serde_json::json!({ "seen": *asked });
        }
        Value::Json(response.to_string())
    });
    let entries = log.entries.clone();
    host.add("wpcf7_spam", 10, move |args| {
        let Value::Json(submission) = &args[1] else {
            panic!("{args:?}")
        };
        let submission: serde_json::Value = serde_json::from_str(submission).unwrap();
        let spam_log = submission["spam_log"].clone();
        let logged = serde_json::json!(["wpcf7_spam", json_value(&args[0]), spam_log]);
        entries.borrow_mut().push(logged);
        args[0].clone()
    });
}

#[test]
fn submissions_are_checked_as_php_checks_them() {
    let host = Host::<ContactForm7>::new();
    let forms = crate::rest::tests::forms_of(&host, GOLDEN);
    let log = Log::default();
    add_on(&host, &log);
    let services = [
        "wpcf7_spam",
        "wpcf7_recaptcha_threshold",
        "wpcf7_recaptcha_verify_response",
    ];
    let mut seen = 0;
    for f in rows("submit") {
        let mut flat = Json::parse(&unhex(f[4])).unwrap();
        if let Json::Map(entries) = &mut flat {
            for entry in entries.iter_mut() {
                entry.1 = Json::Text(entry.1.string());
            }
        }
        let id = forms.iter().find(|(key, _)| key == f[2]).unwrap().1;
        let unit_tag = flat.get("_wpcf7_unit_tag").unwrap().string();
        let case = format!("{} {} {}", f[1], f[2], unhex(f[4]));
        let php: serde_json::Value = serde_json::from_str(&unhex(f[6])).unwrap();
        let verify: Vec<serde_json::Value> = serde_json::from_str(&unhex(f[7])).unwrap();
        let signed: Vec<String> = serde_json::from_str(&unhex(f[10])).unwrap();
        *log.subject.borrow_mut() = flat.get("your-subject").unwrap().string();
        let option = Value::Json(option_of(f[1]));
        crate::form_tag::forget_added();
        host.state(|state| {
            state.options.insert("wpcf7".into(), option);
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
            state.post = crate::rest::tests::posted(&flat).encode();
            state.server = [
                ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
                ("HTTP_USER_AGENT".into(), Some(unhex(f[3]).into_bytes())),
            ]
            .into();
            state.mails.clear();
            state.sent.clear();
            state.responses.clear();
            for request in &verify {
                let status = request["status"].as_u64().unwrap();
                if status > 0 {
                    let body = request["answer"].as_str().unwrap().as_bytes().to_vec();
                    let url = request["url"].as_str().unwrap().into();
                    let status = u16::try_from(status).unwrap();
                    state.responses.insert(url, (status, Vec::new(), body));
                }
            }
        });
        let request = serde_json::json!({
            "method": "POST",
            "route": format!("/contact-form-7/v1/contact-forms/{id}/feedback"),
            "params": { "id": id.to_string(), "_wpcf7_unit_tag": unit_tag },
            "content_type": "multipart/form-data; boundary=x",
            "body": "",
        });
        let answer = crate::rest::create_feedback(vec![Value::Json(request.to_string())]);
        let Ok(Value::Json(answer)) = answer else {
            panic!("{case}: {answer:?}")
        };
        let answer: serde_json::Value = serde_json::from_str(&answer).unwrap();
        assert_eq!(answer, php, "{case}");
        host.state(|state| {
            assert_eq!(state.sent.len(), verify.len(), "{case}");
            for (sent, php) in state.sent.iter().zip(&verify) {
                assert_eq!(sent.url, php["url"].as_str().unwrap(), "{case}");
                assert_eq!(sent.method, php["method"].as_str().unwrap());
                assert_eq!(u64::from(sent.timeout), php["timeout"].as_u64().unwrap());
                let body = String::from_utf8_lossy(&sent.body);
                assert_eq!(body, php["body"].as_str().unwrap(), "{case}");
                let form = "application/x-www-form-urlencoded; charset=UTF-8";
                assert_eq!(sent.headers, [("Content-Type".into(), form.into())]);
            }
            let mails: Vec<serde_json::Value> = serde_json::from_str(&unhex(f[9])).unwrap();
            assert_eq!(state.mails.len(), mails.len(), "{case}");
        });
        let hooks: Vec<serde_json::Value> = serde_json::from_str(&unhex(f[8])).unwrap();
        let hooks = hooks.into_iter();
        let hooks = hooks.filter(|hook| services.iter().any(|name| hook[0] == *name));
        assert_eq!(log.entries.take(), hooks.collect::<Vec<_>>(), "{case}");
        seen += 1;
    }
    assert_eq!(seen, 33);
}

#[test]
fn passwords_are_masked_as_php_masks_them() {
    assert_eq!(mask_password("abcdefgh", 4, 4), "abcdefgh");
    assert_eq!(mask_password("abcdefghij", 4, 4), "abcd**ghij");
    assert_eq!(mask_password("abc", 4, 4), "***");
    let long = "x".repeat(60);
    let masked = format!("xxxx{}xxxx", "*".repeat(40));
    assert_eq!(mask_password(&long, 4, 4), masked);
    let masked = format!("{}****{}", "x".repeat(30), "x".repeat(30));
    assert_eq!(mask_password(&long, 30, 30), masked);
}

#[test]
fn keys_print_without_their_secret() {
    let keys = Keys {
        sitekey: "site".into(),
        secret: "test-secret".into(),
    };
    let printed = format!("{keys:?}");
    assert!(
        printed.contains("site") && !printed.contains("test-secret"),
        "{printed}"
    );
}

#[test]
fn scores_compare_as_php_8_compares_them() {
    let text = |t: &str| Php::Text(t.into());
    let number = Php::Number;
    let cases = [
        (Php::Array, Php::Array, false),
        (Php::Array, number(1.0), false),
        (number(1.0), Php::Array, true),
        (Php::Null, text("a"), true),
        (Php::Null, text(""), false),
        (text("a"), Php::Null, false),
        (Php::Bool(false), number(1.0), true),
        (number(0.5), Php::Bool(true), false),
        (number(0.0), Php::Bool(true), true),
        (number(0.5), number(0.9), true),
        (number(0.5), text(" 0.7"), true),
        (number(0.5), text("abc"), true),
        (text("0.3"), number(0.5), true),
        (text("abc"), number(0.5), false),
        (text("1e1"), text("9"), false),
        (text("a"), text("b"), true),
    ];
    for (a, b, less_than) in cases {
        assert_eq!(less(&a, &b), less_than, "{a:?} < {b:?}");
    }
    assert_eq!(numeric("1."), Some(1.0));
    assert_eq!(numeric(".5"), Some(0.5));
    assert_eq!(numeric("."), None);
    assert_eq!(numeric("1e"), None);
    assert_eq!(numeric("-2e+1"), Some(-20.0));
    assert_eq!(leading_number("0.7abc"), 0.7);
    assert_eq!(leading_number("abc"), 0.0);
    let floats = [
        (Php::Null, 0.0),
        (Php::Array, 0.0),
        (Php::Bool(true), 1.0),
        (text("0.25x"), 0.25),
    ];
    for (value, float) in floats {
        assert_eq!(value.float(), float);
    }
    assert!(!Php::Null.truthy() && Php::Array.truthy() && !text("0").truthy());
    assert_eq!(Php::of_value(&Value::Int(1)), number(1.0));
    assert_eq!(Php::of_value(&Value::Null), Php::Null);
    assert_eq!(Php::of_value(&Value::Bool(true)), Php::Bool(true));
    assert_eq!(Php::of_value(&Value::Json("[1]".into())), Php::Array);
    assert_eq!(Php::of_json(&Json::Bool(false)), Php::Bool(false));
    assert_eq!(Php::of_json(&Json::Null), Php::Null);
    assert_eq!(Php::of_json(&Json::Number("x".into())), number(0.0));
    assert_eq!(Php::of_json(&Json::List(Vec::new())), Php::Array);
    assert_eq!(Php::of_value(&Value::Text("t".into())), text("t"));
    assert_eq!(Php::of_value(&Value::Float(0.5)), number(0.5));
}

#[test]
fn answers_read_as_each_service_reads_them() {
    assert_eq!(
        verdicts(200, br#"{"success":true,"score":0.9}"#),
        (true, true)
    );
    let strings = br#"{"success":"false","score":"0.5"}"#;
    assert_eq!(verdicts(200, strings), (false, true));
    assert_eq!(verdicts(200, b"\xff"), (false, false));
    assert_eq!(
        verdicts(500, br#"{"success":true,"score":0.9}"#),
        (false, false)
    );
}

#[test]
fn stored_values_read_as_php_holds_them() {
    assert_eq!(text_of(&Value::Int(3)), "3");
    assert_eq!(text_of(&Value::Float(0.5)), "0.5");
    assert_eq!(text_of(&Value::Bool(true)), "1");
    assert_eq!(text_of(&Value::Bool(false)), "");
    assert_eq!(value_of(&Json::Null), Value::Null);
    assert_eq!(value_of(&Json::Bool(true)), Value::Bool(true));
    assert_eq!(value_of(&Json::Number("2".into())), Value::Int(2));
    assert_eq!(value_of(&Json::Number("2.5".into())), Value::Float(2.5));
    assert_eq!(value_of(&Json::List(Vec::new())), Value::Json("[]".into()));
    assert_eq!(key_value("12"), Value::Int(12));
    assert_eq!(key_value("012"), Value::Text("012".into()));
    let listed = entries(Some(&Json::List(Vec::from([Json::text("s")]))));
    assert_eq!(listed, [("0".into(), Json::text("s"))]);
    assert_eq!(
        entries(Some(&Json::text("k"))),
        [("0".into(), Json::text("k"))]
    );
    assert_eq!(json_of(&Value::Null), Json::Null);
    assert_eq!(json_of(&Value::Bool(true)), Json::Bool(true));
    assert_eq!(json_of(&Value::Int(1)), Json::Number("1".into()));
    assert_eq!(json_of(&Value::Float(1.5)), Json::Number("1.5".into()));
    assert_eq!(json_of(&Value::Text("t".into())), Json::text("t"));
}

#[test]
fn every_service_is_read_from_the_option() {
    let option = r#"{"recaptcha":["0"],"turnstile":{"7":"seven"},"sendinblue":{"api_key":"k"},"stripe":{"api_keys":{"publishable":"p","secret":null}},"constant_contact":{"client_id":"","client_secret":"s"},"recaptcha_v2_v3_warning":true}"#;
    let services = Services::of(&Json::parse(option).unwrap(), &mut |_, value| value);
    assert!(services.recaptcha.is_none());
    let secret = services.turnstile.as_ref().map(|keys| keys.secret.as_str());
    assert_eq!(secret, Some("seven"));
    assert!(services.brevo && !services.stripe && services.v2v3);
    let secret = services.constant_contact.map(|keys| keys.secret);
    assert_eq!(secret, Some("s".into()));
    let option = r#"{"stripe":{"api_keys":{"publishable":"p","secret":"s"}},"recaptcha":"k"}"#;
    let services = Services::of(&Json::parse(option).unwrap(), &mut |_, value| value);
    assert!(services.stripe && services.recaptcha.is_none());
    assert!(services.constant_contact.is_none());
}

#[test]
fn what_the_host_fails_ends_the_service() {
    let host = host("both", "default");
    host.state(|state| state.fails.insert("options.get"));
    assert!(Services::read().is_err());
    assert!(ContactForm7::invoke(Cb::RecaptchaScripts as u32, Vec::new()).is_err());
    assert!(ContactForm7::invoke(Cb::ServiceTags as u32, Vec::new()).is_err());
    for call in [
        "assets.register",
        "assets.enqueue",
        "assets.add-inline",
        "assets.is",
    ] {
        let host = self::host("both", "default");
        host.state(|state| state.fails.insert(call));
        let cb = match call {
            "assets.is" => Cb::ServiceTags,
            _ => Cb::RecaptchaScripts,
        };
        assert!(
            ContactForm7::invoke(cb as u32, Vec::new()).is_err(),
            "{call}"
        );
    }
    let host = self::host("none", "default");
    host.state(|state| {
        state
            .options
            .insert("wpcf7".into(), Value::Text("x".into()))
    });
    assert_eq!(Services::read(), Ok(Services::default()));
    host.state(|state| {
        state
            .options
            .insert("wpcf7".into(), Value::Json("[".into()))
    });
    assert_eq!(Services::read(), Ok(Services::default()));
}

#[test]
fn the_token_field_takes_the_place_of_one_another_extension_adds() {
    let host = host("recaptcha", "default");
    let forms = crate::rest::tests::forms_of(&host, GOLDEN);
    host.add("wpcf7_form_hidden_fields", 10, |_| {
        Value::Json(r#"{"_wpcf7_recaptcha_response":"x","other":"y"}"#.into())
    });
    crate::tests::page_of_the_golden(&host, false);
    let id = forms[0].1;
    host.state(|state| {
        let post = state.posts.iter().find(|post| post.id == id).cloned();
        state.found.posts = post.into_iter().collect();
    });
    let given = Value::Json(format!("{{\"id\":\"{id}\"}}"));
    let Ok(Value::Text(printed)) = ContactForm7::invoke(Cb::Shortcode as u32, vec![given]) else {
        panic!()
    };
    let fields = "<input type=\"hidden\" name=\"_wpcf7_recaptcha_response\" value=\"\" /><input type=\"hidden\" name=\"other\" value=\"y\" />";
    assert!(printed.contains(fields), "{printed}");
}

#[test]
fn what_fails_after_the_check_ends_the_submission() {
    // Leaked, so that a callback can change the site mid submission.
    let host: &'static Host<ContactForm7> = Box::leak(Box::new(self::host("recaptcha", "default")));
    let forms = crate::rest::tests::forms_of(host, GOLDEN);
    host.add("wpcf7_recaptcha_threshold", 10, |args| {
        host.state(|state| state.fails.insert("options.get"));
        args[0].clone()
    });
    let answer = br#"{"success":true,"score":0.9}"#.to_vec();
    host.state(|state| {
        let fields = r#"{"your-name":"A","your-email":"a@example.com","your-subject":"S","_wpcf7_recaptcha_response":"pass"}"#;
        state.post = fields.into();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"127.0.0.1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(b"agent".to_vec())),
        ]
        .into();
        state.values.insert("wp_hash".into(), Value::Text("h".into()));
        let url = String::from(RECAPTCHA_VERIFY);
        state.responses.insert(url, (200, Vec::new(), answer));
    });
    let request = serde_json::json!({
        "method": "POST",
        "route": format!("/contact-form-7/v1/contact-forms/{}/feedback", forms[0].1),
        "params": { "id": forms[0].1.to_string(), "_wpcf7_unit_tag": "u" },
        "content_type": "multipart/form-data",
        "body": "",
    });
    let answer = crate::rest::create_feedback(vec![Value::Json(request.to_string())]);
    let answer = format!("{answer:?}");
    assert!(answer.contains("501"), "{answer}");
    assert_eq!(host.state(|state| state.sent.len()), 1, "{answer}");
    // The API script's URL the host cannot escape ends the footer.
    let _host = self::host("recaptcha", "default");
    ContactForm7::invoke(Cb::RecaptchaScripts as u32, Vec::new()).unwrap();
    assert!(ContactForm7::invoke(Cb::ServiceTags as u32, Vec::new()).is_err());
}

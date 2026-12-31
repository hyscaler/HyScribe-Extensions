// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;
use crate::ContactForm7;

fn form(text: &str, settings: &str) -> ContactForm {
    ContactForm {
        id: 7,
        title: "T".into(),
        locale: "en_US".into(),
        form: text.into(),
        additional_settings: settings.into(),
        ..ContactForm::default()
    }
}

fn host(post: &str, agent: &str) -> Host<ContactForm7> {
    let host = Host::<ContactForm7>::new();
    host.state(|state| {
        state.post = post.into();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"10.0.0.1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(agent.as_bytes().to_vec())),
        ]
        .into();
        state
            .values
            .insert("wp_hash".into(), Value::Text("h".into()));
    });
    host
}

#[test]
fn posted_text_is_cleaned_as_php_cleans_it() {
    assert_eq!(no_null("a\u{1}b\\\\00c\\x\\"), "abc\\x\\");
    assert_eq!(no_null("\t\n\r\u{7f}"), "\t\n\r\u{7f}");
    assert_eq!(absint(" -12x"), 12);
    assert_eq!(absint("+3"), 3);
    assert_eq!(absint("x"), 0);
    assert_eq!(
        canonical("a \t\r\n b\u{3000}\u{3000}c\u{ff21}").as_deref(),
        Some("a b cA")
    );
    assert_eq!(canonical("&amp;"), None);
    assert_eq!(canonical("\u{ff71}"), None);
    assert_eq!(code_units("a\r\nb\r😀"), 6);
    assert_eq!(sanitize_unit_tag("wpcf7-f1_o2!é"), "wpcf7-f1_o2");
}

#[test]
fn values_are_checked_as_the_schema_s_rules_check_them() {
    for (email, valid) in [
        ("a@example.com", true),
        ("a.b+c@x-y.example", true),
        ("@a.example", false),
        ("a@b.c", false),
        ("a b@example.com", false),
        ("a@exa..mple.com", false),
        ("a@.example.com", false),
        ("a@example", false),
        ("a@-x.example", false),
        ("a@x_y.example", false),
        ("a@x.example.", false),
        ("a@x-.example", false),
        ("a@x.example ", false),
        ("plainaddress", false),
    ] {
        assert_eq!(is_email(email), valid, "{email}");
    }
    for (url, valid) in [
        ("http://x", true),
        ("https:x", true),
        ("HTTP://x", false),
        ("ftp://x", false),
        ("http:80", false),
        ("1http://x", false),
        ("a+b://x", false),
        ("http:12345", false),
        ("http:123456", true),
        ("http:80?x", true),
        ("http:80/x", false),
        ("nocolon", false),
    ] {
        assert_eq!(is_url(url), valid, "{url}");
    }
    for (tel, valid) in [
        ("+81 (3) 1234-5678", true),
        ("0012345", true),
        ("001234", false),
        ("123456#99", true),
        ("12345", false),
        ("1234567890123456", false),
        ("12a456", false),
        ("+", false),
    ] {
        assert_eq!(is_tel(tel), valid, "{tel}");
    }
    assert_eq!(threshold(Some("0".into())), None);
    let _host = host("{}", "agent");
    let unlimited = form(
        "[text t maxlength:0] [textarea a minlength:0 maxlength:0]",
        "",
    );
    let mut sub = Submission::new(&unlimited).unwrap();
    assert_eq!(sub.validate(), Ok(()));
    assert!(sub.invalid.is_empty());
    assert_eq!(threshold(Some("12".into())), Some(12));
    assert!(Check::Enum(vec!["a\r\nb".into()]).passes(&["a\nb".into()]));
    assert!(!Check::MinLength(3).passes(&["ab".into()]));
    assert!(Check::MinLength(3).passes(&[]));
}

#[test]
fn rules_follow_the_modules_order() {
    let text = "[select s first_as_label \"Pick\" \"a\" \"a\" \"\"] [select s \"b\"] [checkbox f free_text \"x\"] [radio r \"p\"]";
    let _host = host(r#"{"s":"Pick","f":"y","r":"p"}"#, "agent");
    let contact = form(text, "");
    let mut sub = Submission::new(&contact).unwrap();
    assert_eq!(sub.validate(), Ok(()));
    let undefined = "Undefined value was submitted through this field.";
    assert_eq!(sub.invalid, [("s".into(), undefined.into(), None)]);
    for (text, post) in [
        ("[select s data:x]", "{}"),
        ("[select s \"&amp;|v\"]", r#"{"s":"x"}"#),
        ("[checkbox c \"&amp;\"]", "{}"),
        ("[select s \"x\"]", r#"{"s":"\uff71"}"#),
    ] {
        let _host = host(post, "agent");
        let contact = form(text, "");
        let refusal = Submission::new(&contact).and_then(|mut sub| sub.validate());
        assert!(refusal.is_err(), "{text}");
    }
}

fn value_of(sub: &Submission<'_>, name: &str) -> String {
    sub.posted
        .iter()
        .find(|(key, _)| key == name)
        .unwrap()
        .1
        .encode()
}

#[test]
fn checkboxes_pipe_and_take_free_text() {
    let text =
        "[checkbox c free_text \"a|A\" \"Other\"] [select s \"x|X\"] [acceptance ok] [hidden h]";
    let post = r#"{"c":["a","Other"],"_wpcf7_free_text_c":" more ","s":{"0":"x","1":7},"ok":"1"}"#;
    let _host = host(post, "agent");
    let form = form(text, "");
    let sub = Submission::new(&form).unwrap();
    let value = |name: &str| {
        sub.posted
            .iter()
            .find(|(key, _)| key == name)
            .unwrap()
            .1
            .encode()
    };
    assert_eq!(value("c"), r#"["A","Other more"]"#);
    assert_eq!(value("s"), r#"["X","7"]"#);
    assert_eq!(
        (value("ok"), value("h")),
        (r#"["1"]"#.into(), r#""""#.into())
    );
    let _host = host(r#"{"s":[["x"]]}"#, "agent");
    let sub = Submission::new(&form).unwrap();
    assert_eq!(
        value_of(&sub, "s"),
        r#"[["x"]]"#,
        "an array of arrays is not piped"
    );
    let _host = host("[1]", "agent");
    let sub = Submission::new(&form).unwrap();
    assert_eq!(value_of(&sub, "s"), "[]");
    let _host = host(r#"{"c":""}"#, "agent");
    let sub = Submission::new(&form).unwrap();
    assert_eq!(
        sub.posted.iter().find(|(key, _)| key == "c").unwrap().1,
        Json::List(Vec::new())
    );
}

#[test]
fn acceptance_and_spam_checks_follow_php() {
    let text = "[acceptance a] [acceptance b optional] [acceptance c invert] [text t]";
    let _host = host(r#"{"a":"1","c":"","t":"Hello Viagra"}"#, "agent");
    let form = form(text, "");
    let sub = Submission::new(&form).unwrap();
    assert!(sub.accepted());
    let _host = host(r#"{"a":"1","c":"1"}"#, "agent");
    assert!(!Submission::new(&form).unwrap().accepted());
    let site = host(r#"{"t":"Hello Viagra"}"#, "agent");
    let spam = |keys: Value| {
        site.state(|state| state.options.insert("disallowed_keys".into(), keys));
        crate::rest::spam(&Submission::new(&form).unwrap())
    };
    assert_eq!(spam(Value::Text("x\n  viagra  \n".into())), Ok(true));
    assert_eq!(
        spam(Value::Text("10.0.0".into())),
        Ok(true),
        "the client's address"
    );
    assert_eq!(spam(Value::Text("v".into())), Ok(false), "too short a word");
    assert_eq!(spam(Value::Int(10)), Ok(true));
    assert_eq!(spam(Value::Null), Ok(false));
    site.state(|state| {
        state.options.remove("disallowed_keys");
        state
            .server
            .insert("HTTP_USER_AGENT".into(), Some(b"ab".to_vec()));
    });
    assert_eq!(
        crate::rest::spam(&Submission::new(&form).unwrap()),
        Ok(false),
        "two characters"
    );
    site.state(|state| state.fails.insert("options.get"));
    assert!(crate::rest::spam(&Submission::new(&form).unwrap()).is_err());
    let subscribers = self::form(text, "subscribers_only: on");
    site.state(|state| state.server.insert("HTTP_USER_AGENT".into(), None));
    assert_eq!(
        crate::rest::spam(&Submission::new(&subscribers).unwrap()),
        Ok(false)
    );
}

#[test]
fn messages_are_the_form_s_or_their_defaults() {
    let host = host("{}", "agent");
    let mut form = form("[text t]", "");
    form.messages = Json::parse(r#"{"spam":"<b>Bad</b> [t]","mail_sent_ok":7}"#).unwrap();
    let sub = Submission::new(&form).unwrap();
    assert_eq!(sub.message("mail_sent_ok"), Ok("7".into()));
    assert_eq!(
        sub.message("invalid_required"),
        Ok("Please fill out this field.".into())
    );
    assert_eq!(sub.message("unknown"), Ok(String::new()));
    assert!(sub.message("spam").is_err(), "the host strips the tags");
    host.state(|state| {
        state
            .values
            .insert("wp_strip_all_tags".into(), Value::Text("Bad".into()))
    });
    assert_eq!(sub.message("spam"), Ok("Bad".into()));
}

#[test]
fn the_hash_covers_the_half_hour_the_client_and_the_data() {
    let host = host(
        r#"{"_wpcf7_unit_tag":"u!","t":" a ","x":["b","c"]}"#,
        "agent",
    );
    host.state(|state| {
        state.now = 1801;
        state.values.insert(
            "wp_hash[Text(\"2, 10.0.0.1, u, a, b, c\"), Text(\"wpcf7_submission\")]".into(),
            Value::Text("signed".into()),
        );
    });
    let form = form("[text t]", "");
    let sub = Submission::new(&form).unwrap();
    assert_eq!(sub.posted_data_hash, "signed");
    host.state(|state| state.fails.insert("clock.time"));
    assert!(Submission::new(&form).is_err());
}

#[test]
fn what_is_not_ported_refuses() {
    let host = host("{}", "agent");
    assert!(Submission::new(&form("[date d]", "")).is_err());
    assert!(schema(&form("[date d]", "")).is_err());
    let validation = form("[acceptance a]", "acceptance_as_validation: on");
    assert!(Submission::new(&validation).is_err());
    let plain = form("[text t] [submit \"Go\"] [text t]", "");
    host.state(|state| state.post = "not json".into());
    let posted = Submission::new(&plain).unwrap().posted;
    assert_eq!(posted, [("t".to_string(), Json::text(""))]);
    for fails in ["superglobals.post", "superglobals.server"] {
        host.state(|state| state.fails = [fails].into());
        assert!(Submission::new(&plain).is_err(), "{fails}");
    }
    host.state(|state| {
        state.fails.clear();
        state.server.remove("HTTP_USER_AGENT");
    });
    assert!(Submission::new(&plain).is_err(), "an unserved user agent");
}

#[test]
fn a_rule_s_error_is_filtered_when_the_rule_fails() {
    let _host = host("{}", "agent");
    let mut required = form("[text* t]", "");
    required.messages = Json::parse(r#"{"invalid_required":"[_url]"}"#).unwrap();
    assert!(Submission::new(&required).unwrap().validate().is_err());
}

#[test]
fn only_checkboxes_take_free_text_and_each_select_its_values() {
    let text = "[select s free_text \"x\"] [checkbox c \"y\"] [select t \"z\"]";
    let post =
        r#"{"s":"x","_wpcf7_free_text_s":"more","c":"y","_wpcf7_free_text_c":"more","t":"q"}"#;
    let _host = host(post, "agent");
    let contact = form(text, "");
    let mut sub = Submission::new(&contact).unwrap();
    assert_eq!(
        (value_of(&sub, "s"), value_of(&sub, "c")),
        (r#"["x"]"#.into(), r#"["y"]"#.into())
    );
    assert_eq!(sub.validate(), Ok(()));
    assert_eq!(
        sub.invalid
            .iter()
            .map(|(name, ..)| name.as_str())
            .collect::<Vec<_>>(),
        ["t"]
    );
}

#[test]
fn texts_and_textareas_have_their_own_default_lengths() {
    let long = "a".repeat(401);
    let post = format!(r#"{{"t":"{long}","a":"{long}"}}"#);
    let _host = host(&post, "agent");
    let contact = form("[text t] [textarea a]", "");
    let mut sub = Submission::new(&contact).unwrap();
    assert_eq!(sub.validate(), Ok(()));
    assert_eq!(
        sub.invalid
            .iter()
            .map(|(name, ..)| name.as_str())
            .collect::<Vec<_>>(),
        ["t"]
    );
}

#[test]
fn numbers_are_read_as_number_rule_reads_them() {
    for (text, valid) in [
        ("12", true),
        ("-12", true),
        ("1.5", true),
        (".5", true),
        ("-.5e+3", true),
        ("1E5", true),
        ("1e-2", true),
        ("", false),
        ("-", false),
        ("+1", false),
        ("--1", false),
        ("1.", false),
        (".", false),
        ("a.5", false),
        ("1.2.3", false),
        ("1e", false),
        ("1e+-2", false),
        ("1e2e3", false),
        ("0x1f", false),
        ("NaN", false),
        ("inf", false),
    ] {
        assert_eq!(is_number(text), valid, "{text}");
    }
    let passes = |check: Check, value: &str| check.passes(&[value.into()]);
    let (min, max) = (
        || Check::MinNumber("-1".into()),
        || Check::MaxNumber("2.5".into()),
    );
    let within = |value: &str| (passes(min(), value), passes(max(), value));
    assert_eq!(within("-1"), (true, true));
    assert_eq!(within("-1.01"), (false, true));
    assert_eq!(within("25e-1"), (true, true));
    assert_eq!(within("1e1"), (true, false));
    assert_eq!(within("word"), (true, true));
    assert!(!Check::Number.passes(&["1".into(), "word".into()]));
}

#[test]
fn number_and_range_fields_have_their_rules_after_the_checkboxes() {
    let form = form(
        "[select* s \"a\"][number n min:-1 max:x][range* r max:5][range q][checkbox* c \"a\"]",
        "",
    );
    let schema = schema(&form).unwrap();
    let rules: Vec<String> = schema
        .get("rules")
        .unwrap()
        .items()
        .into_iter()
        .map(|rule| {
            let text = |key: &str| rule.get(key).map(Json::string).unwrap_or_default();
            format!("{} {} {}", text("field"), text("rule"), text("threshold"))
        })
        .collect();
    let expected = [
        "c required ",
        "n number ",
        "n minnumber -1",
        "r required ",
        "r number ",
        "r minnumber 0",
        "r maxnumber 5",
        "q number ",
        "q minnumber 0",
        "q maxnumber 100",
        "s required ",
        "c enum ",
        "s enum ",
    ];
    assert_eq!(rules, expected);
}

#[test]
fn types_other_extensions_add_are_submitted_unless_they_upload() {
    let host = host(r#"{"u":"x","w":"y","n":"z"}"#, "agent");
    let types = r#"{"upload":{"name-attr":true,"file-uploading":true},"wide":true,"note":{"name-attr":true,"not-for-mail":true}}"#;
    host.add("hyscribe_wpcf7_form_tag_types", 10, |_| {
        Value::Json(types.into())
    });
    crate::form_tag::forget_added();
    assert_eq!(
        Submission::new(&form("[upload u]", "")).err().as_deref(),
        Some("submissions of [upload] are not ported")
    );
    let both = form("[wide w] [note n]", "");
    let sub = Submission::new(&both).unwrap();
    assert_eq!(value_of(&sub, "w"), "\"y\"");
    assert_eq!(value_of(&sub, "n"), "\"z\"", "kept as posted");
    let answer = std::rc::Rc::new(std::cell::RefCell::new(Value::Json("[\"a\"]".into())));
    let given = answer.clone();
    host.add("wpcf7_posted_data", 10, move |_| given.borrow().clone());
    let wide = form("[wide w]", "");
    let sub = Submission::new(&wide).unwrap();
    assert_eq!(
        sub.posted,
        [("0".to_string(), Json::text("a"))],
        "a list's keys"
    );
    for kept in [Value::Json("true".into()), Value::Text("x".into())] {
        *answer.borrow_mut() = kept;
        let sub = Submission::new(&wide).unwrap();
        assert_eq!(value_of(&sub, "w"), "\"y\"");
    }
    crate::form_tag::forget_added();
}

#[test]
fn the_disallowed_list_is_read_after_wpcf7_spam() {
    let host = std::rc::Rc::new(host(r#"{"t":"x"}"#, "agent"));
    let failing = std::rc::Rc::downgrade(&host);
    host.add("wpcf7_spam", 10, move |args| {
        let failing = failing.upgrade().unwrap();
        failing.state(|state| state.fails.insert("options.get"));
        args[0].clone()
    });
    let plain = form("[text t]", "");
    assert!(crate::rest::spam(&Submission::new(&plain).unwrap()).is_err());
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;
use crate::ContactForm7;
use crate::form::ContactForm;

fn form() -> ContactForm {
    ContactForm {
        id: 7,
        title: "T".into(),
        locale: "en_US".into(),
        form: "[text name] [checkbox c \"a\" \"b\"] [text z.dot]".into(),
        ..ContactForm::default()
    }
}

fn host(post: &str) -> Host<ContactForm7> {
    let host = Host::<ContactForm7>::new();
    host.state(|state| {
        state.post = post.into();
        state.server = [
            ("REMOTE_ADDR".into(), Some(b"::1".to_vec())),
            ("HTTP_USER_AGENT".into(), Some(b"agent".to_vec())),
        ]
        .into();
        let text = |text: &str| Value::Text(text.into());
        state.options.insert("blogname".into(), text("A &amp; B &#039;&#x27;&quot;&#34;&lt;&#060;&gt;&#62;&#038;&#x26;&#x22;&#x3c;&#61;&nope;&#;&#x;&"));
        state.options.insert("home".into(), text("https://www.example.org/x"));
        state.options.insert("admin_email".into(), Value::Int(5));
        state.values.insert("wp_hash".into(), text("h"));
    });
    host
}

#[test]
fn tags_are_replaced_as_php_replaces_them() {
    let _host = host(r#"{"name":" Bo ","c":["a","b"],"z_dot":"d","raw":"r\u0001"}"#);
    let form = form();
    let sub = Submission::new(&form).unwrap();
    let plain = Mail::default();
    let replace = |text: &str| replace_tags(&sub, text, plain).unwrap();
    assert_eq!(
        replace("[name] [ name \"v\" 'w' ] [[name]] [[name] [c]"),
        "Bo Bo [name] Bo a, b"
    );
    assert_eq!(
        replace("[z.dot] [_raw_raw] [_raw_none] [unknown] [9x] [name \"open] [ ]"),
        "d r  [unknown] [9x] [name \"open] [ ]"
    );
    assert_eq!(
        replace("[_remote_ip] [wpcf7.user_agent] [_invalid_fields] [_contact_form_title]"),
        "::1 agent 0 T"
    );
    assert_eq!(
        replace("[_site_title]"),
        "A & B ''\"\"<<>>&&\"&#x3c;&#61;&nope;&#;&#x;&"
    );
    assert_eq!(
        replace("[_site_url] [_site_domain] [_site_admin_email] [_site_description]|"),
        "https://www.example.org/x example.org 5 |"
    );
    assert_eq!(
        replace("[_post_id] [_user_login] [_user_x]|"),
        "  [_user_x]|"
    );
    assert_eq!(
        replace("[wpcf7.site_title] [nam [name\"x\"]"),
        "[wpcf7.site_title] [nam [name\"x\"]"
    );
    for refused in ["[_url]", "[_date]", "[_format_name \"Y\"]", "[wpcf7.time]"] {
        assert!(replace_tags(&sub, refused, plain).is_err(), "{refused}");
    }
    let blank = Mail {
        exclude_blank: true,
        ..Mail::default()
    };
    let lines = "a [none]\n[_post_id]\n[name] [_post_id]\nfixed";
    assert_eq!(
        replace_tags(&sub, lines, blank).unwrap(),
        "a [none]\nBo \nfixed"
    );
}

#[test]
fn logged_in_details_and_post_details_are_not_ported() {
    let host = host(r#"{"_wpcf7_container_post":"3"}"#);
    host.state(|state| state.user = 2);
    let form = form();
    let sub = Submission::new(&form).unwrap();
    for refused in ["[_post_title]", "[_user_email]"] {
        assert!(
            replace_tags(&sub, refused, Mail::default()).is_err(),
            "{refused}"
        );
    }
    host.state(|state| state.fails.insert("options.get"));
    assert!(replace_tags(&sub, "[_site_title]", Mail::default()).is_err());
    assert!(special_tags(&sub).is_err());
}

#[test]
fn special_tags_cross_as_the_mail_replaces_them() {
    let host = host("{}");
    let form = form();
    let sub = Submission::new(&form).unwrap();
    let tags = special_tags(&sub).unwrap();
    assert_eq!(tags.get("_remote_ip"), Some(&Json::text("::1")));
    assert_eq!(tags.get("_site_domain"), Some(&Json::text("example.org")));
    assert_eq!(tags.get("_post_id"), Some(&Json::text("")));
    assert_eq!(tags.get("_user_display_name"), Some(&Json::text("")));
    host.state(|state| {
        state.post = r#"{"_wpcf7_container_post":"3"}"#.into();
        state.user = 2;
    });
    let sub = Submission::new(&form).unwrap();
    let Json::Map(tags) = special_tags(&sub).unwrap() else {
        panic!("not a map")
    };
    let names: Vec<&str> = tags.iter().map(|(name, _)| name.as_str()).collect();
    assert_eq!(names.len(), 9);
    assert_eq!(names.last(), Some(&"_site_admin_email"));
}

#[test]
fn mail_is_composed_as_php_composes_it() {
    let _host = host(r#"{"name":"Bo"}"#);
    let form = form();
    let sub = Submission::new(&form).unwrap();
    let template = Json::parse(
        r#"{"subject":"S\r\n[name]","sender":"[name] <a@b.c>","body":"B","recipient":"x@y.z,[name]","additional_headers":"Cc: [name]\r\nnone\nX: [c]","exclude_blank":"1"}"#,
    )
    .unwrap();
    let message = compose(&sub, ("mail", &template), false).unwrap();
    assert_eq!(message.to, ["x@y.z", "Bo"]);
    assert_eq!(
        (message.subject.as_str(), message.body.as_str()),
        ("SBo", "B")
    );
    assert_eq!(
        message.headers,
        [
            "From: Bo <a@b.c>",
            "X-WPCF7-Content-Type: text/plain",
            "Cc: Bo",
            "X:"
        ]
    );
    assert_eq!(strip_newline(" a\r\nb "), "ab");
}

#[test]
fn what_a_template_cannot_replace_refuses() {
    let host = host("{}");
    let form = form();
    let sub = Submission::new(&form).unwrap();
    for template in [
        r#"{"subject":"[_url]"}"#,
        r#"{"additional_headers":"X: [_url]"}"#,
    ] {
        assert!(
            compose(&sub, ("mail", &Json::parse(template).unwrap()), false).is_err(),
            "{template}"
        );
    }
    host.state(|state| state.fails.insert("options.get"));
    for tag in [
        "[_site_description]",
        "[_site_url]",
        "[_site_domain]",
        "[_site_admin_email]",
    ] {
        assert!(replace_tags(&sub, tag, Mail::default()).is_err(), "{tag}");
    }
}

#[test]
fn other_extensions_change_a_replaced_tag_as_php_reads_it() {
    let host = host(r#"{"name":" Bo ","c":["a","b"],"raw":"r"}"#);
    let form = form();
    let sub = Submission::new(&form).unwrap();
    let seen = std::rc::Rc::new(std::cell::RefCell::new(Vec::new()));
    let held = seen.clone();
    host.add("wpcf7_mail_tag_replaced", 10, move |args| {
        held.borrow_mut().push(args.clone());
        let tag = args[3].clone();
        let Value::Json(tag) = tag else { panic!() };
        match Json::parse(&tag)
            .unwrap()
            .get("tag_name")
            .unwrap()
            .string()
            .as_str()
        {
            "name" => Value::Int(7),
            "c" => Value::Bool(true),
            "z.dot" => Value::Bool(false),
            "_site_url" => Value::Text(" site ".into()),
            "_raw_raw" => Value::Float(1.5),
            "none" => Value::Null,
            _ => args[0].clone(),
        }
    });
    let replace = |text: &str, dry| {
        let mail = Mail {
            dry,
            ..Mail::default()
        };
        replace_tags(&sub, text, mail).unwrap()
    };
    let text = "[name] [c] [z.dot] [_site_url] [_raw_raw] [none] [[name]]";
    assert_eq!(
        replace(text, true),
        "Bo a, b  https://www.example.org/x r [none] [name]"
    );
    assert!(seen.borrow().is_empty(), "a dry run fires nothing");
    assert_eq!(replace(text, false), "7 1  site 1.5 [none] [name]");
    let seen = seen.take();
    assert_eq!(seen.len(), 6);
    assert_eq!(
        seen[0],
        [
            Value::Text("Bo".into()),
            Value::Text("Bo".into()),
            Value::Bool(false),
            Value::Json(r#"{"tag_name":"name","field_name":"name"}"#.into()),
        ]
    );
    assert_eq!(seen[1][1], Value::Json(r#"["a","b"]"#.into()));
    assert_eq!(
        seen[2][..2],
        [Value::Text(String::new()), Value::Text(String::new())]
    );
    assert_eq!(seen[3][0], Value::Null);
    assert_eq!(seen[4][1], Value::Text("r".into()));
    host.add("wpcf7_mail_tag_replaced", 20, |_| Value::Json("[]".into()));
    assert!(
        replace_tags(&sub, "[name]", Mail::default()).is_err(),
        "an array"
    );
}

#[test]
fn other_extensions_change_the_components_as_php_reads_them() {
    let host = host(r#"{"name":"Bo"}"#);
    let form = form();
    let sub = Submission::new(&form).unwrap();
    let template = Json::parse(
        r#"{"subject":"S [name]","sender":"a@b.c","body":"B","recipient":"x@y.z","additional_headers":"Cc: [name]\nX: y"}"#,
    )
    .unwrap();
    let seen = std::rc::Rc::new(std::cell::RefCell::new(Vec::new()));
    let (held, answer) = (
        seen.clone(),
        std::rc::Rc::new(std::cell::RefCell::new(None)),
    );
    let given = answer.clone();
    host.add("wpcf7_mail_components", 10, move |args| {
        held.borrow_mut().push(args.clone());
        given.borrow().clone().unwrap_or_else(|| args[0].clone())
    });
    let message = compose(&sub, ("mail_2", &template), false).unwrap();
    assert_eq!(
        (message.subject.as_str(), message.to.as_slice()),
        ("S Bo", ["x@y.z".to_string()].as_slice())
    );
    let seen = seen.take();
    assert_eq!(
        seen[0][0],
        Value::Json(r#"{"subject":"S Bo","sender":"a@b.c","body":"B","recipient":"x@y.z","additional_headers":"Cc: Bo\nX: y","attachments":[]}"#.into())
    );
    assert_eq!(seen[0][2], Value::Json(r#"{"name":"mail_2"}"#.into()));
    let Value::Json(form_json) = &seen[0][1] else {
        panic!()
    };
    assert!(
        form_json
            .starts_with(r#"{"id":7,"title":"T","locale":"en_US","form_tags":[{"type":"text""#)
    );
    *answer.borrow_mut() = Some(Value::Json(
        r#"{"subject":"A\nB","sender":"s@t.u","body":"Body","recipient":"r@s.t,\nq@s.t","additional_headers":"X: 1\r\n Y: 2 "}"#.into(),
    ));
    let message = compose(&sub, ("mail", &template), false).unwrap();
    assert_eq!(message.subject, "AB");
    assert_eq!(message.body, "Body");
    assert_eq!(message.to, ["r@s.t", "q@s.t"]);
    assert_eq!(message.headers[0], "From: s@t.u");
    assert_eq!(&message.headers[2..], ["X: 1", "Y: 2"]);
    *answer.borrow_mut() = Some(Value::Json("[]".into()));
    let message = compose(&sub, ("mail", &template), false).unwrap();
    assert_eq!((message.subject.as_str(), message.body.as_str()), ("", ""));
    *answer.borrow_mut() = Some(Value::Text("not an array".into()));
    assert_eq!(
        compose(&sub, ("mail", &template), false).unwrap().subject,
        "S Bo"
    );
    *answer.borrow_mut() = Some(Value::Json(r#"{"attachments":["x.pdf"]}"#.into()));
    assert!(
        compose(&sub, ("mail", &template), false).is_err(),
        "an attachment"
    );
    assert!(
        compose(&sub, ("mail", &template), true).is_ok(),
        "nothing fires in a dry run"
    );
}

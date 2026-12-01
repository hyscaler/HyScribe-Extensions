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
    let message = compose(&sub, &template).unwrap();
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
            compose(&sub, &Json::parse(template).unwrap()).is_err(),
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

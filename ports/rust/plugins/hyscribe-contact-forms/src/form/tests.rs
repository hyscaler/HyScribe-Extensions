// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::query::{Found, Post};
use hyscribe_sdk::test::Host;

use super::*;
use crate::ContactForm7;
use crate::tests::unhex;

/// PHP's `form_html()`, `reference/form-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/form.tsv");

fn page(in_loop: bool) -> Page {
    Page {
        request_uri: "/sample-page/?a=1&b=2".into(),
        home: "http://127.0.0.1:8081".into(),
        html_type: "text/html".into(),
        in_loop: in_loop.then_some(1),
        rtl: false,
    }
}

#[test]
fn forms_print_as_php_prints_them() {
    let _host = Host::<ContactForm7>::new();
    let mut failures = Vec::new();
    for line in GOLDEN.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let form = ContactForm {
            id: f[0].parse().unwrap(),
            locale: f[3].into(),
            form: unhex(f[1]),
            additional_settings: unhex(f[2]),
            ..ContactForm::default()
        };
        let atts: BTreeMap<String, String> = serde_json::from_str(&unhex(f[4])).unwrap();
        let expected = unhex(f[7]);
        let mut page = page(f[5] == "1");
        if expected.contains("wpcf7-invalid-action-url") {
            page.request_uri = "//evil".into();
        }
        let count: u32 = f[6].parse().unwrap();
        let mut found = count.saturating_sub(1);
        match form_html(&form, &atts, &page, &mut found) {
            Ok(got) if got == expected && (count == 0 || found == count) => {}
            got => failures.push(format!(
                "{:?}\n  PHP:  {expected:?}\n  port: {got:?}",
                form.form
            )),
        }
    }
    assert_eq!(GOLDEN.lines().count(), 23);
    assert!(failures.is_empty(), "{}", failures.join("\n"));
}

fn form(text: &str) -> ContactForm {
    ContactForm {
        id: 7,
        locale: "en_US".into(),
        form: text.into(),
        ..ContactForm::default()
    }
}

#[test]
fn what_is_not_ported_refuses() {
    let host = Host::<ContactForm7>::new();
    let atts = BTreeMap::new();
    let page = page(false);
    let refused = |text: &str| form_html(&form(text), &atts, &page, &mut 0).is_err();
    assert!(refused("[file f]") && refused("[quiz q]") && refused("[text t default:get]"));
    let mut empty = form("[text t]");
    empty.locale.clear();
    let rtl = Page {
        rtl: true,
        ..page.clone()
    };
    let html = form_html(&empty, &atts, &rtl, &mut 0).unwrap();
    assert!(
        html.contains(" lang=\"\" dir=\"rtl\" "),
        "the site's direction"
    );
    for keys in [r#"{"recaptcha":{"k":"s"}}"#, r#"{"turnstile":{"k":"s"}}"#] {
        host.state(|state| {
            state
                .options
                .insert("wpcf7".into(), Value::Json(keys.into()))
        });
        assert!(refused("[text t]"));
    }
    host.state(|state| {
        state
            .options
            .insert("wpcf7".into(), Value::Json(r#"{"recaptcha":[]}"#.into()))
    });
    assert!(!refused("[text t]"));
    host.state(|state| {
        state
            .options
            .insert("wpcf7".into(), Value::Json("[".into()))
    });
    assert!(!refused("[text t]"));
    host.state(|state| state.fails.insert("options.get"));
    assert!(refused("[text t]"));
}

#[test]
fn actions_may_be_absolute_urls_of_the_site() {
    let _host = Host::<ContactForm7>::new();
    let mut page = page(false);
    page.html_type = "application/xhtml+xml".into();
    page.request_uri = "http://127.0.0.1:8081/x#old".into();
    let html = form_html(&form("[text t]"), &BTreeMap::new(), &page, &mut 1).unwrap();
    assert!(
        html.contains(" xml:lang=\"en-US\" ")
            && html.contains("action=\"http://127.0.0.1:8081/x#wpcf7-f7-o2\"")
    );
    page.request_uri = "http://elsewhere.test/x".into();
    let html = form_html(&form("[text t]"), &BTreeMap::new(), &page, &mut 1).unwrap();
    assert!(html.contains("wpcf7-invalid-action-url"));
}

#[test]
fn only_doubled_brackets_escape_a_form_tag() {
    let mut render = Render::new(BTreeMap::new());
    let html = replace_all_form_tags("[response]]", &mut render).unwrap();
    assert_eq!(
        html,
        "<div class=\"wpcf7-response-output\" aria-hidden=\"true\"></div>]"
    );
}

#[test]
fn subscribers_get_a_nonce() {
    let host = Host::<ContactForm7>::new();
    host.state(|state| {
        state.user = 3;
        state.caps.insert("wpcf7_submit".into());
    });
    let mut subscribers = form("[text t]");
    subscribers.additional_settings = "subscribers_only: on".into();
    let html = form_html(&subscribers, &BTreeMap::new(), &page(false), &mut 0).unwrap();
    assert!(html.contains("<input type=\"hidden\" name=\"_wpnonce\" value=\"nonce-wp_rest\" />"));
    let html = form_html(&form("[text t]"), &BTreeMap::new(), &page(false), &mut 0).unwrap();
    assert!(!html.contains("_wpnonce"), "only with subscribers_only");
}

#[test]
fn settings_and_locales_read_as_php_reads_them() {
    let mut f = form("");
    f.additional_settings = "x y: on\ndemo_mode\t : true \r\ndemo_mode: off\n9_a:1".into();
    assert!(f.is_true("demo_mode") && f.is_true("9_a") && !f.is_true("x y"));
    for (locale, valid) in [
        ("en", true),
        ("ary", true),
        ("en_US", true),
        ("en_U", false),
        ("e", false),
        ("enus", false),
        ("En", false),
        ("en_", false),
        ("en_U1", false),
        ("pt_BR_x", true),
    ] {
        f.locale = locale.into();
        assert_eq!(f.locale() == locale, valid, "{locale}");
    }
    assert_eq!(short_lang("de-de-formal"), Some("de-de"));
    assert_eq!(short_lang("de-de"), None);
    assert_eq!(short_lang("de-1-x"), None);
    assert_eq!(
        esc_url("/a?b=1&c='2'&amp;#x"),
        "/a?b=1&#038;c=&#039;2&#039;&#038;#x"
    );
}

fn post(id: u64, post_type: &str) -> Post {
    Post {
        id,
        post_type: post_type.into(),
        title: "Contact form 1".into(),
        ..Post::default()
    }
}

#[test]
fn forms_are_found_by_id_hash_and_title() {
    let host = Host::<ContactForm7>::new();
    host.state(|state| {
        state.posts = vec![post(5, POST_TYPE), post(6, "page")];
        let text = |text: &str| vec![Value::Text(text.into())];
        state
            .meta
            .insert((ObjectKind::Post, 5, "_form".into()), text("[text t]"));
        state
            .meta
            .insert((ObjectKind::Post, 5, "_locale".into()), text("en_US"));
        state.meta.insert(
            (ObjectKind::Post, 5, "_additional_settings".into()),
            vec![Value::Int(1)],
        );
    });
    let found = ContactForm::find(5).unwrap().unwrap();
    assert_eq!(
        (found.form.as_str(), found.additional_settings.as_str()),
        ("[text t]", "1")
    );
    assert_eq!(ContactForm::find(6), Ok(None));
    assert_eq!(ContactForm::find(9), Ok(None));
    assert_eq!(ContactForm::by_hash("abc12"), Ok(None));
    assert_eq!(ContactForm::by_hash("abc123g"), Ok(None));
    assert_eq!(ContactForm::by_hash("abc1234"), Ok(None));
    assert_eq!(ContactForm::by_title(""), Ok(None));
    host.state(|state| {
        state.found = Found {
            posts: vec![post(5, POST_TYPE)],
            total: 1,
            max_pages: 1,
        }
    });
    assert_eq!(
        ContactForm::by_title("Contact form 1").unwrap().unwrap().id,
        5
    );
    assert_eq!(ContactForm::by_hash("abcdef0").unwrap().unwrap().id, 5);
    host.state(|state| {
        let queries = &state.queries;
        assert!(
            queries[0].contains(
                r#""meta_query":[{"key":"_hash","compare":"REGEXP","value":"^abc1234"}]"#
            )
        );
        assert!(
            queries[1].contains(r#""title":"Contact form 1""#)
                && queries[1].contains(r#""post_type":"wpcf7_contact_form""#)
        );
        state
            .meta
            .insert((ObjectKind::Post, 5, "_locale".into()), vec![Value::Null]);
    });
    assert_eq!(ContactForm::find(5).unwrap().unwrap().locale, "");
    for fails in ["query.get-post", "meta.get"] {
        host.state(|state| state.fails = [fails].into());
        assert!(ContactForm::find(5).is_err());
    }
    host.state(|state| state.fails = ["query.posts"].into());
    assert!(ContactForm::by_title("x").is_err());
}

#[test]
fn other_extensions_answers_are_read_as_php_reads_them() {
    let host = Host::<ContactForm7>::new();
    host.state(|state| {
        state.posts.push(Post {
            id: 9,
            post_type: POST_TYPE.into(),
            ..Post::default()
        });
        let key = |key: &str| (ObjectKind::Post, 9, String::from(key));
        state
            .meta
            .insert(key("_form"), vec![Value::Text("[text a]".into())]);
        let mail = Value::Json(r#"{"body":"B"}"#.into());
        state.meta.insert(key("_mail"), vec![mail]);
    });
    let answer = std::rc::Rc::new(std::cell::RefCell::new(Value::Null));
    let given = answer.clone();
    host.add("wpcf7_contact_form_properties", 10, move |args| {
        let answer = given.borrow().clone();
        if answer == Value::Null {
            args[0].clone()
        } else {
            answer
        }
    });
    let found = || ContactForm::find(9).unwrap().unwrap();
    let form = found();
    assert_eq!(
        (form.form.as_str(), &form.mail_2),
        ("[text a]", &Json::List(Vec::new()))
    );
    *answer.borrow_mut() = Value::Text("kept".into());
    assert_eq!(found().mail, Json::parse(r#"{"body":"B"}"#).unwrap());
    *answer.borrow_mut() = Value::Json("[\"x\"]".into());
    let emptied = found();
    assert_eq!((emptied.form.as_str(), &emptied.mail), ("", &Json::Null));
    *answer.borrow_mut() =
        Value::Json(r#"{"form":"[text b]","additional_settings":"demo_mode: on"}"#.into());
    let changed = found();
    assert!(changed.is_true("demo_mode") && changed.form == "[text b]");

    let fields = std::rc::Rc::new(std::cell::RefCell::new(Value::Null));
    let given = fields.clone();
    host.add("wpcf7_form_hidden_fields", 10, move |_| {
        given.borrow().clone()
    });
    let page = page(false);
    let printed = |answer: &str| {
        *fields.borrow_mut() = Value::Json(answer.into());
        let html = form_html(&form, &BTreeMap::new(), &page, &mut 0).unwrap();
        let fieldset = html.split("hidden-fields-container\">").nth(1).unwrap();
        fieldset.split("</fieldset>").next().unwrap().to_string()
    };
    let plain = printed("[]");
    assert!(
        plain.ends_with("name=\"_wpcf7_posted_data_hash\" value=\"\" />\n"),
        "{plain}"
    );
    assert_eq!(printed("true"), plain);
    assert_eq!(
        printed(r#"["a",{"b":1}]"#),
        format!(
            "{}<input type=\"hidden\" name=\"0\" value=\"a\" /><input type=\"hidden\" name=\"1\" />\n",
            plain.trim_end()
        )
    );
    *fields.borrow_mut() = Value::Text("x".into());
    let html = form_html(&form, &BTreeMap::new(), &page, &mut 0).unwrap();
    assert!(html.contains(&plain));
}

#[test]
fn set_properties_takes_only_the_properties_it_is_given() {
    let mut held = ContactForm {
        form: "[text a]".into(),
        additional_settings: "x: y".into(),
        mail: Json::text("mail"),
        ..ContactForm::default()
    };
    let before = held.clone();
    held.set_properties(&Json::map(Vec::new()));
    assert_eq!(held, before);
    held.set_properties(&Json::map(Vec::from([
        ("form", Json::text("[email b]")),
        ("mail", Json::List(Vec::new())),
        ("mail_2", Json::text("second")),
        ("messages", Json::text("third")),
        ("additional_settings", Json::text("")),
        ("other", Json::text("left out")),
    ])));
    assert_eq!(held.form, "[email b]");
    assert_eq!(
        held.properties().encode(),
        "{\"form\":\"[email b]\",\"mail\":[],\"mail_2\":\"second\",\"messages\":\"third\",\"additional_settings\":\"\"}"
    );
}

// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin against the SDK's test host.

use hyscribe_sdk::test::Host;

use super::*;

mod tags;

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
    host.state(|state| {
        let locale = Value::Text("en_US".into());
        state.values.insert("determine_locale".into(), locale);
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

/// PHP's `[contact-form-7]` on a page, `reference/shortcode-golden.php`.
const SHORTCODE_GOLDEN: &str = include_str!("../tests/golden/shortcode.tsv");

/// The page of the shortcode golden, its loop as `in_loop` says.
pub(crate) fn page_of_the_golden(host: &Host<ContactForm7>, in_loop: bool) {
    host.state(|state| {
        let text = |text: &str| Value::Text(text.into());
        let uri = b"/?page_id=2".to_vec();
        state.server.insert("REQUEST_URI".into(), Some(uri));
        state.values.insert("esc_url".into(), text("/?page_id=2"));
        state
            .values
            .insert("home_url".into(), text("http://127.0.0.1:8081"));
        state.values.insert("get_the_ID".into(), Value::Int(2));
        state.options.insert("html_type".into(), text("text/html"));
        state.conditionals.clear();
        state.refused.clear();
        state.fails.clear();
        if in_loop {
            state.conditionals.insert("in_the_loop".into());
        }
    });
}

#[test]
fn shortcodes_print_forms_as_php_prints_them() {
    let host = Host::<ContactForm7>::new();
    found_items(|found| *found = 0);
    let mut forms = Vec::new();
    for line in SHORTCODE_GOLDEN
        .lines()
        .filter(|line| line.starts_with("form\t"))
    {
        let f: Vec<&str> = line.split('\t').collect();
        let id: u64 = f[1].parse().unwrap();
        forms.push((id, f[2].to_string()));
        host.state(|state| {
            state.posts.push(hyscribe_sdk::query::Post {
                id,
                post_type: "wpcf7_contact_form".into(),
                title: unhex(f[3]),
                ..Default::default()
            });
            let text = |text: String| vec![Value::Text(text)];
            let key = |key: &str| (hyscribe_sdk::ObjectKind::Post, id, String::from(key));
            state
                .meta
                .insert(key("_form"), text(install::default_form()));
            state.meta.insert(key("_locale"), text("en_US".into()));
        });
    }
    let mut cases = 0;
    for line in SHORTCODE_GOLDEN
        .lines()
        .filter(|line| line.starts_with("case\t"))
    {
        let f: Vec<&str> = line.split('\t').collect();
        let mut shortcode = f[1].to_string();
        for (n, (id, hash)) in forms.iter().enumerate() {
            shortcode = shortcode.replace(&format!("%hash{n}%"), hash);
            shortcode = shortcode.replace(&format!("%id{n}%"), &id.to_string());
        }
        let expected = unhex(f[3]);
        let printed = forms
            .iter()
            .find(|(id, _)| expected.contains(&format!("data-wpcf7-id=\"{id}\"")));
        host.state(|state| {
            let posts = state
                .posts
                .iter()
                .filter(|post| Some(post.id) == printed.map(|p| p.0));
            state.found.posts = posts.cloned().collect();
        });
        page_of_the_golden(&host, f[2] == "1");
        let mut atts = serde_json::Map::new();
        let mut rest = shortcode
            .trim_start_matches("[contact-form-7")
            .trim_end_matches(']');
        while let Some((key, after)) = rest.split_once("=\"") {
            let (value, after) = after.split_once('"').unwrap();
            atts.insert(key.trim().into(), value.into());
            rest = after;
        }
        let given = Value::Json(serde_json::Value::Object(atts).to_string());
        let answer = ContactForm7::invoke(Cb::Shortcode as u32, vec![given]);
        assert_eq!(answer, Ok(Value::Text(expected)), "{shortcode}");
        cases += 1;
    }
    assert_eq!(cases, 6);
    host.state(|state| state.options.remove("html_type"));
    let given = Value::Json(format!("{{\"id\":\"{}\"}}", forms[0].0));
    let answer = ContactForm7::invoke(Cb::Shortcode as u32, vec![given]);
    assert!(matches!(answer, Ok(Value::Text(html)) if html.contains(" xml:lang=\"en-US\" ")));
    let refused = |change: &dyn Fn(&mut hyscribe_sdk::test::State)| {
        page_of_the_golden(&host, true);
        host.state(change);
        let given = Value::Json(format!("{{\"id\":\"{}\"}}", forms[0].0));
        ContactForm7::invoke(Cb::Shortcode as u32, vec![given]).is_err()
    };
    for value in ["esc_url", "home_url"] {
        assert!(
            refused(&|state| {
                state.values.remove(value);
            }),
            "{value}"
        );
    }
    assert!(refused(&|state| {
        state.refused.insert("is_rtl".into());
    }));
    // A block template's host answers neither the loop nor the global post,
    // and the form is printed as outside the loop.
    let given = Value::Json(format!("{{\"id\":\"{}\"}}", forms[0].0));
    page_of_the_golden(&host, false);
    found_items(|found| *found = 0);
    let outside = ContactForm7::invoke(Cb::Shortcode as u32, vec![given.clone()]);
    assert!(outside.is_ok());
    let unreadable: [&dyn Fn(&mut hyscribe_sdk::test::State); 2] = [
        &|state| {
            state.refused.insert("in_the_loop".into());
        },
        &|state| {
            state.values.remove("get_the_ID");
        },
    ];
    for change in unreadable {
        page_of_the_golden(&host, true);
        host.state(change);
        found_items(|found| *found = 0);
        let answer = ContactForm7::invoke(Cb::Shortcode as u32, vec![given.clone()]);
        assert_eq!(answer, outside);
    }
    for call in ["options.get", "superglobals.server"] {
        assert!(refused(&|state| {
            state.fails.insert(call);
        }));
    }
    // A post's REST content renders no page.
    page_of_the_golden(&host, true);
    host.state(|state| {
        state.server.insert("REQUEST_URI".into(), None);
        state.fails.insert("context.conditional");
    });
    found_items(|found| *found = 0);
    let answer = ContactForm7::invoke(Cb::Shortcode as u32, vec![given.clone()]);
    assert_eq!(answer, outside);
    let file = |state: &mut hyscribe_sdk::test::State| {
        let key = (
            hyscribe_sdk::ObjectKind::Post,
            forms[0].0,
            String::from("_form"),
        );
        state
            .meta
            .insert(key, vec![Value::Text("[captchac c]".into())]);
    };
    assert!(refused(&file), "a form the port cannot print");
    let feed = SHORTCODE_GOLDEN
        .lines()
        .find_map(|line| line.strip_prefix("feed\t"));
    host.state(|state| state.conditionals.insert("is_feed".into()));
    let given = Value::Json(r#"{"title":"Golden one"}"#.into());
    let answer = ContactForm7::invoke(Cb::Shortcode as u32, vec![given.clone()]);
    assert_eq!(answer, Ok(Value::Text(unhex(feed.unwrap()))));
    host.state(|state| state.refused.insert("is_feed".into()));
    assert!(ContactForm7::invoke(Cb::Shortcode as u32, vec![given]).is_err());
}

/// PHP's `[contact-form-7]` with the test add-on on the form's properties
/// and hidden fields, `reference/addon-golden.php`.
const ADDON_GOLDEN: &str = include_str!("../tests/golden/addon.tsv");

#[test]
fn other_extensions_change_a_form_as_php_lets_them() {
    use std::{cell::RefCell, rc::Rc};
    let host = Host::<ContactForm7>::new();
    let (asked, log) = (
        Rc::new(RefCell::new(String::new())),
        rest::tests::Log::default(),
    );
    rest::tests::add_on(&host, &asked, &log);
    rest::tests::forms_of(&host, ADDON_GOLDEN);
    found_items(|found| *found = 0);
    let mut cases = 0;
    for line in ADDON_GOLDEN
        .lines()
        .filter(|line| line.starts_with("case\t"))
    {
        let f: Vec<&str> = line.split('\t').collect();
        page_of_the_golden(&host, false);
        let given = Value::Json(format!("{{\"id\":\"{}\"}}", f[1]));
        let answer = ContactForm7::invoke(Cb::Shortcode as u32, vec![given]);
        assert_eq!(answer, Ok(Value::Text(unhex(f[2]))), "{}", f[1]);
        let php = unhex(f[3]);
        assert_eq!(log.take(), php.lines().collect::<Vec<_>>(), "{}", f[1]);
        cases += 1;
    }
    assert_eq!(cases, 3);
}

// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin against the SDK's test host.

use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::Host;

use super::*;

const FORM: &str = r#"{"id":"5","fields":{"1":{"id":"1","type":"text","label":"Name","description":"","required":"","size":"medium","css":""}},"field_id":2,"settings":{"form_title":"Contact","submit_text":"Send"}}"#;

fn text(text: &str) -> Value {
    Value::Text(text.into())
}

/// A site with the form as post 5, on the front page.
fn site(host: &Host<FormBuilder>) {
    host.state(|state| {
        state.refused.clear();
        state.fails.clear();
        state.server.clear();
        state.posts = vec![
            Post {
                id: 5,
                post_type: "wpforms".into(),
                status: "publish".into(),
                content: FORM.into(),
                ..Default::default()
            },
            Post {
                id: 2,
                post_type: "page".into(),
                status: "publish".into(),
                title: "Sample Page".into(),
                ..Default::default()
            },
        ];
        let uri = b"/sample-page/?a=1&wpforms=2".to_vec();
        state.server.insert("REQUEST_URI".into(), Some(uri));
        state
            .values
            .insert("home_url".into(), text("http://site.test"));
        state.values.insert("get_the_ID".into(), Value::Int(2));
        state
            .values
            .insert("get_queried_object_id".into(), Value::Int(2));
        state.conditionals.insert("is_singular".into());
        state.options.insert("blogname".into(), text("Blog"));
        state.options.insert(
            "wpforms_crypto_secret_key".into(),
            text("a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s="),
        );
        state.server.insert("HTTP_REFERER".into(), None);
        state.now = 1_700_000_000;
    });
}

fn run(atts: &str) -> Answer {
    let given = Value::Json(atts.into());
    FormBuilder::invoke(
        Cb::Shortcode as u32,
        vec![given, Value::Null, "wpforms".into()],
    )
}

fn html(atts: &str) -> String {
    match run(atts) {
        Ok(Value::Text(html)) => html,
        other => panic!("{other:?}"),
    }
}

#[test]
fn init_registers_the_post_type_and_shortcode() {
    let host = Host::<FormBuilder>::new();
    host.init().unwrap();
    host.state(|state| {
        assert_eq!(state.post_types[0].0, "wpforms");
        assert!(state.post_types[0].1.contains("\"public\":false"));
        assert_eq!(state.shortcodes, [("wpforms".into(), Cb::Shortcode as u32)]);
    });
    assert_eq!((host.activate(), host.deactivate()), (Ok(()), Ok(())));
    assert!(FormBuilder::invoke(99, Vec::new()).is_err());
    for fails in ["content.register-post-type", "shortcodes.add"] {
        let host = Host::<FormBuilder>::new();
        host.state(|state| state.fails.insert(fails));
        let failure = host.init().unwrap_err();
        assert!(
            failure.contains(fails) && failure.starts_with("SdkError::Failed("),
            "{failure}"
        );
    }
}

#[test]
fn a_form_prints_in_its_page() {
    let host = Host::<FormBuilder>::new();
    site(&host);
    let out = html(r#"{"id":"5"}"#);
    assert!(
        out.starts_with("<div class=\"wpforms-container wpforms-container-full wpforms-embed-")
    );
    assert!(out.contains("action=\"/sample-page/?a=1\""));
    assert!(out.contains("name=\"page_title\" value=\"Sample Page\""));
    assert!(
        out.contains(
            "name=\"page_url\" value=\"http://site.test/sample-page/?a=1&#038;wpforms=2\""
        )
    );
    assert!(out.contains("name=\"page_id\" value=\"2\""));
    assert!(out.contains("data-token-time=\"1700000000\""));
    assert!(!out.contains("wpforms[nonce]") && !out.contains("wpforms-title"));
    host.state(|state| {
        assert_eq!(state.enqueued.len(), 1);
        assert_eq!(state.assets[0].handle, "wpforms-classic-full");
    });
    assert!(
        html(r#"{"id":" 5x","title":"1","description":"yes"}"#).contains("wpforms-title\">Contact")
    );
    host.state(|state| {
        state.user = 3;
        state
            .values
            .insert("wp_create_nonce".into(), text("abc123"));
    });
    assert!(html(r#"{"id":"5"}"#).contains("name=\"wpforms[nonce]\""));
}

#[test]
fn a_front_page_and_a_referer_fill_the_hidden_fields() {
    let host = Host::<FormBuilder>::new();
    site(&host);
    host.state(|state| {
        state.conditionals.clear();
        state.values.insert("get_the_ID".into(), Value::Bool(false));
        state.options.insert("blogname".into(), text("A <b> Blog"));
        state
            .server
            .insert("HTTP_REFERER".into(), Some(b"http://other.test/x".to_vec()));
    });
    let out = html(r#"{"id":"5"}"#);
    assert!(!out.contains("page_title") && !out.contains("page_id"));
    assert!(out.contains("name=\"url_referer\" value=\"http://other.test/x\""));
    host.state(|state| {
        state.server.insert(
            "HTTP_REFERER".into(),
            Some(b"http://site.test/sample-page/?a=1&wpforms=2".to_vec()),
        );
    });
    assert!(html(r#"{"id":"5"}"#).contains("name=\"url_referer\" value=\"\""));
    host.state(|state| {
        state.options.insert("blogname".into(), text("Blog"));
        state.options.insert(
            "wpforms_settings".into(),
            Value::Json(r#"{"modern-markup":"1","disable-css":"2"}"#.into()),
        );
    });
    let out = html(r#"{"id":"5"}"#);
    assert!(out.contains("wpforms-render-modern"));
    host.state(|state| assert_eq!(state.assets.last().unwrap().handle, "wpforms-modern-base"));
}

/// A post's REST content renders no page: no main query, and no assets.
#[test]
fn a_form_prints_in_a_posts_rest_content() {
    let host = Host::<FormBuilder>::new();
    site(&host);
    host.state(|state| {
        let uri = b"/wp-json/wp/v2/pages/2".to_vec();
        state.server.insert("REQUEST_URI".into(), Some(uri));
        state.values.remove("get_queried_object_id");
        state
            .fails
            .extend(["context.conditional", "assets.enqueue"]);
    });
    let out = html(r#"{"id":"5"}"#);
    assert!(out.contains("action=\"/wp-json/wp/v2/pages/2\""), "{out}");
    assert!(out.contains("name=\"page_title\" value=\"Blog\""), "{out}");
    assert!(!out.contains("page_id"), "{out}");
    host.state(|state| assert!(state.enqueued.is_empty()));
}

#[test]
fn what_is_not_a_published_form_prints_nothing() {
    let host = Host::<FormBuilder>::new();
    site(&host);
    for atts in ["", r#"{"id":"0"}"#, r#"{"id":"2"}"#, r#"{"id":"9"}"#] {
        assert_eq!(run(atts), Ok(text("")), "{atts}");
    }
    host.state(|state| state.posts[0].status = "draft".into());
    assert_eq!(run(r#"{"id":"5"}"#), Ok(text("")));
    host.state(|state| {
        state.posts[0].status = "publish".into();
        state.posts[0].content = "not json".into();
    });
    assert_eq!(run(r#"{"id":"5"}"#), Ok(text("")));
    assert_eq!(shortcode_atts(&Value::Json("[".into()))["id"], "");
    assert_eq!(shortcode_atts(&text("x"))["title"], "");
}

#[test]
fn what_the_host_refuses_stops_the_form() {
    let host = Host::<FormBuilder>::new();
    for fails in [
        "query.get-post",
        "options.get",
        "clock.time",
        "assets.register",
    ] {
        site(&host);
        host.state(|state| state.fails.insert(fails));
        assert!(run(r#"{"id":"5"}"#).is_err(), "{fails}");
        host.state(|state| state.fails.clear());
    }
    for name in ["home_url", "get_queried_object_id"] {
        site(&host);
        host.state(|state| {
            state.values.remove(name);
        });
        assert!(run(r#"{"id":"5"}"#).is_err(), "{name}");
    }
    // A block template has no global post the host can read: the queried
    // page's stands in for it.
    site(&host);
    let with_post = html(r#"{"id":"5"}"#);
    host.state(|state| {
        state.values.remove("get_the_ID");
    });
    assert_eq!(html(r#"{"id":"5"}"#), with_post);
    site(&host);
    host.state(|state| {
        state.refused.insert("is_singular".into());
    });
    assert!(run(r#"{"id":"5"}"#).is_err());
    site(&host);
    host.state(|state| {
        state.server.remove("HTTP_REFERER");
        state.fails.insert("query.get-post");
    });
    assert!(run(r#"{"id":"5"}"#).is_err());
    host.state(|state| state.fails.clear());
    host.state(|state| {
        state.server.remove("HTTP_REFERER");
    });
    assert!(html(r#"{"id":"5"}"#).contains("name=\"url_referer\" value=\"\""));
}

#[test]
fn an_option_that_is_not_text_reads_as_empty() {
    let host = Host::<FormBuilder>::new();
    site(&host);
    host.state(|state| {
        state.conditionals.clear();
        state.options.insert("blogname".into(), Value::Int(3));
        state
            .options
            .insert("wpforms_settings".into(), text("not json"));
    });
    let out = html(r#"{"id":"5"}"#);
    assert!(out.contains("name=\"page_title\" value=\"\""));
}

#[test]
fn urls_are_cut_to_their_origin() {
    assert_eq!(origin("http://a.test:8080/x/y"), "http://a.test:8080");
    assert_eq!(origin("https://a.test"), "https://a.test");
    assert_eq!(origin("http://x.y/p"), "http://x.y");
    assert_eq!(origin("a.test/x"), "a.test");
}

#[test]
fn a_form_prints_from_its_json_alone() {
    let out = form_markup(FORM, false, 1).unwrap();
    assert!(out.contains("wpforms-field-text") && out.contains("wpforms-title\">Contact"));
    assert!(
        form_markup(FORM, true, 1)
            .unwrap()
            .contains("wpforms-render-modern")
    );
    assert_eq!(form_markup("[", false, 1), None);
    assert!(form_markup("{}", false, 1).unwrap().contains("no fields"));
}

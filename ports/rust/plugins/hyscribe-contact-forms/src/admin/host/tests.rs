// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::{Answer as Sent, Host as TestHost};

use super::*;
use crate::ContactForm7;

fn text(value: &str) -> Value {
    Value::Text(value.into())
}

/// A site with one form, 7001, its user the administrator.
fn site(caps: &[&str], post: &str) -> TestHost<ContactForm7> {
    let host = TestHost::<ContactForm7>::new();
    host.state(|state| {
        let values = [
            ("admin_url", "http://127.0.0.1:8081/wp-admin/admin.php"),
            ("determine_locale", "en_US"),
            ("get_the_author_meta", "admin"),
            ("wp_strip_all_tags", "Mine"),
        ];
        for (name, value) in values {
            state.values.insert(name.into(), text(value));
        }
        let uri = b"/wp-admin/admin.php?page=wpcf7".to_vec();
        state.server.insert("REQUEST_URI".into(), Some(uri));
        state
            .options
            .insert("home".into(), text("http://127.0.0.1:8081"));
        let bulk = "{\"bulk_validate\":{\"version\":\"6.2.6\",\"count_invalid\":1}}";
        state
            .options
            .insert("wpcf7".into(), Value::Json(bulk.into()));
        state.caps = caps.iter().map(|cap| String::from(*cap)).collect();
        state.user = 1;
        state.post = post.into();
        let form = hyscribe_sdk::query::Post {
            id: 7001,
            post_type: POST_TYPE.into(),
            status: "publish".into(),
            author: 1,
            title: "Contact form 1".into(),
            date_gmt: "2026-11-02 09:30:00".into(),
            ..Default::default()
        };
        state.posts.push(form.clone());
        state.found.posts.push(form);
        state.found.total = 1;
        for (key, value) in [("_form", text("[text a]")), ("_hash", text("abcdef0123"))] {
            state
                .meta
                .insert((ObjectKind::Post, 7001, key.into()), Vec::from([value]));
        }
        let errors = Value::Json("{\"mail.body\":[{\"code\":\"maybe_empty\"}]}".into());
        state.meta.insert(
            (ObjectKind::Post, 7001, "_config_validation".into()),
            Vec::from([errors]),
        );
    });
    host
}

const EDITOR: [&str; 4] = [
    "unfiltered_html",
    "wpcf7_edit_contact_forms",
    "wpcf7_edit_contact_form",
    "wpcf7_delete_contact_form",
];

type Screen = fn(Vec<Value>) -> Answer;

/// Sends `$_GET` and `$_REQUEST`, each as JSON.
fn ask(host: &TestHost<ContactForm7>, get: &str, request: &str) {
    host.state(|state| (state.get, state.request) = (get.into(), request.into()));
}

fn shown(host: &TestHost<ContactForm7>, request: &str, screen: Screen) -> String {
    ask(host, "{}", request);
    match screen(Vec::new()) {
        Ok(Value::Text(printed)) => printed,
        other => format!("{other:?}"),
    }
}

/// The site after `load-` ran with `$_POST` and `$_REQUEST` `posted`, one
/// host call failing or none, and how the request ended.
fn loaded(posted: &str, fails: Option<&'static str>) -> (TestHost<ContactForm7>, Option<Sent>) {
    let host = site(&EDITOR, posted);
    ask(&host, "{}", posted);
    host.state(|state| state.fails.extend(fails));
    assert_eq!(load(Vec::new()), Ok(Value::Null));
    let answer = host.state(|state| state.answer.take());
    (host, answer)
}

fn save_of(id: &str) -> String {
    format!(
        "{{\"action\":\"save\",\"_wpnonce\":\"nonce-wpcf7-save-contact-form_{id}\",\"post_ID\":\"{id}\",\"post_title\":\"x\",\"wpcf7-form\":\"[text \\\"a\\\"]\"}}"
    )
}

fn to(query: &str) -> Option<Sent> {
    let url = format!("http://127.0.0.1:8081/wp-admin/admin.php?page=wpcf7{query}");
    Some(Sent::Redirect(url, 302, "WordPress".into()))
}

#[test]
fn the_menu_and_capabilities_are_registered() {
    let host = TestHost::<ContactForm7>::new();
    host.init().unwrap();
    host.state(|state| {
        let slugs: Vec<&str> = state.pages.iter().map(|page| page.slug.as_str()).collect();
        let integration = "wpcf7-integration";
        assert_eq!(
            slugs,
            ["wpcf7-dashboard", "wpcf7", "wpcf7-new", integration]
        );
        // `$admin_page_hooks` is the sanitized title of the parent menu.
        assert_eq!(state.pages[0].menu_title, "Contact");
        for slug in ["wpcf7", "wpcf7-new", "wpcf7-integration"] {
            let load = format!("load-contact_page_{slug}");
            assert!(state.hooks().iter().any(|hook| hook.hook == load), "{load}");
        }
        assert_eq!(state.pages[0].icon, "dashicons-email");
        assert_eq!(state.pages[2].capability, "wpcf7_edit_contact_forms");
    });
    host.state(|state| {
        let expected = CAPABILITIES.map(|(own, core)| (own.into(), vec![core.into()]));
        assert_eq!(state.meta_caps, expected.into());
        assert_eq!(
            state.meta_caps["wpcf7_edit_contact_form"],
            ["publish_pages"]
        );
        assert_eq!(state.meta_caps["wpcf7_read_contact_forms"], ["edit_posts"]);
        assert!(!state.hooks().iter().any(|hook| hook.hook == "map_meta_cap"));
    });
}

#[test]
fn the_dashboard_counts_the_forms() {
    let host = site(&EDITOR, "{}");
    ask(&host, "{}", "{}");
    let Ok(Value::Text(page)) = dashboard(Vec::new()) else {
        panic!("no page");
    };
    let forms =
        "<a href=\"http://127.0.0.1:8081/wp-admin/admin.php?page=wpcf7\">1 Contact form</a>";
    assert!(page.contains(forms), "{page}");
    assert!(page.contains("<div id=\"dashboard-widgets-wrap\">"));
    host.state(|state| state.fails.insert("query.posts"));
    assert!(dashboard(Vec::new()).is_err());
    host.state(|state| state.fails.insert("superglobals.get"));
    assert!(dashboard(Vec::new()).is_err());
}

/// The host does not tell a screen's locale: the site's language stands in.
#[test]
fn a_screen_without_a_locale_takes_the_sites() {
    let host = site(&EDITOR, "{}");
    assert_eq!(locale(), Ok("en_US".into()));
    host.state(|state| state.values.insert("determine_locale".into(), text("ja")));
    assert_eq!(locale(), Ok("ja".into()));
    host.state(|state| state.fails.insert("context.get"));
    assert_eq!(locale(), Ok("en_US".into()));
    host.state(|state| state.options.insert("WPLANG".into(), text("de_DE")));
    assert_eq!(locale(), Ok("de_DE".into()));
    host.state(|state| state.fails.insert("options.get"));
    assert!(locale().is_err());
}

#[test]
fn the_screens_print_on_the_site() {
    let host = site(&EDITOR, "{}");
    let list = shown(&host, "{}", forms);
    assert!(
        list.contains("<span class=\"tag warning\">has config errors</span>"),
        "{list}"
    );
    assert!(list.contains("data-colname=\"Author\">admin</td>"));
    let editor = shown(&host, "{\"post\":\"7001\"}", forms);
    assert!(
        editor.contains("[contact-form-7 id=&quot;abcdef0&quot; title=&quot;Contact form 1&quot;]"),
        "{editor}"
    );
    let validate = shown(&host, "{\"action\":\"validate\"}", forms);
    assert!(validate.contains("Validate 1 contact form now"));
    let new = shown(&host, "{}", add_new);
    assert!(new.contains("<h1 class=\"wp-heading-inline\">Add Contact Form"));
    let site = Host::read().unwrap();
    assert_eq!(site.origin(), "http://127.0.0.1:8081");
    assert_eq!(site.bulk_validate(), ("6.2.6".into(), 1));
    assert_eq!(site.strip_all_tags("<b>x</b>"), Ok("Mine".into()));
}

#[test]
fn a_new_form_is_inserted_and_an_old_one_updated() {
    let (host, answer) = loaded(&save_of("-1"), None);
    assert_eq!(answer, to("&post=1&active-tab&message=created"));
    let postarr = |text: &str| Json::parse(text).unwrap();
    let filled = |saved: &Json| {
        assert_eq!(saved.get("post_status"), Some(&Json::text("publish")));
        assert_eq!(saved.get("post_title"), Some(&Json::text("Mine")));
        let content = saved.get("post_content").unwrap().string();
        assert!(content.starts_with("[text \\\"a\\\"]"), "{content}");
        let meta = saved.get("meta_input").unwrap();
        let form = Json::text("[text \\\"a\\\"]");
        assert_eq!(meta.get("_form"), Some(&form));
    };
    let has_hash = |state: &hyscribe_sdk::test::State, id: u64| {
        state
            .meta
            .contains_key(&(ObjectKind::Post, id, "_hash".into()))
    };
    host.state(|state| {
        let new = postarr(&state.inserted[0]);
        filled(&new);
        assert_eq!(new.get("post_type"), Some(&Json::text(POST_TYPE)));
        assert!(has_hash(state, 1) && state.post_writes.is_empty());
    });
    let (host, answer) = loaded(&save_of("7001"), None);
    assert_eq!(answer, to("&post=1&active-tab&message=saved"));
    host.state(|state| {
        assert!(state.inserted.is_empty());
        let old = postarr(state.post_writes[0].strip_prefix("update ").unwrap());
        filled(&old);
        assert_eq!(old.get("ID"), Some(&Json::Number("7001".into())));
        assert_eq!(old.get("post_type"), None);
    });
}

#[test]
fn forms_are_deleted_one_after_another() {
    let bulk =
        "{\"action\":\"delete\",\"_wpnonce\":\"nonce-bulk-posts\",\"post\":[\"7001\",\"7001\"]}";
    let (host, answer) = loaded(bulk, None);
    assert_eq!(answer, to("&message=deleted"));
    host.state(|state| assert_eq!(state.post_writes, ["delete 7001 true"]));
    let one = "{\"action\":\"delete\",\"_wpnonce\":\"nonce-wpcf7-delete-contact-form_9\",\"post_ID\":\"9\"}";
    let (host, answer) = loaded(one, None);
    assert_eq!(answer, to(""));
    host.state(|state| assert!(state.post_writes.is_empty()));
    let then = || Plan::Redirect("list".into());
    let failed = Ok(Plan::Die("Error in deleting.".into(), 500));
    let stops = |id| match id {
        3 => Err(SdkError::Failed("read on".into())),
        id => Ok(id == 1),
    };
    assert_eq!(delete(Vec::from([1, 2, 3]), then(), stops), failed);
    assert_eq!(delete(Vec::from([1, 1]), then(), stops), Ok(then()));
    assert!(delete(Vec::from([1, 3]), then(), stops).is_err());
}

#[test]
fn a_request_that_cannot_finish_ends_with_wp_die() {
    let died = |message: &str, status: u16| Some(Sent::Died(message.into(), String::new(), status));
    let (host, answer) = loaded(
        "{\"action\":\"copy\",\"post\":\"7001\",\"_wpnonce\":\"x\"}",
        None,
    );
    assert_eq!(answer, died("The link you followed has expired.", 403));
    host.state(|state| assert!(state.inserted.is_empty()));
    let failed = |call: &str| {
        let error = format!("SdkError::Failed(&quot;{call} failed in the test host&quot;)");
        died(&error, 501)
    };
    for (id, call) in [
        ("-1", "posts.insert"),
        ("-1", "clock.time"),
        ("7001", "post-writes.update"),
        ("7001", "superglobals.post"),
    ] {
        assert_eq!(loaded(&save_of(id), Some(call)).1, failed(call), "{call}");
    }
    let one = "{\"action\":\"delete\",\"_wpnonce\":\"nonce-wpcf7-delete-contact-form_7001\",\"post_ID\":\"7001\"}";
    let call = "post-writes.delete";
    assert_eq!(loaded(one, Some(call)).1, failed(call));
    let arrays = "{\"action\":\"save\",\"post_title\":[1]}";
    let refused = "a posted form with arrays where strings are read is not ported";
    assert_eq!(loaded(arrays, None).1, died(refused, 501));
    let validate = "{\"action\":\"validate\"}";
    let refused = "Contact Form 7&#039;s configuration validation is not ported";
    assert_eq!(loaded(validate, None).1, died(refused, 501));
    assert_eq!(loaded("{}", None).1, None);
    let host = site(&EDITOR, validate);
    ask(&host, "{}", validate);
    host.state(|state| state.fails.insert("admin.wp-die"));
    assert!(load(Vec::new()).is_err());
}

#[test]
fn what_the_site_answers_otherwise() {
    let host = site(&EDITOR, "{}");
    host.state(|state| {
        state.options.remove("wpcf7");
        state.options.insert("home".into(), Value::Int(1));
        state
            .meta
            .remove(&(ObjectKind::Post, 7001, "_config_validation".into()));
        let mut gone = state.found.posts[0].clone();
        gone.id = 7002;
        state.found.posts.push(gone);
    });
    let list = shown(&host, "{}", forms);
    assert!(!list.contains("has config errors"), "{list}");
    assert!(!list.contains("cb-select-7002"));
    assert_eq!(Host::read().unwrap().bulk_validate(), (String::new(), 0));
    assert!(shown(&host, "{}", add_new).contains("Add Contact Form"));
    for name in ["determine_locale", "admin_url"] {
        host.state(|state| state.values.remove(name));
        assert!(Host::read().is_err(), "{name}");
    }
    for call in [
        "superglobals.get",
        "superglobals.request",
        "superglobals.post",
        "superglobals.server",
        "options.get",
    ] {
        let host = site(&EDITOR, "{}");
        host.state(|state| state.fails.insert(call));
        assert!(Host::read().is_err(), "{call}");
    }
    let host = TestHost::<ContactForm7>::new();
    host.state(|state| state.fails.insert("admin.add-page"));
    assert!(host.init().is_err());
}

#[test]
fn a_refused_author_is_left_out() {
    assert_eq!(named(Ok("admin".into())), Ok(Some("admin".into())));
    assert_eq!(named(Err(SdkError::Denied("[users]".into()))), Ok(None));
    assert!(named(Err(SdkError::Failed("read".into()))).is_err());
}

#[test]
fn what_the_host_fails_ends_the_page() {
    let host = site(&EDITOR, "{}");
    host.state(|state| state.fails.insert("query.posts"));
    let failed = "SdkError::Failed(\"query.posts failed in the test host\")";
    for request in ["{}", "{\"action\":\"validate\"}"] {
        ask(&host, "{}", request);
        assert_eq!(forms(Vec::new()), Err(failed.into()), "{request}");
    }
    let host = site(&EDITOR, "{}");
    host.state(|state| state.values.remove("get_the_author_meta"));
    ask(&host, "{}", "{}");
    assert!(forms(Vec::new()).is_err());
    host.state(|state| state.fails.insert("superglobals.get"));
    assert!(forms(Vec::new()).is_err() && add_new(Vec::new()).is_err());
}

#[test]
fn the_site_answers_through_the_sdk() {
    let test = site(&EDITOR, "{\"a\":\"b\"}");
    ask(&test, "{\"g\":1}", "{\"r\":\"x\",\"list\":[1]}");
    test.state(|state| {
        for name in ["wp_kses", "wp_kses_post"] {
            state.values.insert(name.into(), text(name));
        }
    });
    let host = Host::read().unwrap();
    assert_eq!(host.kses("<p>", Kses::Form), Ok("wp_kses".into()));
    assert_eq!(host.kses("<p>", Kses::Mail), Ok("wp_kses_post".into()));
    test.state(|state| state.values.clear());
    assert!(host.kses("<p>", Kses::Form).is_err());
    let _test = site(&EDITOR, "{\"a\":\"b\"}");
    assert!(host.can("wpcf7_edit_contact_form", Some(7001)));
    assert!(!host.can("manage_options", None));
    assert_eq!(host.nonce("x"), "nonce-x");
    assert!(host.verify_nonce("nonce-x", "x"));
    assert!(!host.verify_nonce("bad", "x"));
    let list = "http://127.0.0.1:8081/wp-admin/admin.php?page=wpcf7";
    assert_eq!(host.page_url("wpcf7"), list);
    assert_eq!(host.request_uri(), "/wp-admin/admin.php?page=wpcf7");
    assert_eq!(
        (host.arg("r"), host.arg("list"), host.arg("none")),
        (Some("x".into()), None, None)
    );
    assert_eq!(
        (host.get(), host.post()),
        ("{\"g\":1}".into(), "{\"a\":\"b\"}".into())
    );
    assert_eq!(host.locale(), "en_US");
    let origin = |admin: &str| {
        Host {
            admin: admin.into(),
            ..Host::read().unwrap()
        }
        .origin()
    };
    assert_eq!(origin("/hs-admin/admin"), "");
    assert_eq!(origin("https://h.test"), "https://h.test");
    assert_eq!(origin("https://h.test:8/a/b"), "https://h.test:8");
    assert_eq!(origin("http://a/wp-admin/admin.php"), "http://a");
}

#[test]
fn the_list_links_and_nonces_come_from_the_site() {
    let host = site(&EDITOR, "{}");
    let list = shown(&host, "{}", forms);
    let copy = "href=\"http://127.0.0.1:8081/wp-admin/admin.php?page=wpcf7&#038;post=7001&#038;action=copy&#038;_wpnonce=nonce-wpcf7-copy-contact-form_7001\"";
    assert!(list.contains(copy), "{list}");
    assert!(list.contains("value=\"nonce-bulk-posts\""));
    assert!(
        list.contains(
            "<td class='date column-date' data-colname=\"Date\">2026/11/02 at 9:30 am</td>"
        )
    );
    let host = site(&[], "{}");
    let list = shown(&host, "{}", forms);
    assert!(
        !list.contains("Add Contact Form") && !list.contains("cb-select-7001"),
        "{list}"
    );
}

/// The host refuses a query with `s`, even an empty one.
#[test]
fn the_list_is_read_without_a_search() {
    let host = site(&EDITOR, "{}");
    ask(&host, "{}", "{}");
    assert!(forms(Vec::new()).is_ok());
    let query = host.state(|state| state.queries.pop().unwrap());
    assert!(
        !query.contains("\"s\"") && query.contains("\"orderby\":\"title\""),
        "{query}"
    );
    ask(&host, "{}", "{\"s\":\"<b>\"}");
    let Ok(Value::Text(page)) = forms(Vec::new()) else {
        panic!("no page")
    };
    assert!(page.contains("Searching the contact forms is not part of this port."));
    assert!(host.state(|state| state.queries.is_empty()));
    host.state(|state| state.values.insert("admin_url".into(), Value::Null));
    assert!(forms(Vec::new()).is_ok());
    host.state(|state| state.values.remove("admin_url"));
    assert!(own_page("Contact Forms", "x").is_err());
}

/// What another extension is handed on `hook`, each call's arguments.
fn seen_on(
    host: &TestHost<ContactForm7>,
    hook: &str,
    answer: impl Fn(&[Value]) -> Value + 'static,
) -> std::rc::Rc<std::cell::RefCell<Vec<Vec<Value>>>> {
    let seen = std::rc::Rc::new(std::cell::RefCell::new(Vec::new()));
    let held = seen.clone();
    host.add(hook, 10, move |args| {
        let answered = answer(&args);
        held.borrow_mut().push(args);
        answered
    });
    seen
}

fn json_arg(value: &Value) -> Json {
    match value {
        Value::Json(json) => Json::parse(json).unwrap(),
        other => panic!("not JSON: {other:?}"),
    }
}

#[test]
fn a_save_fires_its_actions_to_other_extensions() {
    let host = site(&EDITOR, &save_of("7001"));
    ask(&host, "{}", &save_of("7001"));
    let hooks = [
        "wpcf7_after_create",
        "wpcf7_after_update",
        "wpcf7_after_save",
    ];
    let seen = hooks.map(|hook| seen_on(&host, hook, |args| args[0].clone()));
    assert_eq!(load(Vec::new()), Ok(Value::Null));
    assert!(seen[0].borrow().is_empty());
    for seen in &seen[1..] {
        // The form's ID is the one the update answers, 1 on the test host.
        let form = json_arg(&seen.borrow()[0][0]);
        assert_eq!(form.get("id"), Some(&Json::Number("1".into())));
        let properties = form.get("properties").unwrap();
        assert_eq!(properties.get("form"), Some(&Json::text("[text \"a\"]")));
    }
    let host = site(&EDITOR, &save_of("-1"));
    ask(&host, "{}", &save_of("-1"));
    let seen = hooks.map(|hook| seen_on(&host, hook, |args| args[0].clone()));
    assert_eq!(load(Vec::new()), Ok(Value::Null));
    assert!(seen[1].borrow().is_empty());
    let created = json_arg(&seen[0].borrow()[0][0]);
    assert_eq!(created.get("id"), Some(&Json::Number("1".into())));
    assert_eq!(seen[2].borrow().len(), 1);
}

#[test]
fn a_copy_is_what_wpcf7_copy_answers() {
    let copy = "{\"action\":\"copy\",\"post\":\"7001\",\"_wpnonce\":\"nonce-wpcf7-copy-contact-form_7001\"}";
    let host = site(&EDITOR, copy);
    ask(&host, "{}", copy);
    let seen = seen_on(&host, "wpcf7_copy", |args| {
        let mut new = json_arg(&args[0]);
        let Json::Map(entries) = &mut new else {
            panic!("no form")
        };
        entries.retain(|(key, _)| key != "title");
        entries.push(("title".into(), Json::text("Theirs")));
        Value::Json(new.encode())
    });
    let saved = seen_on(&host, "wpcf7_after_save", |args| args[0].clone());
    assert_eq!(load(Vec::new()), Ok(Value::Null));
    let args = seen.borrow()[0].clone();
    let (new, original) = (json_arg(&args[0]), json_arg(&args[1]));
    assert_eq!(new.get("id"), Some(&Json::Null));
    assert_eq!(new.get("title"), Some(&Json::text("Contact form 1_copy")));
    assert_eq!(original.get("id"), Some(&Json::Number("7001".into())));
    let inserted = host.state(|state| Json::parse(&state.inserted[0]).unwrap());
    assert_eq!(inserted.get("post_title"), Some(&Json::text("Theirs")));
    let after = json_arg(&saved.borrow()[0][0]);
    assert_eq!(after.get("title"), Some(&Json::text("Theirs")));
    let site = Host::read().unwrap();
    host.add("wpcf7_copy", 20, |_| Value::Text("no form".into()));
    assert_eq!(site.copy("{}".into(), "{}".into()), "null");
}

#[test]
fn other_extensions_add_panels_and_print_at_the_foot() {
    let host = site(&EDITOR, "{}");
    let panels = seen_on(&host, "wpcf7_editor_panels", |args| {
        let mut panels = json_arg(&args[0]);
        let Json::Map(entries) = &mut panels else {
            panic!("no panels")
        };
        let theirs = Json::parse("{\"title\":\"Theirs\",\"content\":\"<p>their panel</p>\"}");
        entries.push(("their-panel".into(), theirs.unwrap()));
        Value::Json(panels.encode())
    });
    let footer = seen_on(&host, "wpcf7_admin_footer", |args| match &args[0] {
        Value::Text(text) => Value::Text(format!("{text}<div id=\"their-footer\"></div>")),
        other => panic!("not text: {other:?}"),
    });
    let editor = shown(
        &host,
        "{\"post\":\"7001\",\"active-tab\":\"their-panel\"}",
        forms,
    );
    assert!(
        editor.contains("data-active-tab=\"4\"") && editor.contains("<p>their panel</p>"),
        "{editor}"
    );
    assert!(
        editor.ends_with("<div id=\"their-footer\"></div>"),
        "{editor}"
    );
    let given = json_arg(&panels.borrow()[0][0]);
    let form = given.get("form-panel").unwrap().get("callback").unwrap();
    assert_eq!(form, &Json::text("wpcf7_editor_panel_form"));
    let form = json_arg(&panels.borrow()[0][1]);
    assert_eq!(form.get("id"), Some(&Json::Number("7001".into())));
    assert_eq!(json_arg(&footer.borrow()[0][1]), form);
    let new = shown(&host, "{}", add_new);
    assert!(new.contains("<p>their panel</p>"), "{new}");
    let form = json_arg(&footer.borrow()[1][1]);
    assert_eq!(
        (form.get("id"), form.get("title")),
        (Some(&Json::Null), Some(&Json::text("Untitled")))
    );
    let host = site(&EDITOR, "{}");
    host.add("wpcf7_editor_panels", 10, |_| {
        Value::Text("no panels".into())
    });
    host.add("wpcf7_admin_footer", 10, |_| Value::Null);
    let editor = shown(&host, "{\"post\":\"7001\"}", forms);
    assert!(!editor.contains("contact-form-editor-tabs"), "{editor}");
}

#[test]
fn other_extensions_add_form_tag_generators() {
    let host = site(&EDITOR, "{}");
    let generators = seen_on(&host, "hyscribe_wpcf7_tag_generators", |args| {
        let mut generators = json_arg(&args[0]);
        let Json::Map(entries) = &mut generators else {
            panic!("no generators")
        };
        let theirs = "{\"title\":\"Theirs\",\"version\":\"2\",\"content\":\"<p>their dialog</p>\"}";
        entries.push(("theirs".into(), Json::parse(theirs).unwrap()));
        Value::Json(generators.encode())
    });
    let editor = shown(&host, "{\"post\":\"7001\"}", forms);
    let button = "data-target=\"tag-generator-panel-submit\" title=\"Form-tag Generator: submit\">submit</button><button type=\"button\" data-taggen=\"open-dialog\" data-target=\"tag-generator-panel-theirs\"";
    assert!(editor.contains(button), "{editor}");
    let dialog = "data-id=\"theirs\" data-version=\"2\">\n<p>their dialog</p>\n";
    assert!(editor.contains(dialog), "{editor}");
    let given = json_arg(&generators.borrow()[0][0]);
    let text = given.get("text").unwrap().get("callback").unwrap();
    assert_eq!(text, &Json::text("wpcf7_tag_generator_text"));
    let form = json_arg(&generators.borrow()[0][1]);
    assert_eq!(form.get("id"), Some(&Json::Number("7001".into())));
    let host = site(&EDITOR, "{}");
    host.add("hyscribe_wpcf7_tag_generators", 10, |_| {
        Value::Text("no generators".into())
    });
    let editor = shown(&host, "{\"post\":\"7001\"}", forms);
    assert_eq!(editor.matches("class=\"tag-generator-dialog\"").count(), 14);
}

/// `$_REQUEST`: the query and what was posted.
fn merged(posted: &str, request: &str) -> String {
    let mut both = Json::parse(request).unwrap();
    if let (Json::Map(held), Some(Json::Map(more))) = (&mut both, Json::parse(posted)) {
        held.extend(more);
    }
    both.encode()
}

/// The Integration page's `load-` with `$_POST` and the query `request`,
/// the host failing `fails`.
fn integration_load(
    posted: &str,
    request: &str,
    fails: &[&'static str],
) -> (TestHost<ContactForm7>, Answer) {
    let host = site(&["manage_options"], posted);
    ask(&host, request, &merged(posted, request));
    host.state(|state| state.fails.extend(fails));
    let ended = load_integration(Vec::new());
    (host, ended)
}

#[test]
fn a_service_s_setup_is_stored_as_php_stores_it() {
    let posted = r#"{"_wpnonce":"nonce-wpcf7-recaptcha-setup","sitekey":"test-site","secret":"test-secret"}"#;
    let request = r#"{"page":"wpcf7-integration","service":"recaptcha","action":"setup"}"#;
    let (host, ended) = integration_load(posted, request, &[]);
    assert_eq!(ended, Ok(Value::Null));
    host.state(|state| {
        let stored = r#"{"bulk_validate":{"version":"6.2.6","count_invalid":1},"recaptcha":{"test-site":"test-secret"}}"#;
        assert_eq!(state.options.get("wpcf7"), Some(&Value::Json(stored.into())));
        let to = "http://127.0.0.1:8081/wp-admin/admin.php?page=wpcf7-integration&service=recaptcha&message=success";
        let sent = state.answer.take();
        assert_eq!(sent, Some(Sent::Redirect(to.into(), 302, "WordPress".into())));
    });
    // A page with nothing posted goes on to the screen.
    let (host, ended) = integration_load("{}", request, &[]);
    assert_eq!(ended, Ok(Value::Null));
    assert_eq!(host.state(|state| state.answer.take()), None);
    // Setting up a service the port does not talk to ends the request.
    let brevo = r#"{"page":"wpcf7-integration","service":"sendinblue","action":"setup"}"#;
    let (host, _) = integration_load("{}", brevo, &[]);
    let ended = host.state(|state| state.answer.take());
    assert!(matches!(ended, Some(Sent::Died(_, _, 501))), "{ended:?}");
    // What the host fails ends it as well.
    for fails in [&["options.update"][..], &["options.get"]] {
        let (host, ended) = integration_load(posted, request, fails);
        assert_eq!(ended, Ok(Value::Null));
        let died = host.state(|state| state.answer.take());
        assert!(matches!(died, Some(Sent::Died(_, _, 501))), "{died:?}");
    }
    let (_, ended) = integration_load(posted, request, &["options.get", "admin.wp-die"]);
    assert!(ended.is_err());
    // A request URI the port cannot read ends it too.
    let host = site(&["manage_options"], posted);
    let uri = b"/wp-admin/admin.php?page=wpcf7-integration&x[]=1".to_vec();
    host.state(|state| state.server.insert("REQUEST_URI".into(), Some(uri)));
    ask(&host, request, &merged(posted, request));
    assert_eq!(load_integration(Vec::new()), Ok(Value::Null));
    let died = host.state(|state| state.answer.take());
    assert!(matches!(died, Some(Sent::Died(_, _, 501))), "{died:?}");
}

#[test]
fn the_integration_page_is_printed_for_its_menu() {
    let host = site(&["manage_options"], "{}");
    let request = r#"{"page":"wpcf7-integration"}"#;
    let printed = shown(&host, request, integration);
    assert!(
        printed.starts_with("<div class=\"wrap\" id=\"wpcf7-integration\">"),
        "{printed}"
    );
    host.state(|state| state.fails.insert("options.get"));
    assert!(integration(Vec::new()).is_err());
}

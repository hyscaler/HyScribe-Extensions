// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host as TestHost;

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
            ("REQUEST_URI", "/wp-admin/admin.php?page=wpcf7"),
            ("determine_locale", "en_US"),
            ("get_the_author_meta", "admin"),
            ("wp_strip_all_tags", "Mine"),
            (
                "get_rest_url",
                "http://127.0.0.1:8081/wp-json/contact-form-7/v1",
            ),
        ];
        for (name, value) in values {
            state.values.insert(name.into(), text(value));
        }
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

const EDITOR: [&str; 3] = [
    "wpcf7_edit_contact_forms",
    "wpcf7_edit_contact_form",
    "wpcf7_delete_contact_form",
];

/// The pending calls answering as a site where they are served.
const SERVED: Pending = Pending {
    get_user_option: |_| Ok(None),
    get_date_from_gmt: |date| Ok(date.into()),
    wp_update_post: |postarr| {
        Ok(Json::parse(postarr)
            .unwrap()
            .get("ID")
            .unwrap()
            .string()
            .parse()
            .unwrap())
    },
    wp_delete_post: |_, _| Ok(true),
};

/// The pending calls answering otherwise: a user's options set, posts gone.
const OTHERWISE: Pending = Pending {
    get_user_option: |name| {
        Ok(Some(text(if name.contains("per_page") {
            "1"
        } else {
            "x"
        })))
    },
    get_date_from_gmt: |_| Err(SdkError::Failed("date".into())),
    wp_update_post: |_| Ok(0),
    wp_delete_post: |_, _| Ok(false),
};

fn read_with(calls: &'static Pending, get: &str, request: &str) -> Result<Host, SdkError> {
    let host = Host::read(Ok(get.into()), Ok(request.into()), Ok("POST".into()));
    host.map(|host| Host { calls, ..host })
}

fn read(get: &str, request: &str) -> Result<Host, SdkError> {
    read_with(&SERVED, get, request)
}

fn shown(request: &str, of: fn(Result<Host, SdkError>) -> Answer) -> String {
    match of(read("{}", request)) {
        Ok(Value::Text(printed)) => printed,
        other => format!("{other:?}"),
    }
}

#[test]
fn the_menu_and_capabilities_are_registered() {
    let host = TestHost::<ContactForm7>::new();
    host.init().unwrap();
    host.state(|state| {
        let slugs: Vec<&str> = state.pages.iter().map(|page| page.slug.as_str()).collect();
        assert_eq!(slugs, ["wpcf7-dashboard", "wpcf7", "wpcf7-new"]);
        assert_eq!(state.pages[0].icon, "dashicons-email");
        assert_eq!(state.pages[2].capability, "wpcf7_edit_contact_forms");
    });
    let mapped = |caps: &str, cap: &str| {
        map_meta_cap(Vec::from([Value::Json(caps.into()), text(cap)])).unwrap()
    };
    let json = |text: &str| Value::Json(text.into());
    assert_eq!(
        mapped(
            "[\"wpcf7_edit_contact_form\",\"x\"]",
            "wpcf7_edit_contact_form"
        ),
        json("[\"x\",\"publish_pages\"]")
    );
    assert_eq!(
        mapped("[]", "wpcf7_read_contact_forms"),
        json("[\"edit_posts\"]")
    );
    assert_eq!(
        mapped("[]", "wpcf7_manage_integration"),
        json("[\"manage_options\"]")
    );
    assert_eq!(mapped("[]", "wpcf7_submit"), json("[\"read\"]"));
    assert_eq!(map_meta_cap(Vec::new()), Ok(json("[]")));
    assert!(dashboard(Vec::new()).is_err());
    assert!((PENDING.get_user_option)("x").is_err());
    assert!((PENDING.get_date_from_gmt)("x").is_err());
    assert!((PENDING.wp_update_post)("{}").is_err());
    assert!((PENDING.wp_delete_post)(1, true).is_err());
}

#[test]
fn the_dashboard_prints_on_the_site() {
    let host = site(&EDITOR, "{}");
    let printed = match dashboard_of(read("{}", "{}")) {
        Ok(Value::Text(printed)) => printed,
        other => panic!("{other:?}"),
    };
    assert!(printed.contains(">1 Contact form</a>"), "{printed}");
    let refused = "the dashboard with the user option closedpostboxes_toplevel_page_wpcf7-dashboard is not ported";
    assert_eq!(
        dashboard_of(read_with(&OTHERWISE, "{}", "{}")),
        Err(refused.into())
    );
    assert!(
        dashboard_of(Host::read(
            Ok("{}".into()),
            Ok("{}".into()),
            Ok("GET".into())
        ))
        .is_err()
    );
    assert!(dashboard_of(Err(SdkError::Failed("x".into()))).is_err());
    host.state(|state| {
        let updates = "{\"response\":{\"contact-form-7/wp-contact-form-7.php\":{}}}";
        let updates = (Value::Json(updates.into()), 0);
        state
            .transients
            .insert((true, "update_plugins".into()), updates);
    });
    let update = "the dashboard's new version link is not ported";
    assert_eq!(dashboard_of(read("{}", "{}")), Err(update.into()));
    host.state(|state| {
        state.transients.clear();
        let news = (text("cached"), 0);
        state
            .transients
            .insert((false, dashboard::news_key("en_US")), news);
    });
    let cached = "the dashboard's cached news is not ported";
    assert_eq!(dashboard_of(read("{}", "{}")), Err(cached.into()));
    for call in ["transients.get", "query.posts"] {
        let host = site(&EDITOR, "{}");
        host.state(|state| state.fails.insert(call));
        assert!(dashboard_of(read("{}", "{}")).is_err(), "{call}");
    }
}

#[test]
fn what_sdk_0_8_serves_is_refused_until_then() {
    let _host = site(&EDITOR, "{}");
    let refused = |answer: Answer| answer.unwrap_err();
    assert!(refused(forms(Vec::new())).contains("$_GET on an admin page"));
    assert!(refused(add_new(Vec::new())).contains("$_GET on an admin page"));
    assert!(request_superglobal().is_err());
    assert!(request_method().is_err());
    assert!(leave(&Plan::Redirect(String::new())).is_err());
}

#[test]
fn the_screens_print_on_the_site() {
    let _host = site(&EDITOR, "{}");
    let list = shown("{}", forms_of);
    assert!(
        list.contains("<span class=\"tag warning\">has config errors</span>"),
        "{list}"
    );
    assert!(list.contains("data-colname=\"Author\">admin</td>"));
    let editor = shown("{\"post\":\"7001\"}", forms_of);
    assert!(
        editor.contains("[contact-form-7 id=&quot;abcdef0&quot; title=&quot;Contact form 1&quot;]"),
        "{editor}"
    );
    let validate = shown("{\"action\":\"validate\"}", forms_of);
    assert!(validate.contains("Validate 1 contact form now"));
    let new = shown("{}", add_new_of);
    assert!(new.contains("<h1 class=\"wp-heading-inline\">Add Contact Form"));
    let site = read("{}", "{}").unwrap();
    assert_eq!(site.origin(), "http://127.0.0.1:8081");
    assert_eq!(site.bulk_validate(), ("6.2.6".into(), 1));
    assert_eq!(site.strip_all_tags("<b>x</b>", true), Ok("Mine".into()));
}

#[test]
fn saves_run_up_to_what_the_sdk_serves() {
    let run = |posted: &str| {
        let host = site(&EDITOR, posted);
        let answer = forms_of(read("{}", posted)).unwrap_err();
        (host, answer)
    };
    let (host, answer) = run(
        "{\"action\":\"save\",\"_wpnonce\":\"nonce-wpcf7-save-contact-form_-1\",\"post_title\":\"x\"}",
    );
    assert!(answer.contains("wp_safe_redirect()"), "{answer}");
    host.state(|state| assert_eq!(state.inserted.len(), 1));
    let (_, answer) = run(
        "{\"action\":\"save\",\"_wpnonce\":\"nonce-wpcf7-save-contact-form_7001\",\"post_ID\":\"7001\"}",
    );
    assert!(answer.contains("wp_safe_redirect()"), "{answer}");
    let (_, answer) = run(
        "{\"action\":\"delete\",\"_wpnonce\":\"nonce-wpcf7-delete-contact-form_7001\",\"post_ID\":\"7001\"}",
    );
    assert!(answer.contains("wp_safe_redirect()"), "{answer}");
    let (_, answer) = run(
        "{\"action\":\"delete\",\"_wpnonce\":\"nonce-wpcf7-delete-contact-form_9\",\"post_ID\":\"9\"}",
    );
    assert!(answer.contains("wp_safe_redirect()"), "{answer}");
    let posted = "{\"action\":\"copy\",\"post\":\"7001\",\"_wpnonce\":\"x\"}";
    let _host = site(&EDITOR, posted);
    assert!(
        add_new_of(read("{}", posted))
            .unwrap_err()
            .contains("wp_die()")
    );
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
    let list = shown("{}", forms_of);
    assert!(!list.contains("has config errors"), "{list}");
    assert!(!list.contains("cb-select-7002"));
    assert_eq!(
        read("{}", "{}").unwrap().bulk_validate(),
        (String::new(), 0)
    );
    assert!(shown("{}", add_new_of).contains("Add Contact Form"));
    for name in ["determine_locale", "REQUEST_URI", "admin_url"] {
        host.state(|state| state.values.remove(name));
        assert!(read("{}", "{}").is_err(), "{name}");
    }
    let _host = site(&EDITOR, "{}");
    let failed = || Err(SdkError::Failed("x".into()));
    let ok = || Ok(String::from("{}"));
    assert!(Host::read(failed(), ok(), ok()).is_err());
    assert!(Host::read(ok(), failed(), ok()).is_err());
    assert!(Host::read(ok(), ok(), failed()).is_err());
    for call in ["superglobals.post", "options.get"] {
        let host = site(&EDITOR, "{}");
        host.state(|state| state.fails.insert(call));
        assert!(read("{}", "{}").is_err(), "{call}");
    }
    let host = TestHost::<ContactForm7>::new();
    host.state(|state| state.fails.insert("admin.add-page"));
    assert!(host.init().is_err());
}

#[test]
fn what_the_host_fails_ends_the_page() {
    for call in ["query.posts", "posts.insert", "clock.time"] {
        let posted = "{\"action\":\"save\",\"_wpnonce\":\"nonce-wpcf7-save-contact-form_-1\"}";
        let host = site(&EDITOR, posted);
        host.state(|state| state.fails.insert(call));
        let read = |posted: &str| read("{}", posted);
        let failed = format!("SdkError::Failed(\"{call} failed in the test host\")");
        let answer = match call {
            "query.posts" => forms_of(read("{}")),
            _ => add_new_of(read(posted)),
        };
        assert_eq!(answer, Err(failed.clone()), "{call}");
        if call == "query.posts" {
            assert_eq!(forms_of(read("{\"action\":\"validate\"}")), Err(failed));
        }
    }
    let host = site(&EDITOR, "{}");
    host.state(|state| state.values.remove("get_the_author_meta"));
    assert!(forms_of(read("{}", "{}")).is_err());
    let arrays = "{\"action\":\"save\",\"post_title\":[1]}";
    let _host = site(&EDITOR, arrays);
    let refused = "a posted form with arrays where strings are read is not ported";
    assert_eq!(forms_of(read("{}", arrays)), Err(refused.into()));
    assert_eq!(add_new_of(read("{}", arrays)), Err(refused.into()));
}

#[test]
fn the_site_answers_through_the_sdk() {
    let _host = site(&EDITOR, "{\"a\":\"b\"}");
    let host = read("{\"g\":1}", "{\"r\":\"x\",\"list\":[1]}").unwrap();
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
            ..read("{}", "{}").unwrap()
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
    let _host = site(&EDITOR, "{}");
    let list = shown("{}", forms_of);
    let copy = "href=\"http://127.0.0.1:8081/wp-admin/admin.php?page=wpcf7&amp;post=7001&amp;action=copy&amp;_wpnonce=nonce-wpcf7-copy-contact-form_7001\"";
    assert!(list.contains(copy), "{list}");
    assert!(list.contains("value=\"nonce-bulk-posts\""));
    assert!(list.contains(
        "<td class=\"date column-date\" data-colname=\"Date\">2026/11/02 at 9:30 am</td>"
    ));
    let _host = site(&[], "{}");
    let list = shown("{}", forms_of);
    assert!(
        !list.contains("Add Contact Form") && !list.contains("cb-select-7001"),
        "{list}"
    );
}

#[test]
fn the_admin_script_waits_for_the_host() {
    let _host = site(&EDITOR, "{}");
    let suffix = |suffix: &str| Vec::from([text(suffix)]);
    assert_eq!(admin_scripts(suffix("index.php")), Ok(Value::Null));
    assert_eq!(admin_scripts(Vec::new()), Ok(Value::Null));
    let refused = admin_scripts(suffix("toplevel_page_wpcf7-dashboard")).unwrap_err();
    assert!(refused.contains("$_GET on an admin page"), "{refused}");
    let unserved = "SdkError::Invalid(\"scripts on hs-admin's extension pages are not served\")";
    for request in [
        "{\"page\":\"wpcf7\",\"post\":\"7001\"}",
        "{\"page\":\"wpcf7-new\"}",
        "{\"page\":\"wpcf7\"}",
        "{\"page\":\"wpcf7-dashboard\"}",
    ] {
        assert_eq!(
            admin_scripts_of(read("{}", request)),
            Err(unserved.into()),
            "{request}"
        );
    }
    let host = site(&EDITOR, "{}");
    host.state(|state| state.values.remove("get_rest_url"));
    assert!(admin_scripts_of(read("{}", "{}")).is_err());
}

#[test]
fn a_bulk_validation_writes_what_it_found() {
    let posted =
        "{\"action\":\"validate\",\"page\":\"wpcf7\",\"_wpnonce\":\"nonce-wpcf7-bulk-validate\"}";
    let host = site(&EDITOR, posted);
    host.state(|state| {
        let messages = Value::Json("{\"spam\":\"<b>x</b>\"}".into());
        let key = (ObjectKind::Post, 7001, "_messages".into());
        state.meta.insert(key, Vec::from([messages]));
    });
    let answer = forms_of(read("{}", posted)).unwrap_err();
    assert!(answer.contains("wp_safe_redirect()"), "{answer}");
    host.state(|state| {
        let kept = &state.meta[&(ObjectKind::Post, 7001, "_config_validation".into())];
        let Value::Json(errors) = &kept[0] else {
            panic!("{kept:?}")
        };
        assert!(errors.contains("\"messages.spam\""), "{errors}");
        let Some(Value::Json(option)) = state.options.get("wpcf7") else {
            panic!("no option")
        };
        assert!(option.contains("\"count_invalid\":1"), "{option}");
    });
    for call in [
        "clock.time",
        "query.posts",
        "meta.delete",
        "meta.update",
        "options.set",
    ] {
        let host = site(&EDITOR, posted);
        host.state(|state| state.fails.insert(call));
        assert!(forms_of(read("{}", posted)).is_err(), "{call}");
    }
    let host = site(&EDITOR, posted);
    host.state(|state| {
        let option = "{\"turnstile\":{\"k\":\"s\"}}";
        state
            .options
            .insert("wpcf7".into(), Value::Json(option.into()));
    });
    assert!(read("{}", posted).unwrap().captcha());
}

#[test]
fn the_pending_calls_answer_otherwise() {
    let host = site(&EDITOR, "{}");
    let failed = "SdkError::Failed(\"date\")";
    assert_eq!(
        forms_of(read_with(&OTHERWISE, "{}", "{}")),
        Err(failed.into())
    );
    host.state(|state| {
        state.found.posts.clear();
        state.found.total = 5;
    });
    let list = match forms_of(read_with(&OTHERWISE, "{}", "{}")) {
        Ok(Value::Text(list)) => list,
        other => panic!("{other:?}"),
    };
    assert!(
        list.contains("<span class=\"total-pages\">5</span>"),
        "{list}"
    );
    let saved = "{\"action\":\"save\",\"_wpnonce\":\"nonce-wpcf7-save-contact-form_7001\",\"post_ID\":\"7001\",\"wpcf7-form\":\"[text b]\"}";
    let host = site(&EDITOR, saved);
    assert!(forms_of(read_with(&OTHERWISE, "{}", saved)).is_err());
    host.state(|state| {
        let form = &state.meta[&(ObjectKind::Post, 7001, "_form".into())];
        assert_eq!(form, &Vec::from([text("[text a]")]));
    });
    let deleted = "{\"action\":\"delete\",\"_wpnonce\":\"nonce-wpcf7-delete-contact-form_7001\",\"post_ID\":\"7001\"}";
    let _host = site(&EDITOR, deleted);
    assert!(forms_of(read_with(&OTHERWISE, "{}", deleted)).is_err());
    let host = site(&EDITOR, saved);
    assert!(forms_of(read("{}", saved)).is_err());
    host.state(|state| {
        let form = &state.meta[&(ObjectKind::Post, 7001, "_form".into())];
        assert_eq!(form, &Vec::from([text("[text b]")]));
    });
    for call in ["meta.update", "clock.time"] {
        let host = site(&EDITOR, saved);
        host.state(|state| state.fails.insert(call));
        assert!(forms_of(read("{}", saved)).is_err(), "{call}");
    }
}

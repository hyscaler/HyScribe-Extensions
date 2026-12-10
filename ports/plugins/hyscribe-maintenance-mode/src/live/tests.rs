// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::Value;
use hyscribe_sdk::test::{Answer, Host};

use crate::Maintenance;

const ON: &str = "{\"status\":\"1\",\"no_cache_headers\":\"1\",\"blockse\":\"1\",\"login_button\":\"1\",\"title\":\"%sitetitle%\",\"themes\":{\"t\":{}},\"theme_global\":\"t\"}";

/// A site with the option and the values every page view has.
fn host(options: &str) -> Host<Maintenance> {
    let host = Host::<Maintenance>::new();
    host.init().unwrap();
    host.state(|state| {
        let stored = format!("{{\"meta\":{{}},\"options\":{options}}}");
        state
            .options
            .insert("mtnc-options".into(), Value::Json(stored));
        state.options.insert("home".into(), "http://hs.test".into());
        state
            .options
            .insert("siteurl".into(), "http://hs.test".into());
        state.options.insert("blogname".into(), "Site".into());
        state.values.insert("REQUEST_URI".into(), "/".into());
        state.values.insert("get_locale".into(), "en_US".into());
        state.values.insert("esc_url".into(), "U".into());
        state
            .server
            .insert("REMOTE_ADDR".into(), Some(b"1.2.3.4".to_vec()));
        state
            .server
            .insert("HTTP_USER_AGENT".into(), Some(b"Firefox".to_vec()));
    });
    host
}

fn run(host: &Host<Maintenance>) -> Option<Answer> {
    host.action("template_redirect", &[]);
    host.state(|state| state.answer.take())
}

fn sent(answer: Option<Answer>) -> (u16, Vec<(String, String)>, String) {
    match answer {
        Some(Answer::Sent(status, headers, body)) => {
            (status, headers, String::from_utf8(body).unwrap())
        }
        other => panic!("{other:?}"),
    }
}

#[test]
fn a_site_under_maintenance_answers_with_the_page() {
    let host = host(ON);
    let (status, headers, body) = sent(run(&host));
    assert_eq!(status, 503);
    let names: Vec<&str> = headers.iter().map(|(name, _)| name.as_str()).collect();
    assert_eq!(names, ["Expires", "Cache-Control", "Retry-After"]);
    assert!(body.starts_with("<!DOCTYPE html>\n<html lang=\"en-US\">"));
    assert!(body.contains("<title>Site</title>"));
    assert!(body.contains("value=\"nonce-mtnc_login\""));
    assert!(body.ends_with("</html>"));
}

#[test]
fn an_open_site_is_left_alone() {
    assert_eq!(run(&host("{\"status\":\"0\"}")), None);
}

#[test]
fn a_site_with_no_stored_option_is_left_alone() {
    for stored in [
        None,
        Some(Value::Text("x".into())),
        Some(Value::Json("[".into())),
        Some(Value::Json("{}".into())),
    ] {
        let host = host(ON);
        host.state(|state| match stored {
            Some(value) => state.options.insert("mtnc-options".into(), value),
            None => state.options.remove("mtnc-options"),
        });
        assert_eq!(run(&host), None);
    }
    let host = host(ON);
    host.state(|state| state.fails.insert("options.get"));
    assert_eq!(run(&host), None);
}

#[test]
fn what_wordpress_answers_before_a_template_is_left_alone() {
    let host = host(ON);
    host.state(|state| state.conditionals.insert("is_feed".into()));
    assert_eq!(run(&host), None);
}

#[test]
fn a_member_is_let_through_where_the_site_says_so() {
    let host = host("{\"status\":\"1\",\"show_logged_in\":\"1\"}");
    host.state(|state| state.user = 5);
    assert_eq!(run(&host), None);
}

#[test]
fn the_preview_and_the_filter_show_the_page_on_an_open_site() {
    let host = host("{\"status\":\"0\",\"themes\":{},\"theme_global\":\"t\"}");
    host.state(|state| {
        state
            .vars
            .insert("maintenance-preview".into(), String::new())
    });
    assert_eq!(sent(run(&host)).0, 200);
    host.state(|state| state.vars.clear());
    assert_eq!(run(&host), None);
    host.add("mtnc_force_display", 10, |_| Value::Bool(true));
    assert_eq!(sent(run(&host)).0, 200);
}

#[test]
fn a_main_wp_request_is_left_alone() {
    let host = host(ON);
    host.state(|state| state.vars.insert("mainwpsignature".into(), "x".into()));
    assert_eq!(run(&host), None);
}

#[test]
fn a_right_to_left_site_says_so() {
    let host = host(ON);
    host.state(|state| state.conditionals.insert("is_rtl".into()));
    assert!(
        sent(run(&host))
            .2
            .contains("<html dir=\"rtl\" lang=\"en-US\">")
    );
}

#[test]
fn what_the_host_does_not_answer_ends_the_call_without_a_page() {
    for missing in ["REQUEST_URI", "get_locale"] {
        let host = host(ON);
        host.state(|state| state.values.remove(missing));
        assert_eq!(run(&host), None, "{missing}");
    }
    let host = host(ON);
    host.state(|state| state.fails.insert("rewrite.respond"));
    assert_eq!(run(&host), None);
}

#[test]
fn the_page_is_made_without_the_host_s_extras() {
    let on = "{\"status\":\"1\",\"themes\":{\"t\":{\"modules\":{\"m\":{\"type\":\"content\",\"groups\":{\"col1\":{\"fields\":{\"text\":{\"value\":\"<P>y</P>\"}}}}}},\"modules_order\":[\"m\"]}},\"theme_global\":\"t\"}";
    let host = host(on);
    host.state(|state| {
        state.options.remove("home");
        state.options.remove("siteurl");
        state.options.remove("blogname");
        state.server.clear();
        state.values.remove("esc_url");
    });
    let body = sent(run(&host)).2;
    assert!(!body.contains("<P>"), "{body}");
    host.state(|state| {
        state.values.insert(
            "wp_strip_all_tags[Text(\"<div style=\\\"\\\"><P>y</P></div>\"), Bool(false)]".into(),
            "stripped".into(),
        );
    });
    assert!(sent(run(&host)).2.contains("stripped"));
}

#[test]
fn the_login_link_and_the_client_address_come_from_the_host() {
    let open = host(ON);
    let body = sent(run(&open)).2;
    assert!(
        body.contains("href=\"U\" title=\"Lost Password\""),
        "{body}"
    );
    let listed = ON.replace("\"status\"", "\"ip_whitelist\":\"1.2.3.4\",\"status\"");
    assert_eq!(run(&host(&listed)), None);
}

#[test]
fn a_failed_call_is_returned_for_the_log_once_the_page_is_sent() {
    use hyscribe_sdk::Plugin;
    let redirect = u32::from(crate::Callback::Redirect);
    let first = host(ON);
    first.state(|state| {
        state.values.remove("esc_url");
        state.options.remove("blogname");
    });
    let failed = Maintenance::invoke(redirect, Vec::new()).unwrap_err();
    assert!(failed.contains("esc_url"), "{failed}");
    assert_eq!(sent(first.state(|state| state.answer.take())).0, 503);

    let second = host(ON);
    second.state(|state| state.server.clear());
    second.state(|state| state.fails.insert("superglobals.server"));
    let failed = Maintenance::invoke(redirect, Vec::new()).unwrap_err();
    assert!(failed.contains("superglobals.server"), "{failed}");

    let third = host(ON);
    third.state(|state| state.fails.insert("options.get"));
    assert!(Maintenance::invoke(redirect, Vec::new()).is_err());
    assert_eq!(third.state(|state| state.answer.take()), None);
}

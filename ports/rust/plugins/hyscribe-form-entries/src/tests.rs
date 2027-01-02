// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin against the SDK's test host.

use hyscribe_sdk::test::{Answer as Answered, Host};

use super::*;
use crate::golden::{hex, rows};

fn host() -> Host<FormEntries> {
    let host = Host::<FormEntries>::new();
    host.state(|state| {
        state.prefix = "wp_".into();
        state
            .columns
            .insert("wp_db7_forms".into(), crate::golden::columns());
        state.charset_collate =
            "DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_520_ci".into();
    });
    host
}

#[test]
fn init_adds_the_hooks_pages_and_setting() {
    let host = host();
    host.init().unwrap();
    let hooks: Vec<String> = host
        .state(|state| state.hooks())
        .into_iter()
        .map(|hook| hook.hook)
        .collect();
    assert_eq!(
        hooks,
        [
            "init",
            "wpcf7_before_send_mail",
            "load-toplevel_page_cfdb7-list",
            "admin_enqueue_scripts",
            "cfdb7_csv_delimiter",
            "plugin_action_links_contact-form-cfdb7/contact-form-cfdb-7.php"
        ]
    );
    host.state(|state| {
        assert_eq!(state.pages.len(), 2);
        assert_eq!(state.pages[0].slug, "cfdb7-list.php");
        assert_eq!(state.pages[1].parent.as_deref(), Some("cfdb7-list.php"));
        assert_eq!(state.settings[0].sanitize, Some(Cb::Sanitize as u32));
        assert_eq!(state.sections[0].id, "cfdb7_export_section");
        assert_eq!(state.fields[0].id, "cfdb7_csv_delimiter");
    });
}

#[test]
fn a_page_the_host_refuses_leaves_the_rest_working() {
    let host = host();
    host.state(|state| state.fails.insert("admin.add-page"));
    host.init().unwrap();
    assert_eq!(host.state(|state| state.hooks()).len(), 6);
}

/// `add_pages()` over a host whose menu call answers `first` for the PHP
/// slug: the slugs tried with their capabilities, the pages left and the
/// Submissions link.
fn registered(first: Result<(), SdkError>) -> (Vec<String>, Vec<Option<String>>, String) {
    let host = host();
    host.state(|state| state.registering = true);
    let mut tried = Vec::new();
    add_pages(|slug, capability| {
        tried.push(format!("{slug} {capability}"));
        match slug == admin::SLUG {
            true => first.clone(),
            false => Ok(()),
        }
    })
    .unwrap();
    host.state(|state| state.registering = false);
    let parents = host.state(|state| state.pages.iter().map(|p| p.parent.clone()).collect());
    let hook = "plugin_action_links_contact-form-cfdb7/contact-form-cfdb-7.php";
    let Value::Json(links) = host.filter(hook, Value::Json("[]".into()), &[]) else {
        panic!("no links");
    };
    (tried, parents, links)
}

#[test]
fn a_host_that_takes_the_php_slug_has_the_pages_and_link_under_it() {
    let (tried, parents, links) = registered(Ok(()));
    assert_eq!(tried, ["cfdb7-list.php cfdb7_access|manage_options"]);
    assert_eq!(parents, [Some("cfdb7-list.php".to_string())]);
    assert!(
        links.contains(r#"admin.php?page=cfdb7-list.php\""#),
        "{links}"
    );
}

#[test]
fn a_host_that_refuses_the_php_slug_has_them_without_it() {
    let why = "cfdb7-list.php is not a page slug";
    let (tried, parents, links) = registered(Err(SdkError::Invalid(why.into())));
    assert_eq!(
        tried,
        [
            "cfdb7-list.php cfdb7_access|manage_options",
            "cfdb7-list cfdb7_access"
        ]
    );
    assert_eq!(parents, [Some("cfdb7-list".to_string())]);
    assert!(links.contains(r#"admin.php?page=cfdb7-list\""#), "{links}");
}

#[test]
fn another_refusal_of_the_menu_tries_no_other_slug() {
    for error in [
        SdkError::Invalid("a page has a capability".into()),
        SdkError::Failed("broken".into()),
    ] {
        let (tried, parents, links) = registered(Err(error));
        assert_eq!(tried, ["cfdb7-list.php cfdb7_access|manage_options"]);
        assert!(parents.is_empty());
        assert!(links.contains("page=cfdb7-list.php"), "{links}");
    }
}

#[test]
fn a_hook_the_host_refuses_fails_init() {
    let host = host();
    host.state(|state| state.fails.insert("hooks.add"));
    assert!(host.init().unwrap_err().contains("Failed("));
}

#[test]
fn activation_makes_the_table_as_php_makes_it() {
    let host = host();
    host.state(|state| {
        state
            .times
            .insert(("Y-m-d G:i:s".into(), true), "2026-12-19 9:05:00".into());
        state
            .roles
            .insert("administrator".into(), ("Administrator".into(), Vec::new()));
    });
    host.activate().unwrap();
    let delta = &rows("setup.tsv", "delta")[0];
    let delta = Val::parse_json(&hex(&delta[0])).unwrap();
    host.state(|state| {
        assert_eq!(state.deltas, [delta.entries()[0].1.text()]);
        let date = state.options.get("cfdb7_view_install_date");
        assert_eq!(date, Some(&Value::Text("2026-12-19 9:05:00".into())));
        let caps = &state.roles["administrator"].1;
        assert_eq!(caps, &[(CAPABILITY.to_string(), true)]);
    });
}

#[test]
fn activation_stops_at_the_first_failure() {
    for call in [
        "db.prefix",
        "db.charset-collate",
        "db.delta",
        "clock.current-time",
        "options.add",
        "roles.cap",
    ] {
        let host = host();
        host.state(|state| {
            state
                .times
                .insert(("Y-m-d G:i:s".into(), true), "2026-12-19 9:05:00".into());
            state.fails.insert(call);
        });
        assert!(host.activate().is_err(), "{call}");
    }
}

#[test]
fn deactivation_takes_the_capability_from_every_core_role() {
    let host = host();
    host.state(|state| {
        for role in ["administrator", "editor"] {
            let caps = Vec::from([(CAPABILITY.to_string(), true), ("read".into(), true)]);
            state.roles.insert(role.into(), (role.into(), caps));
        }
    });
    host.deactivate().unwrap();
    host.state(|state| {
        for (_, caps) in state.roles.values() {
            assert_eq!(caps, &[("read".to_string(), true)]);
        }
    });
}

#[test]
fn a_submission_is_saved_from_the_hook_arguments() {
    let host = host();
    host.init().unwrap();
    host.state(|state| {
        state
            .times
            .insert(("Y-m-d H:i:s".into(), false), "2026-12-19 10:00:00".into());
        state.files = r#"{"your-file":{"name":"a.txt"}}"#.into();
        for key in ["your-name", "your-file"] {
            let call = format!("sanitize_text_field[Text({key:?})]");
            state.values.insert(call, Value::Text(key.into()));
        }
    });
    let form = r#"{"id":7001,"title":"Contact","locale":"en_US","form_tags":[{"type":"text*","basetype":"text","name":"your-name"},{"type":"file","basetype":"file","name":"your-file"},{"type":"submit","basetype":"submit","name":""}]}"#;
    let submission = r#"{"posted_data":{"your-name":"Ann","your-file":""},"uploaded_files":{},"posted_data_hash":"x"}"#;
    let args = [
        Value::Json(form.into()),
        Value::Bool(false),
        Value::Json(submission.into()),
    ];
    host.action("wpcf7_before_send_mail", &args);
    let statements = host.state(|state| format!("{:?}", state.statements));
    assert!(
        statements.contains("INSERT INTO `wp_db7_forms`"),
        "{statements}"
    );
    let stored = "a:3:{s:12:\\\"cfdb7_status\\\";s:6:\\\"unread\\\";s:9:\\\"your-name\\\";s:3:\\\"Ann\\\";s:19:\\\"your-filecfdb7_file\\\";s:0:\\\"\\\";}";
    assert!(statements.contains(stored), "{statements}");
}

#[test]
fn a_submission_of_no_form_is_saved_under_form_zero() {
    let host = host();
    host.state(|state| {
        state
            .times
            .insert(("Y-m-d H:i:s".into(), false), "2026-12-19 10:00:00".into());
        state.files = "not json".into();
    });
    assert_eq!(on_send(Vec::new()), Ok(Value::Null));
    let statements = host.state(|state| format!("{:?}", state.statements));
    assert!(statements.contains("a:1:{s:12:"), "{statements}");
}

#[test]
fn the_load_hook_dies_as_the_page_dies() {
    let host = host();
    host.state(|state| state.get = r#"{"page":"cfdb7-list.php","fid":"7002","ufid":"5"}"#.into());
    on_load(Vec::new()).unwrap();
    let died = Answered::Died("Not valid contact form".into(), String::new(), 500);
    assert_eq!(host.state(|state| state.answer.clone()), Some(died));
}

#[test]
fn the_load_hook_shows_the_page_otherwise() {
    let host = host();
    on_load(Vec::new()).unwrap();
    assert_eq!(host.state(|state| state.answer.clone()), None);
}

fn exporting(host: &Host<FormEntries>) {
    host.state(|state| {
        state.get = r#"{"fid":"7002","csv":"true","nonce":"nonce-dnonce"}"#.into();
        state.request = state.get.clone();
        state.caps.insert(CAPABILITY.into());
        state
            .times
            .insert(("Y-m-d".into(), true), "2026-12-19".into());
        let row = |id: &str, value: &str| {
            Vec::from(
                [id, "7002", value, "2026-12-19 10:00:00"].map(|f| Some(f.as_bytes().to_vec())),
            )
        };
        let columns = ["form_id", "form_post_id", "form_value", "form_date"]
            .map(String::from)
            .to_vec();
        let value = "a:2:{s:12:\"cfdb7_status\";s:4:\"read\";s:4:\"name\";s:3:\"Ann\";}";
        let rows = (
            String::new(),
            columns.clone(),
            vec![row("3", value)],
            0,
            0,
            None,
        );
        let count = (
            String::new(),
            vec!["COUNT(*)".into()],
            vec![vec![Some(b"1".to_vec())]],
            0,
            0,
            None,
        );
        state
            .answers
            .extend([Ok(rows.clone()), Ok(count), Ok(rows.clone()), Ok(rows)]);
        state.values.insert(
            "wp_upload_dir".into(),
            Value::Json(r#"{"baseurl":"http://x.test/up"}"#.into()),
        );
    });
}

#[test]
fn an_export_is_sent_from_its_kept_file() {
    let host = host();
    exporting(&host);
    on_load(Vec::new()).unwrap();
    let path = "cfdb7_exports/000102030405060708090a0b0c0d0e0f.csv";
    assert_eq!(
        host.state(|state| state.answer.clone()),
        Some(Answered::File(
            path.into(),
            "cfdb7-2026-12-19.csv".into(),
            Some("text/csv".into()),
            false
        ))
    );
    assert_eq!(
        host.state(|state| state.kept[path].clone()),
        "\u{feff}Id,Date,Status,Name\n3,\"2026-12-19 10:00:00\",read,Ann\n".as_bytes()
    );
}

#[test]
fn an_export_the_host_does_not_send_fails() {
    let host = host();
    exporting(&host);
    host.state(|state| state.fails.insert("files.serve"));
    assert!(on_load(Vec::new()).is_err());
}

#[test]
fn a_long_export_is_sent_on_to_its_next_request() {
    let host = host();
    exporting(&host);
    host.state(|state| {
        state.server.insert(
            "REQUEST_URI".into(),
            Some(b"/hs-admin/admin?page=cfdb7-list&fid=7002&csv=true&nonce=nonce-dnonce".to_vec()),
        );
        // An entry of 2 MiB: the first request ends after reading it.
        let (_, columns, mut rows, ..) = state.answers[0].clone().unwrap();
        let long = "x".repeat(2 << 20);
        let value = format!("a:1:{{s:4:\"name\";s:{}:\"{long}\";}}", long.len());
        rows[0][2] = Some(value.into_bytes());
        let big = (String::new(), columns, rows, 0, 0, None);
        state.answers.truncate(2);
        state.answers.push_back(Ok(big));
    });
    on_load(Vec::new()).unwrap();
    let location = "/hs-admin/admin?page=cfdb7-list&fid=7002&csv=true&nonce=nonce-dnonce&export=000102030405060708090a0b0c0d0e0f";
    assert_eq!(
        host.state(|state| state.answer.clone()),
        Some(Answered::Redirect(location.into(), 302, "WordPress".into()))
    );
    let kept = host.state(|state| state.transients.len());
    assert_eq!(kept, 1);
}

#[test]
fn the_page_callbacks_print_the_screens() {
    let host = host();
    host.init().unwrap();
    host.state(|state| state.found.total = 0);
    let Ok(Value::Text(page)) = on_page(Vec::new()) else {
        panic!()
    };
    assert!(
        page.contains("<h2>Contact Forms List</h2>") || page.contains("wrap"),
        "{page}"
    );
    host.state(|state| {
        state
            .printed
            .insert("settings_fields[cfdb7_settings]".into(), b"<f>".to_vec());
    });
    let Ok(Value::Text(settings)) = on_settings(Vec::new()) else {
        panic!()
    };
    assert!(settings.contains("<f>") && settings.contains(pages::SUBMIT_BUTTON));
    host.state(|state| state.fails.insert("admin.settings-fields"));
    assert!(on_settings(Vec::new()).is_err());
}

#[test]
fn the_delimiter_is_the_option_or_a_comma() {
    let host = host();
    assert_eq!(on_delimiter(Vec::new()), Ok(Value::Text(",".into())));
    assert!(on_field(Vec::new()).unwrap() != Value::Null);
    host.state(|state| {
        state
            .options
            .insert(settings::OPTION.into(), Value::Text(";".into()))
    });
    assert_eq!(on_delimiter(Vec::new()), Ok(Value::Text(";".into())));
    host.state(|state| state.fails.insert("options.get"));
    assert!(on_delimiter(Vec::new()).is_err());
    assert!(on_field(Vec::new()).is_err());
}

#[test]
fn the_setting_is_sanitized() {
    let _host = host();
    assert_eq!(
        on_sanitize(vec![Value::Text("|".into())]),
        Ok(Value::Text("|".into()))
    );
    assert_eq!(on_sanitize(Vec::new()), Ok(Value::Text(",".into())));
}

#[test]
fn the_links_gain_submissions() {
    let host = host();
    host.init().unwrap();
    let links = host.filter(
        "plugin_action_links_contact-form-cfdb7/contact-form-cfdb-7.php",
        Value::Json(r#"{"deactivate":"<a>D</a>"}"#.into()),
        &[],
    );
    let expected = r#"{"0":"<a href=\"admin.php?page=cfdb7-list.php\">Submissions</a>","deactivate":"<a>D</a>"}"#;
    assert_eq!(links, Value::Json(expected.into()));
    assert_eq!(
        on_links(Vec::new()),
        Ok(Value::Json(
            r#"["<a href=\"admin.php?page=cfdb7-list.php\">Submissions</a>"]"#.into()
        ))
    );
}

#[test]
fn the_stylesheet_is_added_to_admin_pages() {
    let host = host();
    host.init().unwrap();
    host.action("admin_enqueue_scripts", &[Value::Text("index.php".into())]);
    host.state(|state| {
        assert_eq!(state.assets[0].src, "css/admin-style.css");
        assert_eq!(state.assets[0].version.as_deref(), Some("1.4.1"));
        assert_eq!(
            state.enqueued,
            [(AssetKind::Style, "cfdb7-admin-style".to_string())]
        );
    });
    host.state(|state| state.fails.insert("assets.register"));
    assert!(on_styles(Vec::new()).is_err());
}

#[test]
fn an_unknown_callback_is_refused() {
    assert!(FormEntries::invoke(99, Vec::new()).is_err());
}

#[test]
fn init_fires_the_admin_action_in_the_admin_only() {
    let host = host();
    host.init().unwrap();
    let fired = std::rc::Rc::new(std::cell::RefCell::new(Vec::new()));
    for hook in ["cfdb7_init", "cfdb7_admin_init"] {
        let fired = fired.clone();
        host.add(hook, 10, move |_| {
            fired.borrow_mut().push(hook);
            Value::Null
        });
    }
    host.action("init", &[]);
    assert_eq!(fired.take(), ["cfdb7_init"]);
    host.state(|state| state.conditionals.insert("is_admin".into()));
    host.action("init", &[]);
    assert_eq!(fired.take(), ["cfdb7_init", "cfdb7_admin_init"]);
    host.state(|state| state.refused.insert("is_admin".into()));
    assert!(on_init(Vec::new()).is_err());
}

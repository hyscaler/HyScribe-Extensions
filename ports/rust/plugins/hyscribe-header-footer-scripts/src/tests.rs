// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against what PHP answered (`tests/golden/oracle.tsv`, recorded
//! by `reference/golden.sh`).

use hyscribe_sdk::test::Host;

use super::*;

const GOLDEN: &str = include_str!("../tests/golden/oracle.tsv");

type Site = Host<HeaderFooterScripts>;

fn rows(kind: &str) -> Vec<Vec<&'static str>> {
    GOLDEN
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>())
        .filter(|row| row.first() == Some(&kind))
        .collect()
}

/// A JSON value of the golden as it crosses to the component: none for
/// `null`, an array or object as its JSON.
fn value(json: &str) -> Option<Value> {
    let parsed: serde_json::Value = serde_json::from_str(json).unwrap();
    match parsed {
        serde_json::Value::Null => None,
        serde_json::Value::Bool(b) => Some(Value::Bool(b)),
        serde_json::Value::Number(n) => Some(match n.as_i64() {
            Some(n) => Value::Int(n),
            None => Value::Float(n.as_f64().unwrap()),
        }),
        serde_json::Value::String(text) => Some(Value::Text(text)),
        _ => Some(Value::Json(json.into())),
    }
}

/// A JSON string of the golden, decoded.
fn text(json: &str) -> String {
    match value(json) {
        Some(Value::Text(text)) => text,
        other => panic!("{json}: {other:?}"),
    }
}

/// The options of the state `state`, as PHP read them.
fn options_of(state: &str) -> Vec<(&'static str, Value)> {
    let rows = rows("option").into_iter().filter(|row| row[1] == state);
    rows.filter_map(|row| Some((row[2], value(row[3])?)))
        .collect()
}

/// A site in the state `state`, the plugin's `init` run.
fn site(state: &str) -> Site {
    let host = Site::new();
    host.state(|s| {
        for (name, value) in options_of(state) {
            s.options.insert(name.into(), value);
        }
    });
    host.init().unwrap();
    host
}

#[test]
fn hooks_where_php_hooks_and_as_php_sorts() {
    let hooks = rows("hook");
    assert_eq!(hooks.len(), 3 * 7);
    for row in hooks {
        let host = site(row[1]);
        let held = host.state(|s| s.hooks());
        let hook = held.iter().find(|hook| hook.hook == row[2]).unwrap();
        let sorted: f64 = serde_json::from_str(row[4]).unwrap();
        assert_eq!(f64::from(hook.priority), sorted.trunc(), "{row:?}");
        assert_eq!(hook.accepted_args, 0);
    }
    let host = site("empty");
    let admin_init = host
        .state(|s| s.hooks())
        .into_iter()
        .find(|h| h.hook == "admin_init");
    assert_eq!(
        admin_init.map(|h| (h.callback, h.priority)),
        Some((Cb::Migrate as u32, 10))
    );
}

/// The meta of the post golden.php saved as `name`, as stored.
fn meta_of(name: &str) -> Option<Value> {
    let row = rows("meta").into_iter().find(|row| row[1] == name).unwrap();
    value(row[2]).filter(|_| name != "none")
}

/// The site of `state` in the request `context` names.
fn in_context(state: &str, context: &str) -> Site {
    let host = site(state);
    host.state(|s| match context {
        "home" => {}
        "feed" => {
            s.conditionals.insert("is_feed".into());
        }
        "admin" => {
            s.conditionals.insert("is_admin".into());
        }
        singular => {
            let name = singular.strip_prefix("singular-").unwrap();
            s.conditionals.insert("is_singular".into());
            s.values.insert("get_the_ID".into(), Value::Int(31));
            if let Some(meta) = meta_of(name) {
                s.meta
                    .insert((ObjectKind::Post, 31, POST_META.into()), vec![meta]);
            }
        }
    });
    host
}

#[test]
fn each_action_prints_what_php_printed() {
    let prints = rows("print");
    assert_eq!(prints.len(), 7 * 10 * 3);
    for row in prints {
        let [_, state, context, action, php] = row[..] else {
            panic!("{row:?}");
        };
        let host = in_context(state, context);
        let printed = host.action(action, &[]);
        if php == "throws TypeError" {
            // PHP's fatal error: the callback answers an error, printing nothing.
            assert_eq!(action, "wp_head");
            assert!(HeaderFooterScripts::invoke(Cb::Head as u32, Vec::new()).is_err());
            assert_eq!(printed, "", "{row:?}");
            continue;
        }
        let php = text(php);
        if state == "smiley" && action == "wp_footer" && !php.is_empty() {
            // convert_smilies() is not ported: the box prints as saved.
            let saved = options_of(state)
                .into_iter()
                .find(|(name, _)| *name == FOOTER);
            let saved = format!("{}\n", php::string(&saved.unwrap().1));
            assert_ne!(php, saved);
            assert_eq!(printed, saved, "{row:?}");
            continue;
        }
        assert_eq!(printed, php, "{row:?}");
    }
}

/// The option `name` of the state `state`, echoed.
fn saved(state: &str, name: &str) -> String {
    let held = options_of(state)
        .into_iter()
        .find(|(held, _)| *held == name);
    php::string(&held.unwrap().1)
}

#[test]
fn a_singular_page_without_a_post_prints_a_line_break() {
    let host = site("boxes");
    host.state(|s| s.conditionals.insert("is_singular".into()));
    host.state(|s| s.values.insert("get_the_ID".into(), Value::Bool(false)));
    assert_eq!(host.action("wp_head", &[]), saved("boxes", HEADER) + "\n\n");
}

#[test]
fn an_empty_string_prints_nothing_and_a_zero_prints() {
    let host = site("empty");
    host.state(|s| {
        for name in [HEADER, BODY, FOOTER] {
            s.options.insert(name.into(), Value::from(""));
        }
    });
    for action in ["wp_head", "wp_body_open", "wp_footer"] {
        assert_eq!(host.action(action, &[]), "", "{action}");
    }
    host.state(|s| {
        for name in [HEADER, BODY, FOOTER] {
            s.options.insert(name.into(), Value::Int(0));
        }
    });
    for action in ["wp_head", "wp_body_open", "wp_footer"] {
        assert_eq!(host.action(action, &[]), "0\n", "{action}");
    }
}

#[test]
fn a_scalar_meta_echoes_a_line_break() {
    assert_eq!(post_script(Some(&Value::from(""))).unwrap(), "");
    for held in [
        Value::Int(5),
        Value::Bool(false),
        Value::Null,
        Value::Float(1.5),
    ] {
        assert_eq!(post_script(Some(&held)).unwrap(), "\n");
    }
    let json = |json: &str| post_script(Some(&Value::Json(json.into()))).unwrap();
    assert_eq!(json(r#"{"synth_header_script":true}"#), "1\n");
    assert_eq!(json(r#"{"synth_header_script":false}"#), "\n");
    assert_eq!(json(r#"{"synth_header_script":null}"#), "\n");
    assert_eq!(json(r#"{"synth_header_script":{"a":1}}"#), "Array\n");
    assert_eq!(json(r#"{"synth_header_script":2.5}"#), "2.5\n");
    assert_eq!(json(r#"["<script>"]"#), "\n");
    assert_eq!(json("not json"), "\n");
}

#[test]
fn the_guards_fall_back_to_printing_when_unserved() {
    let host = site("boxes");
    host.state(|s| {
        s.refused.insert("is_admin".into());
        s.refused.insert("is_feed".into());
        s.refused.insert("is_singular".into());
    });
    assert_eq!(
        host.action("wp_body_open", &[]),
        saved("boxes", BODY) + "\n"
    );
    assert_eq!(host.action("wp_footer", &[]), saved("boxes", FOOTER) + "\n");
    assert_eq!(host.action("wp_head", &[]), saved("boxes", HEADER) + "\n");
    host.state(|s| {
        s.refused.clear();
        s.conditionals.insert("is_feed".into());
        s.refused.insert("is_admin".into());
    });
    assert_eq!(host.action("wp_body_open", &[]), "");
    assert_eq!(host.action("wp_footer", &[]), "");
}

/// PHP's page without its Permissions section, which the port leaves out.
fn without_permissions(page: &str) -> String {
    let start = "            <h3 class=\"shfs-labels\">Permissions</h3>\n";
    let end = "            <h3 class=\"shfs-labels\" for=\"jamify_hfs_insert_header\">";
    let (before, rest) = page.split_once(start).unwrap();
    let (cut, after) = rest.split_once(end).unwrap();
    assert!(cut.contains("jamify_hfs_allow_author") && cut.contains("unfiltered_html"));
    assert!(cut.ends_with("<hr />\n\n"));
    format!("{before}{end}{after}")
}

#[test]
fn the_settings_page_is_php_s_without_its_permissions() {
    let pages = rows("page");
    assert_eq!(pages.len(), 7);
    for row in pages {
        let host = site(row[1]);
        let fields = rows("settings_fields")
            .into_iter()
            .find(|f| f[1] == row[1])
            .unwrap();
        let named = format!("settings_fields[{SLUG}]");
        host.state(|s| s.printed.insert(named, text(fields[2]).into_bytes()));
        let page = HeaderFooterScripts::invoke(Cb::Page as u32, Vec::new()).unwrap();
        assert_eq!(
            page,
            Value::Text(without_permissions(&text(row[2]))),
            "{}",
            row[1]
        );
    }
}

#[test]
fn the_menu_entry_is_php_s() {
    let [row] = &rows("menu")[..] else {
        panic!("one menu row");
    };
    let entry: Vec<String> = serde_json::from_str(row[1]).unwrap();
    assert_eq!(row[2], "settings_page_header-and-footer-scripts");
    let host = site("empty");
    let pages = host.state(|s| s.pages.clone());
    let [page] = &pages[..] else {
        panic!("{pages:?}");
    };
    assert_eq!(page.parent.as_deref(), Some("options-general.php"));
    let held = [
        &page.menu_title,
        &page.capability,
        &page.slug,
        &page.page_title,
    ];
    assert_eq!(held.map(String::clone).to_vec(), entry);
    assert_eq!(page.callback, Cb::Page as u32);
}

/// The callback `register_setting()` gave `option`, none for one the port
/// does not register.
fn sanitizer(option: &str) -> Option<u32> {
    let host = site("empty");
    let settings = host.state(|s| s.settings.clone());
    assert_eq!(settings.len(), 7);
    assert!(settings.iter().all(|s| s.group == SLUG && s.args == "{}"));
    let found = settings.into_iter().find(|s| s.option == option);
    found.map(|s| s.sanitize.unwrap())
}

#[test]
fn the_sanitizers_answer_as_php_s() {
    let sanitizes = rows("sanitize");
    assert_eq!(sanitizes.len(), 135);
    for row in sanitizes {
        let [_, option, input, php] = row[..] else {
            panic!("{row:?}");
        };
        let Some(callback) = sanitizer(option) else {
            // The Author and Contributor options, left out with their grants.
            assert!(
                option == "jamify_hfs_allow_author" || option == "jamify_hfs_allow_contributor"
            );
            continue;
        };
        let given = value(input).unwrap_or(Value::Null);
        let expected = match php {
            // PHP's trim() throws for an array, ending options.php; the port
            // answers it empty.
            "throws TypeError" => Value::Text(String::new()),
            php => value(php).unwrap(),
        };
        // What the host's sanitize_text_field() answers, as PHP's did.
        let host = Site::new();
        if let Value::Text(out) = &expected {
            let key = format!("sanitize_text_field[Text({:?})]", php::string(&given));
            host.state(|s| s.values.insert(key, Value::Text(out.clone())));
        }
        let answer = HeaderFooterScripts::invoke(callback, vec![given]).unwrap();
        assert_eq!(answer, expected, "{row:?}");
    }
}

#[test]
fn a_sanitizer_with_no_value_reads_null() {
    let _host = Site::new();
    assert_eq!(on_int(Vec::new()).unwrap(), Value::Int(0));
    assert_eq!(on_trim(Vec::new()).unwrap(), Value::Text(String::new()));
}

/// The options of a migration row's column, as stored.
fn stored_in(json: &str) -> Vec<(String, Value)> {
    let map: serde_json::Map<String, serde_json::Value> = serde_json::from_str(json).unwrap();
    map.into_iter()
        .filter_map(|(name, held)| Some((name, value(&held.to_string())?)))
        .collect()
}

#[test]
fn the_migration_is_php_s() {
    let migrations = rows("migrate");
    assert_eq!(migrations.len(), 5);
    for row in migrations {
        let host = site("empty");
        host.state(|s| s.options.extend(stored_in(row[2])));
        host.action("admin_init", &[]);
        let after = host.state(|s| s.options.clone());
        let php: Vec<(String, Value)> = stored_in(row[3]);
        assert_eq!(
            after.into_iter().collect::<Vec<_>>(),
            sorted(php),
            "{}",
            row[1]
        );
    }
}

fn sorted(mut options: Vec<(String, Value)>) -> Vec<(String, Value)> {
    options.sort_by(|a, b| a.0.cmp(&b.0));
    options
}

/// Every option the uninstall rows set.
const SET: [&str; 18] = [
    "shfs_insert_header",
    "shfs_insert_body",
    "shfs_insert_footer",
    "shfs_insert_header_priority",
    "shfs_insert_body_priority",
    "shfs_insert_footer_priority",
    "shfs_allow_author",
    "shfs_allow_contributor",
    "shfs_script_access_level",
    HEADER,
    BODY,
    FOOTER,
    PRIORITIES[0],
    PRIORITIES[1],
    PRIORITIES[2],
    "jamify_hfs_allow_author",
    "jamify_hfs_allow_contributor",
    CLEAN,
];

#[test]
fn the_uninstall_is_php_s() {
    let uninstalls = rows("uninstall");
    assert_eq!(uninstalls.len(), 4);
    for row in uninstalls {
        let host = Site::new();
        host.state(|s| {
            for name in SET {
                s.options.insert(name.into(), Value::from("v"));
            }
            match value(row[2]) {
                Some(clean) => s.options.insert(CLEAN.into(), clean),
                None => s.options.remove(CLEAN),
            };
        });
        host.uninstall().unwrap();
        let kept: Vec<&str> = serde_json::from_str(row[3]).unwrap();
        let held = host.state(|s| {
            SET.into_iter()
                .filter(|name| s.options.contains_key(*name))
                .collect::<Vec<_>>()
        });
        assert_eq!(held, kept, "{}", row[1]);
    }
}

#[test]
fn activation_and_deactivation_do_nothing() {
    let host = site("boxes");
    let before = host.state(|s| s.options.clone());
    host.activate().unwrap();
    host.deactivate().unwrap();
    assert_eq!(host.state(|s| s.options.clone()), before);
    assert!(HeaderFooterScripts::invoke(99, Vec::new()).is_err());
}

/// The host's calls that fail each callback, in turn.
#[test]
fn each_failing_call_fails_its_callback() {
    let failing = |call: &'static str, run: &dyn Fn(&Site) -> bool| {
        let host = site("boxes");
        host.state(|s| {
            s.conditionals.insert("is_singular".into());
            s.values.insert("get_the_ID".into(), Value::Int(31));
            s.options
                .insert("shfs_insert_body".into(), Value::from("old"));
            s.fails.insert(call);
        });
        assert!(run(&host), "{call}");
    };
    let fails = |callback: Cb| HeaderFooterScripts::invoke(callback as u32, Vec::new()).is_err();
    for callback in [Cb::Head, Cb::Body, Cb::Footer, Cb::Migrate, Cb::Page] {
        failing("options.get", &|_| fails(callback));
    }
    failing("meta.get", &|_| fails(Cb::Head));
    failing("admin.settings-fields", &|_| fails(Cb::Page));
    failing("options.update", &|host| {
        host.state(|s| s.options.remove(BODY));
        fails(Cb::Migrate)
    });
    failing("context.get", &|_| {
        HeaderFooterScripts::invoke(Cb::Text as u32, vec![Value::from("yes")]).is_err()
    });
    failing("options.delete", &|host| {
        host.state(|s| s.options.insert(CLEAN.into(), Value::from("yes")));
        host.uninstall().is_err()
    });
    failing("options.get", &|host| host.uninstall().is_err());
    for call in [
        "options.get",
        "hooks.add",
        "admin.add-page",
        "admin.register-setting",
    ] {
        let host = Site::new();
        host.state(|s| s.fails.insert(call));
        assert!(host.init().is_err(), "{call}");
    }
}

#[test]
fn a_failure_names_the_host_s_error() {
    let host = site("boxes");
    host.state(|s| s.fails.insert("options.get"));
    let error = HeaderFooterScripts::invoke(Cb::Head as u32, Vec::new()).unwrap_err();
    assert_eq!(
        error,
        r#"SdkError::Failed("options.get failed in the test host")"#
    );
}

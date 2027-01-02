// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against the SDK's test host: what each callback does and what
//! each template prints in the cases the PHP pages of tests/pages.rs do
//! not reach.

use alloc::format;

use hyscribe_sdk::Value;
use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::{Host, State};

use super::*;

/// The tags the port prints through askama, which must be answered.
const PRINTED: [&str; 4] = ["language_attributes", "bloginfo", "wp_head", "body_class"];

fn fresh() -> Host<GeneratePress> {
    let host = Host::<GeneratePress>::new();
    host.init().unwrap();
    host.state(|state| {
        for name in PRINTED {
            state
                .printed
                .insert(name.into(), format!("[{name}]").into_bytes());
        }
        state
            .values
            .insert("get_bloginfo".into(), Value::Text("[bloginfo]".into()));
        state.posts = alloc::vec![Post::default()];
        for (name, value) in [
            ("esc_url", "[url]"),
            ("home_url", "[home]"),
            ("admin_url", "[admin]"),
        ] {
            state.values.insert(name.into(), Value::Text(value.into()));
        }
        state
            .values
            .insert("get_search_form".into(), Value::Json("{}".into()));
        for format in ["c", ""] {
            let call = format!("get_date_from_gmt(\"\", {format:?})");
            state.dates.insert(call, "[date]".into());
        }
    });
    host
}

fn set(host: &Host<GeneratePress>, change: impl FnOnce(&mut State)) {
    host.state(change);
}

fn page(host: &Host<GeneratePress>, file: &str) -> String {
    host.state(|state| state.looped = 0);
    String::from_utf8(host.render(file).unwrap()).unwrap()
}

#[test]
fn init_registers_its_hooks_and_files() {
    let host = Host::<GeneratePress>::new();
    host.init().unwrap();
    assert_eq!(host.state(|state| state.hooks().len()), 18);
    assert_eq!(host.state(|state| state.templates.len()), FILES.len());
    assert_eq!((host.activate(), host.deactivate()), (Ok(()), Ok(())));
    assert!(GeneratePress::invoke(999, Vec::new()).is_err());
}

/// `generate_scripts()`'s `generate-child` with the `stylesheet` and
/// `template` options and what `wp_get_theme()` answers, `theme`: the
/// style's source, dependencies and version, checked enqueued after
/// `generate-style`.
fn child_style(
    stylesheet: &str,
    template: &str,
    theme: Option<&str>,
    load: bool,
) -> Option<(String, Vec<String>, Option<String>)> {
    let host = fresh();
    set(&host, |state| {
        for (name, value) in [("stylesheet", stylesheet), ("template", template)] {
            state.options.insert(name.into(), Value::Text(value.into()));
        }
        if let Some(theme) = theme {
            let theme = Value::Json(theme.into());
            state.values.insert("wp_get_theme".into(), theme);
        }
    });
    if !load {
        host.add("generate_load_child_theme_stylesheet", 10, |_| {
            Value::Bool(false)
        });
    }
    assert_eq!(setup::scripts(Vec::new()), Ok(Value::Null));
    host.state(|state| {
        let at = |handle: &str| state.enqueued.iter().position(|(_, h)| h == handle);
        let child = state.assets.iter().find(|a| a.handle == "generate-child")?;
        assert_eq!(child.kind, hyscribe_sdk::assets::AssetKind::Style);
        assert_eq!(child.placement, "all");
        assert!(at("generate-child")? > at("generate-style")?);
        Some((child.src.clone(), child.deps.clone(), child.version.clone()))
    })
}

#[test]
fn a_child_theme_s_stylesheet_follows_generatepress_s() {
    let theme =
        r#"{"Name":"Child","Version":"1.2.0","Template":"generatepress","Stylesheet":"child"}"#;
    let style = |version: Option<&str>| {
        Some((
            "style.css".into(),
            alloc::vec!["generate-style".into()],
            version.map(Into::into),
        ))
    };
    assert_eq!(
        child_style("child", "generatepress", Some(theme), true),
        style(Some("1.2.0"))
    );
    // A host that does not serve wp_get_theme(), or a child without a
    // version: the host's default.
    assert_eq!(
        child_style("child", "generatepress", None, true),
        style(None)
    );
    let bare = r#"{"Version":"","Template":"generatepress","Stylesheet":"child"}"#;
    assert_eq!(
        child_style("child", "generatepress", Some(bare), true),
        style(None)
    );
    // generate_load_child_theme_stylesheet turns it off.
    assert_eq!(
        child_style("child", "generatepress", Some(theme), false),
        None
    );
    // GeneratePress itself.
    assert_eq!(
        child_style("generatepress", "generatepress", Some(theme), true),
        None
    );
    // A failing wp_get_theme() fails the callback, as on GeneratePress's
    // pages, where it is not asked.
    let host = fresh();
    set(&host, |state| {
        for (name, value) in [("stylesheet", "child"), ("template", "generatepress")] {
            state.options.insert(name.into(), Value::Text(value.into()));
        }
        state.fails.insert("context.get");
    });
    let error = setup::scripts(Vec::new()).unwrap_err();
    assert!(error.contains("context.get"), "{error}");
}

#[test]
fn a_child_theme_numbers_its_own_callbacks_past_the_parents() {
    assert_eq!(GeneratePress::child_callback(3u32), CHILD_CALLBACKS + 3);
    assert_eq!(GeneratePress::child_callback(u32::MAX), u32::MAX);
    let child = |own: u32, args: Vec<Value>| Ok(Value::Json(format!("{own} {}", args.len())));
    let mine = GeneratePress::child_callback(2u32);
    assert_eq!(
        GeneratePress::invoke_with(mine, alloc::vec![Value::Null], child),
        Ok(Value::Json("2 1".into()))
    );
    assert_eq!(
        GeneratePress::invoke_with(CHILD_CALLBACKS, Vec::new(), child),
        Ok(Value::Json("0 0".into()))
    );
    // Below the child's, the parent's: one it does not have is an error.
    assert_eq!(
        GeneratePress::invoke_with(999, Vec::new(), child),
        GeneratePress::invoke(999, Vec::new())
    );
    assert!(GeneratePress::invoke_with(999, Vec::new(), child).is_err());
}

#[test]
fn every_template_renders() {
    let host = fresh();
    set(&host, |_| ());
    for file in FILES {
        let printed = page(&host, file);
        assert!(!printed.contains("not served"), "{file}: {printed}");
    }
    assert!(host.render("nothing.php").is_err());
}

#[test]
fn an_empty_blog_invites_whoever_may_publish_to_start() {
    let host = fresh();
    set(&host, |state| {
        state.posts.clear();
        state.conditionals.insert("is_home".into());
    });
    let invited = "Ready to publish your first post? <a href=\"[url]\">Get started here</a>.";
    assert!(!page(&host, "index.php").contains(invited));
    set(&host, |state| {
        state.caps.insert("publish_posts".into());
    });
    assert!(page(&host, "index.php").contains(invited));
}

#[test]
fn values_cross_as_php_casts_and_encodes_them() {
    use crate::php::Php;
    use crate::site::{strings, to_json, to_value};
    assert_eq!(php_string(&Value::Float(1.5)), "1.5");
    assert_eq!(php_string(&Value::Json("[1]".into())), "Array");
    assert_eq!(php_string(&Value::Bool(true)), "1");
    for (php, value, json) in [
        (Php::Null, Value::Null, "null"),
        (Php::Float(2.5), Value::Float(2.5), "2.5"),
    ] {
        assert_eq!((to_value(&php), to_json(&php).as_str()), (value, json));
    }
    assert!(strings(&Value::Text("a".into())).is_empty());
    assert!(strings(&Value::Json("7".into())).is_empty());
    assert_eq!(
        strings(&Value::Json("{\"x\":\"a\",\"y\":2}".into())),
        ["a", "2"]
    );
}

#[test]
fn an_unserved_call_answers_its_default_whatever_its_kind() {
    fn unserved<T>() -> Result<T, hyscribe_sdk::SdkError> {
        Err(hyscribe_sdk::SdkError::Failed("x is not served".into()))
    }
    assert_eq!(served(unserved(), true), Ok(true));
    assert_eq!(served(unserved(), Value::Int(1)), Ok(Value::Int(1)));
    assert_eq!(served(unserved(), alloc::vec![1u8]), Ok(alloc::vec![1u8]));
    assert_eq!(served(unserved(), String::from("x")), Ok(String::from("x")));
    assert_eq!(
        served(unserved(), Some(String::from("x"))),
        Ok(Some(String::from("x")))
    );
    assert_eq!(served(unserved(), Some(2u64)), Ok(Some(2u64)));
    assert_eq!(served(unserved(), Some(Value::Null)), Ok(Some(Value::Null)));
    assert_eq!(served(unserved(), 3u64), Ok(3u64));
    let src = Some((String::from("x"), 1u32, 2u32, false));
    assert_eq!(served(unserved(), src.clone()), Ok(src));
}

#[test]
fn a_setting_with_no_default_is_null() {
    let _host = fresh();
    let settings = crate::site::Site::settings().unwrap();
    assert_eq!(
        settings.main().get("no_such_setting"),
        crate::php::Php::Null
    );
}

#[test]
fn a_localized_object_filtered_to_other_than_an_array_is_the_theme_s() {
    let host = fresh();
    set(&host, |state| {
        state.conditionals.insert("is_singular".into());
    });
    host.add("generate_back_to_top_js_args", 1000, |_| {
        Value::Text("x".into())
    });
    let mut settings = crate::php::Php::Arr(alloc::vec![]);
    if let crate::php::Php::Arr(members) = &mut settings {
        members.push(("back_to_top".into(), crate::php::Php::Str("enable".into())));
    }
    set(&host, |state| {
        state.options.insert(
            "generate_settings".into(),
            Value::Json(crate::site::to_json(&settings)),
        );
    });
    host.action("wp_enqueue_scripts", &[]);
    let script = "var generatepressBackToTop = {\"smooth\":true};";
    assert!(host.state(|state| state.inline.iter().any(|entry| entry.2 == script)));
}

#[test]
fn the_floats_search_form_submits_with_an_input() {
    let host = fresh();
    set(&host, |state| {
        state.options.insert(
            "generate_settings".into(),
            Value::Json("{\"structure\":\"floats\"}".into()),
        );
    });
    let form = page(&host, "searchform.php");
    assert!(
        form.contains("<input type=\"submit\" class=\"search-submit\" value=\"Search\">"),
        "{form}"
    );
}

/// Asserts `file` fails to render on an empty blog its visitor may publish
/// to, with `change` made.
fn fails_with(file: &str, change: impl FnOnce(&mut State)) {
    let host = fresh();
    set(&host, |state| {
        state.posts.clear();
        state.conditionals.insert("is_home".into());
        state.caps.insert("publish_posts".into());
        change(state);
    });
    assert!(host.render(file).is_err(), "{file}");
}

#[test]
fn the_search_form_and_the_empty_blog_fail_with_their_calls() {
    for (file, name) in [
        ("searchform.php", "home_url"),
        ("searchform.php", "esc_url"),
        ("no-results.php", "admin_url"),
        ("no-results.php", "esc_url"),
    ] {
        fails_with(file, |state| {
            state.values.insert(name.into(), Value::Json("{}".into()));
        });
    }
    fails_with("searchform.php", |state| {
        state
            .values
            .insert("get_search_query".into(), Value::Json("[]".into()));
    });
}

#[test]
fn the_comments_link_shows_where_comments_are_open_or_made_and_unlocked() {
    let cases: [(&str, Option<Value>, bool, bool); 5] = [
        ("closed", None, false, false),
        ("open", None, true, false),
        ("made", Some(Value::Int(2)), false, false),
        ("open, locked", None, true, true),
        ("made, locked", Some(Value::Int(2)), false, true),
    ];
    for (case, count, open, locked) in cases {
        let made = count.is_some();
        let host = fresh();
        set(&host, |state| {
            state.conditionals.insert("is_home".into());
            state
                .values
                .insert("get_post_type".into(), Value::Text("post".into()));
            if let Some(count) = count {
                state.values.insert("get_comments_number".into(), count);
            }
            if open {
                state.conditionals.insert("comments_open".into());
            }
            if locked {
                state.values.insert("get_the_ID".into(), Value::Int(5));
                state
                    .values
                    .insert("get_post_field".into(), Value::Text("secret".into()));
            }
        });
        let shown = page(&host, "index.php").contains("class=\"comments-link\"");
        assert_eq!(shown, (open || made) && !locked, "{case}");
    }
}

#[test]
fn the_comments_link_follows_its_own_filter() {
    for (hook, shown) in [
        ("generate_show_comments", false),
        ("generate_show_post_navigation", true),
    ] {
        let host = fresh();
        set(&host, |state| {
            state.conditionals.insert("is_home".into());
            state
                .values
                .insert("get_post_type".into(), Value::Text("post".into()));
            state
                .values
                .insert("get_comments_number".into(), Value::Int(2));
        });
        host.add(hook, 1000, |_| Value::Bool(false));
        let page = page(&host, "index.php");
        assert_eq!(page.contains("class=\"comments-link\""), shown, "{hook}");
    }
}

#[test]
fn closed_comments_are_said_where_some_were_made() {
    for (count, said) in [("0", false), ("2", true)] {
        let host = fresh();
        set(&host, |state| {
            state.conditionals.insert("post_type_supports".into());
            state
                .values
                .insert("get_comments_number".into(), Value::Text(count.into()));
        });
        let comments = page(&host, "comments.php");
        assert_eq!(comments.contains("no-comments"), said, "{count}");
    }
}

#[test]
fn a_single_post_listed_prints_no_navigation() {
    // index.php over a single post, as a child theme without single.php
    // would have it.
    let host = fresh();
    set(&host, |state| {
        state.conditionals.insert("is_single".into());
        state.conditionals.insert("is_singular".into());
    });
    let printed = page(&host, "index.php");
    assert!(!printed.contains("nav-below"), "{printed}");
}

#[test]
fn a_css_cache_of_another_version_is_written_again() {
    let host = fresh();
    set(&host, |state| {
        for (name, value) in [
            ("generate_dynamic_css_output", "kept"),
            ("generate_dynamic_css_cached_version", "1.0"),
        ] {
            state.options.insert(name.into(), Value::Text(value.into()));
        }
    });
    host.action("wp_enqueue_scripts", &[]);
    let [output, version] = [
        "generate_dynamic_css_output",
        "generate_dynamic_css_cached_version",
    ]
    .map(|name| host.state(|state| state.options.get(name).cloned()));
    assert_ne!(output, Some(Value::Text("kept".into())));
    assert_eq!(version, Some(Value::Text(VERSION.into())));
}

#[test]
fn a_current_css_cache_is_kept_and_printed_unless_caching_is_off() {
    for off in [false, true] {
        let host = fresh();
        set(&host, |state| {
            for (name, value) in [
                ("generate_dynamic_css_output", "kept"),
                ("generate_dynamic_css_cached_version", VERSION),
            ] {
                state.options.insert(name.into(), Value::Text(value.into()));
            }
            if off {
                let settings = Value::Json("{\"dynamic_css_cache\":false}".into());
                state.options.insert("generate_settings".into(), settings);
            }
        });
        host.action("wp_enqueue_scripts", &[]);
        let kept = host.state(|state| state.options.get("generate_dynamic_css_output").cloned());
        assert_eq!(kept, Some(Value::Text("kept".into())), "{off}");
        let inline = host.state(|state| state.inline.clone());
        let printed = inline.iter().any(|entry| entry.2.contains("kept"));
        assert_eq!(printed, !off, "{inline:?}");
    }
}

#[test]
fn a_number_setting_that_is_no_number_is_0_where_php_8_fails() {
    // A difference by choice (README): PHP 8 throws a TypeError here.
    let empty = crate::php::Php::Str(String::new());
    assert_eq!(
        empty.plus(&crate::php::Php::Int(20)),
        crate::php::Php::Int(20)
    );
    let host = fresh();
    set(&host, |state| {
        let settings = Value::Json("{\"container_width\":\"\"}".into());
        state.options.insert("generate_settings".into(), settings);
    });
    host.action("wp_enqueue_scripts", &[]);
    let inline = host.state(|state| state.inline.clone());
    assert!(
        inline.iter().any(|entry| entry.2.contains("max-width:0px")),
        "{inline:?}"
    );
}

#[test]
fn a_post_s_meta_is_empty_outside_the_loop() {
    let _host = Host::<GeneratePress>::new();
    assert_eq!(
        crate::site::post_meta("_generate-sidebar-layout-meta"),
        Ok(String::new())
    );
}

#[test]
fn an_attribute_the_theme_sets_replaces_the_one_given() {
    let _host = fresh();
    let site = crate::site::Site::load().unwrap();
    let given = [
        ("id", "given"),
        ("data-x", "1"),
        ("data-zero", "0"),
        ("data-empty", ""),
    ];
    let attributes = site.attr("header", &given);
    assert!(!attributes.contains("data-zero") && !attributes.contains("data-empty"));
    assert!(
        attributes.starts_with("id=\"masthead\" data-x=\"1\" class=\"site-header"),
        "{attributes}"
    );
}

#[test]
fn a_failing_registration_fails_init() {
    let host = Host::<GeneratePress>::new();
    host.state(|state| state.fails.insert("hooks.add"));
    let error = host.init().unwrap_err();
    assert!(error.contains("hooks.add"), "{error}");
}

#[test]
fn a_host_failure_is_an_error_and_an_unserved_call_a_default() {
    let host = fresh();
    assert_eq!(is("is_page", &[]), Ok(false));
    assert_eq!(get("nothing_served", &[]), Ok(Value::Null));
    host.state(|state| state.fails.insert("template.conditional"));
    let error = is("is_page", &[]).unwrap_err();
    assert!(error.contains("template.conditional"), "{error}");
}

#[test]
fn theme_mods_come_from_their_option_then_the_host() {
    let host = fresh();
    host.state(|state| {
        state
            .options
            .insert("stylesheet".into(), Value::Text("generatepress".into()));
        state.options.insert(
            "theme_mods_generatepress".into(),
            Value::Json("{\"custom_logo\":7,\"unset\":null}".into()),
        );
        state.mods.insert("unset".into(), Value::Int(8));
        state.mods.insert("other".into(), Value::Int(9));
    });
    assert_eq!(theme_mod("custom_logo"), Ok(Some(Value::Int(7))));
    assert_eq!(theme_mod("unset"), Ok(Some(Value::Int(8))));
    assert_eq!(theme_mod("other"), Ok(Some(Value::Int(9))));
    assert_eq!(theme_mod("none"), Ok(None));
    host.state(|state| state.fails.insert("options.get"));
    let error = theme_mod("custom_logo").unwrap_err();
    assert!(error.contains("options.get"), "{error}");
}

mod callbacks;
mod css;
mod failures;
mod pages;
mod units;

#[test]
fn a_tag_outside_a_page_answers_false_as_php_does() {
    use crate::off_page;
    use hyscribe_sdk::SdkError;
    let failed = |why: &str| Err(SdkError::Failed(why.into()));
    assert_eq!(
        off_page(failed("no page is being rendered")),
        Ok(Value::Bool(false))
    );
    assert_eq!(off_page(failed("x is not served")), Ok(Value::Null));
    assert!(off_page(failed("other")).is_err());
    assert_eq!(
        off_page(Ok(Value::Text("page".into()))),
        Ok(Value::Text("page".into()))
    );
}

// A front end request asks the host for each option and post meta value
// once, and the port's own write is seen by the next read.
#[test]
fn a_front_end_request_reads_each_value_once() {
    use hyscribe_sdk::ObjectKind;
    let host = Host::<GeneratePress>::new();
    host.state(|state| {
        state
            .options
            .insert("generate_settings".into(), Value::Text("a".into()));
        state.meta.insert(
            (ObjectKind::Post, 7, "k".into()),
            alloc::vec![Value::Text("v".into())],
        );
    });
    crate::once::start();
    for _ in 0..3 {
        assert_eq!(
            crate::once::option("generate_settings").unwrap(),
            Some(Value::Text("a".into()))
        );
        assert_eq!(crate::once::option("unset").unwrap(), None);
        assert_eq!(
            crate::once::post_meta(7, "k").unwrap(),
            alloc::vec![Value::Text("v".into())]
        );
    }
    assert_eq!(crate::once::asked(), 3);
    crate::once::set_option("generate_settings", &Value::Text("b".into()), None).unwrap();
    assert_eq!(
        crate::once::option("generate_settings").unwrap(),
        Some(Value::Text("b".into()))
    );
    assert_eq!(crate::once::asked(), 4);
}

// An admin request, which may change the values, reads through each time.
#[test]
fn an_admin_request_reads_through() {
    let host = Host::<GeneratePress>::new();
    host.state(|state| {
        state
            .options
            .insert("generate_settings".into(), Value::Text("a".into()));
        state.conditionals.insert("is_admin".into());
    });
    crate::once::start();
    for _ in 0..3 {
        crate::once::option("generate_settings").unwrap();
    }
    assert_eq!(crate::once::asked(), 3);
}

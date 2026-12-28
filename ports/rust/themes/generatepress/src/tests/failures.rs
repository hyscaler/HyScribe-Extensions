// SPDX-License-Identifier: AGPL-3.0-or-later

//! A failing host call fails the template or callback that made it: on
//! each page of the goldens, each kind of call fails in turn at each place
//! the template or one of the theme's callbacks makes it.

use alloc::boxed::Box;
use alloc::collections::BTreeSet;
use alloc::format;
use alloc::string::String;
use alloc::vec;
use alloc::vec::Vec;
use core::cell::Cell;

use hyscribe_sdk::test::{Host, State};
use hyscribe_sdk::{Plugin, Value};

use super::pages::{Page, host, one_post_pages};
use crate::GeneratePress;

/// The host's calls the theme makes and can see fail, as the test host
/// names them (`the_post()` answers nothing, and a test host whose
/// `the_post()` fails loops forever).
const KINDS: [&str; 24] = [
    "options.get",
    "options.update",
    "query.posts",
    "template.conditional",
    "template.get",
    "template.print",
    "context.conditional",
    "context.get",
    "clock.time",
    "dates",
    "query.get-post",
    "meta.get",
    "theme-setup.get-mod",
    "widgets.dynamic-sidebar",
    "attachments.image-src",
    "attachments.metadata",
    "assets.register",
    "assets.enqueue",
    "assets.add-inline",
    "theme-setup.add-support",
    "theme-setup.register-nav-menus",
    "theme-setup.set-content-width",
    "theme-setup.add-editor-style",
    "theme-setup.register-sidebar",
];

/// The theme's sources, for the hooks it runs.
const SOURCES: [&str; 6] = [
    include_str!("../structure.rs"),
    include_str!("../site.rs"),
    include_str!("../setup.rs"),
    include_str!("../templates.rs"),
    include_str!("../dynamic_css.rs"),
    include_str!("../lib.rs"),
];

/// Every quoted name a call in the sources starts with: the hooks the
/// theme runs, and other names that never run.
fn named() -> BTreeSet<&'static str> {
    let mut names = BTreeSet::new();
    for source in SOURCES {
        for (at, _) in source.match_indices('(') {
            let rest = source.get(at + 1..).unwrap_or_default().trim_start();
            let Some((name, _)) = rest.strip_prefix('"').and_then(|rest| rest.split_once('"'))
            else {
                continue;
            };
            if !name.is_empty() && name.bytes().all(|b| b.is_ascii_lowercase() || b == b'_') {
                names.insert(name);
            }
        }
    }
    // The hooks whose names the theme builds.
    let contexts = [
        "top_bar",
        "right_sidebar",
        "left_sidebar",
        "content",
        "header",
        "inside_header",
        "inside_navigation",
        "inside_footer",
        "navigation",
        "menu",
        "footer",
        "main",
        "page",
    ];
    let built = contexts
        .iter()
        .map(|context| format!("generate_{context}_class"));
    let micro = [
        "body",
        "header",
        "navigation",
        "article",
        "post-author",
        "footer",
    ];
    let built = built.chain(
        micro
            .iter()
            .map(|context| format!("generate_{context}_microdata")),
    );
    let sides = ["before_left", "after_left", "before_right", "after_right"];
    let built = built.chain(
        sides
            .iter()
            .map(|side| format!("generate_{side}_sidebar_content")),
    );
    let built = built.chain((1..=5).flat_map(|n| {
        [
            format!("generate_footer_widget_{n}_width"),
            format!("generate_footer_widget_{n}_tablet_width"),
        ]
    }));
    names.extend(built.map(|name| &*String::leak(name)));
    names
}

std::thread_local! {
    /// The hooks run since the page's host was made.
    static RUN: Cell<usize> = const { Cell::new(0) };
    /// The hook run after which `FAILING` fails, 0 from the start.
    static FROM: Cell<usize> = const { Cell::new(0) };
    static FAILING: Cell<&'static str> = const { Cell::new("") };
}

/// The theme's own callbacks the test runs, with their arguments.
fn callbacks() -> Vec<(&'static str, Vec<Value>)> {
    let list = || Value::Json("[]".into());
    let text = |text: &str| Value::Text(text.into());
    let parent = Value::Json(r#"{"classes":["menu-item-has-children"]}"#.into());
    let menu = Value::Json(r#"{"theme_location":"primary","container_class":"main-nav"}"#.into());
    vec![
        ("wp_enqueue_scripts", Vec::new()),
        ("wp_head", Vec::new()),
        ("wp_footer", Vec::new()),
        ("body_class", vec![list()]),
        ("post_class", vec![list()]),
        ("excerpt_more", vec![text(" [&hellip;]")]),
        (
            "the_content_more_link",
            vec![text("<a href=\"#more\">more</a>")],
        ),
        ("get_the_archive_title", vec![text("Archives")]),
        ("after_setup_theme", vec![]),
        ("widgets_init", vec![]),
        (
            "nav_menu_item_title",
            vec![text("Item"), parent.clone(), menu.clone(), Value::Int(0)],
        ),
        (
            "nav_menu_link_attributes",
            vec![Value::Json("{}".into()), parent, menu, Value::Int(0)],
        ),
    ]
}

/// The page's template, or the theme's callback `number` over `args`.
fn run(
    host: &Host<GeneratePress>,
    template: &str,
    callback: Option<&(u32, Vec<Value>)>,
) -> Result<(), String> {
    match callback {
        None => host.render(template).map(drop),
        Some((number, args)) => GeneratePress::invoke(*number, args.clone()).map(drop),
    }
}

/// Makes `failing` fail: a kind of call, a tag the host prints no more,
/// or a value it answers of the wrong type.
fn fail(state: &mut State, failing: &'static str) {
    if !KINDS.contains(&failing) {
        state.printed.retain(|key, _| base(key) != failing);
        for (key, value) in state.values.iter_mut() {
            if base(key) == failing {
                *value = Value::Json("{\"wrong\":\"type\"}".into());
            }
        }
    } else {
        state.fails.insert(failing);
    }
}

/// A held answer's tag: its key without the arguments.
fn base(key: &str) -> &str {
    key.split('[').next().unwrap_or(key)
}

/// The tags and values the page's host answers.
fn answered(host: &Host<GeneratePress>) -> BTreeSet<&'static str> {
    host.state(|state| {
        let keys = state.values.keys().chain(state.printed.keys());
        keys.map(|key| &*String::leak(base(key).into())).collect()
    })
}

/// The page's host, counting the hooks run and failing `kind` after the
/// `from`th.
fn armed(
    page: &Page,
    handle: &'static Host<GeneratePress>,
    names: &BTreeSet<&'static str>,
    kind: &'static str,
    from: usize,
) -> (Host<GeneratePress>, String) {
    let (host, template) = host(page);
    RUN.set(0);
    FROM.set(from);
    FAILING.set(kind);
    if from == 0 {
        host.state(|state| fail(state, kind));
    }
    for &name in names {
        host.add(name, i32::MIN, move |args| {
            RUN.set(RUN.get() + 1);
            if RUN.get() == FROM.get() {
                handle.state(|state| fail(state, FAILING.get()));
            }
            args.into_iter().next().unwrap_or(Value::Null)
        });
    }
    (host, template)
}

/// Every failing call on the pages of one shard of `SHARDS` fails the
/// template or callback that made it.
fn a_failing_call_fails_what_made_it(shard: usize) {
    // A handle on the thread's host that is never dropped, so a callback
    // can change the site while the page renders.
    let handle: &'static Host<GeneratePress> = Box::leak(Box::new(Host::new()));
    let names = named();
    let callbacks = callbacks();
    let pages = one_post_pages().into_iter().enumerate();
    for (_, page) in pages.filter(|(index, _)| index % SHARDS == shard) {
        let (host, _) = host(&page);
        let own: Vec<(u32, Vec<Value>)> = host
            .state(|state| state.hooks())
            .into_iter()
            .filter_map(|hook| {
                let found = callbacks.iter().find(|(name, _)| *name == hook.hook);
                found.map(|(_, args)| (hook.callback, args.clone()))
            })
            .collect();
        let answered = answered(&host);
        drop(host);
        for callback in core::iter::once(None).chain(own.iter().map(Some)) {
            for kind in KINDS.into_iter().chain(answered.iter().copied()) {
                // Each place in turn: the next fails after the hooks run
                // before the last one failed.
                let mut from = 0;
                loop {
                    let (host, template) = armed(&page, handle, &names, kind, from);
                    let Err(error) = run(&host, &template, callback) else {
                        break;
                    };
                    // A wrong value's error names what it answered.
                    let named = error.contains(kind) || error.contains("wrong");
                    assert!(named, "{kind} {from} {}: {error}", page.path);
                    assert!(RUN.get() >= from, "{kind} {from} {}: {error}", page.path);
                    from = RUN.get() + 1;
                }
            }
        }
    }
}

/// The shards the pages are split into, run side by side.
const SHARDS: usize = 16;

macro_rules! shards {
    ($($name:ident = $shard:literal),*) => {
        $(#[test]
        fn $name() {
            a_failing_call_fails_what_made_it($shard);
        })*
    };
}

shards!(
    shard_00 = 0,
    shard_01 = 1,
    shard_02 = 2,
    shard_03 = 3,
    shard_04 = 4,
    shard_05 = 5,
    shard_06 = 6,
    shard_07 = 7,
    shard_08 = 8,
    shard_09 = 9,
    shard_10 = 10,
    shard_11 = 11,
    shard_12 = 12,
    shard_13 = 13,
    shard_14 = 14,
    shard_15 = 15
);

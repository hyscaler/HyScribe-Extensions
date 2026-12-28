// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on the SDK's test host: the heads of `reference/golden.sh`
//! through the real callbacks, and every call that can fail.

use std::cell::RefCell;

use hyscribe_sdk::Plugin;
use hyscribe_sdk::query::Post as QueryPost;
use hyscribe_sdk::test::{Hook, Host, State};

use super::*;
use crate::RankMath;
use crate::tests::{
    Facts, HEADS, OPTIONS, TestWp, facts, page as page_of, settings as settings_of, site as site_of,
};

const POST: (&str, &str) = ("pretty", "/hello-world/");
const PAGE: (&str, &str) = ("pretty", "/about/");
const CATEGORY: (&str, &str) = ("pretty", "/category/news/");
const TAG: (&str, &str) = ("pretty", "/tag/red/");
const SEARCH: (&str, &str) = ("pretty", "/?s=hello");
const HOME: (&str, &str) = ("pretty", "/");
const SHORT_HOME: (&str, &str) = ("plain", "/");
const MISSING: (&str, &str) = ("pretty", "/nothing-here/");

fn text(value: &str) -> Value {
    Value::Text(value.to_string())
}

fn int(value: u64) -> Value {
    Value::Int(i64::try_from(value).unwrap())
}

fn key(name: &str, args: &[Value]) -> String {
    format!("{name}{args:?}")
}

/// The host's answer for `name` with `args`.
fn give(state: &mut State, name: &str, args: &[Value], value: Value) {
    state.values.insert(key(name, args), value);
}

/// What `get_the_author_meta( $field, $id )` answers: Rank Math's reads of
/// an author, and what the manifest's `[users] meta` grants.
fn author_field(state: &mut State, id: u64, field: &str, value: &str) {
    give(
        state,
        "get_the_author_meta",
        &[text(field), int(id)],
        text(value),
    );
}

fn forget(state: &mut State, name: &str, args: &[Value]) {
    state.values.remove(&key(name, args));
}

fn set_option(state: &mut State, name: &str, value: Value) {
    state.options.insert(name.to_string(), value);
}

fn set_meta(state: &mut State, kind: ObjectKind, id: u64, name: &str, value: Value) {
    state.meta.insert((kind, id, name.to_string()), vec![value]);
}

/// The head's calls with [`TestWp`]'s answers, kept for the host.
#[derive(Default)]
struct Recorder(RefCell<Vec<(String, bool, String)>>);

impl Wp for Recorder {
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String {
        let out = TestWp.strip_all_tags(text, remove_breaks);
        self.0
            .borrow_mut()
            .push((text.to_string(), remove_breaks, out.clone()));
        out
    }
}

/// What the pure head makes of a recorded page.
fn pure(f: &Facts, wp: &dyn Wp) -> Result<Head, String> {
    let paged: u64 = f["paged"].parse().unwrap();
    let pages = f["count"].parse::<u64>().unwrap().div_ceil(10);
    head::head(
        &site_of(f),
        &page_of(f),
        paged.max(1),
        pages,
        &settings_of(),
        wp,
    )
}

fn names_of(f: &Facts, key: &str) -> Vec<String> {
    match f[key].is_empty() {
        true => Vec::new(),
        false => f[key].split('\u{1f}').map(String::from).collect(),
    }
}

fn stored(name: &str) -> Value {
    let line = OPTIONS.lines().find(|l| l.starts_with(name)).unwrap();
    Value::Json(line.split_once('\t').unwrap().1.to_string())
}

fn singular_scene(state: &mut State, f: &Facts) {
    let id: u64 = f["post.id"].parse().unwrap();
    let author: u64 = f["author.id"].parse().unwrap();
    state.conditionals.insert("is_singular".into());
    give(state, "get_queried_object_id", &[], int(id));
    let date = |name: &str| f[name].get(..19).unwrap().replace('T', " ");
    let post = QueryPost {
        id,
        post_type: f["post.type"].clone(),
        status: f["post.status"].clone(),
        author,
        title: f["post.title"].clone(),
        content: f["post.content"].clone(),
        excerpt: f["post.excerpt"].clone(),
        date_gmt: date("post.date"),
        modified_gmt: date("post.modified"),
        ..QueryPost::default()
    };
    if f["post.protected"] == "1" {
        state.found.posts.push(post.clone());
    }
    state.posts.push(post);
    give(state, "get_permalink", &[int(id)], text(&f["post.link"]));
    for (fact, taxonomy) in [("cats", "category"), ("tags", "post_tag")] {
        let names = names_of(f, fact);
        let listed: Vec<String> = names
            .iter()
            .map(|n| format!("{{\"name\":{}}}", hyscribe_sdk::json::string(n)))
            .collect();
        let terms = match names.is_empty() {
            true => Value::Bool(false),
            false => Value::Json(format!("[{}]", listed.join(","))),
        };
        give(state, "get_the_terms", &[int(id), text(taxonomy)], terms);
    }
    for (field, value) in [
        ("description", ""),
        ("display_name", f["author.name"].as_str()),
        ("user_url", f["author.site"].as_str()),
    ] {
        give(
            state,
            "get_the_author_meta",
            &[text(field), int(author)],
            text(value),
        );
    }
    let size = Value::Json("{\"size\":96}".into());
    give(
        state,
        "get_avatar_url",
        &[int(author), size],
        text(&f["author.avatar"]),
    );
    give(
        state,
        "get_author_posts_url",
        &[int(author)],
        text(&f["author.url"]),
    );
    for (field, fact) in [
        ("facebook", "author.facebook"),
        ("twitter", "author.twitter"),
        ("additional_profile_urls", "author.extra"),
    ] {
        author_field(state, author, field, &f[fact]);
    }
    for field in [
        "rank_math_description",
        "rank_math_facebook_author",
        "rank_math_twitter_author",
    ] {
        author_field(state, author, field, "");
    }
    for (meta, fact) in [
        ("rank_math_title", "meta.title"),
        ("rank_math_description", "meta.description"),
        ("rank_math_facebook_title", "meta.facebook_title"),
        (
            "rank_math_facebook_description",
            "meta.facebook_description",
        ),
        ("rank_math_canonical_url", "meta.canonical_url"),
    ] {
        if !f[fact].is_empty() {
            set_meta(state, ObjectKind::Post, id, meta, text(&f[fact]));
        }
    }
    if f["meta.robots"].starts_with('[') {
        let robots = Value::Json(f["meta.robots"].clone());
        set_meta(state, ObjectKind::Post, id, "rank_math_robots", robots);
    }
}

fn term_scene(state: &mut State, f: &Facts) {
    let id: u64 = f["term.id"].parse().unwrap();
    let taxonomy = f["term.taxonomy"].as_str();
    let tag = match taxonomy {
        "category" => "is_category",
        _ => "is_tag",
    };
    state.conditionals.insert(tag.into());
    give(state, "get_queried_object_id", &[], int(id));
    let queried = format!(
        "{{\"taxonomy\":{},\"term_id\":{id}}}",
        hyscribe_sdk::json::string(taxonomy)
    );
    give(state, "get_queried_object", &[], Value::Json(queried));
    let term = format!(
        "{{\"name\":{},\"description\":{},\"count\":{}}}",
        hyscribe_sdk::json::string(&f["term.name"]),
        hyscribe_sdk::json::string(&f["term.description"]),
        f["term.count"]
    );
    give(
        state,
        "get_term",
        &[int(id), text(taxonomy)],
        Value::Json(term),
    );
    let children = match f["term.children"] == "1" {
        true => "[3]",
        false => "[]",
    };
    state
        .values
        .insert("get_terms".into(), Value::Json(children.into()));
    give(
        state,
        "get_term_link",
        &[int(id), text(taxonomy)],
        text(&f["term.link"]),
    );
}

/// The site a recorded page was taken from, as the host answers for it.
fn scene(state: &mut State, f: &Facts, path: &str) {
    let pretty = f["site.canonical"].ends_with('/');
    let public = if f["site.public"] == "1" { "1" } else { "0" };
    let structure = if pretty { "/%postname%/" } else { "" };
    for (name, value) in [
        ("rank_math_registration_skip", text("1")),
        (
            "rank-math-options-titles",
            stored("rank-math-options-titles"),
        ),
        (
            "rank-math-options-general",
            stored("rank-math-options-general"),
        ),
        ("permalink_structure", text(structure)),
        ("blogname", text(&f["site.name"])),
        ("blogdescription", text(&f["site.description"])),
        ("blog_public", text(public)),
        ("timezone_string", text("")),
        ("gmt_offset", text("0")),
    ] {
        set_option(state, name, value);
    }
    give(state, "home_url", &[text("")], text(&f["site.home"]));
    give(state, "home_url", &[text("/")], text(&f["site.url"]));
    give(state, "get_locale", &[], text(&f["site.locale"]));
    give(state, "REQUEST_URI", &[], text(path));
    if f["paged"] != "0" {
        state.conditionals.insert("is_paged".into());
    }
    let pages = f["count"].parse::<u64>().unwrap().div_ceil(10);
    state.found.max_pages = u32::try_from(pages).unwrap();
    match f["type"].as_str() {
        "singular" => singular_scene(state, f),
        "term" => term_scene(state, f),
        "search" => {
            state.conditionals.insert("is_search".into());
            state.vars.insert("s".into(), f["search.query"].clone());
            let link = text(&f["search.link"]);
            give(state, "get_search_link", &[text(&f["search.query"])], link);
        }
        "404" => {
            state.conditionals.insert("is_404".into());
        }
        _ => {
            state.conditionals.insert("is_home".into());
            state.conditionals.insert("is_front_page".into());
        }
    }
}

/// [`scene`] with the answers `wp_strip_all_tags()` gives to the head.
fn stage(state: &mut State, (name, path): (&str, &str)) {
    let f = facts(name, path);
    scene(state, &f, path);
    let recorder = Recorder::default();
    let _ = pure(&f, &recorder);
    for (text_in, breaks, out) in recorder.0.into_inner() {
        let args = [text(&text_in), Value::Bool(breaks)];
        give(state, "wp_strip_all_tags", &args, text(&out));
    }
}

/// Runs `run` on a staged page, after `tweak` changed what the host answers.
fn on<R>(page: (&str, &str), tweak: impl FnOnce(&mut State), run: impl FnOnce() -> R) -> R {
    let host = Host::<RankMath>::new();
    host.state(|state| {
        stage(state, page);
        tweak(state);
    });
    run()
}

fn current_of(page: (&str, &str), tweak: impl FnOnce(&mut State)) -> Result<Head, String> {
    on(page, tweak, current)
}

fn singular_of(tweak: impl FnOnce(&mut State)) -> Result<Post, String> {
    on(POST, tweak, || singular(&Options::load().unwrap()))
}

fn page_in(page: (&str, &str), tweak: impl FnOnce(&mut State)) -> Result<(Page, u64), String> {
    on(page, tweak, || super::page(&Options::load().unwrap()))
}

fn refuse(state: &mut State, name: &str) {
    state.refused.insert(name.to_string());
}

fn deny(state: &mut State, name: &'static str) {
    state.fails.insert(name);
}

fn err<T: std::fmt::Debug>(result: Result<T, String>) -> String {
    result.unwrap_err()
}

#[test]
fn live_heads_match_the_pure_head() {
    let mut served = 0;
    for line in HEADS.lines() {
        let columns: Vec<&str> = line.split('\t').collect();
        let (name, path) = (columns[0], columns[1]);
        let f = facts(name, path);
        let expected = pure(&f, &TestWp);
        let host = Host::<RankMath>::new();
        host.init().unwrap();
        host.state(|state| stage(state, (name, path)));
        let title = host.filter("pre_get_document_title", text("core"), &[]);
        let printed = host.action("wp_head", &[]);
        let given = Value::Json("{\"a\":1}".into());
        let robots = host.filter("wp_robots", given.clone(), &[]);
        let removed = host.state(|state| state.core_removed.len());
        match expected {
            Ok(head) => {
                served += 1;
                assert_eq!(title, text(&head.title), "{name} {path}");
                assert_eq!(printed, head.block, "{name} {path}");
                assert_eq!(robots, Value::Json("[]".into()), "{name} {path}");
                assert_eq!(removed, 2, "{name} {path}");
            }
            Err(_) => {
                assert_eq!(title, text("core"), "{name} {path}");
                assert_eq!(printed, "", "{name} {path}");
                assert_eq!(robots, given, "{name} {path}");
                assert_eq!(removed, 0, "{name} {path}");
            }
        }
    }
    assert_eq!(served, 32);
}

#[test]
fn init_adds_the_head_hooks() {
    let host = Host::<RankMath>::new();
    host.init().unwrap();
    let hooks = host.state(|state| state.hooks());
    let hook =
        |hook: &str, action: bool, callback: Callback, priority: i32, accepted_args: u32| Hook {
            hook: hook.into(),
            action,
            callback: callback.into(),
            priority,
            accepted_args,
        };
    assert_eq!(
        hooks,
        [
            hook("wp_head", true, Callback::Head, 1, 0),
            hook("pre_get_document_title", false, Callback::Title, 15, 1),
            hook("wp_robots", false, Callback::Robots, i32::MAX, 1),
        ]
    );
}

#[test]
fn init_reports_a_failed_registration() {
    let host = Host::<RankMath>::new();
    host.state(|state| deny(state, "hooks.add"));
    let failed = host.init().unwrap_err();
    assert!(failed.contains("hooks.add"), "{failed}");
}

#[test]
fn the_plugin_has_nothing_to_tear_down() {
    let host = Host::<RankMath>::new();
    assert_eq!(host.deactivate(), Ok(()));
}

/// The options PHP's activation stored over the default install, as
/// `tests/golden/options.tsv` records them, with `/` unescaped.
fn recorded(option: &str) -> String {
    let golden = include_str!("../../tests/golden/options.tsv");
    let line = golden
        .lines()
        .find(|line| line.starts_with(option))
        .unwrap();
    line.split_once('\t').unwrap().1.replace("\\/", "/")
}

fn activated(tweak: impl FnOnce(&mut State)) -> Host<RankMath> {
    let host = Host::<RankMath>::new();
    host.state(|state| {
        set_option(state, "home", text("http://127.0.0.1:18081"));
        set_option(state, "blogname", text("HyScribe Default Install"));
        tweak(state);
    });
    host
}

#[test]
fn activation_stores_the_options_rank_math_stores() {
    let host = activated(|_| {});
    assert_eq!(host.activate(), Ok(()));
    for option in [
        "rank-math-options-general",
        "rank-math-options-titles",
        "rank-math-options-sitemap",
    ] {
        let stored = host.state(|state| state.options.get(option).cloned());
        assert_eq!(stored, Some(Value::Json(recorded(option))), "{option}");
    }
}

/// 1.0.283 stored no options, so its update adds them, and only those missing.
#[test]
fn an_update_adds_the_options_the_site_lacks() {
    let host = activated(|state| set_option(state, "rank-math-options-titles", text("mine")));
    assert_eq!(host.upgrade("1.0.283"), Ok(()));
    host.state(|state| {
        let general = Value::Json(recorded("rank-math-options-general"));
        let sitemap = Value::Json(recorded("rank-math-options-sitemap"));
        assert_eq!(state.options["rank-math-options-titles"], text("mine"));
        assert_eq!(state.options["rank-math-options-general"], general);
        assert_eq!(state.options["rank-math-options-sitemap"], sitemap);
    });
}

#[test]
fn activation_writes_the_sites_name_and_address_as_json() {
    let host = activated(|state| {
        set_option(state, "home", text("http://a.test/\"x\""));
        set_option(state, "blogname", text("Tom's \"Site\""));
    });
    assert_eq!(host.activate(), Ok(()));
    let titles = host.state(|state| state.options["rank-math-options-titles"].clone());
    let Value::Json(titles) = titles else {
        panic!("not JSON")
    };
    assert!(
        titles.contains("\"knowledgegraph_name\":\"Tom's \\\"Site\\\"\""),
        "{titles}"
    );
    let general = host.state(|state| state.options["rank-math-options-general"].clone());
    let Value::Json(general) = general else {
        panic!("not JSON")
    };
    assert!(
        general.contains("\"attachment_redirect_default\":\"http://a.test/\\\"x\\\"\""),
        "{general}"
    );
}

#[test]
fn activation_leaves_the_options_a_site_holds() {
    let host = activated(|state| set_option(state, "rank-math-options-titles", text("mine")));
    assert_eq!(host.activate(), Ok(()));
    let titles = host.state(|state| state.options["rank-math-options-titles"].clone());
    assert_eq!(titles, text("mine"));
}

#[test]
fn activation_without_a_site_name_stores_an_empty_one() {
    let host = Host::<RankMath>::new();
    host.state(|state| set_option(state, "home", text("http://a.test")));
    assert_eq!(host.activate(), Ok(()));
    let titles = host.state(|state| state.options["rank-math-options-titles"].clone());
    let Value::Json(titles) = titles else {
        panic!("not JSON")
    };
    assert!(titles.contains("\"website_name\":\"\""));
}

#[test]
fn activation_reports_a_failed_call() {
    for call in ["options.get", "options.add"] {
        let host = activated(|state| deny(state, call));
        assert!(host.activate().unwrap_err().contains(call), "{call}");
    }
}

#[test]
fn invoke_runs_a_callback_by_number() {
    let _host = Host::<RankMath>::new();
    let invoke = |callback: Callback, args: Vec<Value>| RankMath::invoke(callback.into(), args);
    let unregistered = Err("the site is not registered with Rank Math".to_string());
    assert_eq!(invoke(Callback::Head, vec![]), unregistered);
    assert_eq!(invoke(Callback::Title, vec![]), unregistered);
    assert_eq!(invoke(Callback::Robots, vec![]), unregistered);
    assert_eq!(
        invoke(Callback::Title, vec![text("core"), text("other")]),
        unregistered
    );
    assert_eq!(
        RankMath::invoke(99, vec![]),
        Err("no such callback".to_string())
    );
}

#[test]
fn a_site_not_registered_is_left_to_core() {
    let host = Host::<RankMath>::new();
    host.init().unwrap();
    assert_eq!(
        host.filter("pre_get_document_title", text("core"), &[]),
        text("core")
    );
    assert_eq!(host.action("wp_head", &[]), "");
    let given = Value::Json("{\"a\":1}".into());
    assert_eq!(host.filter("wp_robots", given.clone(), &[]), given);
    assert!(host.state(|state| state.core_removed.is_empty()));
}

#[test]
fn the_head_callback_reports_a_core_hook_that_cannot_be_removed() {
    let failed = on(
        SHORT_HOME,
        |state| deny(state, "hooks.remove-core"),
        || RankMath::invoke(Callback::Head.into(), vec![]),
    );
    assert!(failed.unwrap_err().contains("hooks.remove-core"));
}

#[test]
fn the_head_callback_removes_core_links_and_prints_the_block() {
    let host = Host::<RankMath>::new();
    host.init().unwrap();
    host.state(|state| stage(state, POST));
    let printed = host.action("wp_head", &[]);
    assert!(printed.starts_with("\n<!-- Search Engine Optimization by Rank Math"));
    let removed = host.state(|state| state.core_removed.clone());
    assert!(removed.contains(&("wp_head".into(), "rel_canonical".into(), 10)));
    assert!(removed.contains(&(
        "wp_head".into(),
        "adjacent_posts_rel_link_wp_head".into(),
        10
    )));
}

#[test]
fn why_names_the_failed_call() {
    assert_eq!(why(SdkError::Failed("x".into())), "SdkError::Failed(\"x\")");
}

#[test]
fn a_failed_strip_leaves_the_head_to_core() {
    let failed = current_of(SHORT_HOME, |state| {
        state
            .values
            .retain(|name, _| !name.starts_with("wp_strip_all_tags"));
    });
    let message = failed.unwrap_err();
    assert!(message.contains("wp_strip_all_tags"), "{message}");
}

#[test]
fn options_are_fetched_together() {
    let failed = current_of(POST, |state| deny(state, "options.get"));
    assert!(err(failed).contains("options.get"));
    let host = Host::<RankMath>::new();
    host.state(|state| {
        set_option(state, "blogname", text("A"));
        set_option(state, "blog_public", text("1"));
    });
    let options = Options::load().unwrap();
    assert_eq!(options.get("blogname"), Some(&text("A")));
    assert_eq!(options.get("rank_math_connect_data"), None);
    assert_eq!(options.text("blogname"), Ok("A".to_string()));
    assert_eq!(options.text("blogdescription"), Ok(String::new()));
    assert_eq!(options.text("gmt_offset"), Ok(String::new()));
}

#[test]
fn an_option_of_the_wrong_kind_is_refused() {
    let host = Host::<RankMath>::new();
    host.state(|state| {
        set_option(state, "blogname", Value::Int(1));
        set_option(state, "rank-math-options-titles", Value::Json("{".into()));
        set_option(state, "rank-math-options-general", text("x"));
    });
    let options = Options::load().unwrap();
    assert_eq!(options.text("blogname"), Err("blogname is Int(1)".into()));
    assert_eq!(
        options.stored("rank-math-options-titles"),
        Err("rank-math-options-titles is not JSON".into())
    );
    assert_eq!(
        options.stored("rank-math-options-general"),
        Err("rank-math-options-general is not an array".into())
    );
    assert_eq!(
        options.stored("missing"),
        Err("missing is not an array".into())
    );
}

fn registration(skip: Option<Value>, connect: Option<Value>) -> Result<Settings, String> {
    let host = Host::<RankMath>::new();
    host.state(|state| {
        for name in ["rank-math-options-titles", "rank-math-options-general"] {
            set_option(state, name, Value::Json("{}".into()));
        }
        if let Some(skip) = skip {
            set_option(state, "rank_math_registration_skip", skip);
        }
        if let Some(connect) = connect {
            set_option(state, "rank_math_connect_data", connect);
        }
    });
    settings(&Options::load().unwrap())
}

#[test]
fn the_site_is_registered_when_skipped() {
    for skip in [text("1"), text("yes"), Value::Int(1), Value::Bool(true)] {
        assert!(registration(Some(skip.clone()), None).is_ok(), "{skip:?}");
    }
}

#[test]
fn the_site_is_not_registered_when_not_skipped() {
    let refused = Err("the site is not registered with Rank Math".to_string());
    for skip in [
        None,
        Some(text("")),
        Some(text("0")),
        Some(Value::Int(0)),
        Some(Value::Bool(false)),
        Some(Value::Null),
        Some(Value::Json("[1]".into())),
    ] {
        assert_eq!(registration(skip.clone(), None), refused, "{skip:?}");
    }
}

#[test]
fn the_site_is_registered_when_connected() {
    let connect = |json: &str| registration(None, Some(Value::Json(json.into())));
    assert!(connect("{\"connected\":true,\"api_key\":\"k\"}").is_ok());
    assert!(connect("{\"connected\":\"yes\",\"api_key\":\"k\"}").is_ok());
    let refused = Err("the site is not registered with Rank Math".to_string());
    for json in [
        "{\"connected\":true}",
        "{\"api_key\":\"k\"}",
        "{\"connected\":false,\"api_key\":\"k\"}",
        "{\"connected\":true,\"api_key\":\"\"}",
        "{",
        "[]",
    ] {
        assert_eq!(connect(json), refused, "{json}");
    }
    assert_eq!(registration(None, Some(text("x"))), refused);
}

#[test]
fn the_settings_must_be_stored_and_ported() {
    let host = Host::<RankMath>::new();
    host.state(|state| set_option(state, "rank_math_registration_skip", text("1")));
    let options = || Options::load().unwrap();
    assert_eq!(
        settings(&options()),
        Err("rank-math-options-titles is not an array".into())
    );
    host.state(|state| set_option(state, "rank-math-options-titles", Value::Json("{}".into())));
    assert_eq!(
        settings(&options()),
        Err("rank-math-options-general is not an array".into())
    );
    host.state(|state| {
        set_option(
            state,
            "rank-math-options-general",
            Value::Json("{\"breadcrumbs\":\"on\"}".into()),
        );
    });
    assert_eq!(
        settings(&options()),
        Err("the setting breadcrumbs is not ported".into())
    );
}

fn site_in(tweak: impl FnOnce(&mut State)) -> Result<Site, String> {
    on(HOME, tweak, || site(&Options::load().unwrap()))
}

#[test]
fn the_site_is_what_the_host_answers() {
    let got = site_in(|_| {}).unwrap();
    let f = facts(HOME.0, HOME.1);
    assert_eq!(got.url, f["site.url"]);
    assert_eq!(got.home, f["site.home"]);
    assert_eq!(got.canonical, f["site.canonical"]);
    assert_eq!(got.name, f["site.name"]);
    assert_eq!(got.description, f["site.description"]);
    assert_eq!(got.language, "en-US");
    assert_eq!(got.locale, "en_US");
    assert!(got.public);
}

#[test]
fn the_canonical_home_follows_the_permalink_structure() {
    let canonical = |structure: &str| {
        let structure = structure.to_string();
        site_in(move |state| set_option(state, "permalink_structure", text(&structure)))
            .unwrap()
            .canonical
    };
    assert_eq!(
        canonical("/%postname%/"),
        format!("{}/", site_in(|_| {}).unwrap().home)
    );
    assert_eq!(canonical("/%postname%"), site_in(|_| {}).unwrap().home);
    assert_eq!(canonical(""), site_in(|_| {}).unwrap().home);
}

#[test]
fn a_site_hidden_from_search_engines_is_not_public() {
    let public = |value: Option<Value>| {
        site_in(|state| match value {
            Some(value) => set_option(state, "blog_public", value),
            None => {
                state.options.remove("blog_public");
            }
        })
        .unwrap()
        .public
    };
    assert!(!public(Some(text("0"))));
    assert!(public(Some(text("1"))));
    assert!(public(Some(text("-1"))));
    assert!(public(None));
}

#[test]
fn the_site_is_refused_when_the_host_cannot_answer() {
    let name =
        |name: &'static str, args: Vec<Value>| site_in(move |state| forget(state, name, &args));
    assert!(err(name("home_url", vec![text("")])).contains("home_url"));
    assert!(err(name("home_url", vec![text("/")])).contains("home_url"));
    assert!(err(name("get_locale", vec![])).contains("get_locale"));
    for option in [
        "permalink_structure",
        "blogname",
        "blogdescription",
        "blog_public",
    ] {
        let failed = site_in(|state| set_option(state, option, Value::Int(1)));
        assert_eq!(err(failed), format!("{option} is Int(1)"));
    }
}

fn utc(zone: Option<Value>, offset: Option<Value>) -> Result<(), String> {
    let host = Host::<RankMath>::new();
    host.state(|state| {
        if let Some(zone) = zone {
            set_option(state, "timezone_string", zone);
        }
        if let Some(offset) = offset {
            set_option(state, "gmt_offset", offset);
        }
    });
    utc_site(&Options::load().unwrap())
}

#[test]
fn only_a_utc_site_is_ported() {
    assert_eq!(utc(None, None), Ok(()));
    assert_eq!(utc(Some(text("UTC")), Some(text("0"))), Ok(()));
    assert_eq!(utc(Some(text("")), Some(text(""))), Ok(()));
    let refused = Err("a site outside UTC is not ported".to_string());
    assert_eq!(utc(Some(text("Europe/Paris")), None), refused);
    assert_eq!(utc(None, Some(text("1"))), refused);
    assert_eq!(utc(Some(text("Europe/Paris")), Some(text("2"))), refused);
    assert_eq!(
        utc(Some(Value::Int(1)), None),
        Err("timezone_string is Int(1)".into())
    );
    assert_eq!(
        utc(None, Some(Value::Int(1))),
        Err("gmt_offset is Int(1)".into())
    );
}

#[test]
fn a_post_is_read_from_the_host() {
    let got = singular_of(|_| {}).unwrap();
    let f = facts(POST.0, POST.1);
    assert!(!got.page);
    assert_eq!(got.title, f["post.title"]);
    assert_eq!(got.link, f["post.link"]);
    assert_eq!(got.content, f["post.content"]);
    assert_eq!(got.date, f["post.date"]);
    assert_eq!(got.modified, f["post.modified"]);
    assert!(!got.protected);
    assert_eq!(got.author.name, f["author.name"]);
    assert_eq!(got.categories, names_of(&f, "cats"));
    assert_eq!(got.tags, names_of(&f, "tags"));
    assert!(got.meta.robots.is_empty());
}

#[test]
fn a_page_has_no_terms() {
    let got = on(
        PAGE,
        |state| {
            forget(state, "get_the_terms", &[int(109), text("category")]);
            forget(state, "get_the_terms", &[int(109), text("post_tag")]);
        },
        || singular(&Options::load().unwrap()),
    );
    let got = got.unwrap();
    assert!(got.page);
    assert!(got.categories.is_empty());
    assert!(got.tags.is_empty());
}

#[test]
fn a_post_is_read_with_its_own_meta() {
    let got = singular_of(|state| {
        for (name, value) in [
            ("rank_math_title", "T"),
            ("rank_math_description", "D"),
            ("rank_math_facebook_title", "FT"),
            ("rank_math_facebook_description", "FD"),
            ("rank_math_canonical_url", "http://c.test/"),
        ] {
            set_meta(state, ObjectKind::Post, 1, name, text(value));
        }
        set_meta(
            state,
            ObjectKind::Post,
            1,
            "rank_math_robots",
            Value::Json("[\"noindex\",1,true]".into()),
        );
        author_field(state, 1, "facebook", "http://fb.test/me");
        author_field(state, 1, "twitter", "tw");
        author_field(state, 1, "additional_profile_urls", "http://e.test");
    })
    .unwrap();
    assert_eq!(got.meta.title, "T");
    assert_eq!(got.meta.description, "D");
    assert_eq!(got.meta.facebook_title, "FT");
    assert_eq!(got.meta.facebook_description, "FD");
    assert_eq!(got.meta.canonical, "http://c.test/");
    assert_eq!(got.meta.robots, ["noindex", "1"]);
    assert_eq!(got.author.facebook, "http://fb.test/me");
    assert_eq!(got.author.twitter, "tw");
    assert_eq!(got.author.extra, "http://e.test");
}

#[test]
fn a_post_the_host_cannot_find_is_refused() {
    let not_found = singular_of(|state| state.posts.clear());
    assert_eq!(err(not_found), "the queried post is not found");
    let failed = singular_of(|state| deny(state, "query.get-post"));
    assert!(err(failed).contains("query.get-post"));
    let no_id = singular_of(|state| forget(state, "get_queried_object_id", &[]));
    assert!(err(no_id).contains("get_queried_object_id"));
}

#[test]
fn only_a_published_post_or_page_is_ported() {
    let other = singular_of(|state| state.posts[0].post_type = "attachment".into());
    assert_eq!(err(other), "a single post of another type is not ported");
    let draft = singular_of(|state| state.posts[0].status = "draft".into());
    let unpublished = "an unpublished post or the front page is not ported";
    assert_eq!(err(draft), unpublished);
    let front = singular_of(|state| {
        state.conditionals.insert("is_front_page".into());
    });
    assert_eq!(err(front), unpublished);
    let refused = singular_of(|state| refuse(state, "is_front_page"));
    assert!(err(refused).contains("is_front_page"));
    let abroad = singular_of(|state| set_option(state, "timezone_string", text("Europe/Paris")));
    assert_eq!(err(abroad), "a site outside UTC is not ported");
}

#[test]
fn a_post_with_rank_math_settings_of_its_own_is_refused() {
    for name in OWN_META {
        let own = format!("rank_math_{name}");
        let set = singular_of(|state| set_meta(state, ObjectKind::Post, 1, &own, text("x")));
        assert_eq!(
            err(set),
            "a post with Rank Math settings of its own is not ported",
            "{name}"
        );
        let odd = singular_of(|state| set_meta(state, ObjectKind::Post, 1, &own, Value::Int(1)));
        assert_eq!(err(odd), format!("{own} is Int(1)"));
    }
}

#[test]
fn a_post_with_a_featured_image_is_refused() {
    let set = singular_of(|state| set_meta(state, ObjectKind::Post, 1, "_thumbnail_id", text("5")));
    assert_eq!(err(set), "a post with a featured image is not ported");
    let odd =
        singular_of(|state| set_meta(state, ObjectKind::Post, 1, "_thumbnail_id", Value::Int(5)));
    assert_eq!(err(odd), "_thumbnail_id is Int(5)");
}

#[test]
fn the_robots_of_a_post_must_be_a_list() {
    for value in [
        Value::Json("{}".into()),
        Value::Json("[".into()),
        text("x"),
        Value::Int(1),
    ] {
        let odd = singular_of(|state| {
            set_meta(
                state,
                ObjectKind::Post,
                1,
                "rank_math_robots",
                value.clone(),
            );
        });
        assert_eq!(err(odd), "rank_math_robots is not a list", "{value:?}");
    }
    assert_eq!(robots_of(Value::Null), Ok(vec![]));
    assert_eq!(
        robots_of(Value::Json("[\"a\",2,null]".into())),
        Ok(vec!["a".to_string(), "2".to_string()])
    );
}

#[test]
fn a_meta_of_the_wrong_kind_is_refused() {
    for name in [
        "rank_math_title",
        "rank_math_description",
        "rank_math_facebook_title",
        "rank_math_facebook_description",
        "rank_math_canonical_url",
    ] {
        let odd = singular_of(|state| set_meta(state, ObjectKind::Post, 1, name, Value::Int(1)));
        assert_eq!(err(odd), format!("{name} is Int(1)"));
    }
    let failed = singular_of(|state| deny(state, "meta.get"));
    assert!(err(failed).contains("meta.get"));
}

#[test]
fn a_protected_post_is_found_by_its_password() {
    let protected = singular_of(|state| {
        let post = state.posts[0].clone();
        state.found.posts.push(post);
    })
    .unwrap();
    assert!(protected.protected);
    let other = singular_of(|state| {
        state.found.posts.push(QueryPost {
            id: 77,
            ..QueryPost::default()
        });
    })
    .unwrap();
    assert!(!other.protected);
    let failed = singular_of(|state| deny(state, "query.posts"));
    assert!(err(failed).contains("query.posts"));
}

#[test]
fn a_post_needs_a_permalink() {
    let none = singular_of(|state| forget(state, "get_permalink", &[int(1)]));
    assert!(err(none).contains("get_permalink"));
    let gone = singular_of(|state| give(state, "get_permalink", &[int(1)], Value::Bool(false)));
    assert_eq!(err(gone), "the post has no permalink");
}

#[test]
fn the_terms_of_a_post_must_be_a_list() {
    for taxonomy in ["category", "post_tag"] {
        let args = [int(1), text(taxonomy)];
        let none = singular_of(|state| forget(state, "get_the_terms", &args));
        assert!(err(none).contains("get_the_terms"));
        for value in [text("x"), Value::Json("{}".into()), Value::Json("[".into())] {
            let odd = singular_of(|state| give(state, "get_the_terms", &args, value.clone()));
            assert_eq!(err(odd), format!("the terms of {taxonomy} are not a list"));
        }
    }
    let got = singular_of(|state| {
        let terms = Value::Json("[{\"name\":\"A\"},{\"x\":1},{\"name\":5}]".into());
        give(state, "get_the_terms", &[int(1), text("category")], terms);
        give(
            state,
            "get_the_terms",
            &[int(1), text("post_tag")],
            Value::Bool(false),
        );
    })
    .unwrap();
    assert_eq!(got.categories, ["A", "5"]);
    assert!(got.tags.is_empty());
}

fn author_in(tweak: impl FnOnce(&mut State)) -> Result<Author, String> {
    on(POST, tweak, || author(1))
}

#[test]
fn an_author_is_read_from_the_host() {
    let got = author_in(|_| {}).unwrap();
    let f = facts(POST.0, POST.1);
    assert_eq!(got.name, f["author.name"]);
    assert_eq!(got.url, f["author.url"]);
    assert_eq!(got.site, f["author.site"]);
    assert_eq!(got.avatar, f["author.avatar"]);
}

#[test]
fn an_author_with_rank_math_settings_of_their_own_is_refused() {
    for name in [
        "rank_math_description",
        "rank_math_facebook_author",
        "rank_math_twitter_author",
    ] {
        let set = author_in(|state| author_field(state, 1, name, "x"));
        assert_eq!(
            err(set),
            "an author with Rank Math settings of their own is not ported"
        );
    }
}

#[test]
fn an_author_needs_what_the_head_prints() {
    let bio = author_in(|state| {
        give(
            state,
            "get_the_author_meta",
            &[text("description"), int(1)],
            text("bio"),
        );
    });
    assert_eq!(err(bio), "an author with a biography is not ported");
    let avatar = Value::Json("{\"size\":96}".into());
    let none =
        author_in(|state| give(state, "get_avatar_url", &[int(1), avatar.clone()], text("")));
    assert_eq!(err(none), "a user without an avatar is not ported");
    for field in ["description", "display_name", "user_url"] {
        let failed = author_in(|state| {
            forget(state, "get_the_author_meta", &[text(field), int(1)]);
        });
        assert!(err(failed).contains("get_the_author_meta"), "{field}");
    }
    let failed = author_in(|state| forget(state, "get_avatar_url", &[int(1), avatar.clone()]));
    assert!(err(failed).contains("get_avatar_url"));
    let failed = author_in(|state| forget(state, "get_author_posts_url", &[int(1)]));
    assert!(err(failed).contains("get_author_posts_url"));
}

#[test]
fn an_author_field_the_host_cannot_answer_fails_the_head() {
    for field in [
        "rank_math_description",
        "rank_math_facebook_author",
        "rank_math_twitter_author",
        "facebook",
        "twitter",
        "additional_profile_urls",
    ] {
        let failed = author_in(|state| {
            forget(state, "get_the_author_meta", &[text(field), int(1)]);
        });
        assert!(err(failed).contains("get_the_author_meta"), "{field}");
    }
}

fn term_in(page: (&str, &str), tweak: impl FnOnce(&mut State)) -> Result<Term, String> {
    on(page, tweak, term)
}

#[test]
fn a_term_is_read_from_the_host() {
    let got = term_in(CATEGORY, |_| {}).unwrap();
    let f = facts(CATEGORY.0, CATEGORY.1);
    assert_eq!(got.name, f["term.name"]);
    assert_eq!(got.taxonomy, "category");
    assert_eq!(got.description, f["term.description"]);
    assert_eq!(got.link, f["term.link"]);
    assert_eq!(got.count, 1);
    assert!(!got.children);
    assert_eq!(term_in(TAG, |_| {}).unwrap().taxonomy, "post_tag");
}

#[test]
fn a_term_has_children_unless_the_host_lists_none() {
    let children = |value: Value| {
        term_in(CATEGORY, |state| {
            state.values.insert("get_terms".into(), value);
        })
        .unwrap()
        .children
    };
    assert!(!children(Value::Json("[]".into())));
    assert!(children(Value::Json("[3]".into())));
    assert!(children(Value::Json("{}".into())));
    assert!(children(text("x")));
}

#[test]
fn a_terms_count_is_zero_when_it_is_no_number() {
    let count = |count: &str| {
        let term = format!("{{\"name\":\"N\",\"count\":{count}}}");
        term_in(CATEGORY, |state| {
            give(
                state,
                "get_term",
                &[int(2), text("category")],
                Value::Json(term),
            );
        })
        .unwrap()
        .count
    };
    assert_eq!(count("7"), 7);
    assert_eq!(count("\"x\""), 0);
    assert_eq!(count("null"), 0);
}

#[test]
fn the_queried_term_must_be_read() {
    let none = term_in(CATEGORY, |state| forget(state, "get_queried_object", &[]));
    assert!(err(none).contains("get_queried_object"));
    for value in [text("x"), Value::Json("[".into()), Value::Null] {
        let odd = term_in(CATEGORY, |state| {
            give(state, "get_queried_object", &[], value.clone())
        });
        assert_eq!(err(odd), "the queried term is not read");
    }
    for json in [
        "{\"taxonomy\":\"category\"}",
        "{\"taxonomy\":\"category\",\"term_id\":\"x\"}",
    ] {
        let odd = term_in(CATEGORY, |state| {
            give(state, "get_queried_object", &[], Value::Json(json.into()));
        });
        assert_eq!(err(odd), "the term has no id");
    }
    let other = term_in(CATEGORY, |state| {
        let queried = Value::Json("{\"taxonomy\":\"genre\",\"term_id\":2}".into());
        give(state, "get_queried_object", &[], queried);
    });
    assert_eq!(err(other), "the queried term is not ported");
}

#[test]
fn a_term_with_rank_math_settings_of_its_own_is_refused() {
    for name in [
        "title",
        "description",
        "robots",
        "canonical_url",
        "facebook_title",
        "facebook_description",
        "focus_keyword",
        "twitter_title",
        "twitter_description",
        "twitter_use_facebook",
        "advanced_robots",
    ] {
        let own = format!("rank_math_{name}");
        let set = term_in(CATEGORY, |state| {
            set_meta(state, ObjectKind::Term, 2, &own, text("x"))
        });
        assert_eq!(
            err(set),
            "a term with Rank Math settings of its own is not ported",
            "{name}"
        );
    }
    let failed = term_in(CATEGORY, |state| deny(state, "meta.get"));
    assert!(err(failed).contains("meta.get"));
}

#[test]
fn a_term_the_host_cannot_read_is_refused() {
    let args = [int(2), text("category")];
    let none = term_in(CATEGORY, |state| forget(state, "get_term", &args));
    assert!(err(none).contains("get_term"));
    let odd = term_in(CATEGORY, |state| give(state, "get_term", &args, text("x")));
    assert_eq!(err(odd), "the term is not read");
    let json = term_in(CATEGORY, |state| {
        give(state, "get_term", &args, Value::Json("[".into()))
    });
    assert_eq!(err(json), "the term is not JSON");
    let none = term_in(CATEGORY, |state| {
        state.values.remove("get_terms");
    });
    assert!(err(none).contains("get_terms"));
    let none = term_in(CATEGORY, |state| forget(state, "get_term_link", &args));
    assert!(err(none).contains("get_term_link"));
    let gone = term_in(CATEGORY, |state| {
        give(state, "get_term_link", &args, Value::Bool(false))
    });
    assert_eq!(err(gone), "the term has no link");
}

fn search_in(tweak: impl FnOnce(&mut State)) -> Result<Page, String> {
    on(SEARCH, tweak, search)
}

#[test]
fn a_search_is_read_from_the_host() {
    let Page::Search { query, link } = search_in(|_| {}).unwrap() else {
        panic!("not a search");
    };
    let f = facts(SEARCH.0, SEARCH.1);
    assert_eq!(query, f["search.query"]);
    assert_eq!(link, f["search.link"]);
    let Page::Search { query, link } = search_in(|state| {
        state.vars.insert("s".into(), "a&b".into());
        give(
            state,
            "get_search_link",
            &[text("a&b")],
            text("http://x.test/?s=a%26b"),
        );
    })
    .unwrap() else {
        panic!("not a search");
    };
    assert_eq!(query, "a&amp;b");
    assert_eq!(link, "http://x.test/?s=a%26b");
}

#[test]
fn a_search_phrase_core_changes_is_refused() {
    let refused = "the search phrase is not served or is not ported";
    let unset = search_in(|state| {
        state.vars.remove("s");
    });
    assert_eq!(err(unset), refused);
    for phrase in ["", "a%b", "a+b", "a'b", "a\"b", "a\\b", "a\nb"] {
        let odd = search_in(|state| {
            state.vars.insert("s".into(), phrase.into());
        });
        assert_eq!(err(odd), refused, "{phrase:?}");
    }
    let none = search_in(|state| forget(state, "get_search_link", &[text("hello")]));
    assert!(err(none).contains("get_search_link"));
}

#[test]
fn page_kinds_and_their_pages() {
    let kind = |page: (&str, &str)| page_in(page, |_| {}).unwrap();
    assert!(matches!(kind(HOME), (Page::Home, 2)));
    assert!(matches!(kind(POST), (Page::Singular(_), 1)));
    assert!(matches!(kind(PAGE), (Page::Singular(_), 1)));
    assert!(matches!(kind(CATEGORY), (Page::Term(_), 1)));
    assert!(matches!(kind(TAG), (Page::Term(_), 1)));
    assert!(matches!(kind(SEARCH), (Page::Search { .. }, 1)));
    assert!(matches!(kind(MISSING), (Page::NotFound, 0)));
}

#[test]
fn the_queries_of_a_term_and_a_search_are_made_for_it() {
    let queries = |page: (&str, &str)| {
        let host = Host::<RankMath>::new();
        host.state(|state| stage(state, page));
        let _ = super::page(&Options::load().unwrap()).unwrap();
        host.state(|state| state.queries.clone())
    };
    let category = queries(CATEGORY);
    assert_eq!(category.len(), 1);
    assert!(category[0].contains("\"cat\":2"), "{category:?}");
    let tag = queries(TAG);
    assert!(tag[0].contains("\"tag_id\":"), "{tag:?}");
    let search = queries(SEARCH);
    assert!(search[0].contains("\"s\":\"hello\""), "{search:?}");
    assert_eq!(queries(HOME).len(), 1);
}

#[test]
fn a_page_with_a_reply_to_comment_is_refused() {
    for uri in [
        "/?replytocom=5",
        "/?a=1&replytocom=5",
        "/?replytocom",
        "/p/?x&replytocom=",
    ] {
        let odd = page_in(POST, |state| give(state, "REQUEST_URI", &[], text(uri)));
        assert_eq!(err(odd), "a page with replytocom is not ported", "{uri}");
    }
    for uri in ["/?xreplytocom=1", "/?a=replytocom", "/replytocom/", "/"] {
        assert!(
            page_in(POST, |state| give(state, "REQUEST_URI", &[], text(uri))).is_ok(),
            "{uri}"
        );
    }
    let none = page_in(POST, |state| forget(state, "REQUEST_URI", &[]));
    assert!(err(none).contains("REQUEST_URI"));
}

#[test]
fn a_page_the_host_cannot_classify_is_refused() {
    for (page, name) in [
        (POST, "is_404"),
        (POST, "is_search"),
        (POST, "is_singular"),
        (HOME, "is_home"),
        (HOME, "is_front_page"),
        (CATEGORY, "is_category"),
        (TAG, "is_tag"),
    ] {
        let refused = page_in(page, |state| refuse(state, name));
        assert!(err(refused).contains(name), "{name}");
    }
}

#[test]
fn a_page_of_another_kind_is_refused() {
    let other = page_in(POST, |state| state.conditionals.clear());
    assert_eq!(err(other), "this kind of page is not ported");
    let author = page_in(HOME, |state| {
        state.conditionals.clear();
        state.conditionals.insert("is_author".into());
    });
    assert_eq!(err(author), "this kind of page is not ported");
}

#[test]
fn a_page_passes_the_errors_of_its_parts_on() {
    let no_post = page_in(POST, |state| state.posts.clear());
    assert_eq!(err(no_post), "the queried post is not found");
    let no_phrase = page_in(SEARCH, |state| {
        state.vars.remove("s");
    });
    assert!(err(no_phrase).contains("not served"));
    let no_term = page_in(CATEGORY, |state| forget(state, "get_queried_object", &[]));
    assert!(err(no_term).contains("get_queried_object"));
    let no_id = page_in(CATEGORY, |state| {
        forget(state, "get_queried_object_id", &[])
    });
    assert!(err(no_id).contains("get_queried_object_id"));
    for page in [SEARCH, HOME, CATEGORY] {
        let failed = page_in(page, |state| deny(state, "query.posts"));
        assert!(err(failed).contains("query.posts"));
    }
}

#[test]
fn the_head_is_left_to_core_when_a_part_fails() {
    let paged = current_of(SHORT_HOME, |state| {
        state.conditionals.insert("is_paged".into());
    });
    assert_eq!(err(paged), "a paged archive is not ported");
    let refused = current_of(HOME, |state| refuse(state, "is_paged"));
    assert!(err(refused).contains("is_paged"));
    let skipped = current_of(POST, |state| {
        state.options.remove("rank_math_registration_skip");
    });
    assert_eq!(err(skipped), "the site is not registered with Rank Math");
    let no_locale = current_of(POST, |state| forget(state, "get_locale", &[]));
    assert!(err(no_locale).contains("get_locale"));
    let german = current_of(POST, |state| give(state, "get_locale", &[], text("de_DE")));
    assert_eq!(err(german), "the locale de_DE is not ported");
    let no_page = current_of(POST, |state| state.conditionals.clear());
    assert_eq!(err(no_page), "this kind of page is not ported");
}

#[test]
fn the_head_of_a_post_is_the_pure_head() {
    let got = current_of(POST, |_| {}).unwrap();
    let f = facts(POST.0, POST.1);
    assert_eq!(got, pure(&f, &TestWp).unwrap());
}

#[test]
fn a_post_passes_the_errors_of_its_author_on() {
    let bio = singular_of(|state| {
        give(
            state,
            "get_the_author_meta",
            &[text("description"), int(1)],
            text("bio"),
        );
    });
    assert_eq!(err(bio), "an author with a biography is not ported");
}

/// The SDK's test host does not check grants, the host does: what the head
/// reads is in the manifest, or it is denied and the head is left unprinted.
#[test]
fn the_manifest_grants_what_the_head_reads() {
    let manifest = include_str!("../../hyscribe.ext.toml");
    assert!(manifest.contains("[meta]\nread = [\"rank_math_*\", \"_thumbnail_id\"]\n"));
    assert!(manifest.contains(
        "[users]\nprofiles = true\nmeta = [\"rank_math_*\", \"additional_profile_urls\"]\n"
    ));
}

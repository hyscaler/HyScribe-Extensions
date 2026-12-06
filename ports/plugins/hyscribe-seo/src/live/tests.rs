// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on the SDK's test host against PHP's answers: the heads of
//! `reference/golden.sh`, the sitemap routes of `reference/sitemaps.sh` and
//! `reference/wiring.sh`, and the settings activation stores.

use std::cell::RefCell;
use std::collections::BTreeMap;

use hyscribe_sdk::test::{Answer, Hook, Host};

use super::*;
use crate::Yoast;
use crate::tests::{TestWp, unescape};

const HEADS: &str = include_str!("../../tests/golden/head.tsv");
const CONTEXT: &str = include_str!("../../tests/golden/context.tsv");
const SITEMAPS: &str = include_str!("../../tests/golden/sitemaps.tsv");
const WIRING: &str = include_str!("../../tests/golden/wiring.tsv");
const ACTIVATION: &str = include_str!("../../tests/golden/activation.tsv");
const PROFILE_HEADS: &str = include_str!("../../tests/golden/profile-head.tsv");
const PROFILE_CONTEXT: &str = include_str!("../../tests/golden/profile-context.tsv");

const HOME: &str = "http://127.0.0.1:8081";

fn fields(line: &str) -> Vec<String> {
    line.split('\t').map(unescape).collect()
}

fn context() -> BTreeMap<String, String> {
    crate::tests::context(CONTEXT)
}

/// The head's calls with [`TestWp`]'s answers, keyed as the test host
/// keys the answers it gives.
#[derive(Default)]
struct Recorder(RefCell<BTreeMap<String, Value>>);

impl Recorder {
    fn keep(&self, name: &str, args: &[Value], answer: String) -> String {
        let key = format!("{name}{args:?}");
        self.0
            .borrow_mut()
            .insert(key, Value::from(answer.as_str()));
        answer
    }
}

impl Wp for Recorder {
    fn strip_all_tags(&self, text: &str, remove_breaks: bool) -> String {
        let args = [Value::from(text), Value::Bool(remove_breaks)];
        self.keep(
            "wp_strip_all_tags",
            &args,
            TestWp.strip_all_tags(text, remove_breaks),
        )
    }

    fn esc_attr(&self, text: &str) -> String {
        TestWp.esc_attr(text)
    }

    fn esc_url(&self, url: &str) -> String {
        self.keep("esc_url", &[Value::from(url)], TestWp.esc_url(url))
    }

    fn strip_shortcodes(&self, text: &str) -> String {
        self.keep(
            "strip_shortcodes",
            &[Value::from(text)],
            TestWp.strip_shortcodes(text),
        )
    }
}

/// The plugin's `init` with its sitemaps on or off, as `Host::init` runs it.
fn register(host: &Host<Yoast>, sitemaps: bool) -> Result<(), String> {
    host.state(|state| state.registering = true);
    let done = super::init(sitemaps, false);
    host.state(|state| state.registering = false);
    done
}

/// A post of a context as `get_post()` gives it.
fn post(c: &BTreeMap<String, String>, key: &str) -> hyscribe_sdk::query::Post {
    let field = |name: &str| c[&format!("post.{key}.{name}")].clone();
    let post_type = c.get(&format!("post.{key}.type"));
    hyscribe_sdk::query::Post {
        id: c
            .get(&format!("post.{key}.id"))
            .map_or(key, |id| id)
            .parse()
            .unwrap(),
        post_type: post_type.cloned().unwrap_or_else(|| "post".into()),
        status: "publish".into(),
        author: field("author").parse().unwrap(),
        title: field("title"),
        content: field("content"),
        date_gmt: field("date_gmt"),
        modified_gmt: field("modified_gmt"),
        ..Default::default()
    }
}

/// A host's answer for `name` with `args`.
fn give(state: &mut hyscribe_sdk::test::State, name: &str, args: &[Value], value: Value) {
    state.values.insert(format!("{name}{args:?}"), value);
}

/// What the host answers for the post `key` of a context.
fn answer_post(state: &mut hyscribe_sdk::test::State, c: &BTreeMap<String, String>, key: &str) {
    let found = post(c, key);
    let id = [Value::Int(found.id as i64)];
    let field = |name: &str| c[&format!("post.{key}.{name}")].clone();
    give(state, "get_permalink", &id, field("permalink").into());
    give(state, "get_the_excerpt", &id, field("excerpt").into());
    for name in ["comment_status", "comment_count"] {
        let args = [Value::from(name), id[0].clone()];
        give(state, "get_post_field", &args, field(name).into());
    }
    for (name, taxonomy) in [("categories", "category"), ("tags", "post_tag")] {
        let names = field(name);
        let terms: Vec<String> = names
            .split(',')
            .filter(|n| !n.is_empty())
            .map(|n| format!("{{\"name\":{}}}", hyscribe_sdk::json::string(n)))
            .collect();
        let terms = match terms.is_empty() {
            true => Value::Bool(false),
            false => Value::Json(format!("[{}]", terms.join(","))),
        };
        give(
            state,
            "get_the_terms",
            &[id[0].clone(), taxonomy.into()],
            terms,
        );
    }
    state.posts.push(found);
}

/// What the host answers for the user `key` of a context, whose login
/// the test takes as `key`.
fn answer_user(state: &mut hyscribe_sdk::test::State, c: &BTreeMap<String, String>, key: &str) {
    let user = crate::tests::user(c, key);
    let id: i64 = match c.get(&format!("user.{key}.id")) {
        Some(id) => id.parse().unwrap(),
        None => key.parse().unwrap(),
    };
    let meta = |state: &mut hyscribe_sdk::test::State, name: &str, value: &str| {
        give(
            state,
            "get_the_author_meta",
            &[name.into(), Value::Int(id)],
            value.into(),
        );
    };
    meta(state, "user_login", key);
    meta(state, "display_name", &user.name);
    meta(state, "user_url", &user.url);
    meta(state, "description", &user.description);
    meta(state, "wpseo_pronouns", &user.pronouns);
    for (name, value) in &user.profiles {
        meta(state, name, value);
    }
    give(
        state,
        "wp_hash",
        &[format!("{key}{id}").into()],
        user.hash.as_str().into(),
    );
    for (size, url) in [(96, &user.avatar), (500, &user.avatar_large)] {
        let args = [Value::Int(id), Value::Json(format!("{{\"size\":{size}}}"))];
        give(state, "get_avatar_url", &args, url.as_str().into());
    }
    give(
        state,
        "get_author_posts_url",
        &[Value::Int(id)],
        user.archive.as_str().into(),
    );
    let args = [
        Value::Int(id),
        Value::Json("[\"post\"]".into()),
        Value::Bool(true),
    ];
    give(
        state,
        "count_user_posts",
        &args,
        user.posts.to_string().into(),
    );
    for name in USER_META {
        let args = [Value::Int(id), name.into(), Value::Bool(true)];
        give(state, "get_user_meta", &args, "".into());
    }
    state.options.insert("show_avatars".into(), "1".into());
}

/// The page a path of `pages.list` is for, the conditional tags true there
/// and the query vars, as WordPress answered them in `context.tsv`.
fn golden_page(
    c: &BTreeMap<String, String>,
    path: &str,
) -> (
    Page,
    &'static [&'static str],
    Vec<(&'static str, &'static str)>,
) {
    let search = |phrase: &'static str| {
        let page = Page::Search {
            phrase: phrase.into(),
            link: c[&format!("search.{phrase}.link")].clone(),
        };
        (page, &["is_search"][..], vec![("s", phrase)])
    };
    let admin = || crate::tests::user(c, "1");
    match path {
        "/" => (Page::Home, &["is_front_page", "is_home"], Vec::new()),
        "/?page_id=2" | "/?p=1" => {
            let key = path.rsplit('=').next().unwrap();
            let post = crate::tests::post(c, key, admin());
            let (tags, var): (&[&str], _) = match key {
                "2" => (&["is_singular", "is_page"], ("page_id", "2")),
                _ => (&["is_singular", "is_single"], ("p", "1")),
            };
            (Page::Single(Box::new(post)), tags, vec![var])
        }
        "/?cat=1" | "/?tag=news" => {
            let key = path.rsplit('=').next().unwrap();
            let term = Term {
                name: c[&format!("term.{key}.name")].clone(),
                taxonomy: c[&format!("term.{key}.taxonomy")].clone(),
                link: c[&format!("term.{key}.link")].clone(),
            };
            let (tags, var): (&[&str], _) = match key {
                "news" => (&["is_archive", "is_tag"], ("tag", "news")),
                _ => (&["is_archive", "is_category"], ("cat", "1")),
            };
            (Page::Term(term), tags, vec![var])
        }
        "/?author=1" => (
            Page::Author(admin()),
            &["is_archive", "is_author"],
            vec![("author", "1")],
        ),
        "/?s=hello" => search("hello"),
        "/?s=nothing" => search("nothing"),
        _ => (Page::NotFound, &["is_404"], Vec::new()),
    }
}

/// A host for the plugin, its sitemaps on or off, on `page` at `path` of
/// the site of `c`, answering what the pure head asks there.
fn hosted(
    c: &BTreeMap<String, String>,
    path: &str,
    sitemaps: bool,
    (page, tags, vars): (Page, &[&str], Vec<(&str, &str)>),
) -> Host<Yoast> {
    let host = Host::<Yoast>::new();
    register(&host, sitemaps).unwrap();
    let site = Site {
        url: c["site.url"].clone(),
        name: c["site.name"].clone(),
        description: c["site.description"].clone(),
        locale: c["site.locale"].clone(),
        language: c["site.language"].clone(),
    };
    let recorder = Recorder::default();
    let _ = head::head(&site, &page, 1, &recorder);
    host.state(|state| {
        state.values.extend(recorder.0.into_inner());
        state
            .options
            .insert("blogname".into(), site.name.as_str().into());
        state
            .options
            .insert("blogdescription".into(), site.description.as_str().into());
        state
            .conditionals
            .extend(tags.iter().map(|tag| tag.to_string()));
        state
            .vars
            .extend(vars.iter().map(|(k, v)| (k.to_string(), v.to_string())));
        give(state, "home_url", &["/".into()], site.url.as_str().into());
        state
            .values
            .insert("get_locale".into(), site.locale.as_str().into());
        state.values.insert("REQUEST_URI".into(), path.into());
    });
    // Core's own `wp_robots` callbacks on a public site, `noindex` first on a search.
    let search = path.starts_with("/?s=");
    host.add("wp_robots", 10, move |_| {
        Value::Json(match search {
            true => "{\"noindex\":true,\"max-image-preview\":\"large\"}".into(),
            false => "{\"max-image-preview\":\"large\"}".into(),
        })
    });
    host
}

/// A host for the plugin, its sitemaps on, on the page `path` of the site of
/// `context.tsv`.
fn on(path: &str) -> Host<Yoast> {
    on_with(path, true)
}

/// [`on`] with the sitemaps on or off.
fn on_with(path: &str, sitemaps: bool) -> Host<Yoast> {
    let c = context();
    let host = hosted(&c, path, sitemaps, golden_page(&c, path));
    host.state(|state| {
        answer_post(state, &c, "1");
        answer_post(state, &c, "2");
        answer_user(state, &c, "1");
        let queried = match path {
            "/?p=1" | "/?author=1" => 1,
            _ => 2,
        };
        let mut value = |key: String, value: Value| state.values.insert(key, value);
        value("get_queried_object_id".into(), Value::Int(queried));
        let key = match path {
            "/?tag=news" => "news",
            _ => "1",
        };
        let field = |name: &str| c[&format!("term.{key}.{name}")].clone();
        let id: i64 = field("id").parse().unwrap();
        let term = format!("{:?}", [Value::Int(id), Value::from(field("taxonomy"))]);
        let queried = format!("{{\"term_id\":{id},\"taxonomy\":\"{}\"}}", field("taxonomy"));
        value("get_queried_object".into(), Value::Json(queried));
        let json = format!(
            "{{\"term_id\":{id},\"name\":{},\"taxonomy\":\"{}\",\"description\":\"\",\"parent\":0,\"count\":0}}",
            hyscribe_sdk::json::string(&field("name")),
            field("taxonomy")
        );
        value(format!("get_term{term}"), Value::Json(json));
        value(format!("get_term_link{term}"), field("link").into());
        for phrase in ["hello", "nothing"] {
            value(
                format!("get_search_link{:?}", [Value::from(phrase)]),
                c[&format!("search.{phrase}.link")].as_str().into(),
            );
        }
    });
    host
}

/// `wp_robots()`'s tag for the filtered array.
fn printed(robots: &Value) -> String {
    let Value::Json(json) = robots else {
        panic!("{robots:?}")
    };
    let directives: Vec<String> = head::robots_from(&parse(json).unwrap())
        .unwrap()
        .into_iter()
        .map(|(key, value)| match value {
            head::Robot::Text(text) => format!("{key}:{text}"),
            _ => key,
        })
        .collect();
    format!("<meta name='robots' content='{}' />", directives.join(", "))
}

fn title(host: &Host<Yoast>) -> Value {
    host.filter("pre_get_document_title", "".into(), &[])
}

fn canonical_removed(host: &Host<Yoast>) -> bool {
    let key = ("wp_head".to_string(), "rel_canonical".to_string(), 10);
    host.state(|state| state.core_removed.contains(&key))
}

#[test]
fn init_adds_yoast_s_hooks_rules_and_query_vars() {
    let host = Host::<Yoast>::new();
    register(&host, true).unwrap();
    let hook = |hook: &str, callback: Callback, priority, action| Hook {
        hook: hook.into(),
        action,
        callback: callback.into(),
        priority,
        accepted_args: u32::from(!action),
    };
    let expected = vec![
        hook("wp_head", Callback::HeadSetup, 0, true),
        hook("wp_head", Callback::Head, 1, true),
        hook("pre_get_document_title", Callback::Title, 15, false),
        hook("wp_robots", Callback::Robots, i32::MAX, false),
        hook("wp_sitemaps_enabled", Callback::CoreSitemaps, 10, false),
        hook("template_redirect", Callback::Sitemaps, 0, true),
    ];
    host.state(|state| {
        assert_eq!(state.hooks(), expected);
        let rules: Vec<(&str, &str, bool)> = state
            .rules
            .iter()
            .map(|(regex, query, top)| (regex.as_str(), query.as_str(), *top))
            .collect();
        assert_eq!(rules, RULES.map(|(regex, query)| (regex, query, true)));
        assert_eq!(state.query_vars, QUERY_VARS);
    });
}

#[test]
fn the_sitemaps_stay_off_and_core_s_on() {
    let host = Host::<Yoast>::new();
    host.init().unwrap();
    host.state(|state| {
        let added = state.hooks();
        let hooks: Vec<&str> = added.iter().map(|h| h.hook.as_str()).collect();
        assert_eq!(
            hooks,
            ["wp_head", "wp_head", "pre_get_document_title", "wp_robots"]
        );
        assert_eq!((state.rules.len(), state.query_vars.len()), (0, 0));
    });
    let enabled = host.filter("wp_sitemaps_enabled", Value::Bool(true), &[]);
    assert_eq!(enabled, Value::Bool(true));
}

#[test]
fn init_stops_at_a_refused_registration() {
    for call in ["hooks.add", "rewrite.add-rule", "rewrite.add-query-var"] {
        let host = Host::<Yoast>::new();
        host.state(|state| state.fails.insert(call));
        assert!(register(&host, true).unwrap_err().contains(call), "{call}");
    }
}

#[test]
fn the_live_head_is_php_s_where_the_sdk_lets_it_read_the_page() {
    let mut checked = 0;
    for line in HEADS.lines() {
        let f = fields(line);
        let host = on(&f[0]);
        assert_eq!(
            host.action("wp_head", &[]),
            format!("\n\t{}\n\n", f[4]),
            "{}",
            f[0]
        );
        assert!(canonical_removed(&host));
        let Value::Text(text) = title(&host) else {
            panic!()
        };
        assert_eq!(format!("<title>{text}</title>"), f[3]);
        let robots = host.filter("wp_robots", Value::Json("[]".into()), &[]);
        assert_eq!(printed(&robots), f[2]);
        checked += 1;
    }
    assert_eq!(checked, 10);
}

/// The page of a path of `profiles.list`, by the keys of its post and user
/// in `profile-context.tsv`.
fn profile_page(path: &str) -> (Option<&'static str>, &'static str) {
    match path {
        "/?p=1" => (Some("hello-world"), "admin"),
        "/?name=second-post" => (Some("second-post"), "admin"),
        "/?name=notes-from-jane" => (Some("notes-from-jane"), "jane"),
        "/?author=1" => (None, "admin"),
        _ => (None, "jane"),
    }
}

/// A host on a page of `profiles.list`, over `profile-context.tsv`.
fn on_profile(path: &str) -> Host<Yoast> {
    let mut c = crate::tests::context(PROFILE_CONTEXT);
    c.extend(
        context()
            .into_iter()
            .filter(|(key, _)| key.starts_with("site.")),
    );
    let (post, login) = profile_page(path);
    let user = crate::tests::user(&c, login);
    let (page, tags, queried): (Page, &[&str], &str) = match post {
        Some(key) => {
            let post = crate::tests::post(&c, key, user);
            let page = Page::Single(Box::new(post));
            (
                page,
                &["is_singular", "is_single"],
                &c[&format!("post.{key}.id")],
            )
        }
        None => {
            let tags = &["is_archive", "is_author"][..];
            (Page::Author(user), tags, &c[&format!("user.{login}.id")])
        }
    };
    let queried = Value::Int(queried.parse().unwrap());
    let host = hosted(&c, path, false, (page, tags, Vec::new()));
    host.state(|state| {
        for key in ["hello-world", "second-post", "notes-from-jane"] {
            answer_post(state, &c, key);
        }
        answer_user(state, &c, "admin");
        answer_user(state, &c, "jane");
        state.values.insert("get_queried_object_id".into(), queried);
    });
    host
}

#[test]
fn posts_and_authors_with_public_profiles_print_php_s_head() {
    for line in PROFILE_HEADS.lines() {
        let f = fields(line);
        let host = on_profile(&f[0]);
        assert_eq!(
            host.action("wp_head", &[]),
            format!("\n\t{}\n\n", f[4]),
            "{}",
            f[0]
        );
        let Value::Text(text) = title(&host) else {
            panic!()
        };
        assert_eq!(format!("<title>{text}</title>"), f[3]);
        let robots = host.filter("wp_robots", Value::Json("[]".into()), &[]);
        assert_eq!(printed(&robots), f[2]);
    }
    assert_eq!(PROFILE_HEADS.lines().count(), 5);
}

#[test]
fn without_the_logins_grant_posts_and_authors_are_core_s() {
    for path in ["/?p=1", "/?author=1"] {
        let host = on(path);
        host.state(|state| {
            let login = format!(
                "get_the_author_meta{:?}",
                [Value::from("user_login"), Value::Int(1)]
            );
            state.values.remove(&login)
        });
        left_alone(&host);
    }
}

#[test]
fn search_and_term_heads_need_no_other_extension_s_hooks() {
    for path in ["/?s=hello", "/?cat=1", "/?tag=news"] {
        let host = on_with(path, false);
        let hooks = host.state(|state| state.hooks());
        let names: Vec<&str> = hooks.iter().map(|hook| hook.hook.as_str()).collect();
        assert_eq!(
            names,
            ["wp_head", "wp_head", "pre_get_document_title", "wp_robots"]
        );
        assert!(
            host.action("wp_head", &[]).contains("yoast-schema-graph"),
            "{path}"
        );
    }
}

/// A page the plugin leaves to core: nothing printed or taken off, the
/// title and robots as given.
fn left_alone(host: &Host<Yoast>) {
    assert_eq!(host.action("wp_head", &[]), "");
    assert!(!canonical_removed(host));
    assert_eq!(title(host), Value::from(""));
    let core = Value::Json("{\"max-image-preview\":\"large\"}".into());
    assert_eq!(
        host.filter("wp_robots", Value::Json("[]".into()), &[]),
        core
    );
}

#[test]
fn other_pages_are_left_to_core() {
    let host = on("/");
    host.state(|state| state.conditionals.remove("is_home"));
    left_alone(&host);
    let host = on("/");
    host.state(|state| state.conditionals.remove("is_front_page"));
    left_alone(&host);
}

/// A change to the test host's site.
type Edit = fn(&mut hyscribe_sdk::test::State);

#[test]
fn a_page_the_port_cannot_answer_is_left_to_core() {
    let edits: [(&str, Edit); 16] = [
        ("refused 404", |s| {
            let _ = s.refused.insert("is_404".into());
        }),
        ("refused front", |s| {
            let _ = s.refused.insert("is_front_page".into());
        }),
        ("refused home", |s| {
            let _ = s.refused.insert("is_home".into());
        }),
        ("paged", |s| {
            let _ = s.conditionals.insert("is_paged".into());
        }),
        ("refused paged", |s| {
            let _ = s.refused.insert("is_paged".into());
        }),
        ("refused archive", |s| {
            let _ = s.refused.insert("is_archive".into());
        }),
        ("refused singular", |s| {
            let _ = s.refused.insert("is_singular".into());
        }),
        ("refused search", |s| {
            let _ = s.refused.insert("is_search".into());
        }),
        ("no request", |s| {
            let _ = s.values.remove("REQUEST_URI");
        }),
        ("reply", |s| {
            let _ = s
                .values
                .insert("REQUEST_URI".into(), "/?a=1&reply%74ocom[x]=2".into());
        }),
        ("locale", |s| {
            let _ = s.values.insert("get_locale".into(), "fr_FR".into());
        }),
        ("no locale", |s| {
            let _ = s.values.remove("get_locale");
        }),
        ("no home", |s| {
            let _ = s.values.remove("home_url[Text(\"/\")]");
        }),
        ("name", |s| {
            let _ = s.options.insert("blogname".into(), Value::Int(1));
        }),
        ("tagline", |s| {
            let _ = s.options.insert("blogdescription".into(), Value::Int(1));
        }),
        ("strip", |s| {
            s.values.retain(|k, _| !k.starts_with("wp_strip_all_tags"))
        }),
    ];
    for (case, edit) in edits {
        let host = on("/");
        host.state(edit);
        left_alone(&host);
        assert!(current().is_err(), "{case}");
    }
    let host = on("/");
    host.state(|state| state.options.remove("blogdescription"));
    assert!(current().is_ok());
}

/// Whether the plugin answers on `path` after `edit`.
fn answers(path: &str, edit: impl FnOnce(&mut hyscribe_sdk::test::State)) -> bool {
    let host = on(path);
    host.state(edit);
    let printed = host.action("wp_head", &[]);
    assert_eq!(printed.is_empty(), current().is_err(), "{path}");
    !printed.is_empty()
}

fn page_meta(s: &mut hyscribe_sdk::test::State, key: &str, value: Value) {
    s.meta
        .insert((ObjectKind::Post, 2, key.into()), vec![value]);
}

#[test]
fn a_page_with_more_than_the_head_reads_is_left_to_core() {
    let cases: [(&str, Edit); 20] = [
        ("front", |s| {
            let _ = s.conditionals.insert("is_front_page".into());
        }),
        ("search", |s| {
            let _ = s.conditionals.insert("is_search".into());
        }),
        ("no post", |s| {
            let _ = s
                .values
                .insert("get_queried_object_id".into(), Value::Int(9));
        }),
        ("draft", |s| s.posts[1].status = "draft".into()),
        ("parent", |s| s.posts[1].parent = 5),
        ("title", |s| s.posts[1].title = "It's".into()),
        ("pages", |s| s.posts[1].content.push_str("<!--nextpage-->")),
        ("image", |s| s.posts[1].content.push_str("<IMG src=x>")),
        ("thumbnail", |s| {
            page_meta(s, "_thumbnail_id", Value::Int(5))
        }),
        ("both", |s| {
            page_meta(s, "_thumbnail_id", Value::Int(5));
            page_meta(s, "_yoast_wpseo_canonical", "x".into());
        }),
        ("unqueried", |s| {
            let _ = s.values.remove("get_queried_object_id");
        }),
        ("title meta", |s| {
            page_meta(s, "_yoast_wpseo_title", "x".into())
        }),
        ("minutes", |s| {
            page_meta(s, "_yoast_wpseo_estimated-reading-time-minutes", "1".into())
        }),
        ("protected", |s| s.found.posts = vec![s.posts[1].clone()]),
        ("no link", |s| {
            let _ = s
                .values
                .insert(format!("get_permalink{:?}", [Value::Int(2)]), false.into());
        }),
        ("unlinked", |s| {
            let _ = s
                .values
                .remove(&format!("get_permalink{:?}", [Value::Int(2)]));
        }),
        ("no excerpt", |s| {
            let _ = s
                .values
                .remove(&format!("get_the_excerpt{:?}", [Value::Int(2)]));
        }),
        ("meta", |s| {
            let _ = s.fails.insert("meta.get");
        }),
        ("query", |s| {
            let _ = s.fails.insert("query.posts");
        }),
        ("get post", |s| {
            let _ = s.fails.insert("query.get-post");
        }),
    ];
    for (case, edit) in cases {
        assert!(!answers("/?page_id=2", edit), "{case}");
        let host = on("/?page_id=2");
        host.state(edit);
        assert!(page().is_err(), "{case}");
    }
    assert!(answers("/?page_id=2", |s| {
        page_meta(s, "_thumbnail_id", "".into());
        let mut other = s.posts[1].clone();
        other.id = 3;
        s.found.posts = vec![other];
    }));
    let host = on("/?page_id=2");
    assert!(current().is_ok());
    let queries = host.state(|s| s.queries.clone());
    assert_eq!(
        queries,
        ["{\"post_type\":\"page\",\"title\":\"Sample Page\",\"has_password\":true}"]
    );
}

#[test]
fn a_page_s_fields_are_get_post_s() {
    let host = on("/?page_id=2");
    host.state(|s| s.posts[1].modified_gmt = "2027-01-02 03:04:05".into());
    let Ok(Page::Single(post)) = page() else {
        panic!()
    };
    let c = context();
    let got = [&post.title, &post.permalink, &post.excerpt, &post.content];
    let fields = ["title", "permalink", "excerpt", "content"];
    for (got, field) in got.into_iter().zip(fields) {
        assert_eq!(got, &c[&format!("post.2.{field}")], "{field}");
    }
    assert!(post.page);
    assert_eq!(post.date_gmt, c["post.2.date_gmt"]);
    assert_eq!(post.modified_gmt, "2027-01-02 03:04:05");
}

#[test]
fn a_title_core_s_filters_change_is_not_plain() {
    assert!(plain_title("Sample Page: 2, yes; no? ok!"));
    assert!(plain_title("Über 3 x 4"));
    for title in [
        "It's",
        " x",
        "x ",
        "a  b",
        "3x4",
        "My Wordpress",
        "a\tb",
        "a&b",
        "a-b",
    ] {
        assert!(!plain_title(title), "{title}");
    }
}

#[test]
fn replytocom_is_read_from_the_query_string() {
    for uri in ["/?replytocom=1", "/x?a=1&replytocom", "/?reply%74ocom[]=2"] {
        assert!(replytocom(uri), "{uri}");
    }
    for uri in ["/replytocom", "/?a=replytocom", "/?replytocomx=1"] {
        assert!(!replytocom(uri), "{uri}");
    }
}

#[test]
fn a_search_the_port_cannot_read_is_left_to_core() {
    let phrases = ["", "it's", "a\\b", "a\"b", "a+b", "100%", "a\nb"];
    for phrase in phrases {
        let set = |s: &mut hyscribe_sdk::test::State| {
            let _ = s.vars.insert("s".into(), phrase.into());
        };
        let host = on("/?s=hello");
        host.state(set);
        // Any phrase's link, so only the phrase itself refuses the page.
        host.state(|s| s.values.insert("get_search_link".into(), "x".into()));
        assert!(page().is_err(), "{phrase:?}");
    }
    let host = on("/?s=hello");
    host.state(|s| s.vars.insert("s".into(), "a b".into()));
    host.state(|s| s.values.insert("get_search_link".into(), "x".into()));
    assert!(matches!(page(), Ok(Page::Search { phrase, .. }) if phrase == "a b"));
    let cases: [(&str, Edit); 5] = [
        ("unread", |s| {
            let _ = s.vars.remove("s");
        }),
        ("archive", |s| {
            let _ = s.conditionals.insert("is_archive".into());
        }),
        ("singular", |s| {
            let _ = s.conditionals.insert("is_singular".into());
        }),
        ("no link", |s| {
            s.values.retain(|k, _| !k.starts_with("get_search_link"))
        }),
        ("home with a query", |s| {
            let home = Value::from("http://x.test/?a=/");
            let _ = s.values.insert("home_url[Text(\"/\")]".into(), home);
        }),
    ];
    for (case, edit) in cases {
        assert!(!answers("/?s=hello", edit), "{case}");
    }
}

/// `wpseo_taxonomy_meta` stored as `value`.
fn taxonomy_meta(value: Value) -> bool {
    answers("/?cat=1", |s| {
        let _ = s.options.insert("wpseo_taxonomy_meta".into(), value);
    })
}

#[test]
fn a_term_with_settings_of_its_own_is_left_to_core() {
    let held = [
        "{\"category\":{\"1\":{\"wpseo_noindex\":\"noindex\"}}}",
        "{\"category\":[1]}",
        "true",
        "{",
    ];
    for json in held {
        assert!(!taxonomy_meta(Value::Json(json.into())), "{json}");
    }
    assert!(!taxonomy_meta(Value::Text("x".into())));
    let others = [
        "{\"category\":{\"7\":{}}}",
        "{\"post_tag\":{\"1\":{}}}",
        "{\"category\":[]}",
        "[]",
    ];
    for json in others {
        assert!(taxonomy_meta(Value::Json(json.into())), "{json}");
    }
}

/// The category's term as `get_term()` answers it, edited by `edit`.
fn with_term(edit: &str) -> bool {
    let json =
        format!("{{\"term_id\":1,\"name\":\"Uncategorized\",\"taxonomy\":\"category\",{edit}}}");
    answers("/?cat=1", move |s| {
        let key = format!("get_term{:?}", [Value::Int(1), Value::from("category")]);
        let _ = s.values.insert(key, Value::Json(json));
    })
}

#[test]
fn a_term_archive_the_port_cannot_read_is_left_to_core() {
    assert!(with_term("\"description\":\"\",\"parent\":0"));
    for edit in [
        "\"description\":\"x\",\"parent\":0",
        "\"description\":\"\",\"parent\":3",
        "\"description\":\"\",\"parent\":0,\"name\":\"\"",
    ] {
        assert!(!with_term(edit), "{edit}");
    }
    let cases: [(&str, Edit); 14] = [
        ("not an object", |s| {
            let _ = s.values.insert("get_queried_object".into(), Value::Null);
        }),
        ("format", |s| {
            let json = "{\"term_id\":1,\"taxonomy\":\"post_format\"}";
            let _ = s
                .values
                .insert("get_queried_object".into(), Value::Json(json.into()));
        }),
        ("unnamed", |s| {
            let _ = s.vars.remove("cat");
        }),
        ("comma", |s| {
            let _ = s.vars.insert("cat".into(), "1,2".into());
        }),
        ("plus", |s| {
            let _ = s.vars.insert("cat".into(), "1+2".into());
        }),
        ("space", |s| {
            let _ = s.vars.insert("category_name".into(), "a b".into());
        }),
        ("excluded", |s| {
            let _ = s.vars.insert("cat".into(), "-1".into());
        }),
        ("no term", |s| {
            let key = format!("get_term{:?}", [Value::Int(1), Value::from("category")]);
            let _ = s.values.insert(key, Value::Null);
        }),
        ("unread term", |s| {
            s.values.retain(|k, _| !k.starts_with("get_term["))
        }),
        ("no link", |s| {
            let key = format!(
                "get_term_link{:?}",
                [Value::Int(1), Value::from("category")]
            );
            let _ = s.values.insert(key, false.into());
        }),
        ("unlinked", |s| {
            s.values.retain(|k, _| !k.starts_with("get_term_link"))
        }),
        ("options", |s| {
            let _ = s.fails.insert("options.get");
        }),
        ("unread queried", |s| {
            let _ = s.values.remove("get_queried_object");
        }),
        ("refused category", |s| {
            let _ = s.refused.insert("is_category".into());
        }),
    ];
    for (case, edit) in cases {
        assert!(!answers("/?cat=1", edit), "{case}");
    }
    assert!(!answers("/?tag=news", |s| {
        let _ = s.refused.insert("is_tag".into());
    }));
    assert!(answers("/?cat=1", |s| {
        let _ = s.vars.remove("cat");
        let _ = s
            .vars
            .insert("category_name".into(), "uncategorized".into());
    }));
}

#[test]
fn the_host_s_escaping_crosses_and_its_failures_are_kept() {
    let host = on("/");
    host.state(|state| {
        state
            .values
            .insert("esc_url[Text(\"x\")]".into(), "y".into())
    });
    let wp = Live::default();
    assert_eq!(wp.esc_url("x"), "y");
    assert_eq!(wp.strip_shortcodes("[x]"), "");
    assert!(wp.failed.into_inner().unwrap().contains("strip_shortcodes"));
}

#[test]
fn removing_core_s_canonical_can_fail() {
    let host = on("/");
    host.state(|state| state.fails.insert("hooks.remove-core"));
    assert!(head_setup(Vec::new()).unwrap_err().contains("remove-core"));
}

#[test]
fn robots_other_than_an_array_of_flags_and_strings_are_left_alone() {
    let host = on("/?p=999");
    for given in [
        Value::Text("x".into()),
        Value::Json("{\"max-snippet\":-1}".into()),
        Value::Json("{".into()),
    ] {
        assert_eq!(robots(vec![given.clone()]).unwrap(), given);
    }
    assert_eq!(robots(Vec::new()).unwrap(), Value::Null);
    drop(host);
}

/// The serialized value activation stores for `key` in the option `option`.
fn activated(option: &str, key: &str) -> String {
    let line = ACTIVATION
        .lines()
        .find(|line| line.starts_with(&format!("+\toption\t{option}\t")))
        .unwrap();
    let field = format!("s:{}:\"{key}\";", key.len());
    let (_, rest) = line.split_once(&field).unwrap();
    let (value, _) = rest.split_once(';').unwrap();
    format!("{value};")
}

#[test]
fn the_settings_followed_are_those_activation_stores() {
    for (option, key, is) in &SETTINGS {
        let expected = match is {
            Is::Text(text) => format!("s:{}:\"{text}\";", text.len()),
            Is::Flag(on) => format!("b:{};", u8::from(*on)),
            Is::Int(n) => format!("i:{n};"),
        };
        assert_eq!(activated(option, key), expected, "{key}");
    }
    let wpseo = activated("wpseo", "version");
    assert_eq!(wpseo, "s:4:\"28.9\";");
    let line = ACTIVATION
        .lines()
        .find(|l| l.contains("\twpseo\t"))
        .unwrap();
    let mut crawl = 0;
    for prefix in CRAWL {
        for (_, rest) in line
            .match_indices(&format!(":\"{prefix}"))
            .map(|(at, _)| line.split_at(at + 2))
        {
            let (key, _) = rest.split_once('"').unwrap();
            assert!(
                ["b:0;", "s:0:\"\";"].contains(&activated("wpseo", key).as_str()),
                "{key}"
            );
            crawl += 1;
        }
    }
    assert_eq!(crawl, 30);
}

/// A host on the home page with the option `name` stored as `value`.
fn with_option(name: &str, value: Value) -> Host<Yoast> {
    let host = on("/");
    host.state(|state| state.options.insert(name.into(), value));
    host
}

#[test]
fn stored_settings_at_their_defaults_are_followed() {
    let json = "{\"separator\":\"sc-dash\",\"forcerewritetitle\":false,\"other\":3,\"post_types-post-maintax\":0}";
    let host = with_option("wpseo_titles", Value::Json(json.into()));
    host.state(|state| {
        let wpseo =
            "{\"remove_shortlinks\":false,\"clean_permalinks_extra_variables\":\"\",\"x\":1}";
        state
            .options
            .insert("wpseo".into(), Value::Json(wpseo.into()));
    });
    assert_eq!(settings(), Ok(()));
    assert_ne!(title(&host), Value::from(""));
}

#[test]
fn other_settings_leave_everything_to_core() {
    let cases = [
        (
            "wpseo_titles",
            Value::Json("{\"separator\":\"sc-pipe\"}".into()),
        ),
        (
            "wpseo_titles",
            Value::Json("{\"forcerewritetitle\":true}".into()),
        ),
        ("wpseo_titles", Value::Json("{\"separator\":false}".into())),
        (
            "wpseo_titles",
            Value::Json("{\"post_types-post-maintax\":1}".into()),
        ),
        (
            "wpseo_titles",
            Value::Json("{\"post_types-post-maintax\":\"0\"}".into()),
        ),
        ("wpseo_social", Value::Json("{\"opengraph\":\"1\"}".into())),
        (
            "wpseo",
            Value::Json("{\"enable_xml_sitemap\":false}".into()),
        ),
        ("wpseo", Value::Json("{\"remove_shortlinks\":true}".into())),
        (
            "wpseo",
            Value::Json("{\"deny_search_crawling\":\"on\"}".into()),
        ),
        ("wpseo", Value::Json("[]".into())),
        ("wpseo_social", Value::Json("{".into())),
        ("wpseo_social", Value::Text("a".into())),
    ];
    for (name, value) in cases {
        let host = with_option(name, value.clone());
        assert!(settings().is_err(), "{name} {value:?}");
        left_alone(&host);
        let enabled = host.filter("wp_sitemaps_enabled", Value::Bool(true), &[]);
        assert_eq!(enabled, Value::Bool(true));
        host.state(|state| state.vars.insert("yoast-sitemap-css".into(), "1".into()));
        host.action("template_redirect", &[]);
        assert_eq!(host.state(|state| state.answer.clone()), None);
    }
    let host = on("/");
    host.state(|state| state.fails.insert("options.get"));
    assert!(settings().unwrap_err().contains("options.get"));
}

#[test]
fn core_s_sitemaps_are_off() {
    let host = on("/");
    let enabled = host.filter("wp_sitemaps_enabled", Value::Bool(true), &[]);
    assert_eq!(enabled, Value::Bool(false));
}

/// The query vars WordPress takes from `path`, by Yoast's rules where it
/// has pretty permalinks and core's for its own sitemaps' paths.
fn vars(state: &str, path: &str) -> Vec<(String, String)> {
    let pair = |k: &str, v: &str| (k.to_string(), v.to_string());
    if let Some(query) = path.strip_prefix("/?") {
        return query
            .split('&')
            .map(|p| p.split_once('=').unwrap())
            .map(|(k, v)| pair(k, v))
            .collect();
    }
    if state != "pretty" {
        return Vec::new();
    }
    if path.starts_with("/wp-sitemap") {
        return vec![pair("sitemap", "index")];
    }
    let file = path.trim_start_matches('/');
    if let Some(name) = file.strip_suffix("sitemap.xsl") {
        return vec![pair("yoast-sitemap-xsl", name.trim_end_matches('-'))];
    }
    let (name, n) = file
        .strip_suffix(".xml")
        .unwrap()
        .split_once("-sitemap")
        .unwrap();
    vec![pair("sitemap", name), pair("sitemap_n", n)]
}

/// The plugin's answer to `path` in `state`, at `now`.
fn answer(state: &str, path: &str, now: i64) -> Option<Answer> {
    let host = on("/");
    host.state(|s| {
        s.vars.extend(vars(state, path));
        s.values.insert("REQUEST_URI".into(), path.into());
        s.now = now;
        for to in [
            "/sitemap_index.xml",
            "/post-sitemap.xml",
            "/page-sitemap.xml",
        ] {
            let key = format!("home_url{:?}", [Value::from(to)]);
            s.values.insert(key, format!("{HOME}{to}").into());
        }
        let golden = WIRING.lines().map(fields);
        for to in golden.filter_map(|f| f[5].strip_prefix(HOME).map(String::from)) {
            let key = format!("home_url{:?}", [Value::from(to.as_str())]);
            s.values.insert(key, format!("{HOME}{to}").into());
        }
    });
    host.action("template_redirect", &[]);
    host.state(|state| state.answer.clone())
}

#[test]
fn the_sitemaps_routes_are_php_s() {
    let mut checked = 0;
    for f in WIRING.lines().map(fields) {
        let got = answer(&f[0], &f[1], 0);
        let expected = match (f[2].as_str(), f[6].as_str()) {
            ("301", "Yoast SEO") => Some(Answer::Redirect(f[5].clone(), 301, f[6].clone())),
            ("301", _) => None,
            (status, _) => {
                let html = vec![("Content-Type".to_string(), f[3].clone())];
                Some(Answer::Sent(
                    status.parse().unwrap(),
                    html,
                    f[7].clone().into_bytes(),
                ))
            }
        };
        assert_eq!(got, expected, "{} {}", f[0], f[1]);
        checked += 1;
    }
    assert_eq!(checked, 28);
}

#[test]
fn the_stylesheet_and_page_number_redirects_are_php_s() {
    let mut checked = 0;
    for f in SITEMAPS.lines().map(fields) {
        let got = match f[1].as_str() {
            "/?yoast-sitemap-css=1" | "/main-sitemap.css" => {
                answer(&f[0], "/?yoast-sitemap-css=1", f[9].parse().unwrap())
            }
            "/?yoast-sitemap-xsl=main" | "/main-sitemap.xsl" => {
                answer(&f[0], "/?yoast-sitemap-xsl=main", 0)
            }
            "/?sitemap=post&sitemap_n=1" | "/post-sitemap1.xml" => {
                answer(&f[0], "/?sitemap=post&sitemap_n=1", 0)
            }
            _ => continue,
        };
        let expected = match f[2].as_str() {
            "301" => Answer::Redirect(f[5].clone(), 301, "Yoast SEO".into()),
            status => {
                let names = [
                    "Content-Type",
                    "X-Robots-Tag",
                    "",
                    "Pragma",
                    "Cache-Control",
                    "Expires",
                ];
                let mut headers: Vec<(String, String)> = names
                    .iter()
                    .zip(&f[3..9])
                    .filter(|(name, value)| !name.is_empty() && !value.is_empty())
                    .map(|(name, value)| (name.to_string(), value.clone()))
                    .collect();
                headers.sort();
                let Some(Answer::Sent(status_got, mut got, body)) = got.clone() else {
                    panic!("{}", f[1])
                };
                got.sort();
                assert_eq!(
                    (status_got, got, body),
                    (
                        status.parse().unwrap(),
                        headers.clone(),
                        f[10].clone().into_bytes()
                    )
                );
                checked += 1;
                continue;
            }
        };
        assert_eq!(got, Some(expected), "{}", f[1]);
        checked += 1;
    }
    assert_eq!(checked, 6);
}

#[test]
fn a_sitemap_the_port_cannot_build_answers_501() {
    let html = vec![(
        "Content-Type".to_string(),
        "text/html; charset=UTF-8".to_string(),
    )];
    for path in [
        "/?sitemap=post",
        "/?sitemap=post&sitemap_n=2",
        "/?sitemap=1&sitemap_n=",
    ] {
        assert_eq!(
            answer("plain", path, 0),
            Some(Answer::Sent(501, html.clone(), Vec::new())),
            "{path}"
        );
    }
    for path in [
        "/?sitemap=0",
        "/?sitemap=",
        "/?yoast-sitemap-css=0",
        "/?yoast-sitemap-xsl=0",
    ] {
        assert_eq!(answer("plain", path, 0), None, "{path}");
    }
}

#[test]
fn a_route_stops_at_a_call_that_fails() {
    let cases: [(&str, &str, Option<&'static str>); 9] = [
        ("/?yoast-sitemap-css=1", "clock.time", None),
        ("/?yoast-sitemap-css=1", "rewrite.respond", None),
        ("/?yoast-sitemap-xsl=main", "rewrite.respond", None),
        ("/?sitemap=post", "rewrite.respond", None),
        ("/?sitemap=post&sitemap_n=1", "rewrite.redirect", None),
        ("/wp-sitemap.xml", "rewrite.redirect", None),
        ("/?sitemap=x&sitemap_n=1", "", Some("home_url")),
        ("/wp-sitemap-users-9.xml", "", Some("home_url")),
        ("/x", "", Some("REQUEST_URI")),
    ];
    for (path, fails, unserved) in cases {
        let host = on("/");
        host.state(|s| {
            s.vars.extend(vars("plain", path));
            s.values.insert("REQUEST_URI".into(), path.into());
            s.values
                .insert("home_url[Text(\"/post-sitemap.xml\")]".into(), "x".into());
            s.values
                .insert("home_url[Text(\"/sitemap_index.xml\")]".into(), "x".into());
            if !fails.is_empty() {
                s.fails.insert(fails);
            }
            if unserved == Some("REQUEST_URI") {
                s.values.remove("REQUEST_URI");
            }
        });
        assert!(sitemaps(Vec::new()).is_err(), "{path} {fails}");
    }
    let host = on("/");
    host.state(|s| {
        s.vars.insert("yoast-sitemap-css".into(), "1".into());
        s.now = -1;
    });
    assert!(sitemaps(Vec::new()).unwrap_err().contains("-1"));
}

/// The keys of the host's answers for `prefix`.
fn keys(path: &str, prefix: &str) -> Vec<String> {
    let host = on(path);
    let held = host.state(|state| state.values.keys().cloned().collect::<Vec<_>>());
    held.into_iter()
        .filter(|key| key.starts_with(prefix))
        .collect()
}

#[test]
fn a_post_or_author_the_host_does_not_answer_is_left_to_core() {
    let calls = [
        ("/?author=1", "get_the_author_meta["),
        ("/?author=1", "wp_hash["),
        ("/?author=1", "get_avatar_url["),
        ("/?author=1", "get_author_posts_url["),
        ("/?author=1", "count_user_posts["),
        ("/?author=1", "get_user_meta["),
        ("/?p=1", "get_post_field[Text(\"comment_status\"), Int(1)"),
        ("/?p=1", "get_post_field[Text(\"comment_count\"), Int(1)"),
        ("/?p=1", "get_the_terms[Int(1)"),
    ];
    for (path, prefix) in calls {
        let held = keys(path, prefix);
        assert!(!held.is_empty(), "{prefix}");
        for key in held {
            assert!(!answers(path, |s| drop(s.values.remove(&key))), "{key}");
        }
    }
}

/// The host's answer for `name` with `args` set to `value` on `path`.
fn answering(path: &str, name: &str, args: &[Value], value: Value) -> bool {
    let (name, args, value) = (name.to_string(), args.to_vec(), value);
    answers(path, move |s| give(s, &name, &args, value))
}

#[test]
fn an_author_the_port_cannot_answer_for_is_left_to_core() {
    let one = Value::Int(1);
    let meta = |name: &str| [Value::from(name), Value::Int(1)];
    assert!(!answering(
        "/?author=1",
        "get_the_author_meta",
        &meta("user_login"),
        "".into()
    ));
    for size in [96, 500] {
        let args = [one.clone(), Value::Json(format!("{{\"size\":{size}}}"))];
        assert!(
            !answering("/?author=1", "get_avatar_url", &args, "".into()),
            "{size}"
        );
    }
    let posts = [
        one.clone(),
        Value::Json("[\"post\"]".into()),
        Value::Bool(true),
    ];
    assert!(!answering(
        "/?author=1",
        "count_user_posts",
        &posts,
        "0".into()
    ));
    for name in USER_META {
        let args = [one.clone(), name.into(), Value::Bool(true)];
        assert!(
            !answering("/?author=1", "get_user_meta", &args, "on".into()),
            "{name}"
        );
        assert!(
            !answering("/?author=1", "get_user_meta", &args, false.into()),
            "{name}"
        );
    }
    let cases: [(&str, Edit); 5] = [
        ("unqueried", |s| {
            drop(s.values.remove("get_queried_object_id"))
        }),
        ("avatars off", |s| {
            let _ = s.options.insert("show_avatars".into(), "".into());
        }),
        ("avatars unset", |s| drop(s.options.remove("show_avatars"))),
        ("refused author", |s| {
            let _ = s.refused.insert("is_author".into());
        }),
        ("not an author", |s| {
            let _ = s.conditionals.remove("is_author");
        }),
    ];
    for (case, edit) in cases {
        assert!(!answers("/?author=1", edit), "{case}");
    }
}

#[test]
fn a_post_the_port_cannot_answer_for_is_left_to_core() {
    let terms = [Value::Int(1), Value::from("category")];
    for value in [Value::Json("{}".into()), Value::from("x")] {
        assert!(
            !answering("/?p=1", "get_the_terms", &terms, value.clone()),
            "{value:?}"
        );
    }
    assert!(!answers("/?p=1", |s| s.posts[0].post_type = "attachment".into()));
    assert!(!answers("/?p=1", |s| s.posts[0].title = String::new()));
    let host = on("/?p=1");
    host.state(|s| {
        give(
            s,
            "get_post_field",
            &[Value::from("comment_count"), Value::Int(1)],
            "".into(),
        )
    });
    let Ok(Page::Single(post)) = page() else {
        panic!()
    };
    assert_eq!((post.comment_count, post.comments_open), (0, true));
}

#[test]
fn urls_in_the_attribute_context_keep_their_ampersands_and_quotes() {
    let host = on("/");
    host.state(|state| {
        let key = |url: &str| format!("esc_url{:?}", [Value::from(url)]);
        state
            .values
            .insert(key("http://x.test/?a&b"), "http://x.test/?a&#038;b".into());
        state
            .values
            .insert(key("http://x.test/'"), "http://x.test/&#039;".into());
    });
    let wp = Live::default();
    assert_eq!(wp.esc_url("http://x.test/?a&b"), "http://x.test/?a&b");
    assert_eq!(wp.esc_url("http://x.test/'"), "http://x.test/'");
    assert!(wp.failed.borrow().is_none());
    for url in ["http://x.test/?a&b;c", "http://x.test/';"] {
        assert_eq!(wp.esc_url(url), "");
    }
    assert!(wp.failed.into_inner().unwrap().contains("attribute"));
    let wp = Live::default();
    assert_eq!(wp.esc_url("http://x.test/;"), "");
    assert!(!wp.failed.into_inner().unwrap().contains("attribute"));
}

#[test]
fn the_login_is_printed_only_as_its_hash() {
    for path in ["/?p=1", "/?author=1"] {
        let host = on(path);
        host.state(|state| {
            let login = [Value::from("user_login"), Value::Int(1)];
            give(state, "get_the_author_meta", &login, "secret-login".into());
            give(state, "wp_hash", &["secret-login1".into()], "c0ffee".into());
        });
        let head = host.action("wp_head", &[]);
        assert!(head.contains("#\\/schema\\/person\\/c0ffee"), "{path}");
        let robots = host.filter("wp_robots", Value::Json("[]".into()), &[]);
        let answers = format!("{head}{:?}{robots:?}", title(&host));
        assert!(!answers.contains("secret-login"), "{path}");
    }
}

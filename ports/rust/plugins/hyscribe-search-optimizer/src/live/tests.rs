// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on the SDK's test host against PHP's heads of
//! `reference/golden.sh`, and the pages and settings it leaves to core.

use std::cell::RefCell;
use std::collections::BTreeMap;

use hyscribe_sdk::Plugin;
use hyscribe_sdk::test::{Hook, Host, State};

use super::*;
use crate::SearchOptimizer;
use crate::head::tests::{TestWp, contexts, page as golden_page, site as golden_site, unescape};

const HEADS: &str = include_str!("../../tests/golden/head.tsv");
const OPTIONS: &str = include_str!("../../tests/golden/aioseo_options.json");
const DYNAMIC: &str = include_str!("../../tests/golden/aioseo_options_dynamic.json");
const MANIFEST: &str = include_str!("../../hyscribe.ext.toml");
const ATTACHED: &str = include_str!("../../tests/golden/attached.tsv");

type Context = BTreeMap<String, String>;

/// The head's calls with [`TestWp`]'s answers, keyed as the test host keys
/// the answers it gives.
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
        let answer = TestWp.strip_all_tags(text, remove_breaks);
        self.keep("wp_strip_all_tags", &args, answer)
    }

    fn strip_shortcodes(&self, text: &str) -> String {
        let answer = TestWp.strip_shortcodes(text);
        self.keep("strip_shortcodes", &[Value::from(text)], answer)
    }
}

/// A host's answer for `name` with `args`.
fn give(state: &mut State, name: &str, args: &[Value], value: Value) {
    state.values.insert(format!("{name}{args:?}"), value);
}

/// The id of the term `key` of a context.
fn term_id(key: &str) -> i64 {
    if key == "news" { 2 } else { 1 }
}

/// What the host answers for the post `id` of a context.
fn answer_post(state: &mut State, c: &Context, id: i64) {
    let field = |name: &str| c[&format!("post.{id}.{name}")].clone();
    let page = field("type") == "page";
    state.posts.push(hyscribe_sdk::query::Post {
        id: u64::try_from(id).unwrap(),
        post_type: field("type"),
        status: "publish".into(),
        author: 1,
        title: field("shown_title"),
        content: field("content"),
        excerpt: field("excerpt"),
        date_gmt: field("date_gmt"),
        modified_gmt: field("modified_gmt"),
        ..Default::default()
    });
    let at = [Value::Int(id)];
    give(state, "get_permalink", &at, field("permalink").into());
    let args = [Value::from("comment_count"), Value::Int(id)];
    give(
        state,
        "get_post_field",
        &args,
        field("comment_count").into(),
    );
    for taxonomy in ["category", "post_tag", "post_format"] {
        let names = field(taxonomy);
        let terms: Vec<String> = names
            .split(',')
            .filter(|name| !name.is_empty())
            .map(|name| {
                let key = if taxonomy == "post_tag" { "news" } else { "1" };
                let name = hyscribe_sdk::json::string(name);
                format!("{{\"name\":{name},\"term_id\":{}}}", term_id(key))
            })
            .collect();
        let terms = match terms.is_empty() || page {
            true => Value::Bool(false),
            false => Value::Json(format!("[{}]", terms.join(","))),
        };
        give(
            state,
            "get_the_terms",
            &[at[0].clone(), taxonomy.into()],
            terms,
        );
    }
}

/// What the host answers for the user 1 of a context.
fn answer_user(state: &mut State, c: &Context) {
    let meta = |state: &mut State, name: &str, value: &str| {
        give(
            state,
            "get_the_author_meta",
            &[name.into(), Value::Int(1)],
            value.into(),
        );
    };
    meta(state, "display_name", &c["user.1.display_name"]);
    meta(state, "description", &c["user.1.description"]);
    meta(state, "user_registered", &c["user.1.registered"]);
    let args = [Value::Int(1), Value::Json("{\"size\":96}".into())];
    give(
        state,
        "get_avatar_url",
        &args,
        c["user.1.avatar96"].as_str().into(),
    );
    let archive = c["user.1.archive"].as_str().into();
    give(state, "get_author_posts_url", &[Value::Int(1)], archive);
}

/// What the host answers for the term `key` of a context.
fn answer_term(state: &mut State, c: &Context, key: &str) {
    let field = |name: &str| c[&format!("term.{key}.{name}")].clone();
    let id = term_id(key);
    let args = [Value::Int(id), Value::from(field("taxonomy"))];
    give(state, "get_term_link", &args, field("link").into());
    let json = format!(
        "{{\"name\":{},\"count\":{},\"parent\":{},\"description\":{}}}",
        hyscribe_sdk::json::string(&field("name")),
        field("count"),
        field("parent"),
        hyscribe_sdk::json::string(&field("description")),
    );
    give(state, "get_term", &args, Value::Json(json));
    let queried = format!(
        "{{\"term_id\":{id},\"taxonomy\":\"{}\"}}",
        field("taxonomy")
    );
    state
        .values
        .insert("get_queried_object".into(), Value::Json(queried));
}

/// The conditional tags true on the page at `path`.
fn tags(path: &str) -> &'static [&'static str] {
    let path = path.trim_end_matches('/');
    match path {
        "" => &["is_front_page", "is_home"],
        "/?p=1" | "/hello-world" => &["is_singular", "is_single"],
        "/?page_id=2" | "/sample-page" => &["is_singular", "is_page"],
        "/?cat=1" | "/category/uncategorized" => &["is_archive", "is_category"],
        "/?tag=news" | "/tag/news" => &["is_archive", "is_tag"],
        "/?author=1" | "/author/admin" => &["is_archive", "is_author"],
        search if search.starts_with("/?s=") => &["is_search"],
        _ => &["is_404"],
    }
}

/// A host on the page `path` of the site in `state`, answering what PHP did.
fn on(state: &str, path: &str) -> Host<SearchOptimizer> {
    let c = &contexts()[state];
    let structure = if state == "pretty" {
        "/%postname%/"
    } else {
        ""
    };
    let (page, urls) = golden_page(c, path, structure);
    let site = golden_site(c);
    let recorder = Recorder::default();
    let _ = head::head(&site, &page, &urls, &recorder);
    let host = Host::<SearchOptimizer>::new();
    host.init().unwrap();
    host.state(|s| {
        s.values.extend(recorder.0.into_inner());
        s.prefix = "wp_".into();
        s.options
            .insert("blogname".into(), site.name.as_str().into());
        s.options
            .insert("blogdescription".into(), site.description.as_str().into());
        if !structure.is_empty() {
            s.options
                .insert("permalink_structure".into(), structure.into());
        }
        s.conditionals
            .extend(tags(path).iter().map(|tag| tag.to_string()));
        give(s, "home_url", &["/".into()], site.url.as_str().into());
        s.values.insert("get_locale".into(), "en_US".into());
        s.values.insert("REQUEST_URI".into(), path.into());
        for id in [1, 2] {
            answer_post(s, c, id);
        }
        answer_user(s, c);
        answer_term(s, c, if path.contains("news") { "news" } else { "1" });
        let queried = match path.trim_end_matches('/') {
            "/?page_id=2" | "/sample-page" => 2,
            _ => 1,
        };
        s.values
            .insert("get_queried_object_id".into(), Value::Int(queried));
        if let Some(phrase) = path.strip_prefix("/?s=") {
            s.vars.insert("s".into(), phrase.into());
            let link = c["search.hello.link"].replace("hello", phrase);
            give(s, "get_search_link", &[phrase.into()], link.into());
        }
        s.found.posts = s.posts.iter().take(1).cloned().collect();
        if !tags(path).contains(&"is_front_page") {
            s.found.posts.clear();
        }
    });
    host
}

fn fields(line: &str) -> Vec<String> {
    line.split('\t').map(unescape).collect()
}

fn title(host: &Host<SearchOptimizer>) -> Value {
    host.filter("pre_get_document_title", "".into(), &[])
}

fn canonical_removed(host: &Host<SearchOptimizer>) -> bool {
    let key = ("wp_head".to_string(), "rel_canonical".to_string(), 10);
    host.state(|state| state.core_removed.contains(&key))
}

fn robots(host: &Host<SearchOptimizer>) -> Value {
    let core = Value::Json("{\"max-image-preview\":\"large\"}".into());
    host.filter("wp_robots", core, &[])
}

/// A page the plugin leaves to core: nothing printed or taken off, the
/// title and robots as given.
fn left_alone(host: &Host<SearchOptimizer>, case: &str) {
    assert_eq!(host.action("wp_head", &[]), "", "{case}");
    assert!(!canonical_removed(host), "{case}");
    assert_eq!(title(host), Value::from(""), "{case}");
    let core = Value::Json("{\"max-image-preview\":\"large\"}".into());
    assert_eq!(robots(host), core, "{case}");
}

#[test]
fn init_adds_the_head_s_hooks() {
    let host = Host::<SearchOptimizer>::new();
    host.init().unwrap();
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
        hook("pre_get_document_title", Callback::Title, 99999, false),
        hook("wp_robots", Callback::Robots, i32::MAX, false),
    ];
    host.state(|state| assert_eq!(state.hooks(), expected));
}

#[test]
fn init_stops_at_a_refused_registration() {
    let host = Host::<SearchOptimizer>::new();
    host.state(|state| state.fails.insert("hooks.add"));
    assert!(host.init().unwrap_err().contains("hooks.add"));
}

#[test]
fn the_live_head_is_php_s_where_the_sdk_lets_it_read_the_page() {
    let mut checked = 0;
    for line in HEADS.lines() {
        let f = fields(line);
        let case = format!("{} {}", f[0], f[1]);
        let host = on(&f[0], &f[1]);
        assert_eq!(host.action("wp_head", &[]), f[5], "{case}");
        assert!(canonical_removed(&host), "{case}");
        match (title(&host), tags(&f[1]) == ["is_404"]) {
            (Value::Text(text), false) => {
                assert_eq!(format!("<title>{text}</title>"), f[4], "{case}");
            }
            (other, not_found) => assert!(not_found && other == Value::from(""), "{case}"),
        }
        assert_eq!(robots(&host), Value::Json("[]".into()), "{case}");
        checked += 1;
    }
    assert_eq!(checked, 27);
}

#[test]
fn the_registration_date_an_author_s_page_shows_is_asked_for() {
    let host = on("default", "/?author=1");
    let head = host.action("wp_head", &[]);
    assert!(head.contains("\"dateCreated\""), "{head}");
    let (_, users) = MANIFEST.split_once("\n[users]\n").unwrap();
    let (users, _) = users.split_once("\n[").unwrap();
    for grant in ["profiles = true", "logins = true"] {
        assert!(users.lines().any(|line| line == grant), "{users}");
    }
}

/// 5.0.7's `auto` image source shows a post's attached image on the post's
/// own page, which the port leaves to core; the home page and the `default`
/// source show none, and the port serves them without asking.
#[test]
fn an_attached_image_is_left_to_core_where_php_shows_it() {
    let mut checked = 0;
    for line in ATTACHED.lines() {
        let f = fields(line);
        let case = format!("{} {}", f[0], f[1]);
        let shown = f[0] == "attached" && f[1] == "/?p=1";
        assert_eq!(f[5].contains("og:image"), shown, "{case}");
        let host = on(&f[0], &f[1]);
        if shown {
            host.state(rows);
            left_alone(&host, &case);
        } else {
            if f[0] == "attached-default" {
                host.state(default_sources);
            }
            assert_eq!(host.action("wp_head", &[]), f[5], "{case}");
            assert!(!asked_for_attachments(&host), "{case}");
        }
        checked += 1;
    }
    assert_eq!(checked, 4);
}

#[test]
fn the_auto_source_asks_for_a_post_s_image_attachments() {
    let host = on("default", "/?p=1");
    host.action("wp_head", &[]);
    let statement = host.state(|state| format!("{:?}", state.statements[0]));
    for part in [
        "SELECT ID FROM wp_posts WHERE post_parent = %d AND post_type = 'attachment' AND post_status = 'inherit' AND post_mime_type LIKE 'image/%%' LIMIT 1",
        "(Int, 1, 0.0, \"\")",
    ] {
        assert!(statement.contains(part), "{statement}");
    }
}

/// A change to the test host's site.
type Edit = fn(&mut State);

fn set(state: &mut State, name: &str, value: Value) {
    state.options.insert(name.into(), value);
}

fn stored(state: &mut State, name: &str, json: &str) {
    set(state, name, Value::Text(json.into()));
}

/// The image sources of posts as versions before 5.0.7 stored them.
fn default_sources(state: &mut State) {
    let general = "{\"general\":{\"defaultImageSourcePosts\":\"default\"}}";
    let json = format!("{{\"social\":{{\"facebook\":{general},\"twitter\":{general}}}}}");
    stored(state, "aioseo_options", &json);
}

/// A row for each of the next statements.
fn rows(state: &mut State) {
    let answer = (
        "".into(),
        vec!["ID".into()],
        vec![vec![Some(b"5".to_vec())]],
        0,
        0,
        None,
    );
    (0..8).for_each(|_| state.answers.push_back(Ok(answer.clone())));
}

/// Whether the plugin asked for a post's attachments.
fn asked_for_attachments(host: &Host<SearchOptimizer>) -> bool {
    host.state(|state| format!("{:?}", state.statements).contains("post_parent"))
}

#[test]
fn settings_that_are_not_the_defaults_are_left_to_core() {
    let edits: Vec<(&str, Edit)> = vec![
        ("array of ints", |s| set(s, "aioseo_options", Value::Int(1))),
        ("not json", |s| stored(s, "aioseo_options", "not json")),
        ("not a map", |s| stored(s, "aioseo_options", "[1]")),
        ("text", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"searchAppearance\":{\"global\":{\"siteTitle\":\"x\"}}}",
            )
        }),
        ("flag", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"breadcrumbs\":{\"homepageLink\":false}}",
            )
        }),
        ("blank", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"searchAppearance\":{\"global\":{\"keywords\":\"x\"}}}",
            )
        }),
        ("number", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"searchAppearance\":{\"advanced\":{\"globalRobotsMeta\":{\"maxSnippet\":5}}}}",
            )
        }),
        ("type", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"breadcrumbs\":{\"homepageLink\":\"yes\"}}",
            )
        }),
        ("verification", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"webmasterTools\":{\"google\":\"abc\"}}",
            )
        }),
        ("robots", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"searchAppearance\":{\"advanced\":{\"globalRobotsMeta\":{\"noindex\":true}}}}",
            )
        }),
        ("dynamic", |s| {
            stored(
                s,
                "aioseo_options_dynamic",
                "{\"searchAppearance\":{\"postTypes\":{\"post\":{\"show\":false}}}}",
            )
        }),
        ("dynamic robots", |s| {
            stored(
                s,
                "aioseo_options_dynamic",
                "{\"searchAppearance\":{\"taxonomies\":{\"category\":{\"advanced\":{\"robotsMeta\":{\"noindex\":true}}}}}}",
            )
        }),
        ("private", |s| set(s, "blog_public", "0".into())),
        ("static front", |s| set(s, "show_on_front", "page".into())),
        ("zone", |s| set(s, "timezone_string", "Asia/Kolkata".into())),
        ("offset", |s| set(s, "gmt_offset", "5".into())),
        ("avatars", |s| set(s, "show_avatars", "0".into())),
        ("icon", |s| set(s, "site_icon", "5".into())),
        ("logo", |s| set(s, "site_logo", "5".into())),
        ("sticky", |s| {
            set(s, "sticky_posts", "a:1:{i:0;i:1;}".into())
        }),
        ("locale", |s| {
            ignore(s.values.insert("get_locale".into(), "fr_FR".into()))
        }),
        ("custom logo", |s| {
            ignore(s.conditionals.insert("current_theme_supports".into()))
        }),
        ("option", |s| set(s, "permalink_structure", Value::Int(1))),
        ("no locale", |s| ignore(s.values.remove("get_locale"))),
        ("custom logo unread", |s| {
            s.conditionals.insert("current_theme_supports".into());
            s.refused.insert("current_theme_supports".into());
        }),
        ("sticky object", |s| {
            set(s, "sticky_posts", Value::Json("{\"a\":1}".into()))
        }),
        ("dynamic not an array", |s| {
            set(s, "aioseo_options_dynamic", Value::Int(1))
        }),
        ("public option", |s| set(s, "blog_public", Value::Int(1))),
        ("name option", |s| set(s, "blogname", Value::Int(1))),
        ("tagline option", |s| {
            set(s, "blogdescription", Value::Int(1))
        }),
        ("dynamic title", |s| {
            let json = "{\"searchAppearance\":{\"postTypes\":{\"post\":{\"title\":\"x\"}}}}";
            stored(s, "aioseo_options_dynamic", json)
        }),
        ("dynamic description", |s| {
            let json =
                "{\"searchAppearance\":{\"postTypes\":{\"post\":{\"metaDescription\":\"x\"}}}}";
            stored(s, "aioseo_options_dynamic", json)
        }),
        ("dynamic default", |s| {
            let json = "{\"searchAppearance\":{\"postTypes\":{\"post\":{\"advanced\":{\"robotsMeta\":{\"default\":false}}}}}}";
            stored(s, "aioseo_options_dynamic", json)
        }),
        ("dynamic custom fields", |s| {
            let json =
                "{\"searchAppearance\":{\"postTypes\":{\"page\":{\"customFields\":\"photo\"}}}}";
            stored(s, "aioseo_options_dynamic", json)
        }),
        ("image source", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"social\":{\"twitter\":{\"general\":{\"defaultImageSourcePosts\":\"featured\"}}}}",
            )
        }),
        ("image source type", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"social\":{\"facebook\":{\"general\":{\"defaultImageSourcePosts\":1}}}}",
            )
        }),
        ("custom field image", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"social\":{\"facebook\":{\"general\":{\"customFieldImagePosts\":\"photo\"}}}}",
            )
        }),
        ("x home image", |s| {
            stored(
                s,
                "aioseo_options",
                "{\"social\":{\"twitter\":{\"homePage\":{\"image\":\"x.png\"}}}}",
            )
        }),
    ];
    for (case, edit) in edits {
        let host = on("default", "/");
        host.state(edit);
        left_alone(&host, case);
    }
}

#[test]
fn settings_at_their_defaults_are_served() {
    let edits: [Edit; 5] = [
        default_sources,
        |s| set(s, "sticky_posts", Value::Json("[]".into())),
        |s| {
            s.conditionals.insert("current_theme_supports".into());
            set(s, "site_logo", "0".into());
        },
        |s| {
            s.conditionals.insert("current_theme_supports".into());
            set(s, "site_logo", "".into());
        },
        |s| {
            let json =
                "{\"searchAppearance\":{\"advanced\":{\"globalRobotsMeta\":{\"maxSnippet\":-1}}}}";
            stored(s, "aioseo_options", json)
        },
    ];
    for edit in edits {
        let host = on("default", "/");
        host.state(edit);
        assert!(host.action("wp_head", &[]).contains("All in One SEO"));
    }
}

#[test]
fn a_page_the_port_cannot_answer_is_left_to_core() {
    let edits: Vec<(&str, &str, Edit)> = vec![
        ("refused 404", "/", |s| {
            ignore(s.refused.insert("is_404".into()))
        }),
        ("paged", "/", |s| {
            ignore(s.conditionals.insert("is_paged".into()))
        }),
        ("refused paged", "/", |s| {
            ignore(s.refused.insert("is_paged".into()))
        }),
        ("refused search", "/", |s| {
            ignore(s.refused.insert("is_search".into()))
        }),
        ("refused home", "/", |s| {
            ignore(s.refused.insert("is_home".into()))
        }),
        ("refused front", "/", |s| {
            ignore(s.refused.insert("is_front_page".into()))
        }),
        ("posts page", "/", |s| {
            ignore(s.conditionals.remove("is_front_page"))
        }),
        ("refused singular", "/?p=1", |s| {
            ignore(s.refused.insert("is_singular".into()))
        }),
        ("refused category", "/", |s| {
            s.conditionals.remove("is_home");
            s.refused.insert("is_category".into());
        }),
        ("refused tag", "/", |s| {
            s.conditionals.remove("is_home");
            s.refused.insert("is_tag".into());
        }),
        ("refused author", "/", |s| {
            s.conditionals.remove("is_home");
            s.refused.insert("is_author".into());
        }),
        ("other page", "/", |s| s.conditionals.clear()),
        ("odd home request", "/", |s| {
            ignore(s.values.insert("REQUEST_URI".into(), "/?a=b".into()))
        }),
        ("odd term request", "/?cat=1", |s| {
            ignore(s.values.insert("REQUEST_URI".into(), "/?a=b".into()))
        }),
        ("no request", "/?p=1", |s| {
            ignore(s.values.remove("REQUEST_URI"))
        }),
        ("odd query", "/?p=1", |s| {
            ignore(s.values.insert("REQUEST_URI".into(), "/?a=b".into()))
        }),
        ("strip", "/?p=1", |s| {
            s.values.retain(|k, _| !k.starts_with("wp_strip_all_tags"))
        }),
        ("shortcodes", "/?page_id=2", |s| {
            s.values.retain(|k, _| !k.starts_with("strip_shortcodes"))
        }),
        ("no post", "/?p=1", |s| s.posts.clear()),
        ("post type", "/?p=1", |s| {
            s.posts[0].post_type = "book".into()
        }),
        ("protected", "/?p=1", |s| s.found.total = 1),
        ("draft", "/?p=1", |s| s.posts[0].status = "draft".into()),
        ("child", "/?p=1", |s| s.posts[0].parent = 5),
        ("title", "/?p=1", |s| {
            s.posts[0].title = "Hello, World's".into()
        }),
        ("image", "/?p=1", |s| {
            s.posts[0].content = "<img src=x>".into()
        }),
        ("thumbnail", "/?p=1", |s| {
            let key = (ObjectKind::Post, 1, "_thumbnail_id".to_string());
            s.meta.insert(key, vec![Value::Text("5".into())]);
        }),
        ("row", "/?p=1", |s| {
            default_sources(s);
            let answer = (
                "".into(),
                vec!["post_id".into()],
                vec![vec![Some(b"1".to_vec())]],
                0,
                0,
                None,
            );
            (0..8).for_each(|_| s.answers.push_back(Ok(answer.clone())));
        }),
        ("table", "/?p=1", |s| {
            default_sources(s);
            let answer = (
                "".into(),
                Vec::new(),
                Vec::new(),
                0,
                0,
                Some("no table".into()),
            );
            (0..8).for_each(|_| s.answers.push_back(Ok(answer.clone())));
        }),
        ("attached image", "/?p=1", rows),
        ("attachments unread", "/?page_id=2", |s| {
            let answer = (
                "".into(),
                Vec::new(),
                Vec::new(),
                0,
                0,
                Some("denied".into()),
            );
            (0..8).for_each(|_| s.answers.push_back(Ok(answer.clone())));
        }),
        ("no permalink", "/?p=1", |s| {
            ignore(
                s.values
                    .insert("get_permalink[Int(1)]".into(), Value::Bool(false)),
            )
        }),
        ("term name", "/?p=1", |s| {
            ignore(s.values.insert(
                "get_the_terms[Int(1), Text(\"category\")]".into(),
                Value::Json("[{\"name\":\"A&B\",\"term_id\":1}]".into()),
            ))
        }),
        ("terms", "/?p=1", |s| {
            ignore(s.values.insert(
                "get_the_terms[Int(1), Text(\"category\")]".into(),
                Value::Text("x".into()),
            ))
        }),
        ("terms object", "/?p=1", |s| {
            ignore(s.values.insert(
                "get_the_terms[Int(1), Text(\"post_tag\")]".into(),
                Value::Json("{}".into()),
            ))
        }),
        ("author name", "/?p=1", |s| {
            ignore(s.values.insert(
                "get_the_author_meta[Text(\"display_name\"), Int(1)]".into(),
                "A&B".into(),
            ))
        }),
        ("avatar", "/?author=1", |s| {
            ignore(s.values.insert(
                "get_avatar_url[Int(1), Json(\"{\\\"size\\\":96}\")]".into(),
                "".into(),
            ))
        }),
    ];
    for (case, path, edit) in edits {
        let host = on("default", path);
        host.state(edit);
        left_alone(&host, case);
    }
}

#[test]
fn a_search_term_or_archive_it_cannot_serve_is_left_to_core() {
    let edits: Vec<(&str, &str, Edit)> = vec![
        ("quote", "/?s=hello", |s| {
            ignore(s.vars.insert("s".into(), "a'b".into()))
        }),
        ("empty", "/?s=hello", |s| ignore(s.vars.remove("s"))),
        ("title", "/?s=hello", |s| {
            ignore(s.vars.insert("s".into(), "a-b".into()))
        }),
        ("other taxonomy", "/?cat=1", |s| {
            ignore(s.values.insert(
                "get_queried_object".into(),
                Value::Json("{\"term_id\":1,\"taxonomy\":\"post_format\"}".into()),
            ))
        }),
        ("no object", "/?cat=1", |s| {
            ignore(s.values.insert("get_queried_object".into(), Value::Null))
        }),
        ("empty category", "/?cat=1", |s| {
            ignore(s.values.insert("get_term[Int(1), Text(\"category\")]".into(), Value::Json("{\"name\":\"Uncategorized\",\"count\":0,\"parent\":0,\"description\":\"\"}".into())))
        }),
        ("parent", "/?cat=1", |s| {
            ignore(s.values.insert("get_term[Int(1), Text(\"category\")]".into(), Value::Json("{\"name\":\"Uncategorized\",\"count\":1,\"parent\":3,\"description\":\"\"}".into())))
        }),
        ("described", "/?tag=news", |s| {
            ignore(s.values.insert(
                "get_term[Int(2), Text(\"post_tag\")]".into(),
                Value::Json(
                    "{\"name\":\"News\",\"count\":0,\"parent\":0,\"description\":\"x\"}".into(),
                ),
            ))
        }),
        ("no link", "/?tag=news", |s| {
            ignore(s.values.insert(
                "get_term_link[Int(2), Text(\"post_tag\")]".into(),
                Value::Bool(false),
            ))
        }),
    ];
    for (case, path, edit) in edits {
        let host = on("default", path);
        host.state(edit);
        left_alone(&host, case);
    }
}

#[test]
fn the_home_page_follows_the_first_post_or_none() {
    let host = on("default", "/");
    host.state(|s| s.found.posts.clear());
    assert!(host.action("wp_head", &[]).contains("All in One SEO"));
    let host = on("default", "/");
    host.state(|s| s.posts[0].post_type = "book".into());
    left_alone(&host, "first post");
    let host = on("default", "/");
    host.state(|s| set(s, "blogname", "#abc".into()));
    left_alone(&host, "smart tag");
}

#[test]
fn a_filter_the_host_cannot_answer_reports_why() {
    let host = on("default", "/");
    host.state(|s| ignore(s.refused.insert("is_404".into())));
    let title = u32::from(Callback::Title);
    let failed = SearchOptimizer::invoke(title, Vec::new()).unwrap_err();
    assert!(failed.contains("is_404"), "{failed}");
    let robots = u32::from(Callback::Robots);
    assert!(SearchOptimizer::invoke(robots, Vec::new()).is_err());
    assert!(SearchOptimizer::invoke(u32::from(Callback::Head), Vec::new()).is_err());
    assert_eq!(SearchOptimizer::activate(), Ok(()));
    assert_eq!(SearchOptimizer::deactivate(), Ok(()));
    assert_eq!(
        SearchOptimizer::invoke(99, Vec::new()),
        Err("no such callback".into())
    );
}

/// What an edit's insert or remove answers, which does not matter.
fn ignore<T>(_: T) {}

#[test]
fn a_call_the_host_fails_leaves_the_page_to_core() {
    for call in ["options.get", "context.get", "query.get-post"] {
        let host = on("default", "/?p=1");
        host.state(|state| state.fails.insert(call));
        left_alone(&host, call);
    }
}

#[test]
fn a_refused_canonical_removal_is_an_error() {
    let host = on("default", "/");
    host.state(|state| state.fails.insert("hooks.remove-core"));
    let setup = u32::from(Callback::HeadSetup);
    let removed = SearchOptimizer::invoke(setup, Vec::new());
    assert!(removed.unwrap_err().contains("hooks.remove-core"));
}

#[test]
fn a_featured_image_that_is_empty_is_none() {
    let host = on("default", "/?p=1");
    host.state(|s| {
        let key = (ObjectKind::Post, 1, "_thumbnail_id".to_string());
        s.meta.insert(key, vec![Value::Text(String::new())]);
    });
    assert!(host.action("wp_head", &[]).contains("All in One SEO"));
}

#[test]
fn a_post_with_a_tag_is_served() {
    let host = on("default", "/?p=1");
    host.state(|s| {
        let tags = Value::Json("[{\"name\":\"News\",\"term_id\":2}]".into());
        let at = [Value::Int(1), "post_tag".into()];
        give(s, "get_the_terms", &at, tags);
        let args = [Value::from("Uncategorized, News"), Value::Bool(false)];
        give(s, "wp_strip_all_tags", &args, "Uncategorized, News".into());
    });
    let printed = host.action("wp_head", &[]);
    assert!(printed.contains("Uncategorized, News"), "{printed:?}");
}

#[test]
fn the_options_a_fresh_install_stores_are_served() {
    let host = on("default", "/");
    host.state(|s| {
        stored(s, "aioseo_options", OPTIONS.trim());
        stored(s, "aioseo_options_dynamic", DYNAMIC.trim());
        for (name, value) in [
            ("blog_public", "1"),
            ("show_on_front", "posts"),
            ("timezone_string", ""),
            ("gmt_offset", "0"),
            ("show_avatars", "1"),
            ("site_icon", "0"),
            ("site_logo", "0"),
        ] {
            set(s, name, value.into());
        }
    });
    assert!(host.action("wp_head", &[]).contains("All in One SEO"));
}

#[test]
fn only_plain_titles_and_content_need_no_filters() {
    assert!(plain_post("Hello", "<p>Text</p>"));
    assert!(!plain_post("Hello, World's", "<p>Text</p>"));
    for content in [
        "<IMG src=x>",
        "<figure>",
        "<div>",
        "<!--nextpage-->",
        "[gallery]",
    ] {
        assert!(!plain_post("Hello", content), "{content}");
    }
}

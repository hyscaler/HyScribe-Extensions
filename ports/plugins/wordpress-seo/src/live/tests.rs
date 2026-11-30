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

const HOME: &str = "http://127.0.0.1:8081";

fn fields(line: &str) -> Vec<String> {
    line.split('\t').map(unescape).collect()
}

fn context() -> BTreeMap<String, String> {
    CONTEXT
        .lines()
        .map(|line| {
            let (key, value) = line.split_once('\t').unwrap();
            (key.to_string(), unescape(value))
        })
        .collect()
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
    let done = super::init(sitemaps);
    host.state(|state| state.registering = false);
    done
}

/// A host for the plugin, its `init` run with the sitemaps on, on `page`
/// of the site of `context.tsv`, the host answering what the pure head asks.
fn on(page: &Page, paged: Option<&str>) -> Host<Yoast> {
    let host = Host::<Yoast>::new();
    register(&host, true).unwrap();
    let c = context();
    let site = Site {
        url: c["site.url"].clone(),
        name: c["site.name"].clone(),
        description: c["site.description"].clone(),
        locale: c["site.locale"].clone(),
        language: c["site.language"].clone(),
    };
    let recorder = Recorder::default();
    let _ = head::head(
        &site,
        page,
        paged.map_or(1, |p| p.parse().unwrap()),
        &recorder,
    );
    host.state(|state| {
        state.values.extend(recorder.0.into_inner());
        state
            .values
            .insert("home_url[Text(\"/\")]".into(), site.url.as_str().into());
        state
            .values
            .insert("get_locale".into(), site.locale.as_str().into());
        state
            .options
            .insert("blogname".into(), site.name.as_str().into());
        state
            .options
            .insert("blogdescription".into(), site.description.as_str().into());
        let tags: &[&str] = match page {
            Page::Home => &["is_front_page", "is_home"],
            _ => &["is_404"],
        };
        state
            .conditionals
            .extend(tags.iter().map(|tag| tag.to_string()));
        if let Some(paged) = paged {
            state.vars.insert("paged".into(), paged.into());
        }
    });
    // Core's own `wp_robots` callbacks on a public site.
    host.add("wp_robots", 10, |_| {
        Value::Json("{\"max-image-preview\":\"large\"}".into())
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
fn the_sitemaps_stay_off_until_the_port_builds_their_xml() {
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
        let (page, paged) = match f[0].as_str() {
            "/" => (Page::Home, None),
            "/?p=999" => (Page::NotFound, None),
            "/?paged=2" => (Page::NotFound, Some("2")),
            _ => continue,
        };
        let host = on(&page, paged);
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
    assert_eq!(checked, 3);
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
    let host = on(&Page::Home, None);
    host.state(|state| state.conditionals.remove("is_home"));
    left_alone(&host);
    let host = on(&Page::Home, None);
    host.state(|state| state.conditionals.remove("is_front_page"));
    left_alone(&host);
}

/// A change to the test host's site.
type Edit = fn(&mut hyscribe_sdk::test::State);

#[test]
fn a_page_the_port_cannot_answer_is_left_to_core() {
    let edits: [(&str, Edit); 11] = [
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
            let _ = s.vars.insert("paged".into(), "2".into());
        }),
        ("paged text", |s| {
            let _ = s.vars.insert("paged".into(), "2x".into());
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
        let host = on(&Page::Home, None);
        host.state(edit);
        left_alone(&host);
        assert!(current().is_err(), "{case}");
    }
    let host = on(&Page::Home, None);
    host.state(|state| state.options.remove("blogdescription"));
    assert!(current().is_ok());
}

#[test]
fn a_url_in_the_attribute_context_is_not_escaped_by_the_host() {
    for url in ["http://x.test/?a&b", "http://x.test/'"] {
        let host = on(&Page::Home, None);
        host.state(|state| {
            let key = format!("esc_url{:?}", [Value::from(url)]);
            state.values.insert(key, url.into());
            state
                .values
                .insert("home_url[Text(\"/\")]".into(), url.into());
        });
        let wp = Live::default();
        assert_eq!(wp.esc_url(url), "");
        assert!(wp.failed.into_inner().unwrap().contains("attribute"));
    }
    let host = on(&Page::Home, None);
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
    let host = on(&Page::Home, None);
    host.state(|state| state.fails.insert("hooks.remove-core"));
    assert!(head_setup(Vec::new()).unwrap_err().contains("remove-core"));
}

#[test]
fn robots_other_than_an_array_of_flags_and_strings_are_left_alone() {
    let host = on(&Page::NotFound, None);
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
    let host = on(&Page::Home, None);
    host.state(|state| state.options.insert(name.into(), value));
    host
}

#[test]
fn stored_settings_at_their_defaults_are_followed() {
    let json = "{\"separator\":\"sc-dash\",\"forcerewritetitle\":false,\"other\":3}";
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
    let host = on(&Page::Home, None);
    host.state(|state| state.fails.insert("options.get"));
    assert!(settings().unwrap_err().contains("options.get"));
}

#[test]
fn core_s_sitemaps_are_off() {
    let host = on(&Page::Home, None);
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
    let host = on(&Page::Home, None);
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
        let host = on(&Page::Home, None);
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
    let host = on(&Page::Home, None);
    host.state(|s| {
        s.vars.insert("yoast-sitemap-css".into(), "1".into());
        s.now = -1;
    });
    assert!(sitemaps(Vec::new()).unwrap_err().contains("-1"));
}

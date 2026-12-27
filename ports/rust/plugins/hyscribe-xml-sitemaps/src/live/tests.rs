// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin on a site, over the SDK's test host.

use hyscribe_sdk::test::{Answer, Host, State};

use super::*;
use crate::SitemapGenerator;
use crate::sitemap::Source;

const HOME: &str = "http://example.org";
const NOW: i64 = 1_796_400_000;

fn host() -> Host<SitemapGenerator> {
    let host = Host::<SitemapGenerator>::new();
    host.state(|state| {
        state.now = NOW;
        state.values.insert("home_url".into(), HOME.into());
        state.options.insert("date_format".into(), "F j, Y".into());
        state.options.insert("time_format".into(), "g:i a".into());
        state
            .options
            .insert("permalink_structure".into(), "/%postname%/".into());
    });
    host
}

fn stored(host: &Host<SitemapGenerator>, json: &str) {
    host.state(|state| {
        state
            .options
            .insert("sm_options".into(), Value::Json(json.into()))
    });
}

fn give(state: &mut State, name: &str, args: &[Value], value: impl Into<Value>) {
    state.values.insert(format!("{name}{args:?}"), value.into());
}

/// `esc_url()` and the permalinks the sitemaps ask for, as given.
fn esc(host: &Host<SitemapGenerator>, urls: &[&str]) {
    host.state(|state| {
        for url in urls {
            give(state, "esc_url", &[Value::from(*url)], *url);
        }
    });
}

type Rows = (
    String,
    Vec<String>,
    Vec<Vec<Option<Vec<u8>>>>,
    u64,
    u64,
    Option<String>,
);

fn rows(rows: &[&[&str]]) -> Result<Rows, SdkError> {
    let width = rows.first().map_or(0, |r| r.len());
    let columns = (0..width).map(|i| format!("c{i}")).collect();
    let rows = rows
        .iter()
        .map(|row| row.iter().map(|f| Some(f.as_bytes().to_vec())).collect())
        .collect();
    Ok((String::new(), columns, rows, 0, 0, None))
}

fn answer(host: &Host<SitemapGenerator>, answers: &[&[&[&str]]]) {
    host.state(|state| {
        for set in answers {
            state.answers.push_back(rows(set));
        }
    });
}

fn answered(host: &Host<SitemapGenerator>) -> Option<Answer> {
    host.state(|state| state.answer.clone())
}

fn sent(host: &Host<SitemapGenerator>) -> (u16, Vec<(String, String)>, String) {
    match answered(host) {
        Some(Answer::Sent(status, headers, body)) => {
            (status, headers, String::from_utf8(body).unwrap())
        }
        other => panic!("not sent: {other:?}"),
    }
}

fn request(host: &Host<SitemapGenerator>, uri: &str, var: &str) {
    host.state(|state| {
        state.values.insert("REQUEST_URI".into(), uri.into());
        state.vars.insert("xml_sitemap".into(), var.into());
    });
}

#[test]
fn init_adds_the_rules_the_var_and_the_hooks() {
    let host = host();
    host.init().unwrap();
    host.state(|state| {
        assert_eq!(state.rules.len(), 12);
        assert!(
            state
                .rules
                .iter()
                .all(|(_, query, top)| *top && query.starts_with("index.php?xml_sitemap=params="))
        );
        assert_eq!(state.rules[0].0, ".*-misc\\.xml$");
        assert_eq!(
            state.rules[1],
            (
                ".*-misc\\.xml\\.gz$".into(),
                "index.php?xml_sitemap=params=;zip=true".into(),
                true
            )
        );
        assert_eq!(state.rules[2].1, "index.php?xml_sitemap=params=;html=true");
        assert_eq!(
            state.rules[3].1,
            "index.php?xml_sitemap=params=;html=true;zip=true"
        );
        assert_eq!(state.rules[8].0, "sitemap(?:\\d{1,4}|-misc)?\\.xml$");
        assert_eq!(state.query_vars, ["xml_sitemap"]);
        let hooks: Vec<_> = state
            .hooks()
            .iter()
            .map(|h| (h.hook.clone(), h.priority, h.accepted_args))
            .collect();
        for expected in [
            ("template_redirect", 1, 0),
            ("wp_sitemaps_enabled", 10, 1),
            ("transition_post_status", 9999, 3),
            ("sm_ping", 10, 0),
            ("robots_txt", 99, 2),
        ] {
            assert!(
                hooks.contains(&(expected.0.to_string(), expected.1, expected.2)),
                "{expected:?}"
            );
        }
    });
}

#[test]
fn core_sitemaps_are_off() {
    assert_eq!(
        core_sitemaps(vec![Value::Bool(true)]),
        Ok(Value::Bool(false))
    );
}

#[test]
fn the_index_is_answered() {
    let host = host();
    request(&host, "/sitemap.xml", "params=");
    esc(
        &host,
        &[
            "http://example.org/wp-content/plugins/google-sitemap-generator/sitemap.xsl",
            "http://example.org/sitemap-misc.xml",
            "http://example.org/post-sitemap.xml",
        ],
    );
    answer(
        &host,
        &[
            &[&["2026-12-03 17:29:35"]],
            &[&["3", "2026-12-02 10:00:00"]],
            &[&["0", ""]],
        ],
    );
    assert_eq!(template_redirect(vec![]), Ok(Value::Null));
    let (status, headers, body) = sent(&host);
    assert_eq!(status, 200);
    assert_eq!(
        headers,
        [(
            "Content-Type".to_string(),
            "text/xml; charset=utf-8".to_string()
        )]
    );
    assert!(body.starts_with("<?xml version='1.0' encoding='UTF-8'?><?xml-stylesheet type='text/xsl' href='http://example.org/wp-content/plugins/google-sitemap-generator/sitemap.xsl'?>"));
    assert!(body.contains("<!-- generated-on='December 4, 2026 "));
    assert!(body.contains("<loc>http://example.org/sitemap-misc.xml</loc>\n\t\t<lastmod>2026-12-03T17:29:35+00:00</lastmod>"));
    assert!(body.contains("<loc>http://example.org/post-sitemap.xml</loc>\n\t\t<lastmod>2026-12-02T10:00:00+00:00</lastmod>"));
    assert!(body.ends_with("</sitemapindex>"));
}

#[test]
fn a_posts_sitemap_is_answered_for_its_file_name() {
    let host = host();
    request(&host, "/post-sitemap.xml?x=1", "params=");
    esc(
        &host,
        &[
            "http://example.org/wp-content/plugins/google-sitemap-generator/sitemap.xsl",
            "http://example.org/first/",
        ],
    );
    host.state(|state| {
        give(
            state,
            "get_permalink",
            &[Value::Int(7)],
            "http://example.org/first/",
        )
    });
    answer(
        &host,
        &[
            &[&["7", "2023-11-14 22:13:20", "2023-11-14 22:13:20", "1"]],
            &[&["1"]],
            &[&["1", ""]],
        ],
    );
    template_redirect(vec![]).unwrap();
    let (status, _, body) = sent(&host);
    assert_eq!(status, 200);
    assert!(body.contains("<loc>http://example.org/first/</loc>\n\t\t<lastmod>2023-11-14T22:13:20+00:00</lastmod>\n\t\t<changefreq>monthly</changefreq>\n\t\t<priority>1.0</priority>"));
}

#[test]
fn the_html_page_asks_for_robots_to_index_it() {
    let host = host();
    stored(&host, r#"{"sm_b_style_default":false,"sm_in_home":false}"#);
    request(&host, "/", "params=misc;html=true");
    host.state(|state| {
        state
            .options
            .insert("permalink_structure".into(), "".into())
    });
    answer(&host, &[&[&[""]]]);
    template_redirect(vec![]).unwrap();
    let (status, headers, body) = sent(&host);
    assert_eq!(status, 200);
    assert!(headers.contains(&("X-Robots-Tag".to_string(), "index, follow".to_string())));
    assert!(body.contains("<urlset") && !body.contains("stylesheet") && !body.contains("<url>"));
}

#[test]
fn a_request_with_no_var_is_left_alone() {
    let host = host();
    template_redirect(vec![]).unwrap();
    host.state(|state| state.vars.insert("xml_sitemap".into(), "0".into()));
    template_redirect(vec![]).unwrap();
    assert_eq!(answered(&host), None);
}

#[test]
fn what_the_port_cannot_serve_answers_501() {
    let refused = |setup: &dyn Fn(&Host<SitemapGenerator>), var: &str| {
        let host = host();
        request(&host, "/sitemap.xml", var);
        setup(&host);
        // The 501 is sent, and the reason is the error the host logs.
        assert!(!template_redirect(vec![]).unwrap_err().is_empty());
        let (status, headers, body) = sent(&host);
        assert_eq!((status, body.as_str()), (501, ""));
        assert_eq!(
            headers,
            [(
                "Content-Type".to_string(),
                "text/html; charset=UTF-8".to_string()
            )]
        );
    };
    refused(&|h| stored(h, r#"{"sm_b_baseurl":"http://x"}"#), "params=");
    refused(
        &|h| {
            h.state(|s| s.options.insert("sm_cpages".into(), "a:1:{}".into()));
        },
        "params=",
    );
    refused(
        &|h| {
            esc(
                h,
                &["http://example.org/wp-content/plugins/google-sitemap-generator/sitemap.xsl"],
            )
        },
        "params=archives",
    );
    refused(
        &|h| {
            h.state(|s| s.fails.insert("clock.time"));
        },
        "params=",
    );
}

#[test]
fn an_empty_external_pages_option_is_no_pages() {
    let host = host();
    request(&host, "/sitemap.xml", "params=misc");
    stored(&host, r#"{"sm_in_home":false}"#);
    host.state(|state| state.options.insert("sm_cpages".into(), Value::Bool(false)));
    esc(
        &host,
        &["http://example.org/wp-content/plugins/google-sitemap-generator/sitemap.xsl"],
    );
    answer(&host, &[&[&[""]]]);
    template_redirect(vec![]).unwrap();
    assert_eq!(sent(&host).0, 200);
    host.state(|state| state.options.insert("sm_cpages".into(), "".into()));
    answer(&host, &[&[&[""]]]);
    template_redirect(vec![]).unwrap();
    assert_eq!(sent(&host).0, 200);
}

#[test]
fn a_front_page_and_the_days_options_are_read() {
    let host = host();
    request(&host, "/sitemap-misc.xml", "params=");
    esc(
        &host,
        &[
            "http://example.org/wp-content/plugins/google-sitemap-generator/sitemap.xsl",
            "http://example.org/",
        ],
    );
    host.state(|state| {
        state.options.insert("show_on_front".into(), "page".into());
        state.options.insert("page_on_front".into(), Value::Int(5));
        state.posts.push(hyscribe_sdk::query::Post {
            id: 5,
            modified_gmt: "2023-11-14 22:13:20".into(),
            ..Default::default()
        });
    });
    answer(&host, &[&[&["2026-12-03 17:29:35"]]]);
    template_redirect(vec![]).unwrap();
    assert!(
        sent(&host)
            .2
            .contains("<lastmod>2023-11-14T22:13:20+00:00</lastmod>")
    );
    host.state(|state| {
        state
            .options
            .insert("page_on_front".into(), Value::Text("x".into()))
    });
    answer(&host, &[&[&["2026-12-03 17:29:35"]]]);
    template_redirect(vec![]).unwrap();
    assert!(
        sent(&host)
            .2
            .contains("<lastmod>2026-12-03T17:29:35+00:00</lastmod>")
    );
}

#[test]
fn the_requests_path_is_read_below_the_homes_own() {
    assert_eq!(
        path("/post-sitemap.xml?a=1#b", "http://example.org"),
        "/post-sitemap.xml"
    );
    assert_eq!(
        path("/post-sitemap.xml/", "http://example.org"),
        "/post-sitemap.xml"
    );
    assert_eq!(
        path("/blog/post-sitemap.xml", "http://example.org/blog"),
        "/blog/post-sitemap.xml"
    );
    assert_eq!(
        path("/other/x.xml", "http://example.org/blog/"),
        "/blog/other/x.xml"
    );
    assert_eq!(path("/", "http://example.org"), "/");
    assert_eq!(path("/x", "example.org"), "/x");
}

#[test]
fn permalinks_rewrite_unless_the_structure_is_empty_or_an_index() {
    for (structure, expected) in [
        ("", false),
        ("/index.php/%postname%/", false),
        ("index.php/%year%/", false),
        ("/%postname%/", true),
        ("/archives/%post_id%", true),
    ] {
        assert_eq!(pretty(structure), expected, "{structure}");
    }
}

fn site(settings: &Settings) -> Site<'_> {
    Site::new(settings)
}

/// The site's posts with a password, which every query of the test answers.
fn locked(host: &Host<SitemapGenerator>, ids: impl IntoIterator<Item = u64>) {
    let post = |id| hyscribe_sdk::query::Post {
        id,
        ..Default::default()
    };
    host.state(|state| state.found.posts = ids.into_iter().map(post).collect());
}

fn statements(host: &Host<SitemapGenerator>) -> String {
    host.state(|state| format!("{:?}", state.statements))
}

#[test]
fn esc_url_raw_undoes_the_display_escapes() {
    let host = host();
    let settings = Settings::load(None).unwrap();
    host.state(|state| {
        give(
            state,
            "esc_url",
            &[Value::from("http://h/?a=1&b=2'")],
            "http://h/?a=1&#038;b=2&#039;",
        );
        give(state, "esc_url", &[Value::from("http://h/x")], "http://h/x");
    });
    let site = site(&settings);
    assert_eq!(
        site.esc_url_raw("http://h/?a=1&b=2'"),
        Ok("http://h/?a=1&b=2'".to_string())
    );
    assert_eq!(site.esc_url("http://h/x"), Ok("http://h/x".to_string()));
    assert!(site.esc_url_raw("http://h/?a=1&amp;b;").is_err());
    assert!(site.esc_url_raw("http://h/unserved").is_err());
}

#[test]
fn the_blogs_last_modification_is_the_newest_of_its_types() {
    let host = host();
    let settings = Settings::load(parse(r#"{"sm_in_customtypes":["book"]}"#).as_ref()).unwrap();
    answer(
        &host,
        &[
            &[&["2026-12-03 17:29:35"]],
            &[&[""]],
            &[&["2026-12-04 17:00:00"]],
        ],
    );
    let site = site(&settings);
    assert_eq!(site.blog_lastmod(), Ok(1_796_318_975));
    assert!(statements(&host).contains("post_type IN (%s,%s,%s)"));
    assert_eq!(site.blog_lastmod(), Ok(0));
    assert!(site.blog_lastmod().is_err());
}

#[test]
fn a_front_page_is_read_through_the_query() {
    let host = host();
    let settings = Settings::load(None).unwrap();
    host.state(|state| {
        state.posts.push(hyscribe_sdk::query::Post {
            id: 4,
            date_gmt: "d".into(),
            modified_gmt: "m".into(),
            ..Default::default()
        })
    });
    let site = site(&settings);
    assert_eq!(
        site.front(4),
        Ok(Some(Front {
            modified_gmt: "m".into(),
            date_gmt: "d".into()
        }))
    );
    assert_eq!(site.front(9), Ok(None));
}

#[test]
fn counts_and_pages_of_posts_follow_the_exclusions() {
    let host = host();
    let settings =
        Settings::load(parse(r#"{"sm_b_exclude":[3,4],"sm_b_exclude_cats":[9]}"#).as_ref())
            .unwrap();
    let site = site(&settings);
    answer(&host, &[&[&["7"]]]);
    assert_eq!(site.comment_total(), Ok(7));
    answer(&host, &[&[&["12", "2026-12-03 17:29:35"]], &[]]);
    assert_eq!(
        site.type_summary("post", true),
        Ok((12, "2026-12-03 17:29:35".into()))
    );
    assert_eq!(site.type_summary("post", false), Ok((0, String::new())));
    let all = statements(&host);
    assert!(all.contains("p.ID NOT IN (%d,%d)"));
    assert!(all.contains("term_taxonomy_id IN (%d)"));
    assert!(all.contains("SELECT term_taxonomy_id FROM %i WHERE term_id IN (%d)"));
}

#[test]
fn a_page_of_posts_has_permalinks() {
    let host = host();
    let settings = Settings::load(None).unwrap();
    let site = site(&settings);
    host.state(|state| {
        give(
            state,
            "get_permalink",
            &[Value::Int(1)],
            "http://example.org/a/",
        );
        give(state, "get_permalink", &[Value::Int(2)], Value::Bool(false));
    });
    answer(
        &host,
        &[&[&["1", "m1", "d1", "2"], &["2", "m2", "d2", "0"]]],
    );
    let got = site.posts("post", 0, 1000).unwrap();
    assert_eq!(
        got[0],
        PostRow {
            id: 1,
            permalink: Some("http://example.org/a/".into()),
            modified_gmt: "m1".into(),
            date_gmt: "d1".into(),
            comment_count: 2
        }
    );
    assert_eq!(got[1].permalink, None);
    assert!(statements(&host).contains("ORDER BY p.post_date_gmt ASC LIMIT %d, %d"));
    answer(&host, &[&[&["1", "m"]]]);
    assert!(
        site.posts("post", 0, 1000).unwrap_err() == Error::Unported("a post row is short".into())
    );
    answer(&host, &[&[&["x", "m", "d", "1"]]]);
    assert!(site.posts("post", 0, 1000).is_err());
}

#[test]
fn authors_have_their_archive_links() {
    let host = host();
    let settings = Settings::load(None).unwrap();
    let site = site(&settings);
    host.state(|state| {
        give(
            state,
            "get_author_posts_url",
            &[Value::Int(1)],
            "http://example.org/author/admin/",
        )
    });
    answer(&host, &[&[&["1", "2026-12-03 17:29:35"]]]);
    let got = site.authors(&["post".into(), "page".into()]).unwrap();
    assert_eq!(
        got,
        [AuthorRow {
            last_post: "2026-12-03 17:29:35".into(),
            url: "http://example.org/author/admin/".into()
        }]
    );
    assert!(statements(&host).contains("p.post_type IN (%s,%s)"));
    answer(&host, &[&[&["", "x"]]]);
    assert!(site.authors(&["post".into()]).is_err());
}

#[test]
fn terms_are_listed_by_name_with_the_exclusions() {
    let host = host();
    let plain = Settings::load(None).unwrap();
    answer(&host, &[&[&["3", "category"], &["4", "category"]]]);
    let got = site(&plain).terms("category", 2, Some(5)).unwrap();
    assert_eq!(
        got,
        [
            TermRow {
                id: 3,
                taxonomy: "category".into()
            },
            TermRow {
                id: 4,
                taxonomy: "category".into()
            }
        ]
    );
    let excluding = Settings::load(parse(r#"{"sm_b_exclude_cats":[1,2]}"#).as_ref()).unwrap();
    answer(&host, &[&[]]);
    assert_eq!(site(&excluding).terms("category", 0, None), Ok(vec![]));
    let all = statements(&host);
    assert!(all.contains(",1,2,"));
    assert!(all.contains(&i64::MAX.to_string()));
    answer(&host, &[&[&["x", "category"]]]);
    assert!(site(&plain).terms("category", 0, None).is_err());
}

#[test]
fn a_terms_link_and_newest_post() {
    let host = host();
    let settings = Settings::load(None).unwrap();
    let site = site(&settings);
    host.state(|state| {
        give(
            state,
            "get_term_link",
            &[Value::Int(3), Value::from("category")],
            "http://example.org/category/news/",
        )
    });
    assert_eq!(
        site.term_link(3, "category"),
        Ok(Some("http://example.org/category/news/".into()))
    );
    assert!(site.term_link(4, "genre").is_err());
    answer(&host, &[&[&["2023-11-14 22:13:20"]], &[]]);
    assert_eq!(site.term_newest(3), Ok("2023-11-14 22:13:20".into()));
    assert_eq!(site.term_newest(3), Ok(String::new()));
}

#[test]
fn archives_and_unknown_taxonomies_are_not_served() {
    let settings = Settings::load(parse(r#"{"sm_in_tax":["genre"]}"#).as_ref()).unwrap();
    let site = site(&settings);
    assert!(site.archives().is_err());
    assert!(site.custom_archives().is_err());
    for name in ["category", "post_tag", "post_format", "genre"] {
        assert!(site.taxonomy_exists(name));
    }
    assert!(!site.taxonomy_exists("nav_menu"));
}

#[test]
fn a_statement_that_fails_is_unported() {
    let host = host();
    let settings = Settings::load(None).unwrap();
    host.state(|state| {
        state.answers.push_back(Ok((
            String::new(),
            vec![],
            vec![],
            0,
            0,
            Some("boom".into()),
        )))
    });
    assert_eq!(
        site(&settings).comment_total(),
        Err(Error::Unported("boom".into()))
    );
    host.state(|state| state.answers.push_back(Err(SdkError::Denied("no".into()))));
    assert!(site(&settings).comment_total().is_err());
    assert_eq!(site(&settings).comment_total(), Ok(0));
}

#[test]
fn the_robots_filter_fences_and_adds_the_lines() {
    let host = host();
    esc(
        &host,
        &[
            "http://example.org/sitemap.xml",
            "http://example.org/sitemap.html",
        ],
    );
    let args = vec![
        Value::from("User-agent: *\nDisallow: /wp-admin/\n"),
        Value::Text("0".into()),
    ];
    let got = robots_txt(args).unwrap();
    assert_eq!(
        got,
        Value::from(
            "User-agent: *\nDisallow: /\nDisallow: /wp-admin/\n\nSitemap: http://example.org/sitemap.xml\nSitemap: http://example.org/sitemap.html\n"
        )
    );
    let public = robots_txt(vec![Value::from("x\n")]).unwrap();
    assert_eq!(
        public,
        Value::from(
            "x\n\nSitemap: http://example.org/sitemap.xml\nSitemap: http://example.org/sitemap.html\n"
        )
    );
    assert_eq!(
        robots_txt(vec![]).unwrap(),
        Value::from(
            "\nSitemap: http://example.org/sitemap.xml\nSitemap: http://example.org/sitemap.html\n"
        )
    );
    stored(&host, r#"{"sm_b_sitemap_name":"sitemap"}"#);
    let unhooked = robots_txt(vec![Value::from("x\n"), Value::Text("0".into())]).unwrap();
    assert_eq!(
        unhooked,
        Value::from(
            "x\n\nSitemap: http://example.org/sitemap.xml\nSitemap: http://example.org/sitemap.html\n"
        )
    );
    stored(&host, r#"{"sm_b_prio_provider":"Other"}"#);
    assert_eq!(
        robots_txt(vec![Value::from("x")]),
        Err("the priority provider Other is not ported".into())
    );
    stored(&host, r#"{"sm_b_robots":false}"#);
    assert_eq!(robots_txt(vec![Value::from("x")]), Ok(Value::from("x")));
}

#[test]
fn a_published_post_schedules_a_ping() {
    let host = host();
    let post = || Value::Json(r#"{"ID":7,"post_title":"x"}"#.into());
    assert_eq!(
        transition(vec!["draft".into(), "new".into(), post()]),
        Ok(Value::Null)
    );
    assert_eq!(
        transition(vec!["publish".into(), "new".into(), post()]),
        Ok(Value::Null)
    );
    host.state(|state| {
        assert_eq!(state.events.len(), 1);
        assert_eq!(
            (state.events[0].hook.as_str(), state.events[0].timestamp),
            ("sm_ping", NOW + 5)
        );
        assert_eq!(
            state.transients[&(false, "sm_ping_post_id".to_string())].0,
            Value::Int(7)
        );
    });
    for bad in [
        Value::Json("[]".into()),
        Value::Json(r#"{"ID":"x"}"#.into()),
        Value::Json("nope".into()),
        Value::Null,
    ] {
        transition(vec!["publish".into(), "new".into(), bad]).unwrap();
    }
    host.state(|state| assert_eq!(state.events.len(), 1));
    assert_eq!(transition(vec![]), Ok(Value::Null));
}

fn key(host: &Host<SitemapGenerator>) {
    host.state(|state| {
        state.options.insert(
            "gsg_indexnow-admin_api_key".into(),
            "MDEyMzQ1Njc4OWFiY2RlZg==".into(),
        );
        state.responses.insert(
            "https://api.indexnow.org/indexnow/".into(),
            (200, vec![], vec![]),
        );
    });
}

#[test]
fn a_ping_sends_the_sitemap_and_the_post() {
    let host = host();
    key(&host);
    host.state(|state| {
        state
            .transients
            .insert((false, "sm_ping_post_id".into()), (Value::Int(7), 0));
        state.posts.push(hyscribe_sdk::query::Post {
            id: 7,
            post_type: "post".into(),
            modified_gmt: "2023-11-14 22:13:20".into(),
            ..Default::default()
        });
    });
    assert_eq!(ping(vec![]), Ok(Value::Null));
    host.state(|state| {
        let urls: Vec<String> = state
            .sent
            .iter()
            .map(|s| String::from_utf8(s.body.clone()).unwrap())
            .collect();
        assert_eq!(state.sent.len(), 2);
        assert!(
            urls[0].contains(r#""key":"0123456789abcdef""#)
                && urls[0].contains(r"http:\/\/example.org\/sitemap.xml")
        );
        assert!(urls[1].contains(r"http:\/\/example.org\/post-2023-11.xml"));
        assert_eq!(state.sent[0].method, "POST");
        assert_eq!(state.sent[0].url, "https://api.indexnow.org/indexnow/");
        assert!(
            state.sent[0]
                .headers
                .contains(&("X-Source-Info".into(), "https://wordpress.com//".into()))
        );
        assert!(
            !state
                .transients
                .contains_key(&(false, "sm_ping_post_id".to_string()))
        );
    });
}

#[test]
fn a_ping_of_the_sitemap_alone() {
    let host = host();
    key(&host);
    assert_eq!(ping(vec![]), Ok(Value::Null));
    host.state(|state| assert_eq!(state.sent.len(), 1));
    host.state(|state| {
        state
            .transients
            .insert((false, "sm_ping_post_id".into()), (Value::Int(99), 0));
    });
    ping(vec![]).unwrap();
    host.state(|state| assert_eq!(state.sent.len(), 2));
    host.state(|state| {
        state
            .transients
            .insert((false, "sm_ping_post_id".into()), (Value::Int(-1), 0));
    });
    ping(vec![]).unwrap();
    host.state(|state| assert_eq!(state.sent.len(), 3));
}

#[test]
fn nothing_is_pinged_without_a_key_or_with_pings_off() {
    let host = host();
    ping(vec![]).unwrap();
    host.state(|state| {
        state
            .options
            .insert("gsg_indexnow-admin_api_key".into(), "!!".into())
    });
    ping(vec![]).unwrap();
    host.state(|state| {
        state
            .options
            .insert("gsg_indexnow-admin_api_key".into(), Value::Int(5))
    });
    ping(vec![]).unwrap();
    key(&host);
    stored(&host, r#"{"sm_b_ping":false}"#);
    ping(vec![]).unwrap();
    host.state(|state| assert!(state.sent.is_empty()));
    stored(&host, r#"{"sm_b_prio_provider":"Other"}"#);
    assert!(ping(vec![]).is_err());
}

#[test]
fn a_ping_the_host_refuses_is_an_error() {
    let host = host();
    key(&host);
    host.state(|state| state.responses.clear());
    assert!(ping(vec![]).is_err());
}

#[test]
fn the_stored_key_is_base64() {
    assert_eq!(
        decode("MDEyMzQ1Njc4OWFiY2RlZg=="),
        Some("0123456789abcdef".into())
    );
    assert_eq!(decode("YQ"), Some("a".into()));
    assert_eq!(decode("fn5+"), Some("~~~".into()));
    assert_eq!(decode("Pz8/"), Some("???".into()));
    for bad in ["", "=", "a b", "/w==", "ab$d"] {
        assert_eq!(decode(bad), None, "{bad:?}");
    }
}

fn failing(host: &Host<SitemapGenerator>, call: &'static str) {
    host.state(|state| state.fails.insert(call));
}

#[test]
fn init_stops_at_a_refused_registration() {
    for call in ["rewrite.add-rule", "rewrite.add-query-var", "hooks.add"] {
        let host = host();
        failing(&host, call);
        assert!(host.init().unwrap_err().contains(call), "{call}");
    }
}

#[test]
fn a_failed_option_read_is_an_error() {
    let host = host();
    failing(&host, "options.get");
    assert!(settings().is_err());
    request(&host, "/sitemap.xml", "params=");
    assert!(build(&Settings::load(None).unwrap(), "params=").is_err());
    assert!(ping(vec![]).is_err());
}

#[test]
fn a_sitemap_stops_at_a_read_that_fails() {
    let settings = Settings::load(None).unwrap();
    for (call, value) in [("clock.time", ""), ("", "home_url"), ("", "REQUEST_URI")] {
        let host = host();
        request(&host, "/sitemap.xml", "params=");
        host.state(|state| {
            if !call.is_empty() {
                state.fails.insert(call);
            }
            state.values.remove(value);
        });
        assert!(build(&settings, "params=").is_err(), "{call}{value}");
    }
    let host = host();
    request(&host, "/sitemap.xml", "params=");
    host.state(|state| state.options.insert("date_format".into(), "B".into()));
    assert!(build(&settings, "params=").is_err());
}

#[test]
fn an_answer_the_host_refuses_to_send_is_an_error() {
    let host = host();
    request(&host, "/", "params=misc");
    answer(&host, &[&[&[""]]]);
    failing(&host, "rewrite.respond");
    assert!(template_redirect(vec![]).is_err());
}

#[test]
fn a_site_read_that_fails_is_an_error() {
    let settings = Settings::load(parse(r#"{"sm_b_exclude_cats":[3]}"#).as_ref()).unwrap();
    let site = site(&settings);
    let host = host();
    failing(&host, "db.prefix");
    let bare = Settings::load(None).unwrap();
    assert!(self::site(&bare).type_summary("post", true).is_err());
    assert!(self::site(&bare).posts("post", 0, 10).is_err());
    assert!(site.blog_lastmod().is_err());
    assert!(site.comment_total().is_err());
    assert!(site.type_summary("post", true).is_err());
    assert!(site.type_summary("post", false).is_err());
    assert!(site.posts("post", 0, 10).is_err());
    assert!(site.authors(&["post".into()]).is_err());
    assert!(site.terms("category", 0, None).is_err());
    assert!(site.term_newest(1).is_err());
}

#[test]
fn a_site_value_the_host_cannot_give_is_an_error() {
    let settings = Settings::load(None).unwrap();
    let site = site(&settings);
    let host = host();
    failing(&host, "query.get-post");
    assert!(site.front(4).is_err());
    assert!(site.term_link(1, "category").is_err());
    answer(&host, &[&[&["x"]]]);
    assert!(site.terms("category", 0, None).is_err());
    answer(&host, &[&[&["1", "m", "d", "1"]]]);
    assert!(site.posts("post", 0, 10).is_err());
    host.state(|state| {
        give(
            state,
            "get_permalink",
            &[Value::Int(1)],
            "http://example.org/a/",
        )
    });
    answer(&host, &[&[&["1", "m", "d", "x"]]]);
    assert!(site.posts("post", 0, 10).is_err());
    answer(&host, &[&[&["1"]]]);
    assert!(site.authors(&["post".into()]).is_err());
    answer(&host, &[&[&["x", "n"]]]);
    assert!(site.type_summary("post", true).is_err());
    failing(&host, "clock.time");
    answer(&host, &[&[&["2026-12-03 17:29:35"]]]);
    assert!(site.blog_lastmod().is_err());
}

#[test]
fn a_ping_stops_at_a_call_that_fails() {
    let post = || Value::Json(r#"{"ID":7}"#.into());
    for call in ["transients.set", "clock.time", "cron.schedule"] {
        let host = host();
        failing(&host, call);
        let args = vec!["publish".into(), "new".into(), post()];
        assert!(transition(args).is_err(), "{call}");
    }
    for call in ["transients.get", "query.get-post", "transients.delete"] {
        let host = host();
        key(&host);
        host.state(|state| {
            state
                .transients
                .insert((false, "sm_ping_post_id".into()), (Value::Int(7), 0));
            state.posts.push(hyscribe_sdk::query::Post {
                id: 7,
                ..Default::default()
            });
        });
        failing(&host, call);
        assert!(ping(vec![]).is_err(), "{call}");
    }
    let host = host();
    key(&host);
    host.state(|state| state.values.remove("home_url"));
    assert!(ping(vec![]).is_err());
}

#[test]
fn a_statement_that_fails_stops_each_read() {
    let settings = Settings::load(None).unwrap();
    let site = site(&settings);
    let host = host();
    for _ in 0..7 {
        host.state(|state| {
            state.answers.push_back(Ok((
                String::new(),
                vec![],
                vec![],
                0,
                0,
                Some("boom".into()),
            )))
        });
    }
    assert!(site.blog_lastmod().is_err());
    assert!(site.type_summary("post", true).is_err());
    assert!(site.posts("post", 0, 10).is_err());
    assert!(site.authors(&["post".into()]).is_err());
    assert!(site.terms("category", 0, None).is_err());
    assert!(site.term_newest(1).is_err());
    assert!(site.type_summary("post", false).is_err());
}

#[test]
fn the_robots_lines_need_the_home_address() {
    let host = host();
    host.state(|state| state.values.remove("home_url"));
    assert!(robots_txt(vec![Value::from("x\n")]).is_err());
}

#[test]
fn only_an_array_n_answer_gives_rows() {
    assert!(numbered(Results::Rows(Vec::new())).is_empty());
    assert_eq!(
        numbered(Results::Numbered(vec![vec![None]])),
        vec![vec![None]]
    );
}

#[test]
fn a_post_modified_in_the_future_stops_five_minutes_on() {
    let settings = Settings::load(None).unwrap();
    let site = site(&settings);
    let host = host();
    for (modified, ok) in [
        ("2026-12-04 16:00:00", true),
        ("2026-12-04 16:05:00", true),
        ("2026-12-04 16:05:01", false),
    ] {
        answer(&host, &[&[&[modified]]]);
        assert_eq!(site.blog_lastmod().is_ok(), ok, "{modified}");
    }
}

/// The manifest asks for no personal data, so a statement that names a
/// post's password is refused on a site.
#[test]
fn no_statement_names_a_posts_password() {
    let host = host();
    let settings = Settings::load(None).unwrap();
    let site = site(&settings);
    locked(&host, [5, 6]);
    site.type_summary("post", true).unwrap();
    site.posts("post", 0, 10).unwrap();
    site.authors(&["post".into(), "page".into()]).unwrap();
    let all = statements(&host);
    assert!(!all.contains("post_password"), "{all}");
    assert_eq!(all.matches("p.ID NOT IN (%d,%d)").count(), 3, "{all}");
    assert_eq!(
        all.matches("(Int, 5, 0.0, \"\"), (Int, 6, 0.0, \"\")")
            .count(),
        3,
        "{all}"
    );
    host.state(|state| {
        assert_eq!(state.queries.len(), 2, "{:?}", state.queries);
        let expected = r#""post_type":["post","page"],"post_status":"publish","has_password":true"#;
        assert!(state.queries[1].contains(expected), "{:?}", state.queries);
    });
}

#[test]
fn the_posts_with_a_password_are_read_in_parts_up_to_a_bound() {
    let settings = Settings::load(None).unwrap();
    let host = host();
    locked(&host, 1..PART);
    assert_eq!(
        site(&settings)
            .locked(&["post"])
            .map(|ids| ids.len() as u64),
        Ok(PART - 1)
    );
    locked(&host, 1..=PART);
    host.state(|state| state.queries.clear());
    assert_eq!(
        site(&settings).locked(&["post"]),
        Err(unported("more than 1000 posts have a password"))
    );
    host.state(|state| {
        assert_eq!(state.queries.len(), 21);
        assert!(state.queries[20].contains(r#""offset":1000"#));
    });
    failing(&host, "query.posts");
    let settings = Settings::load(None).unwrap();
    assert!(site(&settings).type_summary("post", true).is_err());
    assert!(site(&settings).authors(&["post".into()]).is_err());
}

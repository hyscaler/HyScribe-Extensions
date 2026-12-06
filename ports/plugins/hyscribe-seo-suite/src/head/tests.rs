// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json::Parsed;
use crate::tests::TestWp;

const DATE: &str = "2026-10-27T08:08:15+00:00";
const LATER: &str = "2026-10-28T08:08:15+00:00";

fn site() -> Site {
    Site {
        url: "http://x.test/".into(),
        home: "http://x.test".into(),
        canonical: "http://x.test".into(),
        name: "Site".into(),
        description: "Desc".into(),
        language: "en-US".into(),
        locale: "en_US".into(),
        public: true,
    }
}

fn defaults() -> Settings {
    let empty = Parsed::Map(vec![]);
    Settings::parse(&empty, &empty).unwrap()
}

fn tweak(change: impl FnOnce(&mut Settings)) -> Settings {
    let mut settings = defaults();
    change(&mut settings);
    settings
}

fn post() -> Post {
    Post {
        title: "Hello".into(),
        link: "http://x.test/hello/".into(),
        excerpt: "An excerpt.".into(),
        content: "<p>Body</p>".into(),
        date: DATE.into(),
        modified: DATE.into(),
        author: Author {
            name: "Admin".into(),
            url: "http://x.test/author/admin/".into(),
            avatar: "http://x.test/a.png".into(),
            ..Author::default()
        },
        categories: vec!["News".into()],
        tags: vec!["t1".into()],
        ..Post::default()
    }
}

fn singular(change: impl FnOnce(&mut Post)) -> Page {
    let mut post = post();
    change(&mut post);
    Page::Singular(Box::new(post))
}

fn term(taxonomy: &str) -> Term {
    Term {
        name: "News".into(),
        taxonomy: taxonomy.into(),
        description: String::new(),
        link: "http://x.test/category/news/".into(),
        count: 10,
        children: false,
    }
}

fn search(query: &str) -> Page {
    Page::Search {
        query: query.into(),
        link: "http://x.test/?s=hello".into(),
    }
}

fn with<R>(site: &Site, page: &Page, settings: &Settings, run: impl FnOnce(&Paper) -> R) -> R {
    run(&Paper {
        site,
        page,
        settings,
        wp: &TestWp,
    })
}

fn on_page<R>(page: &Page, run: impl FnOnce(&Paper) -> R) -> R {
    with(&site(), page, &defaults(), run)
}

fn run(page: &Page, settings: &Settings) -> Result<Head, String> {
    head(&site(), page, 1, 1, settings, &TestWp)
}

fn block(page: &Page, settings: &Settings) -> String {
    run(page, settings).unwrap().block
}

fn graph_of(block: &str) -> String {
    let start = block.find("rank-math-schema\">").unwrap() + "rank-math-schema\">".len();
    let end = block.find("</script>").unwrap();
    block.get(start..end).unwrap().to_string()
}

fn pairs(list: &[(&str, &str)]) -> Robots {
    list.iter()
        .map(|(k, v)| (k.to_string(), v.to_string()))
        .collect()
}

fn strings(list: &[&str]) -> Vec<String> {
    list.iter().map(|s| s.to_string()).collect()
}

const ADVANCED: [(&str, &str); 3] = [
    ("max-snippet", "max-snippet:-1"),
    ("max-video-preview", "max-video-preview:-1"),
    ("max-image-preview", "max-image-preview:large"),
];

fn with_advanced(list: &[(&str, &str)]) -> Robots {
    let mut robots = pairs(list);
    robots.extend(pairs(&ADVANCED));
    robots
}

#[test]
fn combine_without_values() {
    assert_eq!(combine(&[], false), pairs(&[]));
    assert_eq!(
        combine(&[], true),
        pairs(&[("index", "index"), ("follow", "follow")])
    );
}

#[test]
fn combine_turns_noindex_and_nofollow_into_the_index_and_follow_keys() {
    assert_eq!(
        combine(&strings(&["noindex"]), false),
        pairs(&[("index", "noindex")])
    );
    assert_eq!(
        combine(&strings(&["nofollow"]), false),
        pairs(&[("follow", "nofollow")])
    );
    assert_eq!(
        combine(&strings(&["nofollow", "noindex"]), false),
        pairs(&[("follow", "nofollow"), ("index", "noindex")])
    );
    assert_eq!(
        combine(&strings(&["index", "noindex"]), false),
        pairs(&[("index", "noindex")])
    );
}

#[test]
fn combine_keeps_other_values_once() {
    assert_eq!(
        combine(&strings(&["noarchive", "noarchive", "foo"]), false),
        pairs(&[("noarchive", "noarchive"), ("foo", "foo")])
    );
}

#[test]
fn put_replaces_or_appends_and_front_moves() {
    let mut robots = pairs(&[("a", "1"), ("b", "2")]);
    put(&mut robots, "a", "9");
    put(&mut robots, "c", "3");
    assert_eq!(robots, pairs(&[("a", "9"), ("b", "2"), ("c", "3")]));
    front(&mut robots, "c", "4");
    front(&mut robots, "d", "5");
    assert_eq!(
        robots,
        pairs(&[("d", "5"), ("c", "4"), ("a", "9"), ("b", "2")])
    );
}

#[test]
fn safe_url_accepts_plain_ascii_only() {
    assert!(safe_url("http://a.com/x?y=1#f").is_ok());
    assert!(safe_url("/path,a;b@c%20$*()!").is_ok());
    assert!(safe_url("").is_ok());
    let refused = Err(String::from(
        "a URL with characters esc_url() changes is not ported",
    ));
    for url in ["http://a.com/é", "a b", "a<b", "a&b", "a'b", "a\"b"] {
        assert_eq!(safe_url(url), refused, "{url}");
    }
}

#[test]
fn is_url_follows_filter_var() {
    for url in [
        "http://a.com",
        "https://a.com/x?y#z",
        "http://a-b.example.com:8080/x",
        "http://127.0.0.1/",
    ] {
        assert!(is_url(url), "{url}");
    }
    for url in [
        "",
        "ftp://a.com",
        "a.com",
        "http://",
        "http:///x",
        "http://a_b.com",
        "http://a.com/ x",
        "https://:80",
        "text with words",
    ] {
        assert!(!is_url(url), "{url}");
    }
}

#[test]
fn archetype_follows_the_page() {
    let settings = tweak(|s| {
        s.post.title = "P".into();
        s.page.title = "G".into();
        s.category.title = "C".into();
        s.tag.title = "T".into();
    });
    let title = |page: &Page| {
        with(&site(), page, &settings, |p| {
            p.archetype().map(|a| a.title.clone())
        })
    };
    assert_eq!(title(&singular(|_| {})), Some("P".into()));
    assert_eq!(title(&singular(|p| p.page = true)), Some("G".into()));
    assert_eq!(title(&Page::Term(term("category"))), Some("C".into()));
    assert_eq!(title(&Page::Term(term("post_tag"))), Some("T".into()));
    assert_eq!(title(&Page::Home), None);
    assert_eq!(title(&search("x")), None);
    assert_eq!(title(&Page::NotFound), None);
}

#[test]
fn variables_of_a_page() {
    let named = Site {
        name: "<i>Site</i>  Name".into(),
        description: "<b>d</b>\n".into(),
        ..site()
    };
    let page = singular(|p| p.title = "T".into());
    let value = |page: &Page, name: &str| {
        with(&named, page, &defaults(), |p| {
            p.variable(name, &[]).unwrap()
        })
    };
    assert_eq!(value(&page, "sitename"), Some("Site Name".into()));
    assert_eq!(value(&page, "sitedesc"), Some("d".into()));
    assert_eq!(value(&page, "page"), Some(String::new()));
    assert_eq!(value(&page, "title"), Some("T".into()));
    assert_eq!(value(&Page::Home, "title"), Some(String::new()));
    assert_eq!(
        value(&singular(|p| p.title.clear()), "title"),
        Some(String::new())
    );
    let term = Page::Term(Term {
        description: "About".into(),
        ..term("category")
    });
    assert_eq!(value(&term, "term"), Some("News".into()));
    assert_eq!(value(&term, "term_description"), Some("About".into()));
    assert_eq!(value(&page, "term"), Some(String::new()));
    assert_eq!(value(&page, "term_description"), Some(String::new()));
    assert_eq!(value(&search("q"), "search_query"), Some("q".into()));
    assert_eq!(value(&page, "search_query"), Some(String::new()));
    assert_eq!(value(&page, "excerpt"), Some("An excerpt.".into()));
    assert_eq!(value(&Page::Home, "excerpt"), Some(String::new()));
}

#[test]
fn an_unknown_variable_is_refused_and_an_extra_wins() {
    on_page(&Page::Home, |p| {
        assert_eq!(
            p.variable("foo", &[]),
            Err("the variable %foo% is not ported".to_string())
        );
        assert_eq!(
            p.variable("title", &[("title", "X")]),
            Ok(Some("X".to_string()))
        );
    });
}

#[test]
fn excerpt_of_a_post() {
    let excerpt = |change: fn(&mut Post)| {
        let page = singular(change);
        on_page(&page, |p| match &page {
            Page::Singular(post) => p.excerpt(post),
            _ => unreachable!(),
        })
    };
    assert_eq!(excerpt(|p| p.protected = true), Ok(String::new()));
    assert_eq!(
        excerpt(|p| p.excerpt = "<b>Ex</b> t".into()),
        Ok("Ex t".into())
    );
    assert_eq!(excerpt(|p| p.excerpt.clear()), Ok("Body".into()));
    assert_eq!(excerpt(|p| p.excerpt = "0".into()), Ok("Body".into()));
    assert!(
        excerpt(|p| {
            p.excerpt.clear();
            p.content = "[x]".into();
        })
        .is_err()
    );
}

#[test]
fn replace_reads_the_seo_variables_as_the_plain_ones() {
    let page = singular(|p| {
        p.title = "My Post".into();
        p.excerpt = "Ex".into();
    });
    on_page(&page, |p| {
        assert_eq!(p.replace("%seo_title%", &[]).unwrap(), "My Post");
        assert_eq!(p.replace("%seo_description%", &[]).unwrap(), "Ex");
        assert_eq!(
            p.replace("%title% | %sitename%", &[]).unwrap(),
            "My Post | Site"
        );
        assert!(p.replace("%foo%", &[]).is_err());
        assert_eq!(
            p.replace_raw("%seo_title%", &[("seo_title", "Given")])
                .unwrap(),
            "Given"
        );
    });
}

#[test]
fn raw_title_of_each_page() {
    let settings = tweak(|s| {
        s.homepage_title = "Home %sep% %sitename%".into();
        s.category.title = "%term% Archives".into();
        s.tag.title = "Tagged %term%".into();
        s.page.title = "Page %title%".into();
    });
    let title = |page: &Page| with(&site(), page, &settings, |p| p.raw_title());
    assert_eq!(title(&Page::Home), Ok("Home - Site".into()));
    assert_eq!(title(&singular(|_| {})), Ok("Hello - Site".into()));
    assert_eq!(title(&singular(|p| p.page = true)), Ok("Page Hello".into()));
    assert_eq!(
        title(&Page::Term(term("category"))),
        Ok("News Archives".into())
    );
    assert_eq!(
        title(&Page::Term(term("post_tag"))),
        Ok("Tagged News".into())
    );
    assert_eq!(
        title(&search("hello")),
        Ok("Searched for hello  - Site".into())
    );
    assert_eq!(title(&Page::NotFound), Ok("Page not found".into()));
}

#[test]
fn a_post_title_of_its_own_wins_unless_it_comes_out_empty() {
    let title = |meta: &str| {
        let page = singular(|p| p.meta.title = meta.into());
        on_page(&page, |p| p.raw_title())
    };
    assert_eq!(title("Own %title%"), Ok("Own Hello".into()));
    assert_eq!(title("%page%"), Ok("Hello - Site".into()));
    assert!(title("%foo%").is_err());
}

#[test]
fn title_is_escaped_and_checked() {
    let titled = |template: &str| {
        let settings = tweak(|s| s.homepage_title = template.into());
        with(&site(), &Page::Home, &settings, |p| p.title())
    };
    assert_eq!(titled(""), Ok(String::new()));
    assert_eq!(titled("A & B  <b>c</b>"), Ok("A &amp; B c".into()));
    assert_eq!(
        titled("a\\b"),
        Err("a title with a backslash is not ported".into())
    );
    assert_eq!(
        titled("Hi :)"),
        Err("a title with a smilie is not ported".into())
    );
    assert_eq!(
        titled("%foo%").unwrap_err(),
        "the variable %foo% is not ported"
    );
}

#[test]
fn raw_description_of_each_page() {
    let settings = tweak(|s| {
        s.homepage_description = "Welcome %sitename%".into();
        s.category.description = "Cat %term%".into();
        s.tag.description = "Tag %term%".into();
        s.page.description = "Page %title%".into();
    });
    let description = |page: &Page| with(&site(), page, &settings, |p| p.raw_description());
    assert_eq!(description(&Page::Home), Ok("Welcome Site".into()));
    assert_eq!(
        description(&Page::Term(term("category"))),
        Ok("Cat News".into())
    );
    assert_eq!(
        description(&Page::Term(term("post_tag"))),
        Ok("Tag News".into())
    );
    assert_eq!(description(&search("q")), Ok(String::new()));
    assert_eq!(description(&Page::NotFound), Ok(String::new()));
    let page = singular(|p| {
        p.page = true;
        p.excerpt.clear();
    });
    assert_eq!(description(&page), Ok("Page Hello".into()));
}

#[test]
fn the_home_description_falls_back_to_the_tagline() {
    on_page(&Page::Home, |p| {
        assert_eq!(p.raw_description(), Ok("Desc".into()));
    });
}

#[test]
fn a_post_description_comes_from_its_meta_then_its_excerpt_then_the_template() {
    let description = |settings: &Settings, change: fn(&mut Post)| {
        let page = singular(change);
        with(&site(), &page, settings, |p| p.raw_description())
    };
    let plain = defaults();
    assert_eq!(
        description(&plain, |p| p.meta.description = "Own %title%".into()),
        Ok("Own Hello".into())
    );
    assert_eq!(
        description(&plain, |p| p.meta.description = "%page%".into()),
        Ok("An excerpt.".into())
    );
    assert_eq!(
        description(&plain, |p| p.excerpt = "<b>raw</b>".into()),
        Ok("<b>raw</b>".into())
    );
    assert_eq!(
        description(&plain, |p| p.protected = true),
        Ok(String::new())
    );
    assert_eq!(
        description(&plain, |p| p.excerpt = "0".into()),
        Ok(String::new())
    );
    assert!(description(&plain, |p| p.meta.description = "%foo%".into()).is_err());
    let templated = tweak(|s| s.post.description = "%excerpt%".into());
    assert_eq!(
        description(&templated, |p| p.excerpt.clear()),
        Ok("Body".into())
    );
    assert_eq!(
        description(&templated, |p| {
            p.excerpt.clear();
            p.protected = true;
        }),
        Ok(String::new())
    );
}

#[test]
fn a_long_description_is_cut_at_a_word() {
    let templated = tweak(|s| s.post.description = "%excerpt%".into());
    let long = vec!["abcd"; 40].join(" ");
    let page = singular(|p| {
        p.excerpt.clear();
        p.content = format!("<p>{long}</p>");
    });
    let got = with(&site(), &page, &templated, |p| p.raw_description()).unwrap();
    assert_eq!(got, vec!["abcd"; 31].join(" "));
}

#[test]
fn description_is_escaped_and_checked() {
    let described = |template: &str| {
        let settings = tweak(|s| s.homepage_description = template.into());
        with(&site(), &Page::Home, &settings, |p| p.description())
    };
    assert_eq!(
        described("  \"hi\" & bye  "),
        Ok("&quot;hi&quot; &amp; bye".into())
    );
    assert_eq!(
        described("a\\b"),
        Err("a description with a backslash is not ported".into())
    );
    let no_tagline = Site {
        description: String::new(),
        ..site()
    };
    let got = with(&no_tagline, &Page::Home, &defaults(), |p| p.description());
    assert_eq!(got, Ok(String::new()));
}

fn robots_of(site: &Site, page: &Page, settings: &Settings) -> Result<Robots, String> {
    with(site, page, settings, |p| p.robots())
}

#[test]
fn robots_of_the_home_search_and_not_found_pages() {
    let plain = defaults();
    let index = pairs(&[("index", "index"), ("follow", "follow")]);
    let noindex = pairs(&[("follow", "follow"), ("index", "noindex")]);
    assert_eq!(robots_of(&site(), &Page::Home, &plain), Ok(index.clone()));
    assert_eq!(robots_of(&site(), &search("q"), &plain), Ok(index));
    assert_eq!(
        robots_of(&site(), &Page::NotFound, &plain),
        Ok(noindex.clone())
    );
    let hidden = tweak(|s| s.noindex_search = true);
    assert_eq!(robots_of(&site(), &search("q"), &hidden), Ok(noindex));
}

#[test]
fn robots_of_a_site_hidden_from_search_engines() {
    let hidden = Site {
        public: false,
        ..site()
    };
    let want = pairs(&[("index", "noindex"), ("follow", "nofollow")]);
    assert_eq!(
        robots_of(&hidden, &Page::Home, &defaults()),
        Ok(want.clone())
    );
    assert_eq!(robots_of(&hidden, &singular(|_| {}), &defaults()), Ok(want));
}

#[test]
fn robots_of_a_post() {
    let robots = |values: &[&str]| {
        let page = singular(|p| p.meta.robots = strings(values));
        robots_of(&site(), &page, &defaults())
    };
    assert_eq!(
        robots(&[]),
        Ok(with_advanced(&[("index", "index"), ("follow", "follow")]))
    );
    assert_eq!(
        robots(&["noindex"]),
        Ok(pairs(&[("follow", "follow"), ("index", "noindex")]))
    );
    assert_eq!(
        robots(&["nofollow"]),
        Ok(with_advanced(&[("index", "index"), ("follow", "nofollow")]))
    );
    assert_eq!(
        robots(&["noarchive"]),
        Ok(with_advanced(&[
            ("follow", "follow"),
            ("index", "index"),
            ("noarchive", "noarchive")
        ]))
    );
    assert_eq!(
        robots(&["noimageindex", "nosnippet"]),
        Ok(pairs(&[
            ("follow", "follow"),
            ("index", "index"),
            ("noimageindex", "noimageindex"),
            ("nosnippet", "nosnippet")
        ]))
    );
}

#[test]
fn robots_drops_the_keys_it_does_not_print() {
    let page = singular(|p| p.meta.robots = strings(&["foo"]));
    let got = robots_of(&site(), &page, &defaults()).unwrap();
    assert!(!got.iter().any(|(k, _)| k == "foo"));
    assert!(got.contains(&("index".into(), "index".into())));
    assert!(got.contains(&("follow".into(), "follow".into())));
    assert!(got.contains(&("max-snippet".into(), "max-snippet:-1".into())));
}

#[test]
fn robots_of_a_term() {
    let robots = |page: Page, settings: &Settings| robots_of(&site(), &page, settings);
    let plain = defaults();
    let open = with_advanced(&[("index", "index"), ("follow", "follow")]);
    assert_eq!(
        robots(Page::Term(term("category")), &plain),
        Ok(open.clone())
    );
    let empty = |count: u64, children: bool| {
        Page::Term(Term {
            count,
            children,
            ..term("category")
        })
    };
    let noindex = pairs(&[("follow", "follow"), ("index", "noindex")]);
    let hiding = tweak(|s| s.noindex_empty = true);
    assert_eq!(robots(empty(0, false), &hiding), Ok(noindex));
    assert_eq!(robots(empty(0, true), &hiding), Ok(open.clone()));
    assert_eq!(robots(empty(1, false), &hiding), Ok(open.clone()));
    assert_eq!(robots(empty(0, false), &plain), Ok(open));
}

#[test]
fn custom_robots_of_a_term() {
    let custom = |robots: &[&str]| {
        tweak(|s| {
            s.category.custom_robots = true;
            s.category.robots = strings(robots);
            s.tag.custom_robots = true;
        })
    };
    let advanced = Err("advanced robots of a type are not ported".to_string());
    assert_eq!(
        robots_of(&site(), &Page::Term(term("category")), &custom(&[])),
        advanced
    );
    assert_eq!(
        robots_of(&site(), &Page::Term(term("post_tag")), &custom(&[])),
        advanced
    );
    assert_eq!(
        robots_of(
            &site(),
            &Page::Term(term("category")),
            &custom(&["noindex"])
        ),
        Ok(pairs(&[("follow", "follow"), ("index", "noindex")]))
    );
    let counted = Page::Term(Term {
        count: 0,
        ..term("category")
    });
    let hiding = tweak(|s| {
        s.category.custom_robots = true;
        s.noindex_empty = true;
    });
    assert_eq!(
        robots_of(&site(), &counted, &hiding),
        Ok(pairs(&[("index", "noindex"), ("follow", "follow")]))
    );
}

#[test]
fn custom_robots_of_a_post_type() {
    let custom = tweak(|s| s.post.custom_robots = true);
    let page = |values: &[&str]| singular(|p| p.meta.robots = strings(values));
    assert_eq!(
        robots_of(&site(), &page(&[]), &custom),
        Err("custom robots of a post type are not ported".into())
    );
    assert_eq!(
        robots_of(&site(), &page(&["noarchive"]), &custom),
        Err("advanced robots of a type are not ported".into())
    );
    assert_eq!(
        robots_of(&site(), &page(&["noindex"]), &custom),
        Ok(pairs(&[("follow", "follow"), ("index", "noindex")]))
    );
    let for_pages = singular(|p| {
        p.page = true;
        p.meta.robots = strings(&["noarchive"]);
    });
    assert!(robots_of(&site(), &for_pages, &custom).is_ok());
    let custom_pages = tweak(|s| s.page.custom_robots = true);
    assert!(robots_of(&site(), &for_pages, &custom_pages).is_err());
}

#[test]
fn canonical_of_each_page() {
    let canonical = |page: &Page| on_page(page, |p| p.canonical());
    assert_eq!(canonical(&Page::Home), Ok(Some("http://x.test".into())));
    assert_eq!(
        canonical(&singular(|_| {})),
        Ok(Some("http://x.test/hello/".into()))
    );
    assert_eq!(
        canonical(&singular(|p| p.meta.canonical = "http://y.test/z/".into())),
        Ok(Some("http://y.test/z/".into()))
    );
    assert_eq!(
        canonical(&Page::Term(term("category"))),
        Ok(Some("http://x.test/category/news/".into()))
    );
    assert_eq!(
        canonical(&search("hello")),
        Ok(Some("http://x.test/?s=hello".into()))
    );
    assert_eq!(canonical(&search("page/2")), Ok(Some(String::new())));
    assert_eq!(canonical(&Page::NotFound), Ok(None));
}

#[test]
fn canonical_refuses_odd_and_relative_urls() {
    let canonical = |url: &str| {
        let page = singular(|p| p.meta.canonical = url.into());
        on_page(&page, |p| p.canonical())
    };
    assert_eq!(
        canonical("http://x.test/é"),
        Err("a URL with characters esc_url() changes is not ported".into())
    );
    assert_eq!(
        canonical("/relative/"),
        Err("a relative canonical URL is not ported".into())
    );
}

#[test]
fn paged_phrases() {
    assert!(is_paged_phrase("page/2"));
    assert!(is_paged_phrase("page/120"));
    assert!(!is_paged_phrase("page/"));
    assert!(!is_paged_phrase("page/x"));
    assert!(!is_paged_phrase("page/2x"));
    assert!(!is_paged_phrase("xpage/2"));
    assert!(!is_paged_phrase(""));
}

#[test]
fn the_separator_is_the_setting() {
    assert_eq!(sep_of(&tweak(|s| s.separator = "|".into())), "|");
}

#[test]
fn tag_prints_a_meta() {
    assert_eq!(tag("name", "a", ""), Ok(String::new()));
    assert_eq!(tag("name", "a", "0"), Ok(String::new()));
    assert_eq!(
        tag("property", "og:x", "a \"b\" & c"),
        Ok("<meta property=\"og:x\" content=\"a &quot;b&quot; &amp; c\" />\n".into())
    );
    assert_eq!(
        tag("name", "twitter:y", "http://a.com/x?y=1"),
        Ok("<meta name=\"twitter:y\" content=\"http://a.com/x?y=1\" />\n".into())
    );
}

#[test]
fn tag_refuses_odd_urls() {
    assert_eq!(
        tag("name", "a", "http://a.com/é"),
        Err("a URL with characters esc_url() changes is not ported".into())
    );
    assert_eq!(
        tag("name", "a", "ftp://a.com/x"),
        Err("an odd URL in a tag is not ported".into())
    );
}

#[test]
fn later_compares_dates_in_one_offset() {
    assert_eq!(later(LATER, DATE), Ok(true));
    assert_eq!(later(DATE, DATE), Ok(false));
    assert_eq!(later(DATE, LATER), Ok(false));
    let refused = Err("dates in several offsets are not ported".to_string());
    assert_eq!(later("", DATE), refused);
    assert_eq!(later("2026-10-28T08:08:15", "2026-10-27T08:08:15"), refused);
    assert_eq!(later(DATE, ""), refused);
    assert_eq!(later("2026-10-28T08:08:15+01:00", DATE), refused);
}

#[test]
fn modified_of_is_never_before_the_date() {
    let modified = |modified: &str| {
        modified_of(&Post {
            date: DATE.into(),
            modified: modified.into(),
            ..Post::default()
        })
    };
    assert_eq!(modified(LATER), LATER);
    assert_eq!(modified(DATE), DATE);
    assert_eq!(modified("2026-10-26T08:08:15+00:00"), DATE);
    assert_eq!(modified("2026-10-28T08:08:15+01:00"), DATE);
}

#[test]
fn twitter_handles() {
    assert_eq!(twitter_handle(""), None);
    assert_eq!(twitter_handle("abc"), Some("abc".into()));
    assert_eq!(twitter_handle("foo bar"), Some("bar".into()));
    assert_eq!(
        twitter_handle("https://twitter.com/user_1"),
        Some("user_1".into())
    );
    assert_eq!(twitter_handle("x!"), None);
    assert_eq!(twitter_handle(&"a".repeat(25)), Some("a".repeat(25)));
    let long = format!("b{}", "a".repeat(25));
    assert_eq!(twitter_handle(&long), Some("a".repeat(25)));
}

#[test]
fn a_paged_archive_is_refused() {
    let page = singular(|_| {});
    let refused = "a paged archive is not ported";
    let heads = |paged: u64, pages: u64, page: &Page| {
        head(&site(), page, paged, pages, &defaults(), &TestWp)
    };
    assert_eq!(heads(2, 1, &page).unwrap_err(), refused);
    assert_eq!(heads(1, 2, &Page::Home).unwrap_err(), refused);
    assert_eq!(heads(1, 2, &Page::NotFound).unwrap_err(), refused);
    assert!(heads(1, 2, &page).is_ok());
    assert!(heads(1, 1, &Page::Home).is_ok());
}

#[test]
fn what_the_head_does_not_follow_is_refused() {
    let refused = |page: &Page, settings: &Settings| run(page, settings).unwrap_err();
    assert_eq!(
        refused(&Page::Home, &tweak(|s| s.company = true)),
        "a company as the publisher is not ported"
    );
    let german = Site {
        locale: "de_DE".into(),
        ..site()
    };
    assert_eq!(
        head(&german, &Page::Home, 1, 1, &defaults(), &TestWp).unwrap_err(),
        "the locale de_DE is not ported"
    );
    assert_eq!(
        refused(
            &singular(|p| p.content = "a<!--nextpage-->b".into()),
            &defaults()
        ),
        "a post with pages is not ported"
    );
    for content in ["<img src=x>", "<IMG src=x>"] {
        assert_eq!(
            refused(&singular(|p| p.content = content.into()), &defaults()),
            "a post with images is not ported"
        );
    }
}

#[test]
fn the_head_of_a_post() {
    let got = run(&singular(|_| {}), &defaults()).unwrap();
    assert_eq!(got.title, "Hello - Site");
    assert!(got.block.starts_with(
        "\n<!-- Search Engine Optimization by Rank Math - https://rankmath.com/ -->\n<meta name=\"description\" content=\"An excerpt.\"/>\n<meta name=\"robots\" content=\"index, follow, max-snippet:-1, max-video-preview:-1, max-image-preview:large\"/>\n<link rel=\"canonical\" href=\"http://x.test/hello/\" />\n"
    ));
    assert!(
        got.block
            .ends_with("<!-- /Rank Math WordPress SEO plugin -->\n\n")
    );
    for tag in [
        "<meta property=\"og:locale\" content=\"en_US\" />\n",
        "<meta property=\"og:type\" content=\"article\" />\n",
        "<meta property=\"og:title\" content=\"Hello - Site\" />\n",
        "<meta property=\"og:description\" content=\"An excerpt.\" />\n",
        "<meta property=\"og:url\" content=\"http://x.test/hello/\" />\n",
        "<meta property=\"og:site_name\" content=\"Site\" />\n",
        "<meta property=\"article:tag\" content=\"t1\" />\n",
        "<meta property=\"article:section\" content=\"News\" />\n",
        "<meta property=\"article:published_time\" content=\"2026-10-27T08:08:15+00:00\" />\n",
        "<meta name=\"twitter:card\" content=\"summary\" />\n",
        "<meta name=\"twitter:title\" content=\"Hello - Site\" />\n",
        "<meta name=\"twitter:description\" content=\"An excerpt.\" />\n",
    ] {
        assert!(got.block.contains(tag), "{tag}");
    }
    for tag in [
        "og:updated_time",
        "article:modified_time",
        "twitter:creator",
        "twitter:label1",
    ] {
        assert!(!got.block.contains(tag), "{tag}");
    }
}

#[test]
fn a_noindex_page_prints_no_canonical_link() {
    let page = singular(|p| p.meta.robots = strings(&["noindex"]));
    let got = block(&page, &defaults());
    assert!(got.contains("<meta name=\"robots\" content=\"follow, noindex\"/>\n"));
    assert!(!got.contains("rel=\"canonical\""));
    assert!(!block(&Page::NotFound, &defaults()).contains("rel=\"canonical\""));
}

#[test]
fn a_paged_search_phrase_has_an_empty_canonical_url() {
    let got = block(&search("page/2"), &defaults());
    assert!(!got.contains("rel=\"canonical\""));
    assert!(got.contains("<meta property=\"og:type\" content=\"article\" />"));
    assert!(!got.contains("og:url"));
}

#[test]
fn a_description_is_printed_only_when_there_is_one() {
    let bare = Site {
        description: String::new(),
        ..site()
    };
    let got = head(&bare, &Page::Home, 1, 1, &defaults(), &TestWp).unwrap();
    assert!(!got.block.contains("name=\"description\""));
    assert!(!got.block.contains("og:description"));
    assert!(
        block(&Page::Home, &defaults()).contains("<meta name=\"description\" content=\"Desc\"/>")
    );
}

#[test]
fn a_modified_post_prints_its_dates() {
    let page = singular(|p| p.modified = LATER.into());
    let got = block(&page, &defaults());
    assert!(got.contains(&format!(
        "<meta property=\"og:updated_time\" content=\"{LATER}\" />\n"
    )));
    assert!(got.contains(&format!(
        "<meta property=\"article:modified_time\" content=\"{LATER}\" />\n"
    )));
    assert!(graph_of(&got).contains(&format!("\"dateModified\":\"{LATER}\"")));
    let off = singular(|p| p.modified = "2026-10-28T08:08:15+01:00".into());
    assert_eq!(
        run(&off, &defaults()).unwrap_err(),
        "dates in several offsets are not ported"
    );
}

#[test]
fn the_social_title_and_description_of_a_post() {
    let social = |title: &str, description: &str| {
        let page = singular(|p| {
            p.meta.facebook_title = title.into();
            p.meta.facebook_description = description.into();
        });
        block(&page, &defaults())
    };
    let got = social("FB %title%", "FB says");
    assert!(got.contains("<meta property=\"og:title\" content=\"FB Hello\" />"));
    assert!(got.contains("<meta name=\"twitter:title\" content=\"FB Hello\" />"));
    assert!(got.contains("<meta property=\"og:description\" content=\"FB says\" />"));
    assert!(got.contains("<meta name=\"twitter:description\" content=\"FB says\" />"));
    for empty in ["", "0", "%page%"] {
        let got = social(empty, empty);
        assert!(got.contains("<meta property=\"og:title\" content=\"Hello - Site\" />"));
        assert!(got.contains("<meta property=\"og:description\" content=\"An excerpt.\" />"));
    }
    let page = singular(|p| p.meta.facebook_title = "%foo%".into());
    assert!(run(&page, &defaults()).is_err());
    let page = singular(|p| p.meta.facebook_description = "%foo%".into());
    assert!(run(&page, &defaults()).is_err());
}

#[test]
fn a_page_with_no_description_of_its_own_is_refused_when_it_has_content() {
    let refused = "the excerpt of a page with no description is not ported";
    let page = |change: fn(&mut Post)| {
        singular(|p| {
            p.excerpt.clear();
            change(p);
        })
    };
    assert_eq!(run(&page(|_| {}), &defaults()).unwrap_err(), refused);
    let empty = page(|p| p.content.clear());
    let got = block(&empty, &defaults());
    assert!(!got.contains("name=\"description\""));
    assert!(!got.contains("og:description"));
    let lonely = Page::Term(Term {
        description: "About".into(),
        ..term("category")
    });
    assert_eq!(run(&lonely, &defaults()).unwrap_err(), refused);
    assert!(run(&Page::Term(term("category")), &defaults()).is_ok());
    let tagline_less = Site {
        description: String::new(),
        ..site()
    };
    assert!(head(&tagline_less, &search("q"), 1, 1, &defaults(), &TestWp).is_ok());
}

#[test]
fn the_head_of_each_page_kind_names_its_type() {
    let kind = |page: &Page| {
        let got = block(page, &defaults());
        let start = got.find("og:type\" content=\"").unwrap() + "og:type\" content=\"".len();
        got.get(start..)
            .unwrap()
            .split('"')
            .next()
            .unwrap()
            .to_string()
    };
    assert_eq!(kind(&Page::Home), "website");
    assert_eq!(kind(&singular(|_| {})), "article");
    assert_eq!(kind(&Page::Term(term("category"))), "article");
    assert_eq!(kind(&search("q")), "article");
    assert_eq!(kind(&Page::NotFound), "article");
}

#[test]
fn the_site_name_of_the_open_graph() {
    let named = tweak(|s| s.website_name = "Web".into());
    assert!(block(&Page::Home, &named).contains("og:site_name\" content=\"Web\""));
    assert!(block(&Page::Home, &defaults()).contains("og:site_name\" content=\"Site\""));
    let odd = tweak(|s| s.website_name = "ftp://x".into());
    assert_eq!(
        run(&Page::Home, &odd).unwrap_err(),
        "an odd URL in a tag is not ported"
    );
}

#[test]
fn author_and_taxonomy_tags_of_a_post() {
    let page = singular(|p| {
        p.author.facebook = "http://facebook.test/me".into();
        p.tags = strings(&["one", "two"]);
        p.categories = strings(&["First", "Second"]);
    });
    let got = block(&page, &defaults());
    let facebook = got.find("article:author").unwrap();
    let one = got.find("article:tag\" content=\"one").unwrap();
    let two = got.find("article:tag\" content=\"two").unwrap();
    let section = got.find("article:section\" content=\"First").unwrap();
    assert!(facebook < one && one < two && two < section);
    assert!(!got.contains("Second\" />"));
    let bare = block(
        &singular(|p| {
            p.tags.clear();
            p.categories.clear();
        }),
        &defaults(),
    );
    assert!(!bare.contains("article:tag"));
    assert!(!bare.contains("article:section"));
    let odd = singular(|p| p.categories = strings(&["http://a.com/é"]));
    assert_eq!(
        run(&odd, &defaults()).unwrap_err(),
        "a URL with characters esc_url() changes is not ported"
    );
}

#[test]
fn twitter_cards() {
    let card = |name: &str| block(&Page::Home, &tweak(|s| s.twitter_card = name.into()));
    assert!(card("summary_large_image").contains("twitter:card\" content=\"summary_large_image\""));
    assert!(card("summary").contains("twitter:card\" content=\"summary\""));
    assert!(card("bogus").contains("twitter:card\" content=\"summary\""));
    for name in ["app", "player"] {
        let settings = tweak(|s| s.twitter_card = name.into());
        assert_eq!(
            run(&Page::Home, &settings).unwrap_err(),
            "a Twitter card of this type is not ported"
        );
    }
}

#[test]
fn the_twitter_creator_of_a_post() {
    let creator = |twitter: &str| {
        block(
            &singular(|p| p.author.twitter = twitter.into()),
            &defaults(),
        )
    };
    assert!(
        creator("@rank_math ")
            .contains("<meta name=\"twitter:creator\" content=\"@rank_math\" />\n")
    );
    assert!(!creator("").contains("twitter:creator"));
    assert!(!creator("@").contains("twitter:creator"));
    assert!(!creator("!").contains("twitter:creator"));
}

#[test]
fn slack_labels() {
    let enabled = tweak(|s| {
        s.post.slack = true;
        s.page.slack = true;
        s.category.slack = true;
    });
    let tags = |page: &Page| slack_tags_of(page, &enabled).unwrap();
    let written = "<meta name=\"twitter:label1\" content=\"Written by\" />\n<meta name=\"twitter:data1\" content=\"Admin\" />\n";
    let read = "Less than a minute";
    assert_eq!(
        tags(&singular(|_| {})),
        format!(
            "{written}<meta name=\"twitter:label2\" content=\"Time to read\" />\n<meta name=\"twitter:data2\" content=\"{read}\" />\n"
        )
    );
    assert_eq!(tags(&singular(|p| p.protected = true)), written);
    assert_eq!(
        tags(&singular(|p| p.page = true)),
        format!(
            "<meta name=\"twitter:label1\" content=\"Time to read\" />\n<meta name=\"twitter:data1\" content=\"{read}\" />\n"
        )
    );
    assert_eq!(
        tags(&singular(|p| {
            p.page = true;
            p.protected = true;
        })),
        ""
    );
    assert_eq!(
        tags(&singular(|p| p.author.name.clear())),
        format!(
            "<meta name=\"twitter:label1\" content=\"Time to read\" />\n<meta name=\"twitter:data1\" content=\"{read}\" />\n"
        )
    );
    assert_eq!(
        tags(&Page::Term(term("category"))),
        "<meta name=\"twitter:label1\" content=\"Posts\" />\n<meta name=\"twitter:data1\" content=\"10\" />\n"
    );
    let none = Page::Term(Term {
        count: 0,
        ..term("category")
    });
    assert_eq!(tags(&none), "");
    assert_eq!(tags(&Page::Term(term("post_tag"))), "");
    assert_eq!(tags(&Page::Home), "");
}

fn slack_tags_of(page: &Page, settings: &Settings) -> Result<String, String> {
    with(&site(), page, settings, slack_tags)
}

#[test]
fn slack_is_off_by_default_and_refuses_odd_urls() {
    assert_eq!(
        slack_tags_of(&singular(|_| {}), &defaults()),
        Ok(String::new())
    );
    let enabled = tweak(|s| s.post.slack = true);
    let odd = singular(|p| p.author.name = "a://b".into());
    assert_eq!(
        slack_tags_of(&odd, &enabled),
        Err("an odd URL in a tag is not ported".into())
    );
}

#[test]
fn the_graph_of_the_home_page() {
    let got = graph_of(&block(&Page::Home, &defaults()));
    assert_eq!(
        got,
        "{\"@context\":\"https://schema.org\",\"@graph\":[{\"@type\":\"Person\",\"@id\":\"http://x.test/#person\",\"name\":\"Site\"},{\"@type\":\"WebSite\",\"@id\":\"http://x.test/#website\",\"url\":\"http://x.test\",\"name\":\"Site\",\"publisher\":{\"@id\":\"http://x.test/#person\"},\"inLanguage\":\"en-US\",\"potentialAction\":{\"@type\":\"SearchAction\",\"target\":\"http://x.test/?s={search_term_string}\",\"query-input\":\"required name=search_term_string\"}},{\"@type\":\"CollectionPage\",\"@id\":\"http://x.test#webpage\",\"url\":\"http://x.test\",\"name\":\"\",\"about\":{\"@id\":\"http://x.test/#person\"},\"isPartOf\":{\"@id\":\"http://x.test/#website\"},\"inLanguage\":\"en-US\"}]}"
    );
}

#[test]
fn the_graph_names_follow_the_settings() {
    let named = tweak(|s| s.organization_name = "Org".into());
    let got = graph_of(&block(&Page::Home, &named));
    assert!(got.contains("\"@id\":\"http://x.test/#person\",\"name\":\"Org\""));
    assert!(
        got.contains(
            "\"@id\":\"http://x.test/#website\",\"url\":\"http://x.test\",\"name\":\"Org\""
        )
    );
    let both = tweak(|s| {
        s.organization_name = "Org".into();
        s.website_name = "Web".into();
    });
    let got = graph_of(&block(&Page::Home, &both));
    assert!(got.contains("\"name\":\"Org\""));
    assert!(got.contains("\"url\":\"http://x.test\",\"name\":\"Web\""));
}

#[test]
fn the_graph_types_of_each_page() {
    let webpage = |page: &Page, kind: &str| {
        let got = graph_of(&block(page, &defaults()));
        assert!(
            got.contains(&format!("{{\"@type\":\"{kind}\",\"@id\":\"")),
            "{kind}"
        );
    };
    webpage(&search("q"), "SearchResultsPage");
    webpage(&Page::Term(term("category")), "CollectionPage");
    webpage(&Page::NotFound, "WebPage");
    webpage(&singular(|_| {}), "WebPage");
    let person = graph_of(&block(&singular(|_| {}), &defaults()));
    assert!(person.contains("\"@type\":[\"Person\",\"Organization\"]"));
    let other = graph_of(&block(&Page::NotFound, &defaults()));
    assert!(other.contains("\"@type\":\"Person\",\"@id\":\"http://x.test/#person\""));
    assert!(!other.contains("potentialAction"));
    assert!(!other.contains("\"about\""));
    assert!(!other.contains("datePublished"));
}

#[test]
fn the_graph_of_a_post() {
    let got = graph_of(&block(&singular(|_| {}), &defaults()));
    let webpage = "{\"@type\":\"WebPage\",\"@id\":\"http://x.test/hello/#webpage\",\"url\":\"http://x.test/hello/\",\"name\":\"Hello - Site\",\"datePublished\":\"2026-10-27T08:08:15+00:00\",\"dateModified\":\"2026-10-27T08:08:15+00:00\",\"isPartOf\":{\"@id\":\"http://x.test/#website\"},\"inLanguage\":\"en-US\"}";
    assert!(got.contains(webpage));
    let profile = "{\"@type\":\"Person\",\"@id\":\"http://x.test/author/admin/\",\"name\":\"Admin\",\"url\":\"http://x.test/author/admin/\",\"image\":{\"@type\":\"ImageObject\",\"@id\":\"http://x.test/a.png\",\"url\":\"http://x.test/a.png\",\"caption\":\"Admin\",\"inLanguage\":\"en-US\"}}";
    assert!(got.contains(profile));
    let article = "{\"@type\":\"BlogPosting\",\"headline\":\"Hello - Site\",\"datePublished\":\"2026-10-27T08:08:15+00:00\",\"dateModified\":\"2026-10-27T08:08:15+00:00\",\"articleSection\":\"News\",\"author\":{\"@id\":\"http://x.test/author/admin/\",\"name\":\"Admin\"},\"publisher\":{\"@id\":\"http://x.test/#person\"},\"description\":\"An excerpt.\",\"name\":\"Hello - Site\",\"@id\":\"http://x.test/hello/#richSnippet\",\"isPartOf\":{\"@id\":\"http://x.test/hello/#webpage\"},\"inLanguage\":\"en-US\",\"mainEntityOfPage\":{\"@id\":\"http://x.test/hello/#webpage\"}}";
    assert!(got.contains(article));
}

#[test]
fn a_protected_post_has_no_profile_or_article() {
    let page = singular(|p| {
        p.protected = true;
        p.meta.facebook_description = "FB".into();
    });
    let got = graph_of(&block(&page, &defaults()));
    assert!(!got.contains("ImageObject"));
    assert!(!got.contains("richSnippet"));
    assert!(got.contains("datePublished"));
}

#[test]
fn a_page_is_an_article_without_a_section() {
    let got = graph_of(&block(&singular(|p| p.page = true), &defaults()));
    assert!(got.contains("\"@type\":\"Article\""));
    assert!(!got.contains("articleSection"));
    let bare = graph_of(&block(&singular(|p| p.categories.clear()), &defaults()));
    assert!(!bare.contains("articleSection"));
    let many = graph_of(&block(
        &singular(|p| p.categories = strings(&["A", "B"])),
        &defaults(),
    ));
    assert!(many.contains("\"articleSection\":\"A, B\""));
}

#[test]
fn the_profile_lists_the_authors_other_sites() {
    let profile = |change: fn(&mut Author)| {
        let page = singular(|p| change(&mut p.author));
        graph_of(&block(&page, &defaults()))
    };
    let got = profile(|a| {
        a.site = "http://w.example/".into();
        a.facebook = "http://fb.example/x".into();
        a.twitter = "tw".into();
        a.extra = "http://e1.example http://e2.example".into();
    });
    assert!(got.contains(
        "\"sameAs\":[\"http://w.example/\",\"http://fb.example/x\",\"https://twitter.com/tw\",\"http://e1.example\",\"http://e2.example\"]"
    ));
    let got = profile(|a| {
        a.site = "0".into();
        a.extra = "0 http://e.example".into();
    });
    assert!(got.contains("\"sameAs\":[\"http://e.example\"]"));
    assert!(!profile(|_| {}).contains("sameAs"));
}

#[test]
fn the_headline_is_cut_at_a_word() {
    let long = vec!["abcd"; 30].join(" ");
    let page = singular(|p| p.title = long.clone());
    let settings = tweak(|s| s.post.title = "%title%".into());
    let got = graph_of(&block(&page, &settings));
    let cut = vec!["abcd"; 21].join(" ");
    assert!(got.contains(&format!("\"headline\":\"{cut}\"")));
    assert!(got.contains(&format!("\"name\":\"{cut}\",\"@id\"")));
    assert!(got.contains(&format!("\"name\":\"{long}\",\"datePublished\"")));
}

#[test]
fn an_empty_title_leaves_an_empty_headline() {
    let settings = tweak(|s| s.post.title = String::new());
    let got = graph_of(&block(&singular(|_| {}), &settings));
    assert!(got.contains("\"headline\":\"\""));
}

fn article_of(page: &Page, title: &str, description: &str) -> Result<Json, String> {
    let Page::Singular(post) = page else {
        unreachable!()
    };
    with(&site(), page, &defaults(), |p| {
        article(
            p,
            post,
            title,
            description,
            "http://x.test/hello/",
            "http://x.test/#person",
        )
    })
}

fn text_of(json: &Json) -> String {
    encode(json)
}

#[test]
fn the_schema_description_falls_back_to_the_meta_then_the_excerpt() {
    let described = |change: fn(&mut Post), description: &str| {
        text_of(&article_of(&singular(change), "T", description).unwrap())
    };
    assert!(described(|_| {}, "Given").contains("\"description\":\"Given\""));
    assert!(
        described(|p| p.meta.description = "Meta".into(), "").contains("\"description\":\"Meta\"")
    );
    assert!(described(|_| {}, "").contains("\"description\":\"An excerpt.\""));
    assert!(!described(|p| p.protected = true, "").contains("\"description\""));
}

#[test]
fn the_schema_description_passes_an_excerpt_error_on() {
    let page = singular(|p| {
        p.excerpt.clear();
        p.content = "<div>x</div>".into();
    });
    assert_eq!(
        article_of(&page, "T", "").unwrap_err(),
        "content other than plain paragraphs is not ported"
    );
}

#[test]
fn the_graph_passes_an_article_error_on() {
    let page = singular(|p| {
        p.excerpt.clear();
        p.content = "<div>x</div>".into();
        p.meta.facebook_description = "FB".into();
    });
    assert_eq!(
        run(&page, &defaults()).unwrap_err(),
        "content other than plain paragraphs is not ported"
    );
}

#[test]
fn a_date_that_is_no_date_is_refused_as_a_tag() {
    let page = singular(|p| {
        p.date = "ftp://aaaaaaaaaaaaaaaaaaa".into();
        p.modified = p.date.clone();
    });
    assert_eq!(
        run(&page, &defaults()).unwrap_err(),
        "an odd URL in a tag is not ported"
    );
}

#[test]
fn the_head_passes_the_errors_of_its_parts_on() {
    let odd_url = "a URL with characters esc_url() changes is not ported";
    let tag_url = "an odd URL in a tag is not ported";
    let titled = tweak(|s| s.homepage_title = "a\\b".into());
    assert_eq!(
        run(&Page::Home, &titled).unwrap_err(),
        "a title with a backslash is not ported"
    );
    let custom = tweak(|s| s.post.custom_robots = true);
    assert_eq!(
        run(&singular(|_| {}), &custom).unwrap_err(),
        "custom robots of a post type are not ported"
    );
    let relative = singular(|p| p.meta.canonical = "/relative/".into());
    assert_eq!(
        run(&relative, &defaults()).unwrap_err(),
        "a relative canonical URL is not ported"
    );
    let slack = tweak(|s| s.post.slack = true);
    let named = singular(|p| p.author.name = "a://b".into());
    assert_eq!(run(&named, &slack).unwrap_err(), tag_url);
    let titled = tweak(|s| s.homepage_title = "http://a.com/é".into());
    assert_eq!(run(&Page::Home, &titled).unwrap_err(), odd_url);
    let described = singular(|p| p.excerpt = "http://a.com/é".into());
    assert_eq!(run(&described, &defaults()).unwrap_err(), odd_url);
    let canonical = singular(|p| p.meta.canonical = "ftp://x/y".into());
    assert_eq!(run(&canonical, &defaults()).unwrap_err(), tag_url);
    let author = singular(|p| p.author.facebook = "ftp://x/y".into());
    assert_eq!(run(&author, &defaults()).unwrap_err(), tag_url);
    let tagged = singular(|p| p.tags = strings(&["ftp://x"]));
    assert_eq!(run(&tagged, &defaults()).unwrap_err(), tag_url);
    let updated = singular(|p| p.modified = "ftp://xxxxxxxxxxxxx+00:00".into());
    assert_eq!(run(&updated, &defaults()).unwrap_err(), tag_url);
}

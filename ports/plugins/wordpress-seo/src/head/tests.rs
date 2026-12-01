// SPDX-License-Identifier: AGPL-3.0-or-later

//! The heads of the default install's pages against PHP's, given what
//! WordPress answered for them in the same run (`reference/golden.sh`).

use std::collections::BTreeMap;

use super::*;
use crate::tests::{self, TestWp, unescape};

const HEADS: &str = include_str!("../../tests/golden/head.tsv");
const CONTEXT: &str = include_str!("../../tests/golden/context.tsv");
const PROFILE_HEADS: &str = include_str!("../../tests/golden/profile-head.tsv");
const PROFILE_CONTEXT: &str = include_str!("../../tests/golden/profile-context.tsv");

fn context() -> BTreeMap<String, String> {
    tests::context(CONTEXT)
}

fn user(c: &BTreeMap<String, String>) -> User {
    tests::user(c, "1")
}

fn post(c: &BTreeMap<String, String>, id: u64) -> Post {
    tests::post(c, &id.to_string(), user(c))
}

/// The page a path of `pages.list` is for, and its page number.
fn page(c: &BTreeMap<String, String>, path: &str) -> (Page, u64) {
    let search = |phrase: &str| Page::Search {
        phrase: phrase.into(),
        link: c[&format!("search.{phrase}.link")].clone(),
    };
    match path {
        "/" => (Page::Home, 1),
        "/?p=1" => (Page::Single(Box::new(post(c, 1))), 1),
        "/?page_id=2" => (Page::Single(Box::new(post(c, 2))), 1),
        "/?cat=1" | "/?tag=news" => {
            let key = path.rsplit('=').next().unwrap();
            let term = Term {
                name: c[&format!("term.{key}.name")].clone(),
                taxonomy: c[&format!("term.{key}.taxonomy")].clone(),
                link: c[&format!("term.{key}.link")].clone(),
            };
            (Page::Term(term), 1)
        }
        "/?author=1" => (Page::Author(user(c)), 1),
        "/?s=hello" => (search("hello"), 1),
        "/?s=nothing" => (search("nothing"), 1),
        "/?p=999" => (Page::NotFound, 1),
        "/?paged=2" => (Page::NotFound, 2),
        other => panic!("no page for {other}"),
    }
}

/// Core's `wp_robots` array before Yoast's filter, and `wp_robots()`'s tag.
fn printed_robots(page: &Page) -> String {
    let mut core = Vec::new();
    if matches!(page, Page::Search { .. }) {
        core.push(("noindex".to_string(), Robot::Flag(true)));
    }
    core.push(("max-image-preview".to_string(), Robot::Text("large".into())));
    let directives: Vec<String> = robots(page, &core)
        .into_iter()
        .map(|(key, value)| match value {
            Robot::Text(text) => format!("{key}:{text}"),
            _ => key,
        })
        .collect();
    format!("<meta name='robots' content='{}' />", directives.join(", "))
}

#[test]
fn heads_are_php_s() {
    let c = context();
    let site = Site {
        url: c["site.url"].clone(),
        name: c["site.name"].clone(),
        description: c["site.description"].clone(),
        locale: c["site.locale"].clone(),
        language: c["site.language"].clone(),
    };
    let mut checked = 0;
    for line in HEADS.lines() {
        let fields: Vec<String> = line.split('\t').map(unescape).collect();
        let (page, paged) = page(&c, &fields[0]);
        let head = head(&site, &page, paged, &TestWp).unwrap();
        assert_eq!(printed_robots(&page), fields[2], "{}", fields[0]);
        assert_eq!(
            format!("<title>{}</title>", head.title),
            fields[3],
            "{}",
            fields[0]
        );
        assert_eq!(
            head.block,
            format!("\n\t{}\n\n", fields[4]),
            "{}",
            fields[0]
        );
        checked += 1;
    }
    assert_eq!(checked, 10);
}

#[test]
fn heads_with_public_profiles_are_php_s() {
    let c = tests::context(PROFILE_CONTEXT);
    let site = context();
    let site = Site {
        url: site["site.url"].clone(),
        name: site["site.name"].clone(),
        locale: site["site.locale"].clone(),
        language: site["site.language"].clone(),
        ..Site::default()
    };
    let pages = [
        ("/?p=1", Some("hello-world"), "admin"),
        ("/?name=second-post", Some("second-post"), "admin"),
        ("/?name=notes-from-jane", Some("notes-from-jane"), "jane"),
        ("/?author=1", None, "admin"),
        ("/?author_name=jane", None, "jane"),
    ];
    for (line, (path, post, login)) in PROFILE_HEADS.lines().zip(pages) {
        let fields: Vec<String> = line.split('\t').map(unescape).collect();
        assert_eq!(fields[0], path);
        let user = tests::user(&c, login);
        let page = match post {
            Some(key) => Page::Single(Box::new(tests::post(&c, key, user))),
            None => Page::Author(user),
        };
        let head = head(&site, &page, 1, &TestWp).unwrap();
        assert_eq!(head.block, format!("\n\t{}\n\n", fields[4]), "{path}");
        assert_eq!(format!("<title>{}</title>", head.title), fields[3]);
    }
}

/// The block of a post by a user with these contact methods, pronouns
/// and biography.
fn profiled(profiles: &[(&str, &str)], pronouns: &str, description: &str) -> String {
    let author = User {
        profiles: profiles
            .iter()
            .map(|(k, v)| (k.to_string(), v.to_string()))
            .collect(),
        pronouns: pronouns.into(),
        description: description.into(),
        ..User::default()
    };
    let post = Post {
        date_gmt: "2026-01-01 00:00:00".into(),
        modified_gmt: "2026-01-01 00:00:00".into(),
        author,
        ..Post::default()
    };
    head(&site(), &Page::Single(Box::new(post)), 1, &TestWp)
        .unwrap()
        .block
}

#[test]
fn empty_profiles_print_as_php_s_empty() {
    let block = profiled(&[("facebook", "0"), ("twitter", "0")], "0", "0");
    assert!(block.contains("<meta name=\"twitter:creator\" content=\"@0\" />"));
    for absent in [
        "article:author",
        "sameAs",
        "pronouns",
        "\"description\":\"0\"",
    ] {
        assert!(!block.contains(absent), "{absent}");
    }
    let block = profiled(&[("facebook", " "), ("twitter", " @@x ")], "<b></b>", "");
    assert!(!block.contains("article:author") && !block.contains("pronouns"));
    assert!(
        block.contains("content=\"@x\"")
            && block.contains("\"sameAs\":[\" \",\"https:\\/\\/x.com\\/ @@x \"]")
    );
    let block = profiled(
        &[("facebook", " f "), ("youtube", "y"), ("tumblr", "y")],
        "",
        "",
    );
    assert!(block.contains("<meta property=\"article:author\" content=\"f\" />"));
    assert!(block.contains("\"sameAs\":[\" f \",\"y\"]") && !block.contains("twitter:creator"));
    let page = Post {
        page: true,
        date_gmt: "2026-01-01 00:00:00".into(),
        modified_gmt: "2026-01-01 00:00:00".into(),
        author: tests::user(&tests::context(PROFILE_CONTEXT), "admin"),
        ..Post::default()
    };
    let block = head(&site(), &Page::Single(Box::new(page)), 1, &TestWp)
        .unwrap()
        .block;
    assert!(!block.contains("article:author") && !block.contains("twitter:creator"));
}

fn site() -> Site {
    Site {
        url: "http://x.test/".into(),
        locale: "en_US".into(),
        ..Site::default()
    }
}

#[test]
fn what_is_not_ported_is_refused() {
    let wp = TestWp;
    let term = |taxonomy: &str| {
        Page::Term(Term {
            taxonomy: taxonomy.into(),
            ..Term::default()
        })
    };
    assert!(
        head(&site(), &term("genre"), 1, &wp)
            .unwrap_err()
            .contains("genre")
    );
    assert!(
        head(&site(), &Page::Home, 2, &wp)
            .unwrap_err()
            .contains("paged")
    );
    let fr = Site {
        locale: "fr_FR".into(),
        ..site()
    };
    assert!(
        head(&fr, &Page::Home, 1, &wp)
            .unwrap_err()
            .contains("fr_FR")
    );
    let query = Site {
        url: "http://x.test/?lang=en".into(),
        ..site()
    };
    let search = Page::Search {
        phrase: "a".into(),
        link: String::new(),
    };
    assert!(head(&query, &search, 1, &wp).unwrap_err().contains("query"));
    let dated = |date: &str| {
        Page::Single(Box::new(Post {
            date_gmt: date.into(),
            ..Post::default()
        }))
    };
    assert!(head(&site(), &dated("2026-10-27T08:08:15"), 1, &wp).is_err());
    let later = Page::Single(Box::new(Post {
        date_gmt: "2026-10-27 08:08:15".into(),
        modified_gmt: "2027".into(),
        ..Post::default()
    }));
    assert!(head(&site(), &later, 1, &wp).unwrap_err().contains("2027"));
    let russian = Page::Single(Box::new(Post {
        content: "Привет".into(),
        date_gmt: "2026-10-27 08:08:15".into(),
        ..Post::default()
    }));
    assert!(
        head(&site(), &russian, 1, &wp)
            .unwrap_err()
            .contains("Cyrillic")
    );
    let with_var = Page::Single(Box::new(Post {
        excerpt: "%%term_title%% %%focuskw%%".into(),
        date_gmt: "2026-10-27 08:08:15".into(),
        ..Post::default()
    }));
    assert!(
        head(&site(), &with_var, 1, &wp)
            .unwrap_err()
            .contains("focuskw")
    );
}

#[test]
fn a_post_s_other_fields_print_as_yoast_prints_them() {
    let author = User {
        name: "Ann".into(),
        posts: 3,
        ..User::default()
    };
    let post = Post {
        title: "T".into(),
        permalink: "http://x.test/?p=5".into(),
        excerpt: "Say \\\"hi\\\" by %%name%%".into(),
        content: vec!["w"; 300].join(" "),
        date_gmt: "2026-01-01 00:00:00".into(),
        modified_gmt: "2026-02-01 00:00:00".into(),
        categories: vec!["Uncategorized".into(), "News".into()],
        tags: vec!["Rust".into()],
        author,
        ..Post::default()
    };
    let block = head(&site(), &Page::Single(Box::new(post)), 1, &TestWp)
        .unwrap()
        .block;
    for expected in [
        "content=\"Say &quot;hi&quot; by Ann\"",
        "<meta property=\"article:modified_time\" content=\"2026-02-01T00:00:00+00:00\" />",
        "<meta name=\"twitter:label2\" content=\"Est. reading time\" />\n\t<meta name=\"twitter:data2\" content=\"2 minutes\" />",
        "\"dateModified\":\"2026-02-01T00:00:00+00:00\",\"mainEntityOfPage\"",
        "\"keywords\":[\"Rust\"],\"articleSection\":{\"1\":\"News\"},\"inLanguage\":\"\"}",
        "\"datePublished\":\"2026-01-01T00:00:00+00:00\",\"dateModified\":\"2026-02-01T00:00:00+00:00\",\"author\"",
        "\"name\":\"Ann\",\"image\"",
    ] {
        assert!(block.contains(expected), "{expected} in {block}");
    }
    assert!(!block.contains("commentCount") && !block.contains("sameAs"));
}

#[test]
fn quiet_singles_print_no_author_and_no_labels() {
    let quiet = |page| Post {
        page,
        date_gmt: "2026-01-01 00:00:00".into(),
        modified_gmt: "2026-01-01 00:00:00".into(),
        ..Post::default()
    };
    let block = head(&site(), &Page::Single(Box::new(quiet(false))), 1, &TestWp)
        .unwrap()
        .block;
    assert!(!block.contains("name=\"author\"") && block.contains("twitter:label1"));
    let block = head(&site(), &Page::Single(Box::new(quiet(true))), 1, &TestWp)
        .unwrap()
        .block;
    assert!(!block.contains("twitter:label"));
}

#[test]
fn noindex_pages_and_empty_urls_print_no_link() {
    let author = Page::Author(User {
        archive: "http://x.test/?author=2".into(),
        ..User::default()
    });
    let block = head(&site(), &author, 1, &TestWp).unwrap().block;
    assert!(!block.contains("canonical") && block.contains("og:url"));
    let search = Page::Search {
        phrase: "a".into(),
        link: String::new(),
    };
    let block = head(&site(), &search, 1, &TestWp).unwrap().block;
    assert!(!block.contains("og:url"));
}

#[test]
fn robots_follow_the_page_and_core_s_directives() {
    let author = |posts| {
        Page::Author(User {
            posts,
            ..User::default()
        })
    };
    let format = Page::Term(Term {
        taxonomy: "post_format".into(),
        ..Term::default()
    });
    let text = |t: &str| Robot::Text(t.into());
    let keys = |page: &Page, core: &[(String, Robot)]| -> Vec<String> {
        robots(page, core).into_iter().map(|(key, _)| key).collect()
    };
    assert_eq!(keys(&author(0), &[]), ["noindex", "follow"]);
    assert_eq!(keys(&format, &[]), ["noindex", "follow"]);
    let core = vec![
        ("nofollow".to_string(), Robot::Flag(true)),
        ("noarchive".to_string(), text("1")),
        ("nosnippet".to_string(), Robot::Flag(true)),
        ("noimageindex".to_string(), Robot::Flag(true)),
        ("empty".to_string(), text("0")),
        ("off".to_string(), Robot::Flag(false)),
    ];
    let follow_only = [("nofollow".to_string(), Robot::Flag(true))];
    assert!(
        robots(&author(1), &follow_only)
            .contains(&("max-image-preview".to_string(), text("large")))
    );
    let ranked = [
        ("x".to_string(), Robot::Flag(true)),
        ("nofollow".to_string(), Robot::Flag(true)),
    ];
    assert_eq!(keys(&author(1), &ranked)[..3], ["index", "nofollow", "x"]);
    let answer = robots(&author(1), &core);
    assert_eq!(answer[0], ("index".to_string(), Robot::Flag(true)));
    assert!(answer.contains(&("max-image-preview".to_string(), text("none"))));
    assert!(
        !answer
            .iter()
            .any(|(key, _)| ["follow", "empty", "off", "archive"].contains(&key.as_str()))
    );
}

#[test]
fn urls_decode_and_encode_as_php_s() {
    assert_eq!(rawurlencode("a b/é~"), "a%20b%2F%C3%A9~");
    assert_eq!(urldecode("a+b%2Fc%zz%C3%A9%"), "a b/c%zzé%");
    assert_eq!(urldecode("%FF"), "");
    assert_eq!(stripslashes("a\\\\b\\0\\"), "a\\b\0");
}

#[test]
fn robots_cross_as_the_json_of_php_s_array() {
    let parsed = |text: &str| robots_from(&crate::json::parse(text).unwrap());
    assert_eq!(parsed("[]"), Some(Vec::new()));
    let robots = parsed("{\"a\":null,\"b\":true,\"c\":false,\"d\":\"x\\\"\"}").unwrap();
    assert_eq!(
        robots,
        vec![
            ("a".to_string(), Robot::Null),
            ("b".to_string(), Robot::Flag(true)),
            ("c".to_string(), Robot::Flag(false)),
            ("d".to_string(), Robot::Text("x\"".into())),
        ]
    );
    assert_eq!(
        robots_json(&robots),
        "{\"a\":null,\"b\":true,\"c\":false,\"d\":\"x\\\"\"}"
    );
    assert_eq!(robots_json(&[]), "[]");
    for refused in ["[true]", "{\"a\":1}", "{\"a\":[]}", "\"a\""] {
        assert_eq!(parsed(refused), None, "{refused}");
    }
}

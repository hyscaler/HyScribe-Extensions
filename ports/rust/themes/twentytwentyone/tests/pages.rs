// SPDX-License-Identifier: AGPL-3.0-or-later
// Test code: a golden that does not parse is a failed test.
#![allow(
    clippy::indexing_slicing,
    clippy::string_slice,
    clippy::unwrap_used,
    clippy::panic
)]

//! The pages PHP WordPress 7.2 printed with Twenty Twenty-One 2.9 active
//! (tests/golden/pages.tsv, recorded by reference/golden.sh) against the
//! port. The test host answers each template tag as PHP answered it on
//! that page where reference/facts.php recorded it; every other tag the
//! host serves prints a mark, which stands for whatever PHP printed there.
//! So every byte the theme prints itself is checked against PHP's, and
//! the host's own output is left to the host's golden suites. The theme's
//! own callbacks on `wp_head`, `wp_footer`, `body_class` and `post_class`
//! are checked against what they printed or added in PHP.

use hyscribe_sdk::Value;
use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::Host;
use hyscribe_theme_twentytwentyone::TwentyTwentyOne;

/// The tags the port prints with or reads bytes from.
const PRINTED: [&str; 54] = [
    "admin_url",
    "bloginfo",
    "body_class",
    "comment_form",
    "dynamic_sidebar",
    "edit_post_link",
    "esc_url",
    "esc_url_raw",
    "get_author_posts_url",
    "get_avatar",
    "get_bloginfo",
    "get_edit_post_link",
    "get_permalink",
    "get_search_query",
    "get_template_directory_uri",
    "get_the_archive_description",
    "get_the_author",
    "get_the_author_meta",
    "get_the_category_list",
    "get_the_content",
    "get_the_date",
    "get_the_permalink",
    "get_the_tag_list",
    "get_the_title",
    "home_url",
    "language_attributes",
    "post_class",
    "single_post_title",
    "the_archive_title",
    "the_author_meta",
    "the_comments_pagination",
    "the_content",
    "the_custom_logo",
    "the_excerpt",
    "the_permalink",
    "the_post_navigation",
    "the_posts_pagination",
    "the_post_thumbnail",
    "the_privacy_policy_link",
    "the_title",
    "wpautop",
    "wp_body_open",
    "wp_footer",
    "wp_get_attachment_caption",
    "wp_get_attachment_image",
    "wp_get_list_item_separator",
    "wp_head",
    "wp_kses",
    "wp_kses_post",
    "wp_link_pages",
    "wp_list_comments",
    "wp_nav_menu",
    "wp_print_inline_script_tag",
    "wp_unique_id",
];

/// The tags the port reads a value of.
const VALUES: [&str; 12] = [
    "comments_template",
    "found_posts",
    "get_comments_number",
    "get_post_format",
    "get_post_thumbnail_id",
    "get_post_type",
    "get_query_var",
    "get_the_author_meta",
    "get_the_ID",
    "single_post_title",
    "wp_get_attachment_metadata",
    "wp_get_post_parent_id",
];

fn mark(name: &str) -> String {
    format!("\u{1}{name}\u{1}")
}

/// A recorded page and what its tags answered.
struct Page {
    options: String,
    path: String,
    status: String,
    body: Vec<u8>,
    facts: Vec<[String; 4]>,
}

fn unescape(field: &str) -> Vec<u8> {
    let mut out = Vec::new();
    let mut chars = field.chars();
    while let Some(c) = chars.next() {
        let c = match c {
            '\\' => match chars.next() {
                Some('t') => '\t',
                Some('n') => '\n',
                Some('r') => '\r',
                Some(other) => other,
                None => '\\',
            },
            c => c,
        };
        out.extend(c.encode_utf8(&mut [0; 4]).as_bytes());
    }
    out
}

fn pages() -> Vec<Page> {
    let golden = include_str!("golden/pages.tsv");
    let mut pages: Vec<Page> = Vec::new();
    for line in golden.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        match fields[0] {
            "page" => pages.push(Page {
                options: fields[1].into(),
                path: fields[2].into(),
                status: fields[3].into(),
                body: unescape(fields[4]),
                facts: Vec::new(),
            }),
            _ => {
                let fact = [fields[1], fields[2], fields[3], fields[4]].map(String::from);
                pages.last_mut().unwrap().facts.push(fact);
            }
        }
    }
    pages
}

fn hex(digits: &str) -> Vec<u8> {
    (0..digits.len())
        .step_by(2)
        .map(|at| u8::from_str_radix(&digits[at..at + 2], 16).unwrap())
        .collect()
}

/// A token of reference/facts.php as a value.
fn value(token: &str) -> Value {
    match token.split_at(1) {
        ("b", "1") => Value::Bool(true),
        ("b", _) => Value::Bool(false),
        ("n", _) => Value::Null,
        ("i", n) => Value::Int(n.parse().unwrap()),
        (_, digits) => Value::Text(String::from_utf8(hex(digits)).unwrap()),
    }
}

/// A token as the bytes PHP prints for it.
fn printed(token: &str) -> Vec<u8> {
    match value(token) {
        Value::Text(text) => text.into_bytes(),
        Value::Int(n) => n.to_string().into_bytes(),
        Value::Bool(true) => b"1".to_vec(),
        _ => Vec::new(),
    }
}

fn key(name: &str, args: &str) -> String {
    let args: Vec<Value> = args
        .split(',')
        .filter(|a| !a.is_empty())
        .map(value)
        .collect();
    format!("{name}{args:?}")
}

/// Whether `page` is `port` with each of the port's marks standing for
/// any bytes.
fn matches(port: &[u8], page: &[u8]) -> bool {
    let mut pieces: Vec<&[u8]> = Vec::new();
    let mut rest = port;
    while let Some(open) = rest.iter().position(|&b| b == 1) {
        pieces.push(&rest[..open]);
        let close = rest[open + 1..].iter().position(|&b| b == 1).unwrap();
        rest = &rest[open + close + 2..];
    }
    pieces.push(rest);
    let (first, last) = (pieces[0], pieces[pieces.len() - 1]);
    if pieces.len() == 1 {
        return port == page;
    }
    if !page.starts_with(first) || !page.ends_with(last) {
        return false;
    }
    let mut at = first.len();
    let end = page.len() - last.len();
    for piece in &pieces[1..pieces.len() - 1] {
        match page[at..end]
            .windows(piece.len().max(1))
            .position(|w| piece.is_empty() || w == *piece)
        {
            Some(found) => at += found + piece.len(),
            None => return false,
        }
    }
    at <= end
}

/// A host answering as PHP did on `page`.
fn host(page: &Page) -> (Host<TwentyTwentyOne>, String) {
    let host = Host::<TwentyTwentyOne>::new();
    host.init().unwrap();
    let fact = |kind: &str, name: &str| {
        let found = page.facts.iter().find(|f| f[0] == kind && f[1] == name);
        found.map(|f| f[3].clone()).unwrap()
    };
    assert_eq!(fact("check", "has_nav_menu"), {
        let primary = page
            .facts
            .iter()
            .find(|f| f[0] == "is" && f[1] == "has_nav_menu");
        primary.unwrap()[3].clone()
    });
    let count = value(&fact("check", "post_count")).int().unwrap();
    host.state(|state| {
        for name in PRINTED {
            state.printed.insert(name.into(), mark(name).into_bytes());
        }
        for name in VALUES {
            state.values.insert(name.into(), Value::Text(mark(name)));
        }
        // The theme has a `searchform.php`, which the host has it render.
        state
            .values
            .insert("get_search_form".into(), Value::Json("{}".into()));
        state.posts = vec![Post::default(); usize::try_from(count).unwrap()];
        for [kind, name, args, token] in &page.facts {
            match kind.as_str() {
                "is" if value(token) == Value::Bool(true) => {
                    state.conditionals.insert(name.clone());
                }
                "print" => {
                    state.printed.insert(key(name, args), printed(token));
                    if name == "single_post_title" {
                        state.values.insert(key(name, args), value(token));
                    }
                }
                "get" => {
                    state.values.insert(key(name, args), value(token));
                }
                "mod" => {
                    state.mods.insert(name.clone(), value(token));
                }
                "option" => {
                    state.options.insert(name.clone(), value(token));
                }
                _ => {}
            }
        }
    });
    let template = String::from_utf8(printed(&fact("check", "template"))).unwrap();
    (host, template)
}

/// The facts of `kind` and `name` on a page, joined.
fn facts(page: &Page, kind: &str, name: &str) -> Vec<u8> {
    let found = page.facts.iter().filter(|f| f[0] == kind && f[1] == name);
    found.flat_map(|f| printed(&f[3])).collect()
}

/// The pages whose loop holds one post at most, which the test host's one
/// answer for each tag can stand for.
fn one_post_pages() -> Vec<Page> {
    let pages: Vec<Page> = pages()
        .into_iter()
        .filter(|page| {
            let count = page.facts.iter().find(|f| f[1] == "post_count").unwrap();
            value(&count[3]).int().unwrap() <= 1
        })
        .collect();
    assert_eq!(pages.len(), 65);
    pages
}

#[test]
fn the_pages_print_as_php_prints_them() {
    for page in one_post_pages() {
        let (host, template) = host(&page);
        let port = host.render(&template).unwrap();
        let shown = String::from_utf8_lossy(&port);
        assert!(
            matches(&port, &page.body),
            "{} {} {} ({template}):\n{shown}",
            page.status,
            page.options,
            page.path,
        );
    }
}

#[test]
fn the_head_and_footer_callbacks_print_as_php_prints_them() {
    for page in one_post_pages() {
        let (host, _) = host(&page);
        let head = host.action("wp_head", &[]);
        let pingback = facts(&page, "printed", "twenty_twenty_one_pingback_header");
        assert!(matches(head.as_bytes(), &pingback), "{} {head}", page.path);
        let footer = host.action("wp_footer", &[]);
        let php = [
            facts(&page, "printed", "twenty_twenty_one_supports_js"),
            facts(&page, "printed", "the_switch"),
        ]
        .concat();
        assert!(
            matches(footer.as_bytes(), &php),
            "{} {} {footer}",
            page.options,
            page.path
        );
    }
}

#[test]
fn the_body_and_post_classes_are_php_s() {
    for page in one_post_pages() {
        let (host, _) = host(&page);
        let classes = match host.filter("body_class", Value::Json("[]".into()), &[]) {
            Value::Json(list) => list
                .trim_matches(['[', ']'])
                .replace('"', "")
                .replace(',', " "),
            other => panic!("{other:?}"),
        };
        let php = String::from_utf8(facts(&page, "print", "body_class")).unwrap();
        assert!(
            php.ends_with(&format!(" {classes}\"")),
            "{} {php} {classes}",
            page.path
        );
        let post = facts(&page, "print", "post_class");
        if !post.is_empty() {
            assert_eq!(
                host.filter("post_class", Value::Json("[]".into()), &[]),
                Value::Json("[\"entry\"]".into())
            );
            assert!(post.ends_with(b" entry\""));
        }
    }
}

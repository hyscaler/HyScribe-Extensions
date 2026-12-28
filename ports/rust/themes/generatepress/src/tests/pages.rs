// SPDX-License-Identifier: AGPL-3.0-or-later
// Test code: a golden that does not parse is a failed test.
#![allow(clippy::string_slice)]

//! The pages PHP WordPress 7.2 printed with GeneratePress 3.6.1 active
//! (tests/golden/pages.tsv, recorded by reference/golden.sh) against the
//! port. The test host answers each template tag as PHP answered it on
//! that page where reference/facts.php recorded it; every other tag the
//! host serves prints a mark, which stands for whatever PHP printed there.
//! So every byte the theme prints itself is checked against PHP's, and the
//! host's own output is left to the host's golden suites. The dynamic CSS,
//! the body classes and the theme's own callbacks on `wp_head` and
//! `wp_footer` are checked against what PHP printed or added.

use alloc::collections::BTreeMap;
use alloc::rc::Rc;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use alloc::{format, vec};
use core::cell::RefCell;

use hyscribe_sdk::Value;
use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::Host;

use crate::GeneratePress;
use crate::php::Php;

/// The tags the port prints with, each a mark where no fact holds what
/// PHP printed for the port's arguments; `the_title`, the posts links and
/// the featured image are always recorded with them.
const PRINTED: [&str; 18] = [
    "wp_print_inline_script_tag",
    "body_class",
    "bloginfo",
    "comment_form",
    "dynamic_sidebar",
    "language_attributes",
    "post_class",
    "the_archive_description",
    "the_archive_title",
    "the_content",
    "the_excerpt",
    "the_posts_pagination",
    "wp_body_open",
    "wp_footer",
    "wp_head",
    "wp_link_pages",
    "wp_list_comments",
    "wp_nav_menu",
];

/// The tags and host functions the port reads a value of.
const VALUES: [&str; 18] = [
    "get_search_form",
    "admin_url",
    "get_bloginfo",
    "esc_url",
    "get_author_posts_url",
    "get_avatar_url",
    "get_permalink",
    "get_post_field",
    "get_queried_object_id",
    "get_the_author",
    "get_the_author_meta",
    "get_the_category_list",
    "get_the_date",
    "get_the_ID",
    "get_the_tag_list",
    "get_the_title",
    "home_url",
    "the_title_attribute",
];

fn mark(name: &str) -> String {
    format!("\u{1}{name}\u{1}")
}

/// A recorded page and what its tags answered.
pub(super) struct Page {
    options: String,
    pub(super) path: String,
    status: String,
    body: Vec<u8>,
    facts: Vec<[String; 4]>,
}

pub(super) fn unescape(field: &str) -> Vec<u8> {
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
    let golden = include_str!("../../tests/golden/pages.tsv");
    let mut pages: Vec<Page> = Vec::new();
    for line in golden.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        match fields[0] {
            "page" => pages.push(Page {
                options: fields[1].into(),
                path: fields[2].into(),
                status: fields[3].into(),
                body: without_adjacent(unescape(fields[4])),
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

/// A page without a single post's links to its adjacent posts, which the
/// host does not serve (README), so the port prints no navigation there.
fn without_adjacent(body: Vec<u8>) -> Vec<u8> {
    let text = String::from_utf8(body).unwrap();
    let start = "\t\t<nav id=\"nav-below\" class=\"post-navigation\"";
    let Some(at) = text.find(start) else {
        return text.into_bytes();
    };
    let end = at + text[at..].find("</nav>\n\t\t").unwrap() + "</nav>\n\t\t".len();
    let nav = &text[at..end];
    if !nav.contains(" rel=\"prev\">") && !nav.contains(" rel=\"next\">") {
        return text.into_bytes();
    }
    [&text[..at], &text[end..]].concat().into_bytes()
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
        ("j", digits) => Value::Json(String::from_utf8(hex(digits)).unwrap()),
        (_, digits) => Value::Text(String::from_utf8(hex(digits)).unwrap()),
    }
}

/// A token's text.
fn text(token: &str) -> String {
    String::from_utf8(printed(token)).unwrap()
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

/// A percent-encoded query value, decoded.
fn decode(text: &str) -> String {
    let bytes = text.as_bytes();
    let mut out = Vec::new();
    let mut at = 0;
    while at < bytes.len() {
        match bytes[at] {
            b'%' => {
                out.extend(hex(&text[at + 1..at + 3]));
                at += 3;
            }
            b'+' => {
                out.push(b' ');
                at += 1;
            }
            byte => {
                out.push(byte);
                at += 1;
            }
        }
    }
    String::from_utf8(out).unwrap()
}

/// The options of a page's query string, decoded, in order.
fn options(page: &Page) -> Vec<(String, String)> {
    page.options
        .split('&')
        .filter_map(|pair| pair.split_once('='))
        .map(|(name, value)| (decode(name), decode(value)))
        .collect()
}

/// The JSON a page's options give `name`, if any.
fn option_json(page: &Page, name: &str) -> Option<String> {
    options(page)
        .into_iter()
        .find_map(|(key, value)| (key == name).then_some(value))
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

/// Where the port's page stops matching PHP's: the first of the port's
/// pieces between marks not found in order, and PHP's bytes from there.
fn first_difference(port: &[u8], page: &[u8]) -> String {
    let mut at = 0;
    let mut rest = port;
    loop {
        let open = rest.iter().position(|&b| b == 1).unwrap_or(rest.len());
        let piece = &rest[..open];
        let found = page[at..]
            .windows(piece.len().max(1))
            .position(|w| piece.is_empty() || w == piece);
        match found {
            Some(found) if open < rest.len() => {
                at += found + piece.len();
                let close = rest[open + 1..].iter().position(|&b| b == 1).unwrap();
                rest = &rest[open + close + 2..];
            }
            _ => {
                // Where the piece parts from PHP's bytes at the best start.
                let rest = &page[at..];
                let (from, same) = (0..rest.len().min(4096))
                    .map(|from| {
                        let same = piece.iter().zip(&rest[from..]).take_while(|(a, b)| a == b);
                        (from, same.count())
                    })
                    .max_by_key(|&(_, same)| same)
                    .unwrap_or((0, 0));
                let lead = same.saturating_sub(100);
                return format!(
                    "port: {:?}\nphp:  {:?}",
                    String::from_utf8_lossy(&piece[lead..(same + 200).min(piece.len())]),
                    String::from_utf8_lossy(
                        &rest[from + lead..(from + same + 200).min(rest.len())]
                    )
                );
            }
        }
    }
}

/// How many posts PHP's loop printed.
fn articles(page: &Page) -> usize {
    page.body
        .windows(13)
        .filter(|w| w == b"<article id=\"")
        .count()
}

/// The pages whose loop holds one post at most, which the test host's one
/// answer for each tag can stand for.
pub(super) fn one_post_pages() -> Vec<Page> {
    pages()
        .into_iter()
        .filter(|page| articles(page) <= 1)
        .collect()
}

/// A host answering as PHP did on `page`.
pub(super) fn host(page: &Page) -> (Host<GeneratePress>, String) {
    let host = Host::<GeneratePress>::new();
    host.init().unwrap();
    let fact = |kind: &str, name: &str| {
        let found = page.facts.iter().find(|f| f[0] == kind && f[1] == name);
        found.map(|f| f[3].clone()).unwrap()
    };
    let content = page.options.contains("_v=content");
    host.state(|state| {
        for name in PRINTED {
            state.printed.insert(name.into(), mark(name).into_bytes());
        }
        // reference/cut.py leaves what these print as a fixed mark, which
        // must stand where the port prints them.
        for name in ["wp_head", "wp_footer"] {
            let cut = format!("<!--gp:{name}-->").into_bytes();
            state.printed.insert(name.into(), cut);
        }
        for name in VALUES {
            state.values.insert(name.into(), Value::Text(mark(name)));
        }
        state
            .values
            .insert("esc_url[Text(\"\")]".into(), Value::Text(String::new()));
        state.posts = vec![Post::default(); articles(page)];
        state.values.insert(
            "comments_template".into(),
            Value::Text("comments.php".into()),
        );
        // The fallback menu lists the default install's one published page.
        state.found.posts = vec![Post {
            id: 2,
            post_type: "page".into(),
            status: "publish".into(),
            title: "Sample Page".into(),
            ..Post::default()
        }];
        state
            .options
            .insert("stylesheet".into(), Value::Text("generatepress".into()));
        for (name, option) in [
            ("_gp", "generate_settings"),
            ("_gps", "generate_spacing_settings"),
        ] {
            if let Some(json) = option_json(page, name) {
                state.options.insert(option.into(), Value::Json(json));
            }
        }
        // The variant's own options, and its theme mods as one level of
        // `theme_mods_generatepress[...]`, or the content's.
        let mut mods = Vec::new();
        for (name, value) in options(page) {
            match name.strip_prefix("theme_mods_generatepress[") {
                Some(key) => mods.push((key.trim_end_matches(']').to_string(), value)),
                None if !name.starts_with('_') && !name.contains('[') => {
                    state.options.insert(name, Value::Text(value));
                }
                None => {}
            }
        }
        if content && mods.is_empty() {
            mods.push(("custom_logo".into(), "931".into()));
        }
        for (name, value) in mods {
            state.mods.insert(name, Value::Text(value));
        }
        if content {
            state.attachments.insert(
                931,
                hyscribe_sdk::test::Attachment {
                    url: mark("logo"),
                    metadata: "{\"width\":500,\"height\":150}".into(),
                    sizes: [("full".to_string(), (mark("logo"), 500, 150, false))]
                        .into_iter()
                        .collect(),
                    image: mark("image"),
                },
            );
            // An image uploaded without its metadata.
            state.attachments.insert(
                942,
                hyscribe_sdk::test::Attachment {
                    url: mark("bare"),
                    metadata: String::new(),
                    sizes: [("full".to_string(), (mark("bare"), 0, 0, false))]
                        .into_iter()
                        .collect(),
                    image: mark("image"),
                },
            );
        }
        for area in [
            "sidebar-1",
            "sidebar-2",
            "header",
            "footer-1",
            "footer-2",
            "footer-3",
            "footer-4",
            "footer-5",
            "footer-bar",
            "top-bar",
        ] {
            let printed = mark("dynamic_sidebar").into_bytes();
            state
                .printed
                .insert(format!("dynamic_sidebar[{area}]"), printed);
        }
        for format in ["c", "F j, Y", "g:i a"] {
            let call = format!("get_date_from_gmt({:?}, {format:?})", "");
            state.dates.insert(call, mark("date"));
        }
        for [kind, name, args, token] in &page.facts {
            match kind.as_str() {
                "is" if value(token) == Value::Bool(true) => {
                    state.conditionals.insert(key(name, args));
                }
                "print" => {
                    state.printed.insert(key(name, args), printed(token));
                }
                "get" => {
                    state.values.insert(key(name, args), value(token));
                }
                "option" => {
                    state.options.insert(name.clone(), value(token));
                }
                "check" if name == "time" => {
                    state.now = value(token).int().unwrap();
                }
                "printed" if name == "post" => {
                    let row = Php::from_value(&Value::Json(text(token)));
                    let field = |at: &str| row.key(at).to_php_string();
                    let post = Post {
                        id: row.key("0").intval().unsigned_abs(),
                        post_type: field("1"),
                        status: field("2"),
                        parent: row.key("3").intval().unsigned_abs(),
                        title: field("4"),
                        date_gmt: field("5"),
                        modified_gmt: field("6"),
                        ..Post::default()
                    };
                    state.posts = vec![post; articles(page).max(1)];
                }
                "printed" if name == "pages" => {
                    let rows = Php::from_value(&Value::Json(text(token)));
                    state.found.posts = rows
                        .members()
                        .into_iter()
                        .map(|(_, row)| Post {
                            id: row.key("0").intval().unsigned_abs(),
                            parent: row.key("1").intval().unsigned_abs(),
                            title: row.key("2").to_php_string(),
                            post_type: "page".into(),
                            status: "publish".into(),
                            ..Post::default()
                        })
                        .collect();
                }
                "meta" if !text(token).is_empty() => {
                    let id = value(args).int().unwrap().unsigned_abs();
                    let key = (hyscribe_sdk::ObjectKind::Post, id, name.clone());
                    state.meta.insert(key, vec![value(token)]);
                }
                "date" => {
                    let call = format!("get_date_from_gmt({:?}, {name:?})", text(args));
                    state.dates.insert(call, text(token));
                }
                _ => {}
            }
        }
    });
    if let Some(json) = option_json(page, "_f") {
        let added = Php::from_value(&Value::Json(json));
        for (hook, answer) in added.members() {
            let answer = crate::site::to_value(&answer);
            host.add(&hook, 1000, move |_| answer.clone());
        }
    }
    let template = String::from_utf8(printed(&fact("check", "template"))).unwrap();
    (host, template)
}

/// The facts of `kind` and `name` on a page, joined.
fn facts(page: &Page, kind: &str, name: &str) -> Vec<u8> {
    let found = page.facts.iter().filter(|f| f[0] == kind && f[1] == name);
    found.flat_map(|f| printed(&f[3])).collect()
}

#[test]
fn the_goldens_hold_every_variant() {
    assert_eq!(pages().len(), 217);
}

#[test]
fn the_pages_print_as_php_prints_them() {
    let pages = one_post_pages();
    assert_eq!(pages.len(), 215);
    let differ: Vec<String> = pages
        .iter()
        .filter_map(|page| {
            let (host, template) = host(page);
            let port = host.render(&template).unwrap();
            (!matches(&port, &page.body)).then(|| {
                format!(
                    "{} {} {} ({template}):\n{}",
                    page.status,
                    page.options,
                    page.path,
                    first_difference(&port, &page.body),
                )
            })
        })
        .collect();
    assert!(
        differ.is_empty(),
        "{} differ:\n{}",
        differ.len(),
        differ.join("\n")
    );
}

#[test]
fn the_theme_s_actions_run_as_often_as_php_s() {
    for page in one_post_pages() {
        let (host, template) = host(&page);
        let php = json_fact(&page, "did").members();
        let counts: Rc<RefCell<BTreeMap<String, i64>>> = Rc::default();
        for (hook, _) in &php {
            let (counts, name) = (counts.clone(), hook.clone());
            host.add(hook, 10, move |_| {
                *counts.borrow_mut().entry(name.clone()).or_default() += 1;
                Value::Null
            });
        }
        host.render(&template).unwrap();
        // The test host prints these as marks, without their callbacks.
        for printed in ["wp_head", "wp_footer"] {
            host.action(printed, &[]);
        }
        for (hook, ran) in php {
            let ours = counts.borrow().get(&hook).copied().unwrap_or(0);
            assert_eq!(ours, ran.intval(), "{hook} {} {}", page.options, page.path);
        }
    }
}

#[test]
fn the_dynamic_css_is_php_s() {
    for page in pages() {
        let (host, _) = host(&page);
        // PHP's oracle keeps no cached CSS, so the port's cache is not
        // written either.
        host.state(|state| state.fails.insert("options.update"));
        host.action("wp_enqueue_scripts", &[]);
        let port = host.state(|state| {
            let style = hyscribe_sdk::assets::AssetKind::Style;
            let found = state.inline.iter().find(|(kind, handle, _, before)| {
                *kind == style && handle == "generate-style" && !before
            });
            found.map(|(_, _, data, _)| data.clone()).unwrap()
        });
        let php = String::from_utf8(facts(&page, "printed", "generate-style-inline-css")).unwrap();
        let php = Php::from_value(&Value::Json(php));
        let php = php.key("0").to_php_string();
        assert_eq!(port.trim(), php, "{} {}", page.options, page.path);
    }
}

#[test]
fn the_head_and_footer_callbacks_print_as_php_prints_them() {
    for page in pages() {
        let (host, _) = host(&page);
        let head = host.action("wp_head", &[]);
        let php = [
            facts(&page, "printed", "generate_add_viewport"),
            facts(&page, "printed", "generate_pingback_header"),
        ]
        .concat();
        assert!(matches(head.as_bytes(), &php), "{} {head}", page.path);
        let footer = host.action("wp_footer", &[]);
        let php = [
            facts(&page, "printed", "generate_do_a11y_scripts"),
            facts(&page, "printed", "generate_clone_sidebar_navigation"),
            facts(&page, "printed", "generate_do_search_modal"),
        ]
        .concat();
        assert!(
            matches(footer.as_bytes(), &php),
            "{} {} {footer}",
            page.options,
            page.path
        );
        // A mark of another callback's tag matches anything, so the clone
        // is checked on its own.
        let clone = !facts(&page, "printed", "generate_clone_sidebar_navigation").is_empty();
        assert_eq!(
            footer.contains("sidebar-nav-mobile"),
            clone,
            "{}",
            page.options
        );
    }
}

#[test]
fn the_body_classes_are_php_s() {
    for page in pages() {
        let (host, _) = host(&page);
        let classes = match host.filter("body_class", Value::Json("[]".into()), &[]) {
            Value::Json(list) => list
                .trim_matches(['[', ']'])
                .replace('"', "")
                .replace(',', " "),
            other => panic!("{other:?}"),
        };
        let php = String::from_utf8(facts(&page, "print", "body_class")).unwrap();
        // The theme's classes come last, after core's.
        assert!(
            php.trim_end_matches('"').ends_with(&format!(" {classes}")),
            "{} {} {php} {classes}",
            page.options,
            page.path
        );
    }
}

/// A fact holding JSON, read as a PHP value.
fn json_fact(page: &Page, name: &str) -> Php {
    let json = String::from_utf8(facts(page, "printed", name)).unwrap();
    Php::from_value(&Value::Json(json))
}

#[test]
fn the_queued_styles_and_scripts_are_php_s() {
    for page in pages() {
        let (host, _) = host(&page);
        host.action("wp_enqueue_scripts", &[]);
        let port: Vec<Php> = host.state(|state| {
            let enqueued = state.enqueued.clone();
            let mut queued = Vec::new();
            for (kind, handle) in enqueued {
                let kind_name = match kind {
                    hyscribe_sdk::assets::AssetKind::Style => "style",
                    _ => "script",
                };
                let asset = state
                    .assets
                    .iter()
                    .find(|a| a.kind == kind && a.handle == handle);
                let (file, version) = asset.map_or((String::new(), String::new()), |asset| {
                    (asset.src.clone(), asset.version.clone().unwrap_or_default())
                });
                let before: Vec<Php> = state
                    .inline
                    .iter()
                    .filter(|(k, h, _, before)| *k == kind && *h == handle && *before)
                    .map(|(_, _, data, _)| Php::Str(data.clone()))
                    .collect();
                let before = match before.is_empty() {
                    true => Php::Bool(false),
                    false => Php::Arr(
                        before
                            .into_iter()
                            .enumerate()
                            .map(|(at, data)| (at.to_string(), data))
                            .collect(),
                    ),
                };
                queued.push(Php::Arr(
                    [
                        Php::Str(kind_name.into()),
                        Php::Str(handle),
                        Php::Str(file),
                        Php::Str(version),
                        before,
                    ]
                    .into_iter()
                    .enumerate()
                    .map(|(at, item)| (at.to_string(), item))
                    .collect(),
                ));
            }
            queued
        });
        let mut php: Vec<Php> = json_fact(&page, "queued")
            .members()
            .into_iter()
            .map(|(_, q)| q)
            .collect();
        let mut port = port;
        let order = |q: &Php| {
            format!(
                "{}{}",
                q.key("0").to_php_string(),
                q.key("1").to_php_string()
            )
        };
        php.sort_by_key(order);
        port.sort_by_key(order);
        assert_eq!(port, php, "{} {}", page.options, page.path);
    }
}

#[test]
fn the_theme_setup_is_php_s() {
    for page in &pages() {
        setup_is_php_s(page);
    }
}

fn setup_is_php_s(page: &Page) {
    let (host, _) = host(page);
    host.action("after_setup_theme", &[]);
    host.action("widgets_init", &[]);
    let php_supports = json_fact(page, "supports");
    let names: Vec<String> = host.state(|state| {
        state
            .supports
            .iter()
            .map(|(name, _)| name.clone())
            .collect()
    });
    let php_names: Vec<String> = php_supports
        .members()
        .into_iter()
        .map(|(name, _)| name)
        .collect();
    for name in &names {
        assert!(php_names.contains(name), "{name}");
    }
    for name in &php_names {
        // Core's own, which add_editor_style(), register_sidebar() and
        // register_nav_menus() add.
        let core = [
            "widgets",
            "menus",
            "widgets-block-editor",
            "core-block-patterns",
            "editor-style",
        ];
        assert!(
            names.contains(name) || core.contains(&name.as_str()),
            "{name}"
        );
    }
    host.state(|state| {
        for (name, args) in &state.supports {
            if let Some(Value::Json(json)) = args.first() {
                let ours = Php::from_value(&Value::Json(json.clone()));
                let theirs = php_supports.key(name).key("0");
                match name.as_str() {
                    "post-formats" | "html5" | "editor-color-palette" => {
                        assert_eq!(ours, theirs, "{name}");
                    }
                    _ => {
                        for (key, value) in ours.members() {
                            assert_eq!(
                                theirs.key(&key).to_php_string(),
                                value.to_php_string(),
                                "{name} {key}"
                            );
                        }
                    }
                }
            }
        }
        let php_menus = json_fact(page, "menus");
        let menus: Vec<(String, Php)> = state
            .nav_menus
            .iter()
            .map(|(id, name)| (id.clone(), Php::Str(name.clone())))
            .collect();
        assert_eq!(Php::Arr(menus), php_menus);
        // generate_setup()'s width; PHP narrows it by layout on `wp`, which
        // the host does not fire to extensions.
        assert_eq!(state.content_width, Some(1200));
        let styles: Vec<Php> = state
            .editor_styles
            .iter()
            .map(|s| Php::Str(s.clone()))
            .collect();
        // Core's add_editor_style() adds the first file's `-rtl.css` on a
        // right to left site: the host's part, not the theme's.
        let rtl = Php::Str(styles.first().map_or(String::new(), |first| {
            first.to_php_string().replace(".css", "-rtl.css")
        }));
        let php_styles: Vec<Php> = json_fact(page, "editor_styles")
            .members()
            .into_iter()
            .map(|(_, s)| s)
            .filter(|s| *s != rtl)
            .collect();
        assert_eq!(styles, php_styles);
        let php_sidebars = json_fact(page, "sidebars").members();
        assert_eq!(state.sidebars.len(), php_sidebars.len());
        for (ours, (_, theirs)) in state.sidebars.iter().zip(php_sidebars) {
            let ours = Php::from_value(&Value::Json(ours.clone()));
            for (key, value) in ours.members() {
                assert_eq!(theirs.key(&key), value, "{key}");
            }
        }
    });
}

/// A `filter` fact's value as PHP printed it.
fn filtered(page: &Page, name: &str, args: &str) -> Value {
    let found = page
        .facts
        .iter()
        .find(|f| f[0] == "filter" && f[1] == name && f[2] == args);
    value(&found.unwrap()[3])
}

/// A token's text, for the arguments of a `filter` fact.
fn token(text: &str) -> String {
    format!(
        "s{}",
        text.bytes().map(|b| format!("{b:02x}")).collect::<String>()
    )
}

#[test]
fn the_theme_s_filters_answer_as_php_s() {
    let mut checked_classes = 0;
    for page in pages()
        .iter()
        .filter(|page| page.facts.iter().any(|f| f[0] == "filter"))
    {
        let (host, _) = host(page);
        let text = |t: &str| Value::Text(t.into());
        let json = |t: &str| Value::Json(t.into());
        let php_text = |v: Value| match v {
            Value::Text(t) => t,
            other => Php::from_value(&other).to_php_string(),
        };
        let ours = host.filter("excerpt_more", text(" [&hellip;]"), &[]);
        let (ours, php) = (php_text(ours), php_text(filtered(page, "excerpt_more", "")));
        assert!(matches(ours.as_bytes(), php.as_bytes()), "{ours} {php}");
        let ours = host.filter(
            "the_content_more_link",
            text("<a class=\"more-link\">More</a>"),
            &[text("More")],
        );
        let (ours, php) = (
            php_text(ours),
            php_text(filtered(page, "the_content_more_link", "")),
        );
        assert!(matches(ours.as_bytes(), php.as_bytes()), "{ours} {php}");
        let parent = json(r#"{"classes":["menu-item","menu-item-has-children"]}"#);
        let leaf = json(r#"{"classes":["menu-item"]}"#);
        for location in ["primary", "other"] {
            let menu = json(&format!(
                r#"{{"theme_location":"{location}","container_class":"main-nav"}}"#
            ));
            for depth in [0, 1] {
                let ours = host.filter(
                    "nav_menu_item_title",
                    text("Item"),
                    &[parent.clone(), menu.clone(), Value::Int(depth)],
                );
                let php = filtered(
                    page,
                    "nav_menu_item_title",
                    &format!("{},i{depth}", token(location)),
                );
                assert_eq!(
                    php_text(ours),
                    php_text(php),
                    "{} {location} {depth}",
                    page.options
                );
            }
            let ours = host.filter(
                "nav_menu_link_attributes",
                json(r##"{"href":"#"}"##),
                &[parent.clone(), menu.clone(), Value::Int(0)],
            );
            let php = filtered(page, "nav_menu_link_attributes", &token(location));
            assert_eq!(
                Php::from_value(&ours),
                Php::from_value(&json(&php_text(php))),
                "{} {location}",
                page.options
            );
        }
        let other = json(r#"{"theme_location":"primary","container_class":"other"}"#);
        let main = json(r#"{"theme_location":"primary","container_class":"main-nav"}"#);
        for (args, item, menu) in [("other-container", &parent, &other), ("leaf", &leaf, &main)] {
            let ours = host.filter(
                "nav_menu_item_title",
                text("Item"),
                &[item.clone(), menu.clone(), Value::Int(0)],
            );
            let php = filtered(page, "nav_menu_item_title", &format!("{},i0", token(args)));
            assert_eq!(php_text(ours), php_text(php), "{args}");
        }
        let ours = host.filter(
            "nav_menu_link_attributes",
            json(r##"{"href":"#"}"##),
            &[parent.clone(), other.clone(), Value::Int(0)],
        );
        let php = filtered(page, "nav_menu_link_attributes", &token("other-container"));
        assert_eq!(
            Php::from_value(&ours),
            Php::from_value(&json(&php_text(php)))
        );
        let ours = host.filter(
            "navigation_markup_template",
            text("<nav class=\"navigation %1$s\">%3$s</nav>"),
            &[text("pagination")],
        );
        assert_eq!(
            php_text(ours),
            php_text(filtered(page, "navigation_markup_template", ""))
        );
        let ours = host.filter(
            "img_caption_shortcode_width",
            Value::Int(310),
            &[json("[]"), text("")],
        );
        let php = filtered(page, "img_caption_shortcode_width", "");
        assert_eq!(
            Php::from_value(&ours).intval(),
            Php::from_value(&php).intval()
        );
        // Recorded on single posts and pages, whose type the host answers.
        let classes = page
            .facts
            .iter()
            .find(|f| f[0] == "filter" && f[1] == "post_class");
        if let Some(fact) = classes {
            let ours = host.filter(
                "post_class",
                json(r#"["post","hentry","x"]"#),
                &[json("[]"), Value::Int(0)],
            );
            let php = Php::from_value(&json(&php_text(value(&fact[3]))));
            assert_eq!(Php::from_value(&ours), php, "{}", page.path);
            checked_classes += 1;
        }
    }
    assert!(checked_classes > 0);
}

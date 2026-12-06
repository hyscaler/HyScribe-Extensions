// SPDX-License-Identifier: AGPL-3.0-or-later

//! The sitemaps built from what a host answers the live reads, the
//! answers taken from the rows PHP gave (`reference/sitemaps.sh`), against
//! PHP's sitemaps.

use std::collections::BTreeMap;

use hyscribe_sdk::test::{Host as TestHost, State};

use super::*;
use crate::Yoast;
use crate::sitemap::build;
use crate::tests::unescape;

const ROWS: [&str; 2] = [
    include_str!("../../../tests/golden/sitemap-rows.tsv"),
    include_str!("../../../tests/golden/sitemap-rows-ttd.tsv"),
];
const SITEMAPS: [&str; 2] = [
    include_str!("../../../tests/golden/sitemaps.tsv"),
    include_str!("../../../tests/golden/sitemaps-ttd.tsv"),
];

type Kinds = BTreeMap<String, Vec<Vec<String>>>;

/// A state's rows by kind.
fn rows_of(state: &str) -> Kinds {
    let mut rows: Kinds = BTreeMap::new();
    for line in ROWS.iter().flat_map(|rows| rows.lines()) {
        let f: Vec<String> = line.split('\t').map(unescape).collect();
        if f[1] == state {
            rows.entry(f[0].clone()).or_default().push(f[2..].to_vec());
        }
    }
    rows
}

/// A statement's answer as the test host holds it.
type Answered = (
    String,
    Vec<String>,
    Vec<Vec<Option<Vec<u8>>>>,
    u64,
    u64,
    Option<String>,
);

fn answered(rows: &[Vec<String>]) -> Result<Answered, hyscribe_sdk::SdkError> {
    let width = rows.first().map_or(0, Vec::len);
    let columns = (0..width).map(|at| format!("c{at}")).collect();
    let rows = rows
        .iter()
        .map(|row| row.iter().map(|f| Some(f.as_bytes().to_vec())).collect())
        .collect();
    Ok((String::new(), columns, rows, 1, 0, None))
}

fn answer(state: &mut State, rows: &[Vec<String>]) {
    state.answers.push_back(answered(rows));
}

fn give(state: &mut State, name: &str, args: &[Value], value: impl Into<Value>) {
    state.values.insert(format!("{name}{args:?}"), value.into());
}

fn pick(rows: &[Vec<String>], at: &[usize]) -> Vec<Vec<String>> {
    rows.iter()
        .map(|row| at.iter().map(|i| row[*i].clone()).collect())
        .collect()
}

fn one(text: &str) -> Vec<Vec<String>> {
    vec![vec![text.to_string()]]
}

/// Content with an image WordPress inserted for each of `images`.
fn stand_ins(images: &str) -> String {
    let images = images.split('\x1f').filter(|i| !i.is_empty());
    images
        .map(|i| format!("<img src=\"{i}\" class=\"wp-image-1\">"))
        .collect()
}

/// What the host answers for a post type's count and dates, and the posts
/// of its sitemap page.
fn answer_posts(s: &mut State, rows: &Kinds, ty: &str, page: u64) {
    let posts = rows.get("post").cloned().unwrap_or_default();
    let of: Vec<&Vec<String>> = posts.iter().filter(|p| p[0] == ty).collect();
    answer(s, &one(&of.len().to_string()));
    let types = rows.get("type").cloned().unwrap_or_default();
    let last = types
        .iter()
        .find(|t| t[0] == ty)
        .map_or("", |t| t[1].as_str());
    answer(s, &one(last));
    if page == 0 {
        return;
    }
    let start = (page as usize - 1) * 1000;
    for chunk in of.get(start..).unwrap_or_default().chunks(100).take(10) {
        answer(
            s,
            &pick(
                &chunk.iter().map(|p| (*p).clone()).collect::<Vec<_>>(),
                &[1],
            ),
        );
        for p in chunk {
            let id: u64 = p[1].parse().unwrap();
            s.posts.push(hyscribe_sdk::query::Post {
                id,
                content: stand_ins(&p[7]),
                modified_gmt: p[3].clone(),
                date_gmt: p[4].clone(),
                ..Default::default()
            });
            give(s, "get_permalink", &[int(id)], p[2].as_str());
            for (key, value) in [("meta-robots-noindex", &p[5]), ("canonical", &p[6])] {
                if !value.is_empty() && value != "0" {
                    let key = (ObjectKind::Post, id, format!("_yoast_wpseo_{key}"));
                    s.meta.insert(key, vec![value.as_str().into()]);
                }
            }
        }
    }
}

/// What the host answers for a taxonomy's index entry or sitemap page.
fn answer_terms(s: &mut State, rows: &Kinds, tax: &str, page: u64) {
    let terms = rows.get("term").cloned().unwrap_or_default();
    let of: Vec<&Vec<String>> = terms.iter().filter(|t| t[0] == tax).collect();
    let args = |fields: &str, offset: u64| {
        let args = format!(
            "{{\"taxonomy\":\"{tax}\",\"hide_empty\":true,\"fields\":\"{fields}\",\"offset\":{offset},\"number\":1000}}"
        );
        [Value::Json(args)]
    };
    if page == 0 {
        let ids: Vec<&str> = of.iter().map(|t| t[1].as_str()).collect();
        let listed = Value::Json(format!("[{}]", ids.join(",")));
        give(s, "get_terms", &args("ids", 0), listed);
        let taxonomies = rows.get("taxonomy").cloned().unwrap_or_default();
        if let Some(found) = taxonomies.iter().find(|t| t[0] == tax) {
            answer(s, &one(found[2].split('\x1f').next().unwrap()));
        }
        return;
    }
    let listed: Vec<String> = of
        .iter()
        .map(|t| {
            let description = hyscribe_sdk::json::string(&stand_ins(&t[6]));
            format!("{{\"term_id\":{},\"description\":{description}}}", t[1])
        })
        .collect();
    let own: Vec<String> = of
        .iter()
        .filter(|t| t[4] == "noindex" || !t[5].is_empty())
        .map(|t| format!("\"{}\":{{}}", t[1]))
        .collect();
    let own = format!("{{\"{tax}\":{{{}}}}}", own.join(","));
    s.options
        .insert("wpseo_taxonomy_meta".into(), Value::Json(own));
    let listed = Value::Json(format!("[{}]", listed.join(",")));
    give(s, "get_terms", &args("all", (page - 1) * 1000), listed);
    for t in &of {
        let id = int(t[1].parse().unwrap());
        give(s, "get_term_link", &[id, tax.into()], t[2].as_str());
        answer(s, &one(&t[3]));
    }
}

/// A host answering the reads of the sitemap `name` at `page` (0 for the
/// index) as WordPress answered them in a state.
fn host(rows: &Kinds, name: &str, page: u64) -> TestHost<Yoast> {
    let host = TestHost::<Yoast>::new();
    let get = |kind: &str| rows.get(kind).cloned().unwrap_or_default();
    host.state(|s| {
        s.prefix = "wp_".into();
        give(s, "home_url", &["".into()], get("home")[0][0].as_str());
        give(s, "home_url", &["/".into()], get("base")[0][0].as_str());
        for esc in get("esc") {
            give(s, "esc_url", &[esc[0].as_str().into()], esc[1].as_str());
        }
        let options = get("option");
        for name in [
            "permalink_structure",
            "show_on_front",
            "page_on_front",
            "page_for_posts",
        ] {
            let found = options.iter().find(|o| o[0] == name);
            answer(s, &one(found.map_or("", |o| o[1].as_str())));
        }
        answer(s, &pick(&get("type"), &[0]));
        answer(s, &[vec!["category".into()], vec!["nav_menu".into()]]);
        for ty in TYPES.iter().filter(|ty| page == 0 || **ty == name) {
            answer_posts(s, rows, ty, page);
        }
        for tax in TAXONOMIES.iter().filter(|tax| page == 0 || **tax == name) {
            answer_terms(s, rows, tax, page);
        }
        if page == 0 || name == "author" {
            if page == 0 {
                answer(s, &[]);
            }
            answer(s, &pick(&get("user"), &[0]));
            for u in get("user") {
                let id = int(u[0].parse().unwrap());
                give(
                    s,
                    "get_author_posts_url",
                    std::slice::from_ref(&id),
                    u[1].as_str(),
                );
                let key = Value::from("_yoast_wpseo_profile_updated");
                give(
                    s,
                    "get_user_meta",
                    &[id, key, Value::Bool(true)],
                    u[2].as_str(),
                );
            }
        }
    });
    host
}

/// The name and page of a sitemap request, as the router reads it.
fn request(path: &str) -> Option<(String, u64)> {
    if path == "/sitemap_index.xml" || path == "/?sitemap=1" {
        return Some((String::from("1"), 1));
    }
    if let Some(query) = path.strip_prefix("/?sitemap=") {
        let (name, page) = query.split_once("&sitemap_n=").unwrap_or((query, "1"));
        return Some((name.to_string(), page.parse().unwrap()));
    }
    let file = path.strip_prefix('/')?.strip_suffix(".xml")?;
    let (name, page) = file.split_once("-sitemap")?;
    Some((name.to_string(), page.parse().unwrap_or(1)))
}

#[test]
fn the_live_rows_build_php_s_sitemaps() {
    let mut outcomes: BTreeMap<String, u32> = BTreeMap::new();
    for line in SITEMAPS.iter().flat_map(|sitemaps| sitemaps.lines()) {
        let f: Vec<String> = line.split('\t').map(unescape).collect();
        let Some((name, page)) = request(&f[1]) else {
            continue;
        };
        // A page of 2 entries is another plugin's filter; page 1 redirects.
        if f[0] == "paged" || f[2] == "301" {
            continue;
        }
        let rows = rows_of(&f[0]);
        let _host = host(&rows, &name, if name == "1" { 0 } else { page });
        let built = site().and_then(|site| {
            let rows = super::rows(&site, &name, page)?;
            build(&site, &rows, &name, page, &Host)
        });
        let outcome = match built {
            Ok(xml) => {
                assert_eq!(f[2], "200", "{} {}", f[0], f[1]);
                assert_eq!(xml, f[10], "{} {}", f[0], f[1]);
                String::from("served")
            }
            Err(Error::NotFound) => {
                assert_eq!(f[2], "404", "{} {}", f[0], f[1]);
                String::from("not found")
            }
            Err(Error::Unported(why)) => why,
        };
        *outcomes.entry(format!("{} {outcome}", f[0])).or_default() += 1;
    }
    // The other states register a post type, `book`, which HyScribe's
    // site has no way to.
    let expected = [
        ("archives book is not ported", 3),
        ("content book is not ported", 10),
        ("plain not found", 3),
        ("plain served", 5),
        ("ttd not found", 2),
        ("ttd served", 6),
    ];
    let expected: BTreeMap<String, u32> = expected.map(|(k, n)| (k.to_string(), n)).into();
    assert_eq!(outcomes, expected);
}

/// The route's answer to `/?sitemap=<name>` of the default install.
fn routed(name: &str, edit: impl FnOnce(&mut State)) -> Option<hyscribe_sdk::test::Answer> {
    let host = host(&rows_of("plain"), name, 1);
    host.state(|s| {
        s.vars.insert("sitemap".into(), name.into());
        s.values
            .insert("REQUEST_URI".into(), format!("/?sitemap={name}").into());
        edit(s);
    });
    crate::live::sitemaps(Vec::new()).unwrap();
    host.state(|s| s.answer.clone())
}

#[test]
fn the_route_serves_a_built_sitemap_a_404_or_a_501() {
    use hyscribe_sdk::test::Answer;
    let golden = SITEMAPS[0]
        .lines()
        .find(|l| l.starts_with("plain\t/?sitemap=post\t"));
    let xml = unescape(golden.unwrap().split('\t').nth(10).unwrap());
    let headers = crate::sitemap::HEADERS.map(|(k, v)| (k.to_string(), v.to_string()));
    assert_eq!(
        routed("post", |_| {}),
        Some(Answer::Sent(200, headers.to_vec(), xml.into_bytes()))
    );
    assert_eq!(routed("nothing", |_| {}), Some(Answer::NotFound));
    let html = vec![(
        "Content-Type".to_string(),
        "text/html; charset=UTF-8".to_string(),
    )];
    assert_eq!(
        routed("post", |s| s.user = 1),
        Some(Answer::Sent(501, html, Vec::new()))
    );
}

/// The rows of the sitemap `name` of the default install once `edit`
/// changes what the host answers.
fn edited(name: &str, page: u64, edit: impl FnOnce(&mut State)) -> Result<Rows, Error> {
    let host = host(&rows_of("plain"), name, page);
    host.state(edit);
    site().and_then(|site| super::rows(&site, name, page.max(1)))
}

/// Why they are refused.
fn refused(name: &str, page: u64, edit: impl FnOnce(&mut State)) -> String {
    match edited(name, page, edit) {
        Err(Error::Unported(why)) => why,
        other => panic!("{name} {other:?}"),
    }
}

fn swap(s: &mut State, at: usize, rows: &[Vec<String>]) {
    s.answers[at] = answered(rows);
}

fn terms_args(tax: &str, fields: &str, offset: u64) -> [Value; 1] {
    [Value::Json(format!(
        "{{\"taxonomy\":\"{tax}\",\"hide_empty\":true,\"fields\":\"{fields}\",\"offset\":{offset},\"number\":1000}}"
    ))]
}

#[test]
fn what_the_port_cannot_read_is_refused() {
    let index = refused("1", 0, |s| swap(s, 0, &one("/index.php/%postname%/")));
    assert!(index.contains("index permalinks"));
    assert!(refused("1", 0, |s| swap(s, 4, &one("book"))).contains("book"));
    assert!(refused("1", 0, |s| swap(s, 5, &one("genre"))).contains("genre"));
    assert!(
        refused("1", 0, |s| s.answers[0] =
            Err(hyscribe_sdk::SdkError::Failed("down".into())))
        .contains("down")
    );
    let gone = refused("1", 0, |s| {
        s.answers[6] = Ok((
            String::new(),
            Vec::new(),
            Vec::new(),
            0,
            0,
            Some("gone".into()),
        ));
    });
    assert!(gone.contains("gone"), "{gone}");
    assert!(refused("1", 0, |s| swap(s, 6, &one("x"))).contains("number x"));
    assert!(refused("1", 0, |s| swap(s, 2, &one("1e3"))).contains("1e3"));
    let users = refused("1", 0, |s| {
        let at = s.answers.len() - 2;
        swap(s, at, &one("7"));
    });
    assert!(users.contains("update_user_meta()"));
    let twice = refused("1", 0, |s| {
        let at = s.answers.len() - 1;
        swap(s, at, &[vec!["1".into()], vec!["1".into()]]);
    });
    assert!(twice.contains("two update times"));
    let odd = refused("1", 0, |s| {
        let key = Value::from("_yoast_wpseo_profile_updated");
        give(
            s,
            "get_user_meta",
            &[int(1), key, Value::Bool(true)],
            Value::Null,
        );
    });
    assert!(odd.contains("update time"));
    let clock = refused("1", 0, |s| {
        s.fails.insert("clock.time");
    });
    assert!(clock.contains("clock"));
    let many = refused("1", 0, |s| {
        let ids: Vec<String> = (1..=1001).map(|n| n.to_string()).collect();
        let listed = Value::Json(format!("[{}]", ids[..1000].join(",")));
        give(s, "get_terms", &terms_args("category", "ids", 0), listed);
        let more = Value::Json(format!("[{{\"term_id\":{}}}]", ids[1000]));
        give(s, "get_terms", &terms_args("category", "ids", 1000), more);
    });
    assert!(many.contains("more than one sitemap"));
    let odd = refused("category", 1, |s| {
        give(
            s,
            "get_terms",
            &terms_args("category", "all", 0),
            Value::Bool(false),
        );
    });
    assert!(odd.contains("not a list"));
    let linkless = refused("category", 1, |s| {
        give(
            s,
            "get_term_link",
            &[int(1), "category".into()],
            Value::Bool(false),
        );
    });
    assert!(linkless.contains("no link"), "{linkless}");
    let own = refused("category", 1, |s| {
        let own = Value::Json("{\"category\":{\"1\":{}}}".into());
        s.options.insert("wpseo_taxonomy_meta".into(), own);
    });
    assert!(own.contains("settings of its own"));
    let nolink = refused("post", 1, |s| {
        give(s, "get_permalink", &[int(1)], Value::Bool(false));
    });
    assert!(nolink.contains("no permalink"), "{nolink}");
    let thumbnail = refused("post", 1, |s| {
        s.meta.insert(
            (ObjectKind::Post, 1, "_thumbnail_id".into()),
            vec!["5".into()],
        );
    });
    assert!(thumbnail.contains("wp_upload_dir()"));
    let content = |content: &str| {
        let content = content.to_string();
        move |s: &mut State| s.posts[0].content = content
    };
    let tagged = refused(
        "post",
        1,
        content("<img src=\"/a.png\" class=\"wp-image-3\">"),
    );
    assert!(tagged.contains("get_post_status()"));
    assert!(refused("post", 1, content("[gallery ids=\"3\"]")).contains("attachments"));
    let entity = refused(
        "post",
        1,
        content("<img src=\"http://127.0.0.1:8081/a;b&amp;c.png\">"),
    );
    assert!(entity.contains("attribute context"));
    assert!(refused("post", 1, |s| s.user = 1).contains("signed in"));
}

#[test]
fn the_live_reads_follow_the_site() {
    let image = "http://127.0.0.1:8081/i.png";
    let rows = edited("post", 1, |s| {
        s.posts[0].content = format!("<img src=\"{image}\">");
        give(s, "esc_url", &[image.into()], image);
    });
    assert_eq!(rows.unwrap().types[0].rows[0].images, [image]);
    let gone = edited("post", 1, |s| s.posts.clear());
    assert!(gone.unwrap().types[0].rows.is_empty());
    let more = edited("1", 0, |s| {
        swap(s, 6, &one("1001"));
        s.answers
            .insert(8, answered(&[vec!["b".into()], vec!["a".into()]]));
    });
    assert_eq!(more.unwrap().types[0].modified, ["b", "a"]);
    let fallback = edited("1", 0, |s| {
        swap(s, 10, &[]);
        s.answers.insert(11, answered(&one("2020-01-01 00:00:00")));
    });
    assert_eq!(
        fallback.unwrap().taxonomies[0].dates,
        ["2020-01-01 00:00:00"]
    );
    let page = |s: &mut State| {
        swap(s, 1, &one("page"));
        swap(s, 3, &one("2"));
    };
    let archive = edited("post", 1, |s| {
        page(s);
        give(s, "get_permalink", &[int(2)], "http://127.0.0.1:8081/blog/");
    });
    assert_eq!(
        archive.unwrap().types[0].archive.as_deref(),
        Some("http://127.0.0.1:8081/blog/")
    );
    let hidden = edited("post", 1, |s| {
        page(s);
        let key = (
            ObjectKind::Post,
            2,
            "_yoast_wpseo_meta-robots-noindex".to_string(),
        );
        s.meta.insert(key, vec!["1".into()]);
    });
    assert_eq!(hidden.unwrap().types[0].archive, None);
    assert_eq!(
        edited("post", 1, |s| swap(s, 1, &one("page")))
            .unwrap()
            .types[0]
            .archive,
        None
    );
    let front = edited("page", 1, |s| swap(s, 2, &one("2")));
    assert_eq!(front.unwrap().front.unwrap().id, 2);
    let missing = edited("page", 1, |s| {
        swap(s, 2, &one("9"));
    });
    assert!(missing.unwrap().front.is_none());
    let keyed = edited("category", 1, |s| {
        let listed = Value::Json("{\"3\":{\"term_id\":1,\"description\":\"\"}}".into());
        give(s, "get_terms", &terms_args("category", "all", 0), listed);
    });
    assert_eq!(keyed.unwrap().taxonomies[0].terms.len(), 1);
    for (home, structure, front) in [
        ("http://h.test", "", "http://h.test/"),
        ("http://h.test/", "", "http://h.test/"),
        ("http://h.test/blog/", "", "http://h.test/blog"),
        ("http://h.test/blog", "/%postname%/", "http://h.test/blog/"),
    ] {
        let _host = host(&rows_of("plain"), "1", 0);
        _host.state(|s| {
            give(s, "home_url", &["".into()], home);
            swap(s, 0, &one(structure));
        });
        assert_eq!(site().unwrap().front_home, front, "{home}");
    }
}

type Edit = fn(&mut State);

/// The sitemaps whose reads cover every host call the port makes: each
/// with the change to what the host answers that takes the read there.
const READS: [(&str, u64, Edit); 11] = [
    ("1", 0, |_| {}),
    ("1", 0, |s| {
        swap(s, 6, &one("1001"));
        s.answers
            .insert(8, answered(&[vec!["b".into()], vec!["a".into()]]));
    }),
    ("1", 0, |s| {
        swap(s, 10, &[]);
        s.answers.insert(11, answered(&one("2020-01-01 00:00:00")));
    }),
    ("post", 1, |_| {}),
    ("post", 1, |s| {
        swap(s, 1, &one("page"));
        swap(s, 3, &one("2"));
        give(s, "get_permalink", &[int(2)], "http://127.0.0.1:8081/blog/");
    }),
    ("page", 1, |s| swap(s, 2, &one("2"))),
    ("category", 1, |_| {}),
    ("author", 1, |_| {}),
    ("post_tag", 1, |_| {}),
    ("1", 0, |s| {
        swap(s, 1, &one("page"));
        swap(s, 3, &one("2"));
        give(s, "get_permalink", &[int(2)], "http://127.0.0.1:8081/blog/");
    }),
    ("page", 1, |s| {
        swap(s, 2, &one("2"));
        swap(s, 6, &one("0"));
        s.answers.truncate(8);
    }),
];

/// The rows of a sitemap read after the `edit` of its `READS` entry, and
/// then `more`.
fn read(at: usize, more: impl FnOnce(&mut State)) -> Result<Rows, Error> {
    let (name, page, edit) = READS[at];
    edited(name, page, |s| {
        edit(s);
        more(s);
    })
}

#[test]
fn a_database_that_fails_fails_every_read() {
    for (at, (name, page, edit)) in READS.iter().enumerate() {
        assert!(read(at, |_| {}).is_ok(), "{name} {at}");
        for call in ["db.query", "db.prefix"] {
            let found = read(at, |s| {
                s.fails.insert(call);
            });
            assert!(found.is_err(), "{name} {at} {call}");
        }
        let count = host(&rows_of("plain"), name, *page).state(|s| {
            edit(s);
            s.answers.len()
        });
        for answer in 0..count {
            let found = read(at, |s| {
                s.answers[answer] = Err(hyscribe_sdk::SdkError::Failed("down".into()));
            });
            assert!(found.is_err(), "{name} {at} answer {answer}");
        }
    }
}

#[test]
fn a_host_that_fails_a_call_fails_the_read() {
    let mut seen: Vec<String> = Vec::new();
    for (at, (name, page, edit)) in READS.iter().enumerate() {
        for call in ["meta.get", "query.get-post", "options.get", "clock.time"] {
            let found = read(at, |s| {
                s.fails.insert(call);
            });
            if found.is_err() {
                seen.push(format!("{name} {at} {call}"));
            }
        }
        let keys: Vec<String> = host(&rows_of("plain"), name, *page).state(|s| {
            edit(s);
            s.values.keys().cloned().collect()
        });
        let failed = keys
            .iter()
            .filter(|key| {
                read(at, |s| {
                    s.values.remove(*key);
                })
                .is_err()
            })
            .count();
        assert!(failed > 0, "{name} {at}");
    }
    let expected = [
        "1 0 clock.time",
        "1 1 clock.time",
        "1 2 clock.time",
        "post 3 meta.get",
        "post 3 query.get-post",
        "post 4 meta.get",
        "post 4 query.get-post",
        "page 5 meta.get",
        "page 5 query.get-post",
        "category 6 options.get",
        "1 9 meta.get",
        "1 9 clock.time",
        "page 10 meta.get",
        "page 10 query.get-post",
    ];
    assert_eq!(seen, expected);
}

#[test]
fn numbers_and_images_the_port_cannot_read_are_refused() {
    let bare = edited("post", 1, |s| {
        s.posts[0].content = "<img src=\"http://127.0.0.1:8081/x.png\">".into();
    });
    assert!(bare.is_err());
    let thumbnail = refused("post", 1, |s| {
        let key = (ObjectKind::Post, 1, "_thumbnail_id".into());
        s.meta.insert(key, vec!["1e3".into()]);
    });
    assert!(thumbnail.contains("1e3"), "{thumbnail}");
    let ids = refused("1", 0, |s| {
        let listed = Value::Json("[{}]".into());
        give(s, "get_terms", &terms_args("category", "ids", 0), listed);
    });
    assert!(ids.contains("the number  is not ported"), "{ids}");
    let terms = refused("category", 1, |s| {
        let listed = Value::Json("[{}]".into());
        give(s, "get_terms", &terms_args("category", "all", 0), listed);
    });
    assert!(terms.contains("the number  is not ported"), "{terms}");
    let described = refused("category", 1, |s| {
        let term =
            "{\"term_id\":1,\"description\":\"<img src=\\\"/a.png\\\" class=\\\"wp-image-3\\\">\"}";
        let listed = Value::Json(format!("[{term}]"));
        give(s, "get_terms", &terms_args("category", "all", 0), listed);
    });
    assert!(described.contains("get_post_status()"), "{described}");
    let time = refused("1", 0, |s| {
        let key = Value::from("_yoast_wpseo_profile_updated");
        let args = [int(1), key, Value::Bool(true)];
        give(s, "get_user_meta", &args, Value::Text("x".into()));
    });
    assert!(time.contains("number x"), "{time}");
}

#[test]
fn a_route_whose_host_fails_fails() {
    for (name, call) in [("post", "rewrite.respond"), ("nothing", "rewrite.set-404")] {
        let host = host(&rows_of("plain"), name, 1);
        host.state(|s| {
            s.vars.insert("sitemap".into(), name.into());
            s.values
                .insert("REQUEST_URI".into(), format!("/?sitemap={name}").into());
            s.fails.insert(call);
        });
        assert!(crate::live::sitemaps(Vec::new()).is_err(), "{call}");
    }
}

#[test]
fn rows_the_database_cannot_give_leave_the_route_to_core() {
    use hyscribe_sdk::test::Answer;
    let html = vec![(
        "Content-Type".to_string(),
        "text/html; charset=UTF-8".to_string(),
    )];
    let answer = routed("post", |s| {
        s.answers[5] = Err(hyscribe_sdk::SdkError::Failed("down".into()));
    });
    assert_eq!(answer, Some(Answer::Sent(501, html, Vec::new())));
}

#[test]
fn a_database_that_loses_its_prefix_after_the_site_fails_the_rows() {
    let host = host(&rows_of("plain"), "1", 0);
    let site = site().unwrap();
    host.state(|s| {
        s.fails.insert("db.prefix");
    });
    assert!(super::rows(&site, "1", 0).is_err());
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::collections::BTreeSet;
use alloc::vec;

use super::*;
use crate::tests::unescape;

const DEFAULT: &str = include_str!("../../tests/golden/indexables-default.tsv");
const TTD: &str = include_str!("../../tests/golden/indexables-ttd.tsv");

/// A field as the recording writes it: `\N` for `NULL`.
fn value(field: &str) -> Option<String> {
    (field != "\\N").then(|| unescape(field))
}

/// A row of `yoast_indexable`, column by column.
type Row = Vec<(String, Option<String>)>;

/// What PHP answered and wrote over one fixture.
struct Golden {
    options: BTreeMap<String, String>,
    site: Site,
    dates: Dates,
    terms: Vec<(Term, Vec<u64>)>,
    posts: Vec<(Post, Vec<u64>)>,
    users: Vec<User>,
    /// Each object's rows: PHP writes some pages twice.
    rows: BTreeMap<String, Vec<Row>>,
    hierarchy: Vec<Vec<String>>,
}

impl Options for Golden {
    fn get(&self, key: &str) -> Option<String> {
        self.options.get(key).cloned()
    }
}

fn dates(modified: &str, published: &str) -> Dates {
    Dates {
        last_modified: value(modified),
        published_at: value(published),
    }
}

fn golden(text: &str) -> Golden {
    let mut golden = Golden {
        options: BTreeMap::new(),
        site: Site::default(),
        dates: Dates::default(),
        terms: Vec::new(),
        posts: Vec::new(),
        users: Vec::new(),
        rows: BTreeMap::new(),
        hierarchy: Vec::new(),
    };
    for line in text.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        match fields[..] {
            ["option", key, value] => {
                golden.options.insert(key.into(), unescape(value));
            }
            ["site", "home", home] => golden.site.home = unescape(home),
            ["site", "blogdescription", text] => golden.site.description = unescape(text),
            ["site", "blog_public", on] => golden.site.blog_public = on.into(),
            ["site", "dates", modified, published] => golden.dates = dates(modified, published),
            [
                "term",
                key,
                name,
                link,
                parents,
                settings,
                description,
                modified,
                published,
            ] => {
                let (taxonomy, id) = key.split_once(':').unwrap();
                let parents = parents.split(',').filter(|p| !p.is_empty());
                let term = Term {
                    id: id.parse().unwrap(),
                    taxonomy: taxonomy.into(),
                    name: unescape(name),
                    description: unescape(description),
                    link: unescape(link),
                    settings: settings == "1",
                    dates: dates(modified, published),
                };
                let parents = parents.map(|p| p.parse().unwrap()).collect();
                golden.terms.push((term, parents));
            }
            [
                "post",
                key,
                status,
                author,
                parents,
                protected,
                date,
                modified,
                title,
                link,
                settings,
                thumbnail,
                content,
                rendered,
            ] => {
                let (post_type, id) = key.split_once(':').unwrap();
                let parents: Vec<u64> = parents
                    .split(',')
                    .filter(|p| !p.is_empty())
                    .map(|p| p.parse().unwrap())
                    .collect();
                let post = Post {
                    id: id.parse().unwrap(),
                    post_type: post_type.into(),
                    status: status.into(),
                    author: author.parse().unwrap(),
                    parent: parents.first().copied().unwrap_or(0),
                    protected: protected == "1",
                    date_gmt: date.into(),
                    modified_gmt: modified.into(),
                    title: unescape(title),
                    link: unescape(link),
                    settings: settings != "0",
                    thumbnail: thumbnail == "1",
                    content: unescape(content),
                    rendered: Some(unescape(rendered)),
                };
                golden.posts.push((post, parents));
            }
            [
                "user",
                id,
                link,
                title,
                description,
                noindex,
                avatar,
                wp,
                table,
                modified,
                published,
            ] => golden.users.push(User {
                id: id.parse().unwrap(),
                link: unescape(link),
                title: unescape(title),
                description: unescape(description),
                noindex: unescape(noindex),
                avatar: unescape(avatar),
                public_posts_wp: wp == "1",
                public_posts: (table != "null").then(|| table == "1"),
                dates: dates(modified, published),
            }),
            ["indexable", key, ..] => {
                let columns = fields[2..].iter().map(|field| {
                    let (column, field) = field.split_once('=').unwrap();
                    (column.to_string(), value(field))
                });
                let rows = golden.rows.entry(key.into()).or_default();
                rows.push(columns.collect());
            }
            ["hierarchy", ..] => {
                golden
                    .hierarchy
                    .push(fields[1..].iter().map(|f| f.to_string()).collect());
            }
            _ => {}
        }
    }
    golden
}

/// Checks `built` against PHP's row `key`, or one of them: every column,
/// and the hash's length, whose MD5 the database computes as PHP's `md5()`.
fn same(golden: &Golden, key: &str, built: &Indexable) {
    let length = built.permalink().map(|p| format!("{}:", p.len()));
    let built: Row = built
        .row()
        .into_iter()
        .map(|(column, value)| (column.to_string(), value))
        .collect();
    let rows = golden.rows[key].iter().map(|row| {
        let hash = row.iter().find(|(column, _)| column == "permalink_hash");
        let hash = hash.and_then(|(_, hash)| hash.as_ref());
        let hash = hash.map(|hash| hash.split_inclusive(':').next().unwrap().to_string());
        let row: Row = row
            .iter()
            .filter(|(column, _)| column != "permalink_hash")
            .cloned()
            .collect();
        (hash, row)
    });
    let rows: Vec<_> = rows.collect();
    let found = rows
        .iter()
        .any(|(hash, row)| *hash == length && *row == built);
    assert!(found, "{key}: {built:?} is not in {rows:?}");
}

/// Checks the hierarchy rows of `key` against `ancestors` of its parents,
/// each named by `name`; PHP's duplicate rows count once.
fn same_ancestors(g: &Golden, key: &str, parents: &[u64], name: &dyn Fn(u64) -> String) {
    let expected: BTreeSet<Vec<String>> = ancestors(parents)
        .into_iter()
        .map(|(id, depth)| vec![key.into(), name(id), depth.to_string(), "1".into()])
        .collect();
    let found: BTreeSet<Vec<String>> = g
        .hierarchy
        .iter()
        .filter(|line| line[0] == key)
        .cloned()
        .collect();
    assert_eq!(found, expected, "{key}");
}

#[test]
fn the_general_indexables_are_phps() {
    for text in [DEFAULT, TTD] {
        let g = golden(text);
        same(
            &g,
            "home-page::",
            &home_page(&g, &g.site, &g.dates).unwrap(),
        );
        same(&g, "system-page:404:", &system_page(&g, "404").unwrap());
        let search = system_page(&g, "search-result").unwrap();
        same(&g, "system-page:search-result:", &search);
        same(&g, "date-archive::", &date_archive(&g).unwrap());
    }
}

#[test]
fn every_term_and_its_ancestors_are_phps() {
    let mut built = 0;
    for text in [DEFAULT, TTD] {
        let g = golden(text);
        let rows = g.rows.keys().filter(|key| key.starts_with("term:"));
        assert_eq!(rows.count(), g.terms.len());
        for (term, parents) in &g.terms {
            let key = format!("term:{}:{}", term.taxonomy, term.id);
            same(&g, &key, &self::term(term, &g.site).unwrap());
            let name = |id: u64| match id {
                0 => String::from("0"),
                id => format!("term:{}:{id}", term.taxonomy),
            };
            same_ancestors(&g, &key, parents, &name);
            built += 1;
        }
    }
    assert_eq!(built, 192);
}

#[test]
fn every_post_and_user_without_links_images_or_settings_is_phps() {
    let mut refused = BTreeMap::new();
    let mut built = 0;
    for text in [DEFAULT, TTD] {
        let g = golden(text);
        let rows = g.rows.keys().filter(|key| key.starts_with("post:"));
        assert_eq!(rows.count(), g.posts.len());
        for (post, parents) in &g.posts {
            let key = format!("post:{}:{}", post.post_type, post.id);
            match self::post(post, &g.site) {
                Ok(row) => same(&g, &key, &row.unwrap()),
                Err(why) => {
                    *refused.entry(why).or_insert(0) += 1;
                    continue;
                }
            }
            let name = |id: u64| match id {
                0 => String::from("0"),
                id => format!("post:{}:{id}", post.post_type),
            };
            same_ancestors(&g, &key, parents, &name);
            built += 1;
        }
        let rows = g.rows.keys().filter(|key| key.starts_with("user:"));
        assert_eq!(rows.count(), g.users.len());
        for user in &g.users {
            let row = self::user(&g, user, &g.site).unwrap().unwrap();
            same(&g, &format!("user::{}", user.id), &row);
        }
    }
    assert_eq!(built, 46);
    let refused: Vec<(&str, i32)> = refused.iter().map(|(why, n)| (why.as_str(), *n)).collect();
    assert_eq!(
        refused,
        [
            ("a post with images is not ported", 19),
            ("a post with links is not ported", 19),
            ("a title with tags is not ported", 1),
        ]
    );
}

#[test]
fn what_the_builders_do_not_port_is_refused() {
    let g = golden(DEFAULT);
    let mut options = g.options.clone();
    struct Held(BTreeMap<String, String>);
    impl Options for Held {
        fn get(&self, key: &str) -> Option<String> {
            self.0.get(key).cloned()
        }
    }
    for (key, image) in [
        ("open_graph_frontpage_image", "http://x.test/a.png"),
        ("open_graph_frontpage_image_id", "7"),
    ] {
        let mut changed = options.clone();
        changed.insert(key.into(), image.into());
        let refused = home_page(&Held(changed), &g.site, &g.dates).unwrap_err();
        assert!(refused.contains("image"), "{key}");
    }
    options.insert("metadesc-home-wpseo".into(), "Ours".into());
    let site = Site {
        description: "Theirs".into(),
        blog_public: "0".into(),
        ..g.site.clone()
    };
    let home = home_page(&Held(options.clone()), &site, &g.dates).unwrap();
    assert_eq!(home.0["description"].as_deref(), Some("Ours"));
    assert_eq!(home.0["is_robots_noindex"].as_deref(), Some("1"));
    options.insert("metadesc-home-wpseo".into(), "0".into());
    let home = home_page(&Held(options.clone()), &site, &g.dates).unwrap();
    assert_eq!(home.0["description"].as_deref(), Some("Theirs"));
    options.remove("title-home-wpseo");
    let refused = home_page(&Held(options.clone()), &site, &g.dates).unwrap_err();
    assert_eq!(refused, "the setting title-home-wpseo is not ported");
    assert!(system_page(&g, "other").is_err());
    let pretty = Site {
        permalink_structure: "/%postname%/".into(),
        ..g.site.clone()
    };
    assert!(home_page(&g, &pretty, &g.dates).is_err());
    let odd = Site {
        home: "http://user@x.test".into(),
        ..g.site.clone()
    };
    assert!(home_page(&g, &odd, &g.dates).is_err());
    let paged = Site {
        home: "http://x.test?lang=en".into(),
        ..g.site.clone()
    };
    let home = home_page(&g, &paged, &g.dates).unwrap();
    assert_eq!(home.permalink(), Some("http://x.test/?lang=en"));
    for (home, permalink) in [("http://a/b", "http://a/b"), ("a.test", "a.test/")] {
        let site = Site {
            home: home.into(),
            ..g.site.clone()
        };
        let built = home_page(&g, &site, &g.dates).unwrap();
        assert_eq!(built.permalink(), Some(permalink));
    }
    for key in g.options.keys() {
        let mut held = g.options.clone();
        held.remove(key);
        let held = Held(held);
        let refused = [
            home_page(&held, &g.site, &g.dates).err(),
            system_page(&held, "404").err(),
            system_page(&held, "search-result").err(),
            date_archive(&held).err(),
            user(&held, &g.users[0], &g.site).err(),
        ];
        let why = format!("the setting {key} is not ported");
        assert!(refused.contains(&Some(why)), "{key}");
    }
    let (term, _) = g.terms[0].clone();
    assert!(self::term(&term, &pretty).is_err());
    for (changed, why) in [
        (
            Term {
                taxonomy: "genre".into(),
                ..term.clone()
            },
            "taxonomy",
        ),
        (
            Term {
                settings: true,
                ..term.clone()
            },
            "settings",
        ),
        (
            Term {
                description: "<IMG src=x>".into(),
                ..term.clone()
            },
            "image",
        ),
    ] {
        assert!(
            self::term(&changed, &g.site).unwrap_err().contains(why),
            "{why}"
        );
    }
    assert_eq!(ancestors(&[3, 2, 1]), [(1, 3), (2, 2), (3, 1)]);
}

#[test]
fn posts_and_users_yoast_does_not_build_or_the_port_does_not_are_told_apart() {
    let g = golden(DEFAULT);
    let (first, _) = g.posts.iter().find(|(p, _)| p.id == 1).unwrap().clone();
    let changed = |f: &dyn Fn(&mut Post)| {
        let mut post = first.clone();
        f(&mut post);
        self::post(&post, &g.site)
    };
    assert_eq!(changed(&|p| p.post_type = "wp_block".into()), Ok(None));
    assert_eq!(changed(&|p| p.status = "auto-draft".into()), Ok(None));
    let refused = changed(&|p| p.post_type = "attachment".into()).unwrap_err();
    assert_eq!(refused, "the post type attachment is not ported");
    for (change, why) in [
        (
            &(|p: &mut Post| p.settings = true) as &dyn Fn(&mut Post),
            "settings",
        ),
        (&|p| p.rendered = None, "filtered content"),
        (&|p| p.thumbnail = true, "images"),
        (&|p| p.content = "[gallery ids=\"1\"]".into(), "images"),
        (&|p| p.rendered = Some("<IMG src=x>".into()), "images"),
        (&|p| p.rendered = Some("<a HREF=x>".into()), "links"),
        (&|p| p.title = "a\0b".into(), "tags"),
    ] {
        assert!(changed(change).unwrap_err().contains(why), "{why}");
    }
    let draft = changed(&|p| {
        p.status = "draft".into();
        p.rendered = Some("<a href=x>".into());
        p.title = " \u{b}A \t\n b ".into();
    });
    let draft = draft.unwrap().unwrap();
    assert!(!draft.0.contains_key("link_count"));
    assert_eq!(draft.0["is_public"].as_deref(), Some("0"));
    assert_eq!(draft.0["breadcrumb_title"].as_deref(), Some("A b"));
    let pretty = Site {
        permalink_structure: "/%postname%/".into(),
        ..g.site.clone()
    };
    assert!(self::post(&first, &pretty).is_err());
    assert!(self::user(&g, &g.users[0], &pretty).is_err());

    let user = g.users[0].clone();
    let mut options = g.options.clone();
    struct Held(BTreeMap<String, String>);
    impl Options for Held {
        fn get(&self, key: &str) -> Option<String> {
            self.0.get(key).cloned()
        }
    }
    let lonely = User {
        public_posts_wp: false,
        ..user.clone()
    };
    assert_eq!(self::user(&g, &lonely, &g.site), Ok(None));
    options.insert("noindex-author-noposts-wpseo".into(), "0".into());
    assert!(
        self::user(&Held(options.clone()), &lonely, &g.site)
            .unwrap()
            .is_some()
    );
    options.insert("disable-author".into(), "1".into());
    assert_eq!(self::user(&Held(options.clone()), &user, &g.site), Ok(None));
    let own = User {
        title: "T".into(),
        description: "D".into(),
        noindex: "on".into(),
        avatar: String::new(),
        public_posts: None,
        ..user.clone()
    };
    let row = self::user(&g, &own, &g.site).unwrap().unwrap();
    assert_eq!(row.0["title"].as_deref(), Some("T"));
    assert_eq!(row.0["description"].as_deref(), Some("D"));
    assert_eq!(row.0["is_robots_noindex"].as_deref(), Some("1"));
    assert_eq!(row.0["is_public"].as_deref(), Some("0"));
    assert_eq!(row.0["has_public_posts"], None);
    assert!(!row.0.contains_key("open_graph_image"));
    let public = User {
        public_posts: Some(true),
        ..user
    };
    let row = self::user(&g, &public, &g.site).unwrap().unwrap();
    assert_eq!(row.0["has_public_posts"].as_deref(), Some("1"));
}

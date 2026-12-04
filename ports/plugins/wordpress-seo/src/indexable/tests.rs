// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::vec;

use super::*;
use crate::tests::unescape;

const DEFAULT: &str = include_str!("../../tests/golden/indexables-default.tsv");
const TTD: &str = include_str!("../../tests/golden/indexables-ttd.tsv");

/// A field as the recording writes it: `\N` for `NULL`.
fn value(field: &str) -> Option<String> {
    (field != "\\N").then(|| unescape(field))
}

/// What PHP answered and wrote over one fixture.
struct Golden {
    options: BTreeMap<String, String>,
    site: Site,
    dates: Dates,
    terms: Vec<(Term, Vec<u64>)>,
    rows: BTreeMap<String, Vec<(String, Option<String>)>>,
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
            ["indexable", key, ..] => {
                let columns = fields[2..].iter().map(|field| {
                    let (column, field) = field.split_once('=').unwrap();
                    (column.to_string(), value(field))
                });
                golden.rows.insert(key.into(), columns.collect());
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

/// Checks `built` against PHP's row `key`: every column, and the hash's
/// length, whose MD5 the database computes as PHP's `md5()` does.
fn same(golden: &Golden, key: &str, built: &Indexable) {
    let row = &golden.rows[key];
    let hash = row.iter().find(|(column, _)| column == "permalink_hash");
    let length = built.permalink().map(|p| format!("{}:", p.len()));
    let hash = hash.and_then(|(_, hash)| hash.as_ref());
    assert_eq!(
        hash.map(|hash| hash.split_inclusive(':').next().unwrap().to_string()),
        length,
        "{key}"
    );
    let row: Vec<(String, Option<String>)> = row
        .iter()
        .filter(|(column, _)| column != "permalink_hash")
        .cloned()
        .collect();
    let built: Vec<(String, Option<String>)> = built
        .row()
        .into_iter()
        .map(|(column, value)| (column.to_string(), value))
        .collect();
    assert_eq!(built, row, "{key}");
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
            let mut expected: Vec<Vec<String>> = ancestors(parents)
                .into_iter()
                .map(|(id, depth)| vec![key.clone(), name(id), depth.to_string(), "1".into()])
                .collect();
            expected.sort();
            let mut found: Vec<Vec<String>> = g
                .hierarchy
                .iter()
                .filter(|line| line[0] == key)
                .cloned()
                .collect();
            found.sort();
            assert_eq!(found, expected, "{key}");
            built += 1;
        }
    }
    assert_eq!(built, 192);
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

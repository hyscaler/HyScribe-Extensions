// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::collections::BTreeMap;
use alloc::string::String;
use alloc::vec;
use core::cell::{Cell, RefCell};

use hyscribe_sdk::test::{Host as TestHost, State};

use super::*;
use crate::Yoast;
use crate::indexable::{Dates, Post, Site, Term, User};

/// A row's object: type, subtype and id.
type Key = (String, Option<String>, Option<u64>);

/// A site and a table of rows by object, recording each change.
#[derive(Default)]
struct Fake {
    options: BTreeMap<String, String>,
    posts: BTreeMap<u64, (Post, Vec<u64>)>,
    terms: BTreeMap<u64, (Term, Vec<u64>)>,
    users: BTreeMap<u64, User>,
    rows: RefCell<BTreeMap<Key, u64>>,
    done: RefCell<Vec<String>>,
    saved: RefCell<Vec<Indexable>>,
    calls: Cell<usize>,
    /// The call to the site or table that fails, counted from 0.
    fail_at: Cell<Option<usize>>,
}

impl Fake {
    fn tick(&self) -> Result<(), String> {
        let call = self.calls.replace(self.calls.get() + 1);
        match self.fail_at.get() == Some(call) {
            true => Err(String::from("failed")),
            false => Ok(()),
        }
    }
}

impl Options for Fake {
    fn get(&self, key: &str) -> Option<String> {
        self.options.get(key).cloned()
    }
}

impl Source for Fake {
    fn site(&self) -> Result<Site, String> {
        self.tick()?;
        Ok(Site {
            home: "http://x.test".into(),
            blog_public: "1".into(),
            ..Site::default()
        })
    }
    fn dates(&self) -> Result<Dates, String> {
        self.tick()?;
        Ok(Dates::default())
    }
    fn post(&self, id: u64) -> Result<(Post, Vec<u64>), String> {
        self.posts
            .get(&id)
            .cloned()
            .ok_or_else(|| String::from("no post"))
    }
    fn term(&self, id: u64) -> Result<(Term, Vec<u64>), String> {
        self.terms
            .get(&id)
            .cloned()
            .ok_or_else(|| String::from("no term"))
    }
    fn user(&self, id: u64) -> Result<User, String> {
        self.users
            .get(&id)
            .cloned()
            .ok_or_else(|| String::from("no user"))
    }
    fn post_type(&self, id: u64) -> Result<Option<String>, String> {
        self.tick()?;
        Ok(self.posts.get(&id).map(|(post, _)| post.post_type.clone()))
    }
    fn primary_term(&self, id: u64, taxonomy: &str) -> Result<String, String> {
        self.tick()?;
        let key = format!("{id}:{taxonomy}");
        Ok(self.options.get(&key).cloned().unwrap_or_default())
    }
}

impl Table for &Fake {
    fn find(
        &mut self,
        kind: &str,
        sub: Option<&str>,
        id: Option<u64>,
    ) -> Result<Option<u64>, String> {
        self.tick()?;
        let key = (kind.into(), sub.map(String::from), id);
        Ok(self.rows.borrow().get(&key).copied())
    }
    fn save(&mut self, row: &Indexable, existing: Option<u64>) -> Result<u64, String> {
        self.tick()?;
        let get = |column: &str| row.row().into_iter().find(|(c, _)| *c == column).unwrap().1;
        let kind = get("object_type").unwrap();
        let sub = get("object_sub_type").filter(|_| kind == "system-page");
        let object = get("object_id").map(|id| id.parse().unwrap());
        self.saved.borrow_mut().push(row.clone());
        let mut rows = self.rows.borrow_mut();
        let next = rows.len() as u64 + 1;
        let id = *rows.entry((kind.clone(), sub, object)).or_insert(next);
        let how = if existing.is_some() {
            "update"
        } else {
            "insert"
        };
        self.done
            .borrow_mut()
            .push(format!("{how} {kind} {object:?} as {id}"));
        Ok(id)
    }
    fn ancestors(&mut self, id: u64, ancestors: &[(u64, usize)]) -> Result<(), String> {
        self.tick()?;
        self.done
            .borrow_mut()
            .push(format!("ancestors {id} {ancestors:?}"));
        Ok(())
    }
    fn remove(&mut self, id: u64, post: bool) -> Result<(), String> {
        self.tick()?;
        self.rows.borrow_mut().retain(|_, row| *row != id);
        let what = if post { "post " } else { "" };
        self.done.borrow_mut().push(format!("remove {what}{id}"));
        Ok(())
    }
    fn reassign(&mut self, from: u64, to: u64) -> Result<(), String> {
        self.tick()?;
        self.done.borrow_mut().push(format!("reassign {from} {to}"));
        Ok(())
    }
    fn public_posts(&mut self, author: u64) -> Result<Option<bool>, String> {
        self.tick()?;
        Ok(match author {
            9 => None,
            8 => Some(false),
            _ => Some(true),
        })
    }
    fn set_public_posts(&mut self, id: u64, public: Option<bool>) -> Result<(), String> {
        self.tick()?;
        self.done
            .borrow_mut()
            .push(format!("public {id} {public:?}"));
        Ok(())
    }
    fn primary(&mut self, post: u64, taxonomy: &str) -> Result<Option<u64>, String> {
        self.tick()?;
        let key = (format!("primary:{taxonomy}"), None, Some(post));
        Ok(self.rows.borrow().get(&key).copied())
    }
    fn save_primary(
        &mut self,
        existing: Option<u64>,
        post: u64,
        term: &str,
        taxonomy: &str,
    ) -> Result<(), String> {
        self.tick()?;
        let mut rows = self.rows.borrow_mut();
        let next = rows.len() as u64 + 1;
        let key = (format!("primary:{taxonomy}"), None, Some(post));
        let id = *rows.entry(key).or_insert(next);
        let done = format!("primary {post} {taxonomy} {term} as {id} over {existing:?}");
        self.done.borrow_mut().push(done);
        Ok(())
    }
    fn remove_primary(&mut self, id: u64) -> Result<(), String> {
        self.tick()?;
        self.rows.borrow_mut().retain(|_, row| *row != id);
        self.done.borrow_mut().push(format!("remove primary {id}"));
        Ok(())
    }
    fn clean_up_later(&mut self) -> Result<(), String> {
        self.tick()?;
        self.done.borrow_mut().push(String::from("cleanup"));
        Ok(())
    }
}

fn fake() -> Fake {
    let mut fake = Fake::default();
    for (key, value) in [
        ("title-home-wpseo", "H"),
        ("breadcrumbs-home", "Home"),
        ("metadesc-home-wpseo", ""),
        ("open_graph_frontpage_title", "T"),
        ("open_graph_frontpage_image", ""),
        ("open_graph_frontpage_image_id", "0"),
        ("open_graph_frontpage_desc", ""),
        ("title-search-wpseo", "S"),
        ("title-404-wpseo", "N"),
        ("breadcrumbs-404crumb", "E"),
        ("title-archive-wpseo", "A"),
        ("metadesc-archive-wpseo", ""),
        ("noindex-archive-wpseo", "1"),
        ("disable-author", "0"),
        ("noindex-author-noposts-wpseo", "1"),
    ] {
        fake.options.insert(key.into(), value.into());
    }
    let post = |id: u64, parent: u64| Post {
        id,
        post_type: "page".into(),
        status: "publish".into(),
        author: 1,
        parent,
        title: "P".into(),
        link: format!("http://x.test/?page_id={id}"),
        rendered: Some(String::new()),
        ..Post::default()
    };
    fake.posts.insert(5, (post(5, 4), vec![4]));
    fake.posts.insert(4, (post(4, 0), vec![]));
    let refused = Post {
        thumbnail: true,
        ..post(6, 0)
    };
    fake.posts.insert(6, (refused, vec![]));
    let term = |id: u64| Term {
        id,
        taxonomy: "category".into(),
        name: "C".into(),
        link: format!("http://x.test/?cat={id}"),
        dates: Dates {
            last_modified: Some("2020-01-01 00:00:00".into()),
            published_at: None,
        },
        ..Term::default()
    };
    fake.terms.insert(2, (term(2), vec![3]));
    fake.terms.insert(3, (term(3), vec![]));
    let user = |id: u64| User {
        id,
        link: format!("http://x.test/?author={id}"),
        public_posts_wp: true,
        public_posts: Some(false),
        ..User::default()
    };
    fake.users.insert(1, user(1));
    fake.users.insert(9, user(9));
    fake
}

fn done(fake: &Fake) -> Vec<String> {
    fake.done.take()
}

#[test]
fn a_saved_post_writes_its_row_ancestors_and_authors_public_posts() {
    let fake = fake();
    saved_post(&fake, &mut &fake, 4).unwrap();
    assert_eq!(
        done(&fake),
        [
            "insert post Some(4) as 1",
            "ancestors 1 [(0, 0)]",
            "insert user Some(1) as 2",
        ]
    );
    saved_post(&fake, &mut &fake, 5).unwrap();
    assert_eq!(
        done(&fake),
        [
            "insert post Some(5) as 3",
            "ancestors 3 [(1, 1)]",
            "public 2 Some(true)"
        ]
    );
    saved_post(&fake, &mut &fake, 4).unwrap();
    assert_eq!(done(&fake)[0], "update post Some(4) as 1");
    // A refused post loses its row; one without a row is left as it is.
    fake.rows
        .borrow_mut()
        .insert(("post".into(), None, Some(6)), 7);
    saved_post(&fake, &mut &fake, 6).unwrap();
    assert_eq!(done(&fake), ["remove post 7", "public 2 Some(true)"]);
    saved_post(&fake, &mut &fake, 8).unwrap();
    assert_eq!(done(&fake), Vec::<String>::new());
    deleted_post(&fake, &mut &fake, 5).unwrap();
    assert_eq!(done(&fake), ["public 2 Some(true)", "remove post 3"]);
    let mut orphan = fake.posts[&5].clone();
    orphan.0.id = 10;
    orphan.1 = vec![99];
    let mut fake = fake;
    fake.posts.insert(10, orphan);
    saved_post(&fake, &mut &fake, 10).unwrap();
    assert_eq!(
        done(&fake),
        [
            "insert post Some(10) as 3",
            "ancestors 3 []",
            "public 2 Some(true)"
        ]
    );
}

#[test]
fn terms_users_and_the_general_rows_follow_their_hooks() {
    let fake = fake();
    saved_term(&fake, &mut &fake, 3, "2030-01-01 00:00:00").unwrap();
    saved_term(&fake, &mut &fake, 2, "2000-01-01 00:00:00").unwrap();
    assert_eq!(
        done(&fake),
        [
            "insert term Some(3) as 1",
            "ancestors 1 [(0, 0)]",
            "insert term Some(2) as 2",
            "ancestors 2 [(1, 1)]",
        ]
    );
    let mut term = fake.terms[&2].0.clone();
    term.dates.last_modified = None;
    let mut changed = fake;
    changed.terms.insert(2, (term, vec![3]));
    saved_term(&changed, &mut &changed, 2, "2030-01-01 00:00:00").unwrap();
    assert_eq!(done(&changed)[0], "update term Some(2) as 2");
    deleted(&mut &changed, "term", 2).unwrap();
    assert_eq!(done(&changed), ["remove 2"]);

    saved_user(&changed, &mut &changed, 9).unwrap();
    assert_eq!(done(&changed), ["insert user Some(9) as 2"]);
    let saved = changed.saved.borrow().last().unwrap().row();
    assert!(saved.contains(&("has_public_posts", None)));
    deleted_user(&mut &changed, 9, Some(1)).unwrap();
    deleted_user(&mut &changed, 1, None).unwrap();
    assert_eq!(done(&changed), ["reassign 9 1", "remove 2"]);

    general(&changed, &mut &changed).unwrap();
    let rows = done(&changed);
    assert_eq!(rows.len(), 4);
    assert!(rows.iter().all(|row| row.starts_with("insert")));
    general(&changed, &mut &changed).unwrap();
    assert!(done(&changed).iter().all(|row| row.starts_with("update")));
    changed.options.clear();
    general(&changed, &mut &changed).unwrap();
    assert_eq!(done(&changed).len(), 4);
    general(&changed, &mut &changed).unwrap();
    assert_eq!(done(&changed), Vec::<String>::new());
}

#[test]
fn a_failing_site_or_table_stops_each_watcher_where_it_fails() {
    let mut failed = 0;
    for at in 0..90 {
        let fake = fake();
        fake.fail_at.set(Some(at));
        let mut table = &fake;
        let results = [
            saved_post(&fake, &mut table, 4),
            saved_post(&fake, &mut table, 5),
            saved_post(&fake, &mut table, 6),
            deleted_post(&fake, &mut table, 5),
            saved_term(&fake, &mut table, 3, ""),
            saved_term(&fake, &mut table, 2, ""),
            saved_user(&fake, &mut table, 9),
            deleted_user(&mut table, 9, Some(1)),
            general(&fake, &mut table),
            general(&fake, &mut table),
        ];
        failed += results.iter().filter(|result| result.is_err()).count();
        let mut bare = fake;
        bare.options.clear();
        failed += usize::from(general(&bare, &mut &bare).is_err());
    }
    assert!(failed > 30, "{failed}");
}

#[test]
fn hook_arguments_are_ids() {
    assert_eq!(id(&[Value::Int(3)], 0), Ok(3));
    assert!(id(&[Value::Int(0)], 0).is_err());
    assert!(id(&[], 1).is_err());
}

/// The test host with Yoast's tables, a clock and canned answers.
fn host(answers: &[(&str, &[&str])]) -> TestHost<Yoast> {
    let host = TestHost::<Yoast>::new();
    host.state(|state: &mut State| {
        state.prefix = "wp_".into();
        state
            .times
            .insert(("mysql".into(), true), "2026-01-02 03:04:05".into());
        state
            .times
            .insert(("mysql".into(), false), "2026-01-02 08:34:05".into());
        for (query, fields) in answers {
            let rows = match fields.is_empty() {
                true => vec![],
                false => vec![
                    fields
                        .iter()
                        .map(|f| (*f != "NULL").then(|| f.as_bytes().to_vec()))
                        .collect(),
                ],
            };
            let columns = (0..fields.len()).map(|at| format!("c{at}")).collect();
            state
                .answers
                .push_back(Ok((query.to_string(), columns, rows, 1, 7, None)));
        }
    });
    host
}

/// Each statement with its arguments, as `$wpdb->prepare()` gets them.
fn statements(host: &TestHost<Yoast>) -> Vec<String> {
    host.state(|state| {
        let pieces = state.statements.iter().map(|pieces| {
            let (query, args) = &pieces[0];
            let args = args
                .iter()
                .flatten()
                .map(|arg| format!("{}:{}", arg.1, arg.3));
            format!("{query} {:?}", args.collect::<Vec<_>>())
        });
        pieces.collect()
    })
}

#[test]
fn the_tables_are_written_with_prepared_statements() {
    let host = host(&[("SELECT", &[]), ("INSERT", &[]), ("UPDATE", &[])]);
    let mut tables = Tables::new().unwrap();
    assert_eq!(tables.find("user", None, Some(3)), Ok(None));
    let user = fake().users[&1].clone();
    let row = indexable::user(&fake(), &user, &fake().site().unwrap())
        .unwrap()
        .unwrap();
    assert_eq!(tables.save(&row, None), Ok(7));
    let found = statements(&host);
    assert!(found[0].starts_with(
        "SELECT id FROM %i WHERE object_type = %s AND object_id = %d ORDER BY id LIMIT 1"
    ));
    assert!(found[1].starts_with("INSERT INTO %i (`permalink`, `object_id`"));
    assert!(found[1].contains("`created_at`, `updated_at`) VALUES (%s, %s, %s, NULL"));
    assert!(found[2].starts_with("UPDATE %i SET permalink_hash = CONCAT(LENGTH(permalink), ':', MD5(permalink)) WHERE id = %d"));

    let host = self::host(&[("SELECT", &["4"]), ("UPDATE", &[]), ("UPDATE", &[])]);
    let mut tables = Tables::new().unwrap();
    assert_eq!(tables.find("system-page", Some("404"), None), Ok(Some(4)));
    assert_eq!(tables.save(&row, Some(4)), Ok(4));
    tables.ancestors(4, &[(2, 1)]).unwrap();
    tables.remove(4, true).unwrap();
    tables.reassign(1, 2).unwrap();
    tables.set_public_posts(4, None).unwrap();
    tables.set_public_posts(4, Some(false)).unwrap();
    tables.set_public_posts(4, Some(true)).unwrap();
    let found = statements(&host);
    assert!(found[0].contains("object_sub_type = %s ORDER BY"));
    assert!(found[1].starts_with("UPDATE %i SET `permalink` = %s"));
    assert!(!found[1].contains("created_at"));
    assert!(found[3].starts_with("DELETE FROM %i WHERE indexable_id = %d"));
    assert!(found[4].starts_with("INSERT INTO %i (indexable_id, ancestor_id, depth, blog_id)"));
    assert!(found[5].starts_with("SELECT target_indexable_id FROM %i WHERE indexable_id = %d"));
    assert!(found[6].contains("wp_yoast_indexable_hierarchy"));
    assert!(found[7].contains("wp_yoast_seo_links"));
    assert!(found[8].starts_with("DELETE FROM %i WHERE id = %d"));
    assert!(found[9].starts_with("UPDATE %i SET author_id = %d WHERE author_id = %d"));
    assert!(found[10].starts_with("UPDATE %i SET has_public_posts = NULL, updated_at = %s"));
    assert!(found[11].starts_with("UPDATE %i SET has_public_posts = %s"));
    assert!(found[11].contains("\"0:0\""));

    for (answers, public) in [
        (&[("SELECT", &["1"][..])][..], Some(true)),
        (&[("SELECT", &[][..]), ("SELECT", &["1"][..])][..], None),
        (&[("SELECT", &[][..]), ("SELECT", &[][..])][..], Some(false)),
    ] {
        let _host = self::host(answers);
        assert_eq!(Tables::new().unwrap().public_posts(1), Ok(public));
    }
}

#[test]
fn a_failed_statement_stops_the_watcher() {
    let host = host(&[("DELETE", &[])]);
    host.state(|state| {
        let failed = Err(hyscribe_sdk::SdkError::Failed("down".into()));
        for _ in 0..7 {
            state.answers.push_back(failed.clone());
        }
    });
    let mut tables = Tables::new().unwrap();
    assert!(tables.ancestors(1, &[(2, 1)]).is_err());
    assert!(tables.ancestors(1, &[]).is_err());
    assert!(tables.find("user", None, Some(1)).is_err());
    assert!(tables.remove(1, true).is_err());
    assert!(tables.public_posts(1).is_err());
    let row = indexable::system_page(&fake(), "404").unwrap();
    assert!(tables.save(&row, None).is_err());
    assert!(tables.save(&row, Some(1)).is_err());
    host.state(|state| state.answers.push_back(Ok(Default::default())));
    host.state(|state| {
        state
            .answers
            .push_back(Err(hyscribe_sdk::SdkError::Failed("down".into())))
    });
    assert!(tables.save(&row, None).is_err());
    host.state(|state| state.answers.push_back(Ok(Default::default())));
    host.state(|state| {
        state
            .answers
            .push_back(Err(hyscribe_sdk::SdkError::Failed("down".into())))
    });
    assert!(tables.public_posts(1).is_err());
    host.state(|state| state.fails.insert("clock.current-time"));
    assert!(tables.save(&row, None).is_err());
    assert!(tables.set_public_posts(1, Some(true)).is_err());
    host.state(|state| state.fails.insert("db.prefix"));
    assert!(Tables::new().is_err());
}

/// The test host answering the live source for user 1.
fn answering(avatar: &str) -> TestHost<Yoast> {
    let host = host(&[
        ("SELECT", &["2"]),
        ("SELECT", &["2020-02-02 00:00:00", "2019-01-01 00:00:00"]),
    ]);
    host.state(|state| {
        let give = |state: &mut State, name: &str, args: &[Value], value: &str| {
            state.values.insert(format!("{name}{args:?}"), value.into());
        };
        let size = Value::Json("{\"size\":500}".into());
        give(state, "get_avatar_url", &[Value::Int(1), size], avatar);
        give(
            state,
            "get_author_posts_url",
            &[Value::Int(1)],
            "http://x.test/?author=1",
        );
        for key in ["wpseo_title", "wpseo_metadesc", "wpseo_noindex_author"] {
            give(
                state,
                "get_the_author_meta",
                &[key.into(), Value::Int(1)],
                "",
            );
        }
        give(state, "home_url", &["".into()], "http://x.test");
        state.options.insert("blog_public".into(), Value::Int(1));
        state.options.insert("blogdescription".into(), "D".into());
        let titles = "{\"title-404-wpseo\":\"N\",\"disable-author\":false,\"y\":true,\"x\":[]}";
        state
            .options
            .insert("wpseo_titles".into(), Value::Json(titles.into()));
        state
            .options
            .insert("wpseo_social".into(), Value::Json("{\"n\":3}".into()));
    });
    host
}

#[test]
fn the_host_answers_the_builders_from_wordpress() {
    let _host = answering("https://a.test/x?s=500");
    let user = Host.user(1).unwrap();
    assert_eq!(user.link, "http://x.test/?author=1");
    assert!(user.public_posts_wp);
    assert_eq!(
        user.dates.last_modified.as_deref(),
        Some("2020-02-02 00:00:00")
    );
    assert_eq!(
        user.dates.published_at.as_deref(),
        Some("2019-01-01 00:00:00")
    );
    let site = Host.site().unwrap();
    assert_eq!(
        (site.home.as_str(), site.blog_public.as_str()),
        ("http://x.test", "1")
    );
    assert_eq!(
        (site.description.as_str(), site.permalink_structure.as_str()),
        ("D", "")
    );
    assert_eq!(Host.get("title-404-wpseo").as_deref(), Some("N"));
    assert_eq!(Host.get("disable-author").as_deref(), Some("0"));
    assert_eq!(Host.get("y").as_deref(), Some("1"));
    assert_eq!(Host.get("n").as_deref(), Some("3"));
    assert_eq!(Host.get("x"), None);
    assert_eq!(Host.get("other"), None);
    assert!(Host.post(1).is_err());
    for call in [
        "get_avatar_url",
        "get_author_posts_url",
        "get_the_author_meta[Text(\"wpseo_t",
        "get_the_author_meta[Text(\"wpseo_m",
        "get_the_author_meta[Text(\"wpseo_n",
    ] {
        let host = answering("");
        host.state(|state| state.values.retain(|key, _| !key.starts_with(call)));
        assert!(Host.user(1).is_err(), "{call}");
    }
    let host = answering("");
    host.state(|state| {
        state.answers.truncate(1);
        state
            .answers
            .push_back(Err(hyscribe_sdk::SdkError::Failed("down".into())));
    });
    assert!(Host.user(1).is_err());
    host.state(|state| {
        state
            .options
            .insert("permalink_structure".into(), Value::Bool(true))
    });
    assert!(Host.site().is_err());
    host.state(|state| state.fails.insert("options.get"));
    assert!(Host.site().is_err());

    let host = answering("http://a.test/x");
    assert!(Host.user(1).unwrap_err().contains("http"));
    host.state(|state| {
        state
            .options
            .insert("blogdescription".into(), Value::Bool(true))
    });
    assert!(Host.site().is_err());
    let failing = answering("");
    failing.state(|state| state.fails.insert("db.query"));
    assert!(Host.user(1).is_err());
    assert!(Host.dates().is_err());
    failing.state(|state| state.fails.insert("db.prefix"));
    assert!(Host.user(1).is_err());
    assert!(Host.dates().is_err());
    failing.state(|state| {
        state.options.insert("wpseo_titles".into(), "text".into());
        state.options.remove("wpseo_social");
        state
            .options
            .insert("blog_public".into(), Value::Bool(true));
    });
    assert_eq!(Host.get("n"), None);
    assert!(Host.site().is_err());
    failing.state(|state| state.values.clear());
    assert!(Host.site().is_err());
}

#[test]
fn the_hooks_run_the_watchers_with_the_host() {
    let host = answering("");
    host.state(|state| state.registering = true);
    crate::live::init(false, true).unwrap();
    host.state(|state| state.registering = false);
    for (hook, args) in [
        ("wp_insert_post", vec![Value::Int(1)]),
        ("save_post", vec![Value::Int(1)]),
        ("delete_post", vec![Value::Int(1)]),
        ("edited_term", vec![Value::Int(1)]),
        ("delete_term", vec![Value::Int(1)]),
        ("profile_update", vec![Value::Int(1)]),
        ("deleted_user", vec![Value::Int(1), Value::Int(2)]),
        ("update_option_blog_public", vec![]),
    ] {
        host.action(hook, &args);
    }
    host.state(|state| state.fails.insert("clock.current-time"));
    host.action("created_term", &[Value::Int(1)]);
    host.action("user_register", &[]);
    host.state(|state| state.fails.insert("db.prefix"));
    host.action("user_register", &[Value::Int(1)]);
    let ran = statements(&host);
    assert!(ran.iter().any(|s| s.starts_with("UPDATE %i SET author_id")));
    assert!(!ran.is_empty());
}

/// The test host answering the term 5 of `category`, below 3, below 9,
/// which cannot be read.
fn answering_term() -> TestHost<Yoast> {
    let host = host(&[
        ("SELECT", &["category"]),
        ("SELECT", &["2021-01-01 00:00:00", "NULL"]),
    ]);
    host.state(|state| {
        let mut give = |name: &str, id: i64, value: Value| {
            let args = [Value::Int(id), Value::Text("category".into())];
            state.values.insert(format!("{name}{args:?}"), value);
        };
        let term = |parent: u64| {
            let json = format!("{{\"name\":\"N\",\"description\":\"D\",\"parent\":{parent}}}");
            Value::Json(json)
        };
        give("get_term", 5, term(3));
        give("get_term", 3, term(9));
        give("get_term", 7, term(7));
        give("get_term_link", 5, "http://x.test/?cat=5".into());
        give("get_term_link", 7, "http://x.test/?cat=7".into());
    });
    host
}

#[test]
fn a_term_is_read_with_its_parents_and_dates() {
    let host = answering_term();
    let (term, parents) = Host.term(5).unwrap();
    assert_eq!(parents, vec![3, 9]);
    assert_eq!(
        (term.id, term.taxonomy.as_str(), term.name.as_str()),
        (5, "category", "N")
    );
    assert_eq!(
        (term.description.as_str(), term.link.as_str()),
        ("D", "http://x.test/?cat=5")
    );
    assert!(!term.settings);
    assert_eq!(
        term.dates.last_modified.as_deref(),
        Some("2021-01-01 00:00:00")
    );
    assert_eq!(term.dates.published_at, None);
    let ran = statements(&host);
    assert_eq!(
        ran[0],
        "SELECT taxonomy FROM %i WHERE term_id = %d [\"0:wp_term_taxonomy\", \"5:\"]"
    );
    assert!(ran[1].contains("INNER JOIN %i AS term_rel ON term_rel.object_id = p.ID INNER JOIN %i AS term_tax ON term_tax.term_taxonomy_id = term_rel.term_taxonomy_id AND term_tax.taxonomy = %s AND term_tax.term_id = %d WHERE"));
    assert!(ran[1].ends_with("[\"0:wp_posts\", \"0:wp_term_relationships\", \"0:wp_term_taxonomy\", \"0:category\", \"5:\"]"), "{}", ran[1]);
}

#[test]
fn a_term_the_port_cannot_read_is_refused() {
    let host = answering_term();
    host.state(|state| {
        state.options.insert(
            "wpseo_taxonomy_meta".into(),
            Value::Json("{\"category\":{\"7\":{}}}".into()),
        );
    });
    let (term, parents) = Host.term(7).unwrap();
    assert!(term.settings);
    assert_eq!(parents, vec![7]);
    let rows = |taxonomies: &[&str]| {
        let rows = taxonomies.iter().map(|t| vec![Some(t.as_bytes().to_vec())]);
        Ok((
            "SELECT".into(),
            vec!["c0".into()],
            rows.collect(),
            1,
            7,
            None,
        ))
    };
    for (taxonomies, why) in [
        (&["category", "post_tag"][..], "several"),
        (&[], "does not exist"),
    ] {
        let host = answering_term();
        host.state(|state| state.answers[0] = rows(taxonomies));
        assert!(Host.term(5).unwrap_err().contains(why), "{why}");
    }
    let host = answering_term();
    host.state(|state| {
        state
            .values
            .retain(|key, _| !key.starts_with("get_term[Int(5)"))
    });
    assert!(Host.term(5).is_err());
    let host = answering_term();
    let link = "get_term_link[Int(5), Text(\"category\")]";
    host.state(|state| state.values.insert(link.into(), Value::Bool(false)));
    assert!(Host.term(5).unwrap_err().contains("no link"));
    let host = answering_term();
    host.state(|state| state.values.insert(link.into(), Value::Int(1)));
    assert!(Host.term(5).is_err());
    let host = answering_term();
    host.state(|state| {
        state
            .values
            .insert("get_term[Int(5), Text(\"category\")]".into(), "x".into())
    });
    assert!(Host.term(5).unwrap_err().contains("does not exist"));
    let host = answering_term();
    host.state(|state| {
        state.values.insert(
            "get_term[Int(5), Text(\"category\")]".into(),
            Value::Json("[".into()),
        )
    });
    assert!(Host.term(5).unwrap_err().contains("not read"));
    let host = answering_term();
    host.state(|state| state.answers[1] = Err(hyscribe_sdk::SdkError::Failed("down".into())));
    assert!(Host.term(5).is_err());
    for fails in ["db.prefix", "db.query"] {
        let host = answering_term();
        host.state(|state| state.fails.insert(fails));
        assert!(Host.term(5).is_err(), "{fails}");
    }
}

const WATCHERS: &str = include_str!("../../tests/golden/watchers.tsv");

/// The golden's fields of the line starting with `start`.
fn golden(start: &str) -> Vec<&'static str> {
    let line = WATCHERS
        .lines()
        .find(|line| line.starts_with(start))
        .unwrap();
    line.split('\t').collect()
}

#[test]
fn removing_a_post_sets_what_it_linked_to_the_links_left() {
    // PHP's link from the deleted post to its target, then none.
    let linked = golden("links\tlinked\t");
    let deleted = golden("links\tdeleted\t");
    assert_eq!((linked[2], linked[3]), ("1", "1"));
    let left = deleted[2];
    let host = host(&[
        ("SELECT", &["5"]),
        ("DELETE", &[]),
        ("DELETE", &[]),
        ("DELETE", &[]),
        ("SELECT", &[left]),
    ]);
    assert_eq!(Tables::new().unwrap().remove(3, true), Ok(()));
    let found = statements(&host);
    assert_eq!(found.len(), 6);
    assert!(found[4].starts_with("SELECT COUNT(id) FROM %i WHERE target_indexable_id = %d"));
    assert!(found[4].ends_with("\"5:\"]"));
    let set = format!(
        "UPDATE %i SET incoming_link_count = %d WHERE id = %d [\"0:wp_yoast_indexable\", \"{}:\", \"5:\"]",
        deleted[3]
    );
    assert_eq!(found[5], set);

    // Each statement's failure stops the removal.
    for failing in 0..6 {
        let host = self::host(&[("SELECT", &["5"])]);
        host.state(|state| {
            let failed = Err(hyscribe_sdk::SdkError::Failed("down".into()));
            let mut answers: Vec<_> = state.answers.drain(..).collect();
            answers.resize(6, Ok(Default::default()));
            answers[failing] = failed;
            state.answers.extend(answers);
        });
        assert!(Tables::new().unwrap().remove(3, true).is_err(), "{failing}");
    }

    // A term's or user's row goes alone, as Yoast deletes only the row.
    let host = self::host(&[]);
    assert_eq!(Tables::new().unwrap().remove(3, false), Ok(()));
    assert_eq!(statements(&host).len(), 1);
}

#[test]
fn primary_terms_and_the_cleanup_are_written_through_the_host() {
    let host = host(&[
        ("SELECT", &["4"]),
        ("UPDATE", &[]),
        ("INSERT", &[]),
        ("DELETE", &[]),
    ]);
    let mut tables = Tables::new().unwrap();
    assert_eq!(tables.primary(9, "category"), Ok(Some(4)));
    tables.save_primary(Some(4), 9, "2", "category").unwrap();
    tables.save_primary(None, 9, "2", "category").unwrap();
    tables.remove_primary(4).unwrap();
    let found = statements(&host);
    assert!(found[0].starts_with("SELECT id FROM %i WHERE post_id = %d AND taxonomy = %s LIMIT 1"));
    assert!(found[1].starts_with("UPDATE %i SET term_id = %s, post_id = %d, taxonomy = %s, blog_id = 1, updated_at = %s WHERE id = %d"));
    assert!(found[1].contains("\"0:2026-01-02 03:04:05\", \"4:\""));
    assert!(found[2].starts_with(
        "INSERT INTO %i (term_id, post_id, taxonomy, blog_id, updated_at, created_at)"
    ));
    assert!(
        found[3].starts_with("DELETE FROM %i WHERE id = %d [\"0:wp_yoast_primary_term\", \"4:\"]")
    );
    host.state(|state| state.now = 1_000);
    tables.clean_up_later().unwrap();
    tables.clean_up_later().unwrap();
    let events = host.state(|state| state.events.clone());
    assert_eq!(events.len(), 1);
    // PHP's cleanup, five minutes from now.
    let unpublished = golden("author\tfirst\tunpublished\t");
    assert_eq!(
        events[0].timestamp,
        1_000 + unpublished[4].parse::<i64>().unwrap() * 60
    );
    assert_eq!(
        (events[0].hook.as_str(), events[0].recurrence.clone()),
        (CLEANUP, None)
    );
    host.state(|state| {
        state.events.clear();
        state.fails.insert("clock.time");
    });
    assert!(tables.clean_up_later().is_err());
    host.state(|state| {
        state
            .answers
            .push_back(Err(hyscribe_sdk::SdkError::Failed("down".into())));
        state.fails.insert("clock.current-time");
    });
    assert!(tables.primary(9, "category").is_err());
    assert!(tables.save_primary(None, 9, "2", "category").is_err());
}

#[test]
fn a_post_s_primary_category_follows_its_meta_as_php_s_rows_do() {
    let mut fake = fake();
    let mut post = fake.posts[&5].clone();
    post.0.post_type = "post".into();
    fake.posts.insert(11, post);
    let mut rows = Vec::new();
    for (step, term) in [("saved", "2"), ("cleared", ""), ("again", "1")] {
        fake.options.insert("11:category".into(), term.into());
        saved_primary_terms(&fake, &mut &fake, 11).unwrap();
        let held = fake
            .rows
            .borrow()
            .keys()
            .filter(|k| k.0 == "primary:category")
            .count();
        assert_eq!(
            format!("{held}"),
            golden(&format!("primary\t{step}\t"))[2],
            "{step}"
        );
        rows.extend(done(&fake));
    }
    assert_eq!(
        rows,
        [
            "primary 11 category 2 as 1 over None",
            "remove primary 1",
            "primary 11 category 1 as 1 over None",
        ]
    );
    for step in ["saved", "again"] {
        let row = golden(&format!("primary-row\t{step}\t"));
        assert_eq!(&row[3..], ["category", "1", "1", "1"]);
    }
    fake.options.insert("11:category".into(), "0".into());
    saved_primary_terms(&fake, &mut &fake, 11).unwrap();
    assert_eq!(done(&fake), ["remove primary 1"]);
    saved_primary_terms(&fake, &mut &fake, 11).unwrap();
    fake.options.insert("11:category".into(), "1".into());
    saved_primary_terms(&fake, &mut &fake, 11).unwrap();
    deleted_primary_terms(&fake, &mut &fake, 11).unwrap();
    deleted_primary_terms(&fake, &mut &fake, 11).unwrap();
    assert_eq!(golden("primary\tdeleted\t")[2], "0");
    assert_eq!(done(&fake)[1], "remove primary 1");
    // A page has no hierarchical taxonomy, and no post none.
    for id in [5, 99] {
        saved_primary_terms(&fake, &mut &fake, id).unwrap();
        deleted_primary_terms(&fake, &mut &fake, id).unwrap();
    }
    assert!(done(&fake).is_empty());
    saved_primary_terms(&fake, &mut &fake, 11).unwrap();
    for (fail_at, calls) in [(0, 4), (1, 4), (2, 4), (3, 4), (0, 3), (1, 3), (2, 3)] {
        fake.calls.set(0);
        fake.fail_at.set(Some(fail_at));
        let failed = match calls {
            4 => saved_primary_terms(&fake, &mut &fake, 11),
            _ => deleted_primary_terms(&fake, &mut &fake, 11),
        };
        assert!(failed.is_err(), "{fail_at} {calls}");
    }
    fake.fail_at.set(None);
    saved_primary_terms(&fake, &mut &fake, 11).unwrap();
    fake.options.insert("11:category".into(), String::new());
    fake.calls.set(0);
    fake.fail_at.set(Some(3));
    assert!(saved_primary_terms(&fake, &mut &fake, 11).is_err());
}

#[test]
fn an_author_left_without_public_posts_has_the_cleanup_scheduled() {
    let mut fake = fake();
    let mut post = fake.posts[&5].clone();
    post.0.author = 8;
    fake.posts.insert(12, post);
    fake.rows
        .borrow_mut()
        .insert(("user".into(), None, Some(8)), 20);
    fake.rows
        .borrow_mut()
        .insert(("post".into(), None, Some(12)), 21);
    // PHP: the author's has_public_posts 0 and the cleanup in five minutes.
    let unpublished = golden("author\tfirst\tunpublished\t");
    assert_eq!((unpublished[3], unpublished[4]), ("0", "5"));
    deleted_post(&fake, &mut &fake, 12).unwrap();
    assert_eq!(
        done(&fake),
        ["public 20 Some(false)", "cleanup", "remove post 21"]
    );
    // Deleting a post reads its author first, so its own row still counts.
    let deleted = golden("author\tsecond\tdeleted\t");
    assert_eq!((deleted[3], deleted[4]), ("\\N", ""));
}

#[test]
fn the_dates_leave_out_the_posts_a_visitor_s_query_finds_with_a_password() {
    let host = host(&[("SELECT", &["2020-02-02 00:00:00", "2019-01-01 00:00:00"])]);
    host.state(|state| {
        for id in [7, 9] {
            let post = hyscribe_sdk::query::Post {
                id,
                ..Default::default()
            };
            state.found.posts.push(post);
        }
    });
    let dates = Host.dates().unwrap();
    assert_eq!(dates.published_at.as_deref(), Some("2019-01-01 00:00:00"));
    let queries = host.state(|state| state.queries.clone());
    assert_eq!(
        queries,
        [
            "{\"post_type\":\"any\",\"post_status\":\"publish\",\"has_password\":true,\"nopaging\":true,\"no_found_rows\":true}"
        ]
    );
    let found = statements(&host);
    assert!(found[0].contains(
        "WHERE p.post_status IN ('publish') AND p.post_type = %s AND p.ID NOT IN (%d, %d) ["
    ));
    assert!(found[0].ends_with("\"0:post\", \"7:\", \"9:\"]"));
    assert!(!found[0].contains("post_password"));
    host.state(|state| state.fails.insert("query.posts"));
    assert!(Host.dates().is_err());
}

#[test]
fn the_host_answers_a_post_s_type_and_primary_term() {
    let host = host(&[]);
    host.state(|state| {
        let post = hyscribe_sdk::query::Post {
            id: 3,
            post_type: "post".into(),
            ..Default::default()
        };
        state.posts.push(post);
        let key = |taxonomy: &str| {
            (
                ObjectKind::Post,
                3,
                format!("_yoast_wpseo_primary_{taxonomy}"),
            )
        };
        state
            .meta
            .insert(key("category"), vec![Value::Text("2".into())]);
        state.meta.insert(key("genre"), vec![Value::Int(5)]);
        state.meta.insert(key("other"), vec![Value::Null]);
    });
    assert_eq!(Host.post_type(3), Ok(Some("post".into())));
    assert_eq!(Host.post_type(4), Ok(None));
    assert_eq!(Host.primary_term(3, "category"), Ok("2".into()));
    assert_eq!(Host.primary_term(3, "genre"), Ok("5".into()));
    assert_eq!(Host.primary_term(3, "other"), Ok(String::new()));
    assert_eq!(Host.primary_term(3, "none"), Ok(String::new()));
    host.state(|state| {
        state.fails.insert("query.get-post");
        state.fails.insert("meta.get");
    });
    assert!(Host.post_type(3).is_err());
    assert!(Host.primary_term(3, "category").is_err());
}

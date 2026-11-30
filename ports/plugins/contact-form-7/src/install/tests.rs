// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::query::{Found, Post};
use hyscribe_sdk::test::Host;

use super::*;
use crate::ContactForm7;
use crate::tests::unhex;

/// PHP's activation, `reference/install-golden.php`.
const GOLDEN: &str = include_str!("../../tests/golden/install.tsv");

/// `wp_unslash()`, as the host takes `$postarr`.
fn unslash(value: &Json) -> Json {
    match value {
        Json::Text(text) => {
            let mut out = String::new();
            let mut chars = text.chars();
            while let Some(c) = chars.next() {
                match (c, c == '\\') {
                    (_, true) => match chars.next() {
                        Some('0') => out.push('\0'),
                        Some(next) => out.push(next),
                        None => {}
                    },
                    (c, false) => out.push(c),
                }
            }
            Json::Text(out)
        }
        Json::List(items) => Json::List(items.iter().map(unslash).collect()),
        Json::Map(entries) => Json::Map(
            entries
                .iter()
                .map(|(k, v)| (k.clone(), unslash(v)))
                .collect(),
        ),
        other => other.clone(),
    }
}

fn site() -> Host<ContactForm7> {
    let host = Host::<ContactForm7>::new();
    host.state(|state| {
        let text = |text: &str| Value::Text(text.into());
        state
            .options
            .insert("admin_email".into(), text("admin@default-install.test"));
        state
            .options
            .insert("home".into(), text("http://127.0.0.1:8081"));
        state.user = 1;
        state.now = 1_764_500_000;
    });
    host
}

#[test]
fn activation_saves_the_first_form_as_php_does() {
    let host = site();
    assert_eq!(host.activate(), Ok(()));
    let (postarr, meta, option) = host.state(|state| {
        let hash = state
            .meta
            .get(&(ObjectKind::Post, 1, "_hash".into()))
            .cloned();
        (
            state.inserted.clone(),
            hash,
            state.options.get("wpcf7").cloned(),
        )
    });
    let postarr = Json::parse(&postarr[0]).unwrap();
    let Some([Value::Text(hash)]) = meta.as_deref() else {
        panic!("no hash: {meta:?}");
    };
    let expected = contact_form_hash(1, 1, 1_764_500_000, "http://127.0.0.1:8081");
    assert_eq!((hash.len(), hash), (64, &expected));
    let mut checked = 0;
    for line in GOLDEN.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let got = match (f[0], f[1]) {
            ("option", _) => {
                let Some(Value::Json(json)) = &option else {
                    panic!("no option")
                };
                assert_eq!(json.replace("1764500000", "\"%now%\""), f[2]);
                checked += 1;
                continue;
            }
            ("post", field) => match postarr.get(field) {
                Some(value) => unslash(value).string(),
                None => continue,
            },
            ("meta", "_hash") => continue,
            ("meta", key) => {
                let value = postarr.get("meta_input").and_then(|input| input.get(key));
                unslash(value.unwrap()).encode()
            }
            _ => unreachable!(),
        };
        assert_eq!(got, unhex(f[2]), "{line}");
        checked += 1;
    }
    assert_eq!(checked, 11);
}

#[test]
fn activation_keeps_what_is_there() {
    let host = site();
    for (option, kept) in [
        (Value::Json("{\"version\":\"6.2.6\"}".into()), true),
        (Value::Text("x".into()), true),
        (Value::Int(3), true),
        (Value::Json("[]".into()), false),
        (Value::Json("{}".into()), false),
        (Value::Text("0".into()), false),
        (Value::Bool(false), false),
        (Value::Int(0), false),
        (Value::Bool(true), true),
    ] {
        host.state(|state| {
            state.options.insert("wpcf7".into(), option.clone());
            state.inserted.clear();
        });
        assert_eq!(install(), Ok(()));
        assert_eq!(
            host.state(|state| state.inserted.is_empty()),
            kept,
            "{option:?}"
        );
    }
    host.state(|state| {
        state.options.remove("wpcf7");
        let post = Post {
            id: 9,
            post_type: POST_TYPE.into(),
            ..Post::default()
        };
        state.found = Found {
            posts: vec![post],
            total: 1,
            max_pages: 1,
        };
        state.inserted.clear();
    });
    assert_eq!(install(), Ok(()));
    host.state(|state| {
        assert!(state.inserted.is_empty());
        assert_eq!(
            state.options["wpcf7"],
            Value::Json("{\"version\":\"6.2.6\"}".into())
        );
        assert!(state.queries[0].contains("\"post_status\":\"publish\""));
    });
    let calls = [
        "options.get",
        "options.update",
        "query.posts",
        "meta.get",
        "posts.insert",
        "clock.time",
        "meta.add",
    ];
    for fails in calls {
        let host = site();
        host.state(|state| state.fails.insert(fails));
        assert!(install().is_err(), "{fails}");
    }
}

#[test]
fn the_form_takes_the_user_s_locale_then_the_site_s() {
    let host = site();
    let set_user = |locale: &str| {
        let value = vec![Value::Text(locale.into())];
        host.state(|state| {
            state
                .meta
                .insert((ObjectKind::User, 1, "locale".into()), value)
        });
    };
    let site = || String::from("de_DE");
    assert_eq!(locale(site()), Ok("de_DE".into()));
    set_user("fr_FR");
    assert_eq!(locale(site()), Ok("fr_FR".into()));
    set_user("");
    assert_eq!(locale(site()), Ok("de_DE".into()));
    host.state(|state| {
        state.user = 0;
        let own = vec![Value::Text("x".into())];
        state
            .meta
            .insert((ObjectKind::User, 0, "locale".into()), own);
    });
    assert_eq!(locale(String::new()), Ok("en_US".into()));
    host.state(|state| state.fails.insert("meta.get"));
    assert!(locale(site()).is_err());
}

#[test]
fn mail_comes_from_the_site_s_domain() {
    assert_eq!(from_email("a@x.test", "http://LOCALHOST/"), "a@x.test");
    assert_eq!(from_email("a@x.test", "http://127.0.0.1:8081"), "a@x.test");
    let www = "https://www.example.org:8443/x";
    assert_eq!(from_email("a@example.org", www), "a@example.org");
    let user = "https://user@www.example.org";
    assert_eq!(from_email("a@other.org", user), "wordpress@example.org");
    assert_eq!(
        from_email("nobody", "https://example.org?x"),
        "wordpress@example.org"
    );
    assert_eq!(from_email("a@x", "no-scheme"), "wordpress@");
    assert_eq!(url_host("http://[::1]:80/x").as_deref(), Some("[::1]"));
    assert_eq!(fill("%2$s %1$s %s", &["a", "b"]), "b a a");
}

#[test]
fn slashes_and_flattening_follow_php() {
    let value = Json::map(Vec::from([
        ("a", Json::text("it's \"q\" \\ \0")),
        (
            "b",
            Json::List(vec![Json::Bool(true), Json::Null, Json::Number("2".into())]),
        ),
    ]));
    let slashed = slash(&value);
    assert_eq!(
        slashed.get("a"),
        Some(&Json::text("it\\'s \\\"q\\\" \\\\ \\0"))
    );
    assert_eq!(unslash(&slashed), value);
    let mut flat = Vec::new();
    flatten(&value, &mut flat);
    assert_eq!(flat, ["it's \"q\" \\ \0", "1", "", "2"]);
}

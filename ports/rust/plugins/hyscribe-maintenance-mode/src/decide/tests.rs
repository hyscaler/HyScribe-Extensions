// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json::parse;
use crate::tests::golden;

fn request<'a>(uri: &'a str) -> Request<'a> {
    Request {
        home: "http://hs.test",
        siteurl: "http://hs.test",
        uri,
        ip: "172.18.0.1",
        agent: "Mozilla/5.0 Firefox",
        logged_in: false,
        preview: false,
        mainwp: false,
    }
}

fn plain(value: Value) -> Value {
    value
}

#[test]
fn every_recorded_decision_is_made_as_php_makes_it() {
    let decisions = golden("decisions.tsv");
    let ip = golden("ip.txt");
    let list = std::fs::read_to_string(concat!(
        env!("CARGO_MANIFEST_DIR"),
        "/reference/requests.list"
    ))
    .unwrap();
    let mut checked = 0;
    for line in list.lines().filter(|line| !line.starts_with('#')) {
        let f: Vec<&str> = line.split('\t').collect();
        let (name, state, theme, path, agent) = (f[0], f[1], f[2], f[3], f[4]);
        let recorded = decisions
            .lines()
            .map(|l| l.split('\t').collect::<Vec<_>>())
            .find(|d| d[0] == name)
            .unwrap();
        // The state's option as recorded; its theme is not what decides.
        let option = parse(&golden(&format!("options/{state}.{theme}.json"))).unwrap();
        let options = option.get("options").unwrap();
        let id = options.get("theme_global").unwrap().text();
        let path = path.replace("%themeid%", &id);
        let mut req = request(&path);
        req.ip = &ip;
        if agent != "-" {
            req.agent = agent;
        }
        req.preview = path.contains("maintenance-preview");
        req.mainwp = path.contains("mainwpsignature");
        let shown = shows(options, &req, plain);
        // The status the page itself carries, 200 or 302 for the redirect to the login, is not the decision.
        assert_eq!(shown, recorded[3] == "maintenance", "{name}: {recorded:?}");
        checked += 1;
    }
    assert!(checked >= 40);
}

fn options(json: &str) -> Json {
    parse(json).unwrap()
}

#[test]
fn a_request_is_left_alone_while_the_site_is_open() {
    let off = options("{\"status\":\"0\"}");
    assert!(!shows(&off, &request("/"), plain));
    let mut preview = request("/");
    preview.preview = true;
    assert!(shows(&off, &preview, plain));
    let on = options("{\"status\":\"1\"}");
    assert!(shows(&on, &request("/"), plain));
}

#[test]
fn a_filter_can_force_the_page_or_keep_it_away() {
    let off = options("{\"status\":\"0\"}");
    assert!(shows(&off, &request("/"), |value| match value {
        Value::Bool(false) => Value::Bool(true),
        _ => Value::Int(1),
    }));
    let on = options("{\"status\":\"1\"}");
    assert!(!shows(&on, &request("/"), |value| match value {
        Value::Int(_) => Value::Int(0),
        other => other,
    }));
    for (answer, forced) in [
        (Value::Null, false),
        (Value::Int(2), true),
        (Value::Int(0), false),
        (Value::Float(1.5), true),
        (Value::Float(0.0), false),
        (Value::Text("1".into()), true),
        (Value::Text("0".into()), false),
        (Value::Text(String::new()), false),
        (Value::Text("x".into()), true),
        (Value::Json("[]".into()), false),
        (Value::Json("{}".into()), false),
        (Value::Json("[1]".into()), true),
    ] {
        let given = answer.clone();
        let first = move |value| match value {
            Value::Bool(false) => given.clone(),
            other => other,
        };
        assert_eq!(shows(&off, &request("/"), first), forced, "{answer:?}");
    }
    for (answer, shown) in [
        (Value::Bool(true), true),
        (Value::Float(1.0), true),
        (Value::Float(2.0), false),
        (Value::Text("1".into()), true),
        (Value::Text("1.0".into()), true),
        (Value::Text("x".into()), false),
        (Value::Null, false),
        (Value::Json("[1]".into()), false),
        (Value::Int(2), false),
    ] {
        let second = move |value| match value {
            Value::Int(_) => answer.clone(),
            other => other,
        };
        let on = options("{\"status\":\"1\"}");
        assert_eq!(shows(&on, &request("/"), second), shown);
    }
}

#[test]
fn the_login_the_admin_and_the_other_entrances_are_never_shown_the_page() {
    let on = options("{\"status\":\"1\"}");
    for path in [
        "/wp-login.php",
        "/WP-LOGIN.PHP?x=1",
        "/wp-admin/",
        "/wp-admin/options.php",
        "/async-upload.php",
        "/upgrade.php",
        "/xmlrpc.php",
    ] {
        assert!(!shows(&on, &request(path), plain), "{path}");
    }
    let mut mainwp = request("/");
    mainwp.mainwp = true;
    assert!(!shows(&on, &mainwp, plain));
    assert!(shows(&on, &request("/wp-admins/"), plain));
}

#[test]
fn who_is_let_through() {
    let mut member = request("/");
    member.logged_in = true;
    assert!(!shows(
        &options("{\"status\":\"1\",\"show_logged_in\":\"1\"}"),
        &member,
        plain
    ));
    assert!(shows(
        &options("{\"status\":\"1\",\"show_logged_in\":\"0\"}"),
        &member,
        plain
    ));
    assert!(shows(
        &options("{\"status\":\"1\",\"show_logged_in\":\"1\"}"),
        &request("/"),
        plain
    ));

    let ips = options("{\"status\":\"1\",\"ip_whitelist\":\"10.0.0.1\\n 172.18.0.1 \\r\\n\"}");
    assert!(!shows(&ips, &request("/"), plain));
    let mut other = request("/");
    other.ip = "9.9.9.9";
    assert!(shows(&ips, &other, plain));
    other.ip = "";
    assert!(shows(&options("{\"status\":\"1\"}"), &other, plain));

    let bots = options("{\"status\":\"1\",\"excludese\":\"1\"}");
    let mut bot = request("/");
    bot.agent = "Mozilla (compatible; GOOGLEBOT/2.1)";
    assert!(!shows(&bots, &bot, plain));
    assert!(shows(&bots, &request("/"), plain));
    let mut bot_off = request("/");
    bot_off.agent = "bingbot";
    assert!(shows(
        &options("{\"status\":\"1\",\"excludese\":\"0\"}"),
        &bot_off,
        plain
    ));
}

#[test]
fn urls_are_listed_for_or_against_the_page() {
    let white = options(
        "{\"status\":\"1\",\"per_url_settings\":\"whitelist\",\"per_url_enable_disable\":\"\\n/about/\\n /sample-page/ \\n\"}",
    );
    assert!(!shows(&white, &request("/about/"), plain));
    assert!(!shows(&white, &request("/sample-page"), plain));
    assert!(!shows(&white, &request("/ABOUT/?x=1#y"), plain));
    assert!(shows(&white, &request("/other/"), plain));
    let black = options(
        "{\"status\":\"1\",\"per_url_settings\":\"blacklist\",\"per_url_enable_disable\":\"/about/\"}",
    );
    assert!(shows(&black, &request("/about/"), plain));
    assert!(!shows(&black, &request("/other/"), plain));
    let neither = options(
        "{\"status\":\"1\",\"per_url_settings\":\"\",\"per_url_enable_disable\":\"/about/\"}",
    );
    assert!(shows(&neither, &request("/about/"), plain));
}

#[test]
fn a_custom_login_url_is_left_alone() {
    let custom = options("{\"status\":\"1\",\"custom_login_url\":\"door\"}");
    assert!(!shows(&custom, &request("/door/"), plain));
    assert!(!shows(&custom, &request("/door"), plain));
    assert!(shows(&custom, &request("/elsewhere/"), plain));
    assert!(shows(
        &options("{\"status\":\"1\",\"custom_login_url\":\"\"}"),
        &request("/"),
        plain
    ));
}

#[test]
fn paths_are_made_to_end_in_a_slash_as_the_plugin_does() {
    for (url, expected) in [
        ("", "/"),
        (".", "/."),
        ("a", "/a/"),
        ("/a/b", "/a/b/"),
        ("//a//", "/a/"),
        ("/a.php", "/a.php"),
        ("/a.php/", "/a.php/"),
        ("/page?x=1", "/page?x=1"),
        ("\\a\\", "/\\a/"),
        (".", "/."),
        ("ab", "/ab/"),
        ("/x/.htm", "/x/.htm"),
    ] {
        assert_eq!(slashit(url), expected, "{url:?}");
    }
}

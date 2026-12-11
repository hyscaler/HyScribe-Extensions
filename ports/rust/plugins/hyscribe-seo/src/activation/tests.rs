// SPDX-License-Identifier: AGPL-3.0-or-later

//! Activation on the SDK's test host against PHP's rows: a first activation
//! (`activation.tsv`) and the hook run again (`reactivation.tsv`), both of
//! `reference/golden.sh`.

use alloc::string::ToString;
use alloc::vec;
use alloc::vec::Vec;

use hyscribe_sdk::test::{Event, Host};

use super::*;
use crate::Yoast;
use crate::tests::unescape;

const ACTIVATION: &str = include_str!("../../tests/golden/activation.tsv");
const REACTIVATION: &str = include_str!("../../tests/golden/reactivation.tsv");
const NOW: i64 = 1_800_000_000;

/// A value as PHP's `serialize()` writes it.
fn serialize(value: &Parsed) -> String {
    match value {
        Parsed::Null => "N;".into(),
        Parsed::Bool(on) => format!("b:{};", u8::from(*on)),
        Parsed::Number(n) => format!("i:{n};"),
        Parsed::Str(text) => format!("s:{}:\"{text}\";", text.len()),
        Parsed::List(items) => {
            let items = items.iter().enumerate();
            let items: String = items
                .map(|(at, item)| format!("i:{at};{}", serialize(item)))
                .collect();
            format!("a:{}:{{{items}}}", items_len(value))
        }
        Parsed::Map(entries) => {
            let entries = entries.iter();
            let entries: String = entries
                .map(|(key, item)| format!("{}{}", key_of(key), serialize(item)))
                .collect();
            format!("a:{}:{{{entries}}}", items_len(value))
        }
    }
}

/// A key as PHP keeps it: an integer where it reads as one.
fn key_of(key: &str) -> String {
    match key.parse::<i64>() {
        Ok(n) if n.to_string() == key => format!("i:{n};"),
        _ => serialize(&Parsed::Str(key.into())),
    }
}

fn items_len(value: &Parsed) -> usize {
    match value {
        Parsed::List(items) => items.len(),
        Parsed::Map(entries) => entries.len(),
        _ => 0,
    }
}

/// What `unserialize()` reads of the arrays, strings, integers, booleans
/// and nulls of the options, keys as text.
fn unserialize(text: &str) -> (Parsed, &str) {
    let (kind, rest) = text.split_at(2);
    if kind == "N;" {
        return (Parsed::Null, rest);
    }
    let (head, tail) = rest.split_once([';', ':']).unwrap();
    match kind {
        "b:" => (Parsed::Bool(head == "1"), tail),
        "i:" => (Parsed::Number(head.into()), tail),
        "s:" => {
            let (quoted, rest) = tail.split_at(head.parse::<usize>().unwrap() + 2);
            let text = quoted.split_at(1).1.split_at(quoted.len() - 2).0;
            (Parsed::Str(text.into()), rest.split_at(1).1)
        }
        "a:" => {
            let mut rest = tail.split_at(1).1;
            let mut entries = Vec::new();
            for _ in 0..head.parse::<usize>().unwrap() {
                let (key, after) = unserialize(rest);
                let (value, after) = unserialize(after);
                let (Parsed::Str(key) | Parsed::Number(key)) = key else {
                    unreachable!()
                };
                entries.push((key, value));
                rest = after;
            }
            (Parsed::Map(entries), rest.split_at(1).1)
        }
        _ => unreachable!("{text}"),
    }
}

/// The value of the golden's row `sign` of the option `name`.
fn row(golden: &str, sign: &str, name: &str) -> String {
    let start = format!("{sign}\toption\t{name}\t");
    let line = golden
        .lines()
        .find(|line| line.starts_with(&start))
        .unwrap();
    unescape(line.split('\t').nth(4).unwrap())
}

type Roles = Vec<(String, String, Vec<(String, bool)>)>;

/// The roles of a serialized `wp_user_roles`, in its order.
fn roles(serialized: &str) -> Roles {
    let (Parsed::Map(roles), _) = unserialize(serialized) else {
        unreachable!()
    };
    let role = |(name, role): (String, Parsed)| {
        let Some(Parsed::Map(caps)) = role.get("capabilities").cloned() else {
            unreachable!()
        };
        let caps = caps
            .into_iter()
            .map(|(cap, on)| (cap, on == Parsed::Bool(true)));
        (name, crate::live::field(&role, "name"), caps.collect())
    };
    roles.into_iter().map(role).collect()
}

/// A host over the default install before activation, as user 1.
fn site() -> Host<Yoast> {
    let host = Host::<Yoast>::new();
    host.state(|state| {
        state.now = NOW;
        state.user = 1;
        for (name, display, caps) in roles(&row(ACTIVATION, "-", "wp_user_roles")) {
            state.roles.insert(name, (display, caps));
        }
        state
            .options
            .insert("uninstall_plugins".into(), Value::Json("[]".into()));
    });
    host
}

/// An option the host holds, serialized, `time()` masked as the golden masks it.
fn held(host: &Host<Yoast>, name: &str) -> String {
    let value = host.state(|state| state.options.get(name).cloned());
    let Some(Value::Json(json)) = value else {
        panic!("{name}: {value:?}")
    };
    let text = serialize(&parse(&json).unwrap());
    text.replace(&format!("i:{NOW};"), "i:%now%;")
}

fn events(host: &Host<Yoast>) -> Vec<(i64, Option<String>, String)> {
    let events = host.state(|state| state.events.clone());
    let event = |e: Event| (e.timestamp, e.recurrence, e.hook);
    events.into_iter().map(event).collect()
}

fn daily() -> Vec<(i64, Option<String>, String)> {
    DAILY
        .iter()
        .map(|hook| (NOW, Some("daily".to_string()), hook.to_string()))
        .collect()
}

fn activated_roles() -> Roles {
    roles(&row(ACTIVATION, "+", "wp_user_roles"))
}

fn assert_roles(host: &Host<Yoast>, expected: Roles) {
    let held = host.state(|state| state.roles.clone());
    assert_eq!(held.len(), expected.len());
    for (name, display, caps) in expected {
        assert_eq!(held.get(&name), Some(&(display, caps)), "{name}");
    }
}

#[test]
fn a_first_activation_stores_what_php_stores() {
    let host = site();
    assert_eq!(run(true), Ok(()));
    for name in [
        "wpseo",
        "wpseo_titles",
        "wpseo_social",
        "wpseo_llmstxt",
        "wpseo_tracking_only",
        "uninstall_plugins",
    ] {
        assert_eq!(held(&host, name), row(ACTIVATION, "+", name), "{name}");
    }
    assert_eq!(events(&host), daily());
    assert_roles(&host, activated_roles());
}

#[test]
fn until_the_host_serves_them_no_role_is_added_and_no_uninstall_hook_noted() {
    let host = site();
    assert_eq!(run(false), Ok(()));
    let mut expected = activated_roles();
    expected.retain(|(name, _, _)| !name.starts_with("wpseo_"));
    assert_roles(&host, expected);
    assert_eq!(held(&host, "uninstall_plugins"), "a:0:{}");
    assert_eq!(events(&host), daily());
}

/// The golden's `wpseo` row `which`, its old time back.
fn reactivated(which: &str) -> String {
    let text = REACTIVATION
        .lines()
        .find_map(|l| l.strip_prefix(&format!("{which}\t")));
    text.unwrap().replace("%then%", &(NOW - 600).to_string())
}

/// The roles held, each role's capabilities in the order given: the test
/// host puts a capability given again last, where WordPress keeps its place.
fn sorted(mut roles: Roles) -> Roles {
    for (_, _, caps) in &mut roles {
        caps.sort();
    }
    roles.sort();
    roles
}

#[test]
fn activating_again_sets_what_php_sets_and_schedules_the_cleanup() {
    let host = site();
    assert_eq!(run(true), Ok(()));
    let before = unserialize(&reactivated("before")).0.encode();
    host.state(|state| {
        state.options.insert("wpseo".into(), Value::Json(before));
        state.roles.clear();
        for (name, display, caps) in roles(&reactivated("roles-before")) {
            state.roles.insert(name, (display, caps));
        }
    });
    assert_eq!(run(true), Ok(()));
    assert_eq!(held(&host, "wpseo"), reactivated("after"));
    let held = host.state(|state| state.roles.clone());
    let held = held
        .into_iter()
        .map(|(name, (display, caps))| (name, display, caps));
    let expected = sorted(roles(&reactivated("roles-after")));
    assert_eq!(sorted(held.collect()), expected);
    let mut expected = daily();
    expected.push((NOW + 86400, None, CLEANUP.to_string()));
    assert_eq!(events(&host), expected);
    let crons: Vec<(String, String, i64)> = REACTIVATION
        .lines()
        .filter_map(|line| line.strip_prefix("cron\t"))
        .map(|line| {
            let fields: Vec<&str> = line.split('\t').collect();
            (
                fields[0].into(),
                fields[1].into(),
                fields[2].parse().unwrap(),
            )
        })
        .collect();
    let minutes = |(at, every, hook): (i64, Option<String>, String)| {
        (hook, every.unwrap_or("single".into()), (at - NOW) / 60)
    };
    assert_eq!(
        crons,
        events(&host).into_iter().map(minutes).collect::<Vec<_>>()
    );
    assert_eq!(run(true), Ok(()));
    assert_eq!(events(&host).len(), 3);
}

#[test]
fn the_cleanup_waits_five_minutes_after_the_first_activation_and_tracking_is_reset() {
    for (age, cleanup) in [(300, false), (301, true)] {
        let host = site();
        let wpseo = format!("{{\"first_activated_on\":{},\"tracking\":true}}", NOW - age);
        host.state(|state| {
            state.options.insert("wpseo".into(), Value::Json(wpseo));
        });
        assert_eq!(run(true), Ok(()));
        assert_eq!(events(&host).len(), 2 + usize::from(cleanup), "{age}");
        let held = held(&host, "wpseo");
        assert!(held.contains("s:8:\"tracking\";b:0;"), "{held}");
        assert!(!held.contains("first_activated_by"), "{held}");
    }
    let host = site();
    let wpseo = String::from("{\"first_activated_on\":\"x\"}");
    host.state(|state| {
        state.options.insert("wpseo".into(), Value::Json(wpseo));
    });
    assert_eq!(run(true), Ok(()));
    assert_eq!(events(&host).len(), 3);
}

#[test]
fn the_uninstall_hook_is_noted_once_over_what_uninstall_plugins_holds() {
    let host = site();
    for (held, expected) in [
        (
            "\"x\"",
            "{\"wordpress-seo\\/wp-seo.php\":\"__return_false\"}",
        ),
        (
            "{\"a\":\"b\"}",
            "{\"a\":\"b\",\"wordpress-seo\\/wp-seo.php\":\"__return_false\"}",
        ),
    ] {
        host.state(|state| {
            state
                .options
                .insert("uninstall_plugins".into(), Value::Json(held.into()));
        });
        assert_eq!(
            pending::register_uninstall_hook(FILE, "__return_false"),
            Ok(())
        );
        let stored = host.state(|state| state.options.get("uninstall_plugins").cloned());
        assert_eq!(stored, Some(Value::Json(expected.into())));
    }
    host.state(|state| {
        state.options.remove("uninstall_plugins");
        state.fails.insert("options.update");
    });
    assert!(pending::register_uninstall_hook(FILE, "__return_false").is_err());
    host.state(|state| {
        let held = Value::Json("{\"wordpress-seo\\/wp-seo.php\":\"__return_false\"}".into());
        state.options.insert("uninstall_plugins".into(), held);
    });
    assert_eq!(
        pending::register_uninstall_hook(FILE, "__return_false"),
        Ok(())
    );
}

#[test]
fn a_role_is_synced_only_where_it_exists_and_only_in_what_it_shares() {
    let host = site();
    assert_eq!(pending::sync_role("nobody", "editor"), Ok(false));
    host.state(|state| {
        state
            .roles
            .insert("own".into(), ("Own".into(), vec![("read".into(), false)]));
    });
    assert_eq!(pending::sync_role("own", "editor"), Ok(true));
    let own = host.state(|state| state.roles.get("own").cloned());
    assert_eq!(own, Some(("Own".into(), vec![("read".into(), true)])));
    host.state(|state| state.fails.insert("roles.cap"));
    assert!(pending::sync_role("own", "editor").is_err());
    host.state(|state| state.fails.insert("roles.get"));
    assert!(pending::sync_role("own", "editor").is_err());
}

#[test]
fn a_host_call_that_fails_stops_activation() {
    for call in [
        "clock.time",
        "options.get",
        "options.update",
        "roles.get",
        "roles.add",
        "roles.cap",
        "cron.schedule",
    ] {
        let host = site();
        host.state(|state| state.fails.insert(call));
        assert!(run(true).unwrap_err().contains("Failed"), "{call}");
    }
    let host = site();
    host.state(|state| {
        state
            .options
            .insert("wpseo".into(), Value::Json(String::from("[]")));
    });
    assert_eq!(run(true), Err("wpseo is not an array".into()));
    // The cleanup's event, when the daily ones are there.
    let host = site();
    assert_eq!(run(true), Ok(()));
    host.state(|state| {
        state
            .options
            .insert("wpseo".into(), Value::Json("{}".into()));
        state.fails.insert("cron.schedule");
    });
    assert!(run(true).unwrap_err().contains("Failed"));
    host.state(|state| state.fails.insert("options.get"));
    assert!(pending::register_uninstall_hook(FILE, "x").is_err());
}

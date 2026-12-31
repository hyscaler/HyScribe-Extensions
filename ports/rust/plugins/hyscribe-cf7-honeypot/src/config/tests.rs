// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::vec::Vec;

use hyscribe_sdk::Value;

use super::{LEGACY, SETTINGS, WEEKLY, config, enabled, merge, option, record, save_app, week_key};
use crate::php::{Key, Val};
use crate::tests::host;

fn json(text: &str) -> Val {
    Val::parse_json(text).unwrap_or(Val::Null)
}

fn stored(host: &hyscribe_sdk::test::Host<crate::Honeypot>, name: &str) -> Val {
    host.state(|s| s.options.get(name).map_or(Val::Null, Val::of))
}

#[test]
fn the_app_is_on_unless_its_entry_says_off() {
    let cases = [
        ("false", true),
        ("{}", true),
        (r#"{"honeypot":{"is_enabled":null}}"#, true),
        (r#"{"honeypot":{"is_enabled":"no"}}"#, false),
        (r#"{"honeypot":{"is_enabled":"yes"}}"#, true),
        (r#""honeypot""#, true),
    ];
    for (settings, on) in cases {
        assert_eq!(enabled(&json(settings)), on, "{settings}");
    }
}

#[test]
fn the_older_option_is_written_only_where_it_changes() {
    let host = host();
    let read = config(&Val::Bool(false));
    let written = stored(&host, LEGACY);
    assert_eq!(read.as_ref(), Ok(&written));
    assert_eq!(
        written.at("honeypot_install_date"),
        &Val::Int(crate::tests::NOW_FOR_TESTS)
    );
    host.state(|s| s.fails.insert("options.update"));
    assert_eq!(config(&Val::Bool(false)), read);
    host.state(|s| s.options.remove(LEGACY));
    assert!(config(&Val::Bool(false)).is_err());
    host.state(|s| s.fails.insert("options.get"));
    assert!(config(&Val::Bool(false)).is_err());
    host.state(|s| s.fails.remove("options.get"));
    host.state(|s| s.fails.insert("clock.time"));
    assert!(config(&json(r#"{"honeypot":{"a":1}}"#)).is_err());
    let silent = json(r#"{"silent_spam_response":"2x"}"#);
    host.state(|s| {
        s.fails.clear();
        s.options.insert(LEGACY.into(), silent.value());
    });
    let read = config(&Val::Bool(false)).unwrap_or(Val::Null);
    assert_eq!(read.at("silent_spam_response"), &Val::Int(2));
}

#[test]
fn saving_merges_into_the_app_s_entry() {
    let host = host();
    host.add("cf7apps_pre_save_app_settings", 10, |args| {
        let mut settings = Val::of(&args[0]);
        settings.set("seen", Val::of(&args[1]));
        settings.value()
    });
    let cases = [
        (None, r#"{"honeypot":{"n":1,"seen":"honeypot"}}"#),
        (
            Some(r#""text""#),
            r#"{"honeypot":{"n":1,"seen":"honeypot"}}"#,
        ),
        (
            Some(r#"{"other":1,"honeypot":"odd"}"#),
            r#"{"other":1,"honeypot":{"n":1,"seen":"honeypot"}}"#,
        ),
        (
            Some(r#"{"honeypot":{"n":0,"k":2}}"#),
            r#"{"honeypot":{"n":1,"k":2,"seen":"honeypot"}}"#,
        ),
    ];
    for (before, after) in cases {
        host.state(|s| match before {
            Some(before) => s.options.insert(SETTINGS.into(), json(before).value()),
            None => s.options.remove(SETTINGS),
        });
        assert_eq!(save_app(Val::map(Vec::from([("n", Val::Int(1))]))), Ok(()));
        assert_eq!(stored(&host, SETTINGS), json(after), "{before:?}");
    }
    for call in ["options.get", "options.update"] {
        host.state(|s| s.fails.insert(call));
        assert!(save_app(Val::Null).is_err(), "{call}");
        host.state(|s| s.fails.clear());
    }
}

#[test]
fn array_merge_renumbers_integer_keys() {
    let into = Val::Arr(Vec::from([
        (Key::Int(5), Val::Int(1)),
        (Key::Str("a".into()), Val::Int(2)),
    ]));
    let from = Val::Arr(Vec::from([
        (Key::Int(9), Val::Int(3)),
        (Key::Str("a".into()), Val::Int(4)),
    ]));
    let merged = Val::Arr(Vec::from([
        (Key::Int(0), Val::Int(1)),
        (Key::Str("a".into()), Val::Int(4)),
        (Key::Int(1), Val::Int(3)),
    ]));
    assert_eq!(merge(&into, &from), merged);
}

#[test]
fn a_detection_is_counted() {
    let host = host();
    let config = json(r#"{"honeypot_count":"7"}"#);
    assert_eq!(record(&config, &Val::Bool(false)), Ok(()));
    assert_eq!(stored(&host, LEGACY), json(r#"{"honeypot_count":8}"#));
    assert_eq!(stored(&host, WEEKLY), json(r#"{"2026-12-28":1}"#));
    assert_eq!(record(&Val::Arr(Vec::new()), &Val::Bool(false)), Ok(()));
    assert_eq!(stored(&host, LEGACY), json(r#"{"honeypot_count":1}"#));
    assert_eq!(stored(&host, WEEKLY), json(r#"{"2026-12-28":2}"#));
    for call in ["options.update", "options.get"] {
        host.state(|s| s.fails.insert(call));
        assert!(record(&config, &Val::Bool(false)).is_err(), "{call}");
        host.state(|s| s.fails.clear());
    }
    host.state(|s| s.dates.clear());
    assert!(record(&config, &Val::Bool(false)).is_err());
    host.state(|s| {
        s.dates
            .insert("wp_date(\"Y-m-d N\", None)".into(), "soon".into());
    });
    assert!(record(&config, &Val::Bool(false)).is_err());
    host.state(|s| {
        s.dates
            .insert("wp_date(\"Y-m-d N\", None)".into(), "2026-12-31 4".into());
        s.options.insert(LEGACY.into(), Value::Int(1));
    });
    host.state(|s| s.fails.insert("options.update"));
    let settings = json(r#"{"honeypot":{}}"#);
    assert!(record(&config, &settings).is_err());
}

#[test]
fn the_weekly_counts_keep_52_weeks() {
    let host = host();
    let mut counts = Val::Arr(Vec::new());
    for week in 0..52 {
        counts.set(
            &alloc::format!("2025-{:02}-{:02}", 1 + week / 28, 1 + week % 28),
            Val::Int(1),
        );
    }
    counts.set("1999-01-04", Val::Int(9));
    host.state(|s| s.options.insert(WEEKLY.into(), counts.value()));
    assert_eq!(record(&Val::Arr(Vec::new()), &Val::Bool(false)), Ok(()));
    let kept = stored(&host, WEEKLY);
    assert_eq!(kept.entries().len(), 52);
    assert_eq!(kept.get("1999-01-04"), None);
    assert_eq!(kept.get("2025-01-01"), None);
    assert_eq!(kept.get("2026-12-28"), Some(&Val::Int(1)));
    host.state(|s| s.options.insert(WEEKLY.into(), Value::Text("odd".into())));
    assert_eq!(record(&Val::Arr(Vec::new()), &Val::Bool(false)), Ok(()));
    assert_eq!(stored(&host, WEEKLY), json(r#"{"2026-12-28":1}"#));
}

#[test]
fn a_week_starts_on_monday() {
    let cases = [
        ("2026-12-28 1", "2026-12-28"),
        ("2027-01-03 7", "2026-12-28"),
        ("2024-03-01 5", "2024-02-26"),
        ("2000-03-01 3", "2000-02-28"),
        ("1600-01-05 3", "1600-01-03"),
        ("0001-01-01 1", "0001-01-01"),
    ];
    for (today, monday) in cases {
        assert_eq!(week_key(today).as_deref(), Some(monday), "{today}");
    }
    for odd in ["", "2026-12", "2026-12-31", "a-b-c d"] {
        assert_eq!(week_key(odd), None, "{odd}");
    }
}

#[test]
fn activation_reports_failures() {
    let host = host();
    for call in ["options.get", "clock.time", "options.update"] {
        host.state(|s| s.fails.insert(call));
        assert!(crate::config::activate().is_err(), "{call}");
        host.state(|s| s.fails.clear());
    }
    let legacy = json(r#"{"nomessage":"true","timecheck_enabled":["true"]}"#);
    host.state(|s| s.options.insert(LEGACY.into(), legacy.value()));
    for call in ["clock.time", "options.delete", "options.update"] {
        host.state(|s| s.fails.insert(call));
        assert!(crate::config::activate().is_err(), "{call}");
        host.state(|s| s.fails.clear());
    }
    assert_eq!(crate::config::activate(), Ok(()));
    let app = stored(&host, SETTINGS).at("honeypot").clone();
    assert_eq!(app.at("accessibility_label"), &Val::Int(0));
    assert_eq!(app.at("enable_time_check"), &Val::Int(1));
    assert_eq!(option(LEGACY), Ok(Val::Bool(false)));
}

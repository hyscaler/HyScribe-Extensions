// SPDX-License-Identifier: AGPL-3.0-or-later

//! The settings over the options PHP answered (`reference/functions.php`).

use super::*;
use crate::tests::{Native, replay};

fn settings(value: &Json) -> Settings {
    Settings(Some(value.clone()).filter(Json::is_set))
}

fn list(items: Vec<String>) -> Json {
    Json::List(items.into_iter().map(Json::Str).collect())
}

#[test]
fn languages_are_chosen_as_php_chooses_them() {
    replay("cky_default_language", |v| {
        Json::Str(settings(v).default_language(&Native))
    });
    replay("cky_selected_languages", |v| {
        list(settings(v).selected_languages(&Native, ""))
    });
    replay("cky_selected_languages_xx", |v| {
        list(settings(v).selected_languages(&Native, "xx"))
    });
    replay("cky_current_language", |v| {
        Json::Str(settings(v).current_language(&Native))
    });
}

#[test]
fn settings_are_read_as_php_reads_them() {
    replay("settings_connected", |v| {
        settings(v).get(&Native, "account", "connected")
    });
    replay("settings_status", |v| {
        settings(v).get(&Native, "consent_logs", "status")
    });
    replay("settings_default", |v| {
        settings(v).get(&Native, "languages", "default")
    });
    replay("settings_missing", |v| {
        settings(v).get(&Native, "nope", "key")
    });
}

#[test]
fn the_front_end_reads_two_flags() {
    let parsed = |text: &str| Settings(crate::json::parse(text));
    let connected = |text: &str| parsed(text).is_connected(&Native);
    assert!(connected(r#"{"account":{"connected":true}}"#));
    assert!(connected(r#"{"account":{"connected":"yes"}}"#));
    assert!(!connected(r#"{"account":{"connected":"false"}}"#));
    assert!(!connected("{}") && !Settings(None).is_connected(&Native));
    let logs = |text: &str| parsed(text).logs_consent();
    assert!(logs(r#"{"consent_logs":{"status":true}}"#));
    assert!(!logs(r#"{"consent_logs":{"status":1}}"#));
    assert!(!logs(r#"{"consent_logs":{"status":"true"}}"#));
    assert!(!logs("{}") && !Settings(None).logs_consent());
}

#[test]
fn the_flags_and_counters_are_typed_as_php_types_them() {
    let stored = crate::json::parse(
        r#"{"account":{"connected":"1"},"consent_logs":{"status":"0"},"site":{"installed":"7x"},"onboarding":{"step":"-3"},"languages":{"selected":"junk"}}"#,
    );
    let settings = Settings(stored);
    assert_eq!(
        settings.get(&Native, "account", "connected"),
        Json::Bool(true)
    );
    assert_eq!(
        settings.get(&Native, "consent_logs", "status"),
        Json::Bool(false)
    );
    assert_eq!(
        settings.get(&Native, "site", "installed"),
        Json::Num("7".into())
    );
    assert_eq!(
        settings.get(&Native, "onboarding", "step"),
        Json::Num("3".into())
    );
    assert_eq!(settings.get(&Native, "plan", "x"), Json::List(Vec::new()));
    assert_eq!(settings.selected_languages(&Native, ""), ["en"]);
    assert_eq!(settings.selected_languages(&Native, "de"), ["en", "de"]);
}

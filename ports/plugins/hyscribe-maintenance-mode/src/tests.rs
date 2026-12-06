// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's exports, and what the tests stand in for: the host's
//! functions and the PHP goldens.

use hyscribe_sdk::test::Host;
use hyscribe_sdk::{Plugin, Value};

use super::*;
use crate::markup::Wp;

/// The host's `esc_url()` for the URLs of the goldens, and a
/// `wp_strip_all_tags()` over `strip_tags()`.
pub(crate) struct Native;

impl Wp for Native {
    fn esc_url(&self, url: &str) -> String {
        url.replace(' ', "%20")
            .replace('&', "&#038;")
            .replace('\'', "&#039;")
    }

    fn strip_tags(&self, text: &str) -> String {
        let mut out = String::new();
        let mut inside = false;
        for c in text.chars() {
            match (inside, c) {
                (false, '<') => inside = true,
                (true, '>') => inside = false,
                (false, c) => out.push(c),
                (true, _) => {}
            }
        }
        out.trim().to_string()
    }
}

/// A recorded file of `tests/golden`.
pub(crate) fn golden(path: &str) -> String {
    let file = format!("{}/tests/golden/{path}", env!("CARGO_MANIFEST_DIR"));
    std::fs::read_to_string(&file).unwrap_or_else(|e| panic!("{file}: {e}"))
}

#[test]
fn the_plugin_adds_its_query_vars_and_its_hook() {
    let host = Host::<Maintenance>::new();
    host.init().unwrap();
    host.state(|state| {
        assert_eq!(state.query_vars, ["maintenance-preview", "mainwpsignature"]);
        let hooks = state.hooks();
        assert_eq!(hooks.len(), 1);
        assert_eq!(hooks[0].hook, "template_redirect");
        assert_eq!(hooks[0].priority, 99);
        assert!(hooks[0].action);
    });
}

#[test]
fn activation_and_deactivation_do_nothing() {
    let host = Host::<Maintenance>::new();
    assert_eq!(host.activate(), Ok(()));
    assert_eq!(host.deactivate(), Ok(()));
}

#[test]
fn an_unknown_callback_is_refused() {
    assert!(Maintenance::invoke(99, Vec::<Value>::new()).is_err());
}

#[test]
fn a_query_var_the_host_refuses_fails_the_init() {
    let host = Host::<Maintenance>::new();
    host.state(|state| state.fails.insert("rewrite.add-query-var"));
    assert!(host.init().unwrap_err().contains("Failed"));
}

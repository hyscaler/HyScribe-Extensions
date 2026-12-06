// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's exports, and what the tests stand in for: the host's
//! functions and the PHP goldens.

use hyscribe_sdk::test::Host;
use hyscribe_sdk::{Plugin, Value};

use super::*;
use crate::php::Wp;

/// The host's `esc_url()` for the URLs of the goldens, and a
/// `wp_strip_all_tags()` over `strip_tags()`.
pub(crate) struct Native;

impl Wp for Native {
    fn strip_tags(&self, text: &str) -> String {
        let text = &without_blocks(text);
        let mut out = String::new();
        let mut inside = false;
        let mut chars = text.chars().peekable();
        while let Some(c) = chars.next() {
            match (inside, c) {
                (false, '<') if chars.peek().is_some_and(|next| next.is_whitespace()) => {
                    out.push(c);
                }
                (false, '<') => inside = true,
                (true, '>') => inside = false,
                (false, c) => out.push(c),
                (true, _) => {}
            }
        }
        out.trim().to_string()
    }

    fn esc_url(&self, url: &str) -> String {
        url.replace(' ', "%20")
            .replace('&', "&#038;")
            .replace('\'', "&#039;")
    }
}

/// `wp_strip_all_tags()`'s first step: `<script>` and `<style>` with their
/// contents taken out.
fn without_blocks(text: &str) -> String {
    let mut out = String::from(text);
    for tag in ["script", "style"] {
        loop {
            let lower = out.to_ascii_lowercase();
            let Some(start) = lower.find(&format!("<{tag}")) else {
                break;
            };
            let Some(end) = lower
                .get(start..)
                .and_then(|from| from.find(&format!("</{tag}>")))
            else {
                break;
            };
            out.replace_range(start..start + end + tag.len() + 3, "");
        }
    }
    out
}

/// A recorded file of `tests/golden`.
pub(crate) fn golden(path: &str) -> String {
    let file = format!("{}/tests/golden/{path}", env!("CARGO_MANIFEST_DIR"));
    std::fs::read_to_string(&file).unwrap_or_else(|e| panic!("{file}: {e}"))
}

/// The recorded cases of one function of `functions.php`: its input and its
/// output as PHP wrote it.
pub(crate) fn cases(function: &str) -> Vec<(crate::json::Json, String)> {
    let cases: Vec<_> = golden("functions.tsv")
        .lines()
        .filter_map(|line| {
            let mut fields = line.split('\t');
            let (name, input, output) = (fields.next()?, fields.next()?, fields.next()?);
            (name == function).then(|| {
                (
                    crate::json::parse(input).expect(input),
                    String::from(output),
                )
            })
        })
        .collect();
    assert!(!cases.is_empty(), "no cases for {function}");
    cases
}

/// Runs `function` over the recorded cases of `name`, written as PHP writes them.
pub(crate) fn replay(name: &str, function: impl Fn(&crate::json::Json) -> crate::json::Json) {
    for (input, output) in cases(name) {
        let got = function(&input).encode(false, true);
        assert!(
            got == output,
            "{name}({input:?}): expected {output}, got {got}"
        );
    }
}

#[test]
fn the_plugin_adds_its_query_vars_and_its_hooks() {
    let host = Host::<CookieConsent>::new();
    host.init().unwrap();
    host.state(|state| {
        assert_eq!(state.query_vars, ["et_fb", "elementor-preview"]);
        let hooks: Vec<(String, i32)> = state
            .hooks()
            .iter()
            .map(|h| (h.hook.clone(), h.priority))
            .collect();
        assert_eq!(
            hooks,
            [
                ("wp_enqueue_scripts".into(), 1),
                ("wp_head".into(), 10),
                ("wp_footer".into(), 10)
            ]
        );
    });
}

#[test]
fn activation_and_deactivation_do_nothing() {
    let host = Host::<CookieConsent>::new();
    assert_eq!(host.activate(), Ok(()));
    assert_eq!(host.deactivate(), Ok(()));
}

#[test]
fn an_unknown_callback_is_refused() {
    assert!(CookieConsent::invoke(99, Vec::<Value>::new()).is_err());
}

#[test]
fn a_query_var_the_host_refuses_fails_the_init() {
    let host = Host::<CookieConsent>::new();
    host.state(|state| state.fails.insert("rewrite.add-query-var"));
    assert!(host.init().unwrap_err().contains("Failed"));
}

#[test]
fn a_hook_the_host_refuses_fails_the_init() {
    let host = Host::<CookieConsent>::new();
    host.state(|state| state.fails.insert("hooks.add"));
    assert!(host.init().unwrap_err().contains("Failed"));
}

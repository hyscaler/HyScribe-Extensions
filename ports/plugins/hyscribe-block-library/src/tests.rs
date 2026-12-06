// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's exports, and the recorded pages the other tests read.

use hyscribe_sdk::Plugin;
use hyscribe_sdk::test::Host;

use super::*;

/// A recorded file of `tests/golden`.
pub(crate) fn golden(file: &str) -> String {
    std::fs::read_to_string(format!(
        "{}/tests/golden/{file}",
        env!("CARGO_MANIFEST_DIR")
    ))
    .unwrap()
}

/// What the recording made of a page by its name: `-rtl` is a right to left
/// site, `-inherit-opt` one whose buttons inherit the theme.
pub(crate) fn site_of(name: &str) -> crate::block::Site {
    crate::block::Site {
        rtl: name.ends_with("-rtl"),
        buttons_inherit_theme: name.contains("-inherit-opt"),
    }
}

/// The pages PHP rendered: name, post id and post content.
pub(crate) fn pages() -> Vec<(String, u64, String)> {
    golden("ids.tsv")
        .lines()
        .map(|line| {
            let (name, id) = line.split_once('\t').unwrap();
            let content = std::fs::read_to_string(format!(
                "{}/reference/pages/{name}.html",
                env!("CARGO_MANIFEST_DIR")
            ))
            .unwrap();
            (name.to_string(), id.parse().unwrap(), content)
        })
        .collect()
}

#[test]
fn the_plugin_hooks_the_enqueue_and_the_head() {
    let host = Host::<BlockLibrary>::new();
    host.init().unwrap();
    let hooks: Vec<(String, i32)> = host.state(|s| {
        s.hooks()
            .into_iter()
            .map(|h| (h.hook, h.priority))
            .collect()
    });
    assert_eq!(
        hooks,
        [
            ("wp_enqueue_scripts".to_string(), 10),
            ("wp_head".to_string(), 80)
        ]
    );
    assert_eq!(host.activate(), Ok(()));
    assert_eq!(host.deactivate(), Ok(()));
}

#[test]
fn a_callback_that_is_not_the_plugin_s_is_refused() {
    assert!(BlockLibrary::invoke(99, Vec::new()).is_err());
}

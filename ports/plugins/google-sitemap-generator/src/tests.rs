// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn the_plugin_has_nothing_to_set_up_or_tear_down() {
    assert_eq!(SitemapGenerator::activate(), Ok(()));
    assert_eq!(SitemapGenerator::deactivate(), Ok(()));
}

#[test]
fn an_unknown_callback_is_refused() {
    assert_eq!(
        SitemapGenerator::invoke(99, Vec::new()),
        Err("no such callback".into())
    );
}

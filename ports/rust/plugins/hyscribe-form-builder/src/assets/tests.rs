// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;
use crate::FormBuilder;

#[test]
fn stylesheets_follow_the_setting_and_the_engine() {
    let name = |css, modern| stylesheet(css, modern).0;
    assert_eq!(name(1, false), "wpforms-classic-full");
    assert_eq!(name(1, true), "wpforms-modern-full");
    assert_eq!(name(2, false), "wpforms-classic-base");
    assert_eq!(name(2, true), "wpforms-modern-base");
    let (handle, src) = stylesheet(3, true);
    assert_eq!(handle, "wpforms-no-styles");
    assert_eq!(src, "assets/css/frontend/wpforms-no-styles.min.css");
    assert_eq!(
        stylesheet(2, true).1,
        "assets/css/frontend/modern/wpforms-base.min.css"
    );
}

#[test]
fn the_stylesheet_is_registered_and_enqueued() {
    let host = Host::<FormBuilder>::new();
    host.init().unwrap();
    enqueue(1, false).unwrap();
    host.state(|state| {
        assert_eq!(state.assets.len(), 1);
        assert_eq!(state.assets[0].handle, "wpforms-classic-full");
        assert_eq!(state.assets[0].version.as_deref(), Some("2.0.5.3"));
        assert_eq!(state.enqueued.len(), 1);
    });
}

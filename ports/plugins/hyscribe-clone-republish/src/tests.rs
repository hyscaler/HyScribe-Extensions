// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's exports.

use hyscribe_sdk::test::Host;

use super::*;

#[test]
fn it_registers_nothing_and_has_no_callbacks() {
    let host = Host::<CloneRepublish>::new();
    host.init().unwrap();
    assert_eq!(host.state(|s| s.hooks()).len(), 0);
    assert_eq!(
        CloneRepublish::invoke(0, Vec::new()),
        Err("no such callback".into())
    );
    host.deactivate().unwrap();
}

#[test]
fn activation_stores_the_options() {
    let host = Host::<CloneRepublish>::new();
    host.activate().unwrap();
    host.state(|s| {
        assert_eq!(
            s.options["duplicate_post_version"],
            Value::Text("4.7".into())
        )
    });
}

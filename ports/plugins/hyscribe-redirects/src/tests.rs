// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin against the SDK's test host.

use hyscribe_sdk::test::Host;

use super::*;

#[test]
fn registers_nothing_and_answers_no_callback() {
    let host = Host::<Redirection>::new();
    host.init().unwrap();
    host.deactivate().unwrap();
    assert_eq!(Redirection::invoke(0, Vec::new()), Ok(Value::Null));
}

#[test]
fn names_the_failed_call() {
    let host = Host::<Redirection>::new();
    host.state(|state| {
        state.fails.insert("options.get");
    });
    let error = host.activate().unwrap_err();
    assert!(error.starts_with("SdkError::Failed("), "{error}");
}

#[test]
fn reads_a_null_option_as_unset() {
    let stored = serde_json::from_str(r#"{"flag_case":null,"flag_query":"pass"}"#).unwrap();
    let flags = options::flags(Some(&stored));
    assert_eq!(flags["flag_case"], serde_json::Value::Bool(false));
    assert_eq!(flags["flag_query"], "pass");
}

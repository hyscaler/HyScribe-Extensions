// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;

use super::*;

#[test]
fn scripts_and_styles_register_as_php_registers_them() {
    let host = Host::<ContactForm7>::new();
    host.init().unwrap();
    host.action("wp_enqueue_scripts", &[]);
    host.state(|state| {
        let handles: Vec<(&str, &str)> = state
            .assets
            .iter()
            .map(|a| (a.handle.as_str(), a.src.as_str()))
            .collect();
        assert_eq!(handles.len(), 6);
        assert_eq!(handles[0], ("swv", "includes/swv/js/index.js"));
        assert_eq!(state.assets[1].deps, ["wp-i18n", "swv"]);
        assert_eq!(state.assets[1].placement, "true");
        assert_eq!(state.assets[5].version.as_deref(), Some("1.12.1"));
        assert_eq!(
            state.enqueued,
            [(AssetKind::Style, "contact-form-7".into())]
        );
    });
    let host = Host::<ContactForm7>::new();
    host.init().unwrap();
    host.add("wpcf7_load_css", 10, |_| Value::Text("0".into()));
    host.action("wp_enqueue_scripts", &[]);
    assert!(host.state(|state| state.enqueued.is_empty()));
    for fails in ["assets.register", "assets.enqueue"] {
        let host = Host::<ContactForm7>::new();
        host.state(|state| state.fails.insert(fails));
        assert!(enqueue(Vec::new()).is_err());
    }
}

#[test]
fn filters_answer_as_php_casts_them() {
    let answers = [
        (Value::Null, false),
        (Value::Bool(true), true),
        (Value::Int(0), false),
        (Value::Float(0.5), true),
        (Value::Text("0".into()), false),
        (Value::Json("[]".into()), false),
        (Value::Json("[1]".into()), true),
    ];
    for (value, expected) in answers {
        assert_eq!(truthy(&value), expected, "{value:?}");
    }
}

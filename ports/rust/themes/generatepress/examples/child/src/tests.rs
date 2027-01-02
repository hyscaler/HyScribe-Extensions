// SPDX-License-Identifier: AGPL-3.0-or-later

//! The child over the SDK's test host: the parent's hooks and the child's
//! in one component, the child's doing its one thing, and the parent's
//! enqueueing the child's stylesheet.

use hyscribe_sdk::assets::AssetKind;
use hyscribe_sdk::test::Host;
use hyscribe_theme_generatepress::{CHILD_CALLBACKS, FILES};

use super::*;

fn fresh() -> Host<Child> {
    let host = Host::<Child>::new();
    host.init().unwrap();
    host
}

#[test]
fn init_adds_the_parents_hooks_and_files_then_the_childs() {
    let parent = Host::<GeneratePress>::new();
    parent.init().unwrap();
    let theirs = parent.state(|state| state.hooks().len());
    drop(parent);
    let host = fresh();
    let hooks = host.state(|state| state.hooks());
    assert_eq!(hooks.len(), theirs + 1);
    let own: Vec<_> = hooks
        .iter()
        .filter(|hook| hook.callback >= CHILD_CALLBACKS)
        .map(|hook| (hook.hook.as_str(), hook.priority))
        .collect();
    assert_eq!(own, [("after_setup_theme", 11)]);
    assert_eq!(host.state(|state| state.templates.len()), FILES.len());
    assert_eq!((host.activate(), host.deactivate()), (Ok(()), Ok(())));
}

#[test]
fn setup_adds_its_theme_support() {
    let host = fresh();
    let number = GeneratePress::child_callback(Own::Setup);
    assert_eq!(Child::invoke(number, Vec::new()), Ok(Value::Null));
    let supports = host.state(|state| state.supports.clone());
    assert!(supports.contains(&("responsive-embeds".into(), Vec::new())));
}

/// GeneratePress's `wp_enqueue_scripts` in the child's component enqueues
/// the child's `style.css` (`get_stylesheet_uri()`, which the host serves
/// from the child's folder) after its own, at the child's version.
#[test]
fn generatepress_enqueues_the_childs_stylesheet() {
    let host = fresh();
    let theme = r#"{"Name":"Child example","Version":"0.1.0","Template":"generatepress","Stylesheet":"generatepress-child-example"}"#;
    host.state(|state| {
        for (name, value) in [
            ("stylesheet", "generatepress-child-example"),
            ("template", "generatepress"),
        ] {
            state.options.insert(name.into(), Value::Text(value.into()));
        }
        state
            .values
            .insert("wp_get_theme".into(), Value::Json(theme.into()));
        state
            .values
            .insert("get_bloginfo".into(), Value::Text(String::new()));
        state
            .values
            .insert("esc_url".into(), Value::Text(String::new()));
    });
    host.action("wp_enqueue_scripts", &[]);
    let (assets, enqueued) = host.state(|state| (state.assets.clone(), state.enqueued.clone()));
    let style = assets
        .iter()
        .find(|asset| asset.handle == "generate-child")
        .unwrap();
    assert_eq!(
        (
            style.src.as_str(),
            style.deps.as_slice(),
            style.version.as_deref()
        ),
        (
            "style.css",
            ["generate-style".to_string()].as_slice(),
            Some("0.1.0")
        )
    );
    let at = |handle: &str| {
        enqueued
            .iter()
            .position(|(kind, h)| *kind == AssetKind::Style && h == handle)
    };
    assert!(at("generate-child").unwrap() > at("generate-style").unwrap());
}

#[test]
fn the_parents_callbacks_and_templates_are_the_parents() {
    let _host = fresh();
    assert_eq!(
        Child::invoke(999, Vec::new()),
        GeneratePress::invoke(999, Vec::new())
    );
    assert!(Child::invoke(CHILD_CALLBACKS + 99, Vec::new()).is_err());
    assert_eq!(
        Child::render("nothing.php"),
        GeneratePress::render("nothing.php")
    );
}

#[test]
fn a_failed_host_call_is_the_callbacks_error() {
    let host = fresh();
    host.state(|state| {
        state.fails.insert("theme-setup.add-support");
    });
    let number = GeneratePress::child_callback(Own::Setup);
    assert!(Child::invoke(number, Vec::new()).is_err());
}

#[test]
fn init_fails_where_a_hook_cannot_be_added() {
    let host = Host::<Child>::new();
    host.state(|state| state.fails.insert("hooks.add"));
    assert!(host.init().is_err());
}

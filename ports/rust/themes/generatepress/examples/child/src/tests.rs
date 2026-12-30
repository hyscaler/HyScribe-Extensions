// SPDX-License-Identifier: AGPL-3.0-or-later

//! The child over the SDK's test host: the parent's hooks and the child's
//! in one component, and each of the child's doing its one thing.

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
    assert_eq!(hooks.len(), theirs + 2);
    let own: Vec<_> = hooks
        .iter()
        .filter(|hook| hook.callback >= CHILD_CALLBACKS)
        .map(|hook| (hook.hook.as_str(), hook.priority))
        .collect();
    assert_eq!(own, [("after_setup_theme", 11), ("wp_enqueue_scripts", 20)]);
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

#[test]
fn styles_enqueues_its_stylesheet_after_the_parents() {
    let host = fresh();
    let number = GeneratePress::child_callback(Own::Styles);
    assert_eq!(Child::invoke(number, Vec::new()), Ok(Value::Null));
    let (assets, enqueued) = host.state(|state| (state.assets.clone(), state.enqueued.clone()));
    let style = assets
        .iter()
        .find(|asset| asset.handle == "generatepress-child")
        .unwrap();
    assert_eq!(
        (style.src.as_str(), style.deps.as_slice()),
        ("style.css", ["generate-style".to_string()].as_slice())
    );
    assert!(enqueued.contains(&(AssetKind::Style, "generatepress-child".into())));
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
        state.fails.insert("assets.register");
    });
    for own in [Own::Setup, Own::Styles] {
        let number = GeneratePress::child_callback(own);
        assert!(Child::invoke(number, Vec::new()).is_err());
    }
}

#[test]
fn init_fails_where_a_hook_cannot_be_added() {
    let host = Host::<Child>::new();
    host.state(|state| state.fails.insert("hooks.add"));
    assert!(host.init().is_err());
}

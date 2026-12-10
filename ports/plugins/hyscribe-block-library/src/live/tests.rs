// SPDX-License-Identifier: AGPL-3.0-or-later

//! The two callbacks over the SDK's test host, against the head PHP printed
//! for each page.

use hyscribe_sdk::Plugin;
use hyscribe_sdk::test::Host;

use super::*;
use crate::BlockLibrary;
use crate::tests::{golden, pages, site_of};

fn post(id: u64, content: &str) -> query::Post {
    query::Post {
        id,
        post_type: "page".into(),
        status: "publish".into(),
        content: content.into(),
        ..query::Post::default()
    }
}

/// A site showing `page` as a page, or as nothing when `shown` is false.
fn site(id: u64, content: &str, kind: &str) -> Host<BlockLibrary> {
    site_with(id, content, kind, &crate::block::Site::default())
}

/// The same site, right to left and with its buttons' setting as `site` says.
fn site_with(id: u64, content: &str, kind: &str, site: &crate::block::Site) -> Host<BlockLibrary> {
    let host = Host::<BlockLibrary>::new();
    host.init().unwrap();
    host.state(|state| {
        state.conditionals.insert(kind.into());
        if site.rtl {
            state.conditionals.insert("is_rtl".into());
        }
        if site.buttons_inherit_theme {
            state.options.insert(
                "uag_btn_inherit_from_theme".into(),
                Value::Text("enabled".into()),
            );
        }
        state
            .values
            .insert("get_queried_object_id".into(), Value::Int(id as i64));
        state.posts.push(post(id, content));
    });
    host
}

#[test]
fn every_page_prints_the_head_php_printed() {
    for (name, id, content) in pages() {
        let host = site_with(id, &content, "is_page", &site_of(&name));
        let head = host.action("wp_head", &[]);
        host.action("wp_enqueue_scripts", &[]);
        let expected = golden(&format!("{name}.head"));
        let styles: String = expected
            .lines()
            .filter(|line| line.starts_with("<style"))
            .collect::<Vec<_>>()
            .join("\n");
        let styles = styles.strip_suffix("</head>").unwrap_or(&styles);
        assert_eq!(head, styles, "{name}");
        let linked = expected.contains("id='uagb-block-css-css'");
        let (assets, enqueued) = host.state(|s| (s.assets.clone(), s.enqueued.clone()));
        assert_eq!(assets.len(), usize::from(linked), "{name}");
        assert_eq!(enqueued.len(), usize::from(linked), "{name}");
        if linked {
            let asset = &assets[0];
            assert_eq!(
                (
                    asset.handle.as_str(),
                    asset.src.as_str(),
                    asset.version.as_deref()
                ),
                ("uagb-block-css", "dist/style-blocks.css", Some("2.20.7"))
            );
            assert_eq!(
                enqueued[0],
                (AssetKind::Style, "uagb-block-css".to_string())
            );
        }
    }
}

#[test]
fn a_single_post_is_styled_as_a_page_is() {
    let content = "<!-- wp:uagb/advanced-heading {\"block_id\":\"a\"} /-->";
    let as_page = site(7, content, "is_page").action("wp_head", &[]);
    let as_post = site(7, content, "is_single").action("wp_head", &[]);
    assert!(as_page.contains("uagb-style-frontend-7"));
    assert_eq!(as_page, as_post);
}

#[test]
fn other_pages_print_nothing() {
    let content = "<!-- wp:uagb/advanced-heading {\"block_id\":\"a\"} /-->";
    let host = site(7, content, "is_home");
    assert_eq!(host.action("wp_head", &[]), "");
    host.action("wp_enqueue_scripts", &[]);
    assert!(host.state(|s| s.assets.is_empty()));
}

#[test]
fn a_page_that_is_not_there_prints_nothing() {
    let host = site(7, "<!-- wp:paragraph /-->", "is_page");
    host.state(|s| s.posts.clear());
    assert_eq!(host.action("wp_head", &[]), "");
}

#[test]
fn page_level_css_is_not_ported() {
    let content = "<!-- wp:uagb/advanced-heading {\"block_id\":\"a\"} /-->";
    for (value, refused) in [
        (Value::from("a{b:c}"), true),
        (Value::Json("[1]".into()), true),
        (Value::Float(0.5), true),
        (Value::from(""), false),
        (Value::from("0"), false),
        (Value::Int(0), false),
        (Value::Float(0.0), false),
        (Value::Bool(false), false),
        (Value::Null, false),
        (Value::Json("[]".into()), false),
        (Value::Json("{}".into()), false),
    ] {
        let host = site(7, content, "is_page");
        host.state(|s| {
            s.meta.insert(
                (ObjectKind::Post, 7, "_uag_custom_page_level_css".into()),
                vec![value.clone()],
            );
        });
        let printed = host.action("wp_head", &[]);
        assert_eq!(printed.is_empty(), refused, "{value:?}");
    }
}

#[test]
fn a_refused_page_prints_nothing_and_enqueues_nothing() {
    let host = site(7, "<!-- wp:block {\"ref\":1} /-->", "is_page");
    assert_eq!(host.action("wp_head", &[]), "");
    host.action("wp_enqueue_scripts", &[]);
    assert!(host.state(|s| s.assets.is_empty() && s.enqueued.is_empty()));
}

#[test]
fn a_host_that_fails_is_reported() {
    let host = site(7, "<!-- wp:paragraph /-->", "is_page");
    host.state(|s| s.fails.insert("context.conditional"));
    assert!(BlockLibrary::invoke(u32::from(crate::Callback::Head), Vec::new()).is_err());
    host.state(|s| s.fails.clear());
    host.state(|s| s.fails.insert("context.get"));
    assert!(BlockLibrary::invoke(u32::from(crate::Callback::Head), Vec::new()).is_err());
    host.state(|s| s.fails.clear());
    host.state(|s| s.fails.insert("query.get-post"));
    assert!(BlockLibrary::invoke(u32::from(crate::Callback::Head), Vec::new()).is_err());
    host.state(|s| s.fails.clear());
    host.state(|s| s.fails.insert("meta.get"));
    assert!(BlockLibrary::invoke(u32::from(crate::Callback::Head), Vec::new()).is_err());
    host.state(|s| s.fails.clear());
    host.state(|s| s.fails.insert("options.get"));
    assert!(BlockLibrary::invoke(u32::from(crate::Callback::Head), Vec::new()).is_err());
    host.state(|s| s.fails.clear());
    host.state(|s| s.fails.insert("assets.register"));
    host.state(|s| s.posts[0].content = "<!-- wp:uagb/container /-->".into());
    assert!(BlockLibrary::invoke(u32::from(crate::Callback::Enqueue), Vec::new()).is_err());
    host.state(|s| s.fails.clear());
    host.state(|s| s.fails.insert("assets.enqueue"));
    assert!(BlockLibrary::invoke(u32::from(crate::Callback::Enqueue), Vec::new()).is_err());
}

#[test]
fn init_reports_a_host_that_refuses_a_hook() {
    let host = Host::<BlockLibrary>::new();
    host.state(|s| s.fails.insert("hooks.add"));
    assert!(host.init().is_err());
}

#[test]
fn empty_is_what_php_calls_empty() {
    for empty in [
        Value::Null,
        Value::Bool(false),
        Value::Int(0),
        Value::Float(0.0),
        Value::Text(String::new()),
        Value::Text("0".into()),
        Value::Json("[]".into()),
        Value::Json("{}".into()),
    ] {
        assert!(unset(&empty), "{empty:?}");
    }
    for set in [
        Value::Bool(true),
        Value::Int(1),
        Value::Float(0.5),
        Value::Text("a".into()),
        Value::Json("[1]".into()),
    ] {
        assert!(!unset(&set), "{set:?}");
    }
}

#[test]
fn a_host_error_is_reported_with_what_failed() {
    let host = site(7, "<!-- wp:paragraph /-->", "is_page");
    host.state(|s| s.fails.insert("context.conditional"));
    let error = BlockLibrary::invoke(u32::from(crate::Callback::Head), Vec::new()).unwrap_err();
    assert!(error.contains("context.conditional"), "{error}");
}

/// The SDK's test host does not check grants, the host does: what the head
/// reads is in the manifest, or every page's head is left without its styles.
#[test]
fn the_manifest_grants_what_the_head_reads() {
    let manifest = include_str!("../../hyscribe.ext.toml");
    assert!(manifest.contains("[meta]\nread = [\"_uag_custom_page_level_css\"]\n"));
    assert!(manifest.contains("[options]\nread = [\"uag_btn_inherit_from_theme\"]\n"));
}

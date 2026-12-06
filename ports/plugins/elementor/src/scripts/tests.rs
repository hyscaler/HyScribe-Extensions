// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::string::ToString;

use hyscribe_sdk::test::Host;

use super::*;
use crate::Elementor;

const PAGES: &str = include_str!("../../tests/golden/scripts.tsv");
const SHIPPED: &str = include_str!("../../public.sha256");

#[test]
fn scripts_register_as_elementor_registers_them() {
    let host = Host::<Elementor>::new();
    host.init().unwrap();
    host.action("wp_enqueue_scripts", &[]);
    host.state(|state| {
        assert_eq!(state.assets.len(), SCRIPTS.len());
        for (asset, (handle, src, deps, version)) in state.assets.iter().zip(SCRIPTS) {
            assert_eq!(asset.kind, AssetKind::Script);
            assert_eq!((asset.handle.as_str(), asset.src.as_str()), (handle, src));
            assert_eq!(asset.deps, deps);
            assert_eq!(asset.version.as_deref(), Some(version));
            assert_eq!(asset.placement, "true");
        }
        assert!(state.enqueued.is_empty());
    });
    let host = Host::<Elementor>::new();
    host.state(|state| state.fails.insert("assets.register"));
    assert!(register(Vec::new()).is_err());
}

/// The tags `WP_Scripts` prints for `queue`: each script's own dependencies
/// first, core's printed apart.
fn printed(queue: &[&str], done: &mut Vec<String>) {
    for handle in queue {
        let Some((_, src, deps, version)) = SCRIPTS.iter().find(|s| s.0 == *handle) else {
            continue;
        };
        printed(deps, done);
        let tag = format!(
            "<script id=\"{handle}-js\" src=\"http://127.0.0.1:8081/wp-content/plugins/elementor/{src}?ver={version}\">"
        );
        if !done.contains(&tag) {
            done.push(tag);
        }
    }
}

#[test]
fn the_tags_are_those_php_prints_on_the_recorded_pages() {
    let mut pages: Vec<(&str, Vec<&str>)> = Vec::new();
    for line in PAGES.lines() {
        let (page, tag) = line.split_once('\t').unwrap();
        if pages.last().is_none_or(|(last, _)| *last != page) {
            pages.push((page, Vec::new()));
        }
        if tag.contains("/wp-content/plugins/elementor/") {
            pages.last_mut().unwrap().1.push(tag);
        }
    }
    assert_eq!(pages.len(), 18);
    for (page, tags) in pages {
        // A slideshow background enqueues Swiper first, a counter its numerator.
        let mut queue = Vec::new();
        for handle in ["swiper", "jquery-numerator"] {
            if tags
                .iter()
                .any(|tag| tag.contains(&format!("id=\"{handle}-js\"")))
            {
                queue.push(handle);
            }
        }
        queue.push("elementor-frontend");
        let mut expected = Vec::new();
        printed(&queue, &mut expected);
        let tags: Vec<String> = tags.iter().map(ToString::to_string).collect();
        assert_eq!(tags, expected, "{page}");
    }
}

#[test]
fn every_registered_file_is_shipped_with_its_readable_form() {
    let listed: Vec<&str> = SHIPPED
        .lines()
        .map(|line| {
            let (hash, path) = line.split_once("  ").unwrap();
            assert!(hash.len() == 64 && hash.bytes().all(|b| b.is_ascii_hexdigit()));
            path
        })
        .collect();
    for (_, src, _, _) in SCRIPTS {
        assert!(listed.contains(&src), "{src}");
        assert!(
            listed.contains(&src.replace(".min.js", ".js").as_str()),
            "{src}"
        );
    }
}

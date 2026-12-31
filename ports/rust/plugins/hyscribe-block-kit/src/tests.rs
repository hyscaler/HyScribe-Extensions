// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin's exports, the recorded pages and a model of how WordPress
//! prints what the plugin registered and enqueued, which the pages are
//! checked against.

use hyscribe_sdk::Plugin;
use hyscribe_sdk::assets::AssetKind;
use hyscribe_sdk::test::{Host, State};

use super::*;

/// A recorded file of `tests/golden`.
pub(crate) fn golden(file: &str) -> String {
    std::fs::read_to_string(format!(
        "{}/tests/golden/{file}",
        env!("CARGO_MANIFEST_DIR")
    ))
    .unwrap()
}

/// A file of `reference/`.
pub(crate) fn reference(file: &str) -> String {
    std::fs::read_to_string(format!("{}/reference/{file}", env!("CARGO_MANIFEST_DIR"))).unwrap()
}

/// The blocks of the kit a content renders, outermost ones in order, a
/// synced pattern's in its place.
pub(crate) fn rendered(content: &str) -> Vec<&'static str> {
    let content = content.replace(
        "<!-- wp:block {\"ref\":%testimonial%} /-->",
        &reference("patterns/testimonial.html"),
    );
    let mut found = Vec::new();
    for piece in content.split("<!-- wp:getwid/").skip(1) {
        for name in ["media-text-slider", "testimonial", "banner"] {
            if piece.starts_with(&format!("{name} ")) {
                found.push(name);
            }
        }
    }
    found
}

/// What WordPress 7.2 prints for the plugin's styles and scripts, in the
/// order of the recorded lines: the stylesheets with their inline rules,
/// jQuery and the head scripts, then the footer's.
pub(crate) fn printed(state: &State) -> Vec<String> {
    let site = "%site%/wp-content/plugins/getwid";
    let rtl = state.conditionals.contains("is_rtl");
    let data = |kind: AssetKind, handle: &str, key: &str| {
        let found = state
            .data
            .iter()
            .find(|(k, h, name, _)| (*k, h.as_str(), name.as_str()) == (kind, handle, key));
        found.map(|(.., value)| value.clone())
    };
    let asset = |kind: AssetKind, handle: &str| {
        state
            .assets
            .iter()
            .find(|a| (a.kind, a.handle.as_str()) == (kind, handle))
            .unwrap()
            .clone()
    };
    // A queue holds a handle once.
    let queued = |kind: AssetKind| {
        let mut handles: Vec<String> = Vec::new();
        for (_, handle) in state.enqueued.iter().filter(|(k, _)| *k == kind) {
            if !handles.contains(handle) {
                handles.push(handle.clone());
            }
        }
        handles
    };
    let mut lines = Vec::new();
    for handle in queued(AssetKind::Style) {
        let style = asset(AssetKind::Style, &handle);
        let version = style.version.as_deref().unwrap_or("7.2");
        let mut href = format!("{site}/{}?ver={version}", style.src);
        let mut id = handle.clone();
        if rtl && data(AssetKind::Style, &handle, "rtl").as_deref() == Some("replace") {
            let suffix = data(AssetKind::Style, &handle, "suffix").unwrap_or_default();
            href = href.replace(&format!("{suffix}.css"), &format!("-rtl{suffix}.css"));
            id.push_str("-rtl");
        }
        lines.push(format!(
            "<link rel='stylesheet' id='{id}-css' href='{href}' media='all' />"
        ));
        let inline: Vec<&String> = state
            .inline
            .iter()
            .filter(|(k, h, ..)| *k == AssetKind::Style && *h == handle)
            .map(|(_, _, css, _)| css)
            .collect();
        if !inline.is_empty() {
            lines.push(format!("<style id=\"{handle}-inline-css\">"));
            lines.extend(inline.into_iter().cloned());
            lines.push(format!("/*# sourceURL={handle}-inline-css */"));
            lines.push("</style>".into());
        }
    }
    let scripts = queued(AssetKind::Script);
    if scripts.iter().any(|h| h == "jquery") {
        lines.push("<script id=\"jquery-core-js\" src=\"%site%/wp-includes/js/jquery/jquery.min.js?ver=3.7.1\"></script>".into());
        lines.push("<script id=\"jquery-migrate-js\" src=\"%site%/wp-includes/js/jquery/jquery-migrate.min.js?ver=3.6.0\"></script>".into());
    }
    for footer in ["", "true"] {
        for handle in scripts.iter().filter(|h| *h != "jquery") {
            let script = asset(AssetKind::Script, handle);
            if script.placement != footer {
                continue;
            }
            for (_, _, code, _) in state
                .inline
                .iter()
                .filter(|(k, h, _, before)| *k == AssetKind::Script && h == handle && *before)
            {
                lines.push(format!("<script id=\"{handle}-js-before\">"));
                lines.push(code.clone());
                lines.push(format!("//# sourceURL={handle}-js-before"));
                lines.push("</script>".into());
            }
            let deferred = match data(AssetKind::Script, handle, "strategy") {
                Some(strategy) => format!("data-wp-strategy=\"{strategy}\" {strategy} "),
                None => String::new(),
            };
            let src = format!("{site}/{}?ver={}", script.src, script.version.unwrap());
            lines.push(format!(
                "<script {deferred}id=\"{handle}-js\" src=\"{src}\"></script>"
            ));
        }
    }
    lines
}

/// A site viewed as the recording viewed the page `name`: right to left,
/// its settings and its viewer as the name says (reference/golden.sh).
pub(crate) fn site_for(name: &str) -> Host<BlockKit> {
    let host = Host::<BlockKit>::new();
    host.init().unwrap();
    host.state(|state| {
        if name.ends_with("-rtl") {
            state.conditionals.insert("is_rtl".into());
        }
        let text = |value: &str| Value::Text(value.into());
        if name.contains("-smooth") {
            let set = if name.contains("-smooth-off") {
                "0"
            } else {
                "1"
            };
            state
                .options
                .insert("getwid_smooth_animation".into(), text(set));
        }
        if name.contains("-width") {
            let width = if name.contains("-width-odd") {
                "1e3"
            } else {
                "900"
            };
            state
                .options
                .insert("getwid_section_content_width".into(), text(width));
        }
        if name.contains("-disabled") {
            let block = match name.split('-').next().unwrap() {
                "slider" => "media-text-slider",
                other => other,
            };
            let value = if name.contains("-disabled-false") {
                "false"
            } else {
                "1"
            };
            state
                .options
                .insert(format!("getwid/{block}::disabled"), text(value));
        }
        if name.ends_with("-admin") {
            state.caps.insert("manage_options".into());
        }
        state.values.insert(
            "admin_url".into(),
            text("%site%/wp-admin/options-general.php"),
        );
        state.values.insert(
            "esc_url".into(),
            text("%site%/wp-admin/options-general.php?page=getwid&#038;active_tab=blocks"),
        );
    });
    host
}

/// The recorded pages: name and the content PHP rendered.
pub(crate) fn pages() -> Vec<(String, String)> {
    let mut pages: Vec<(String, String)> = golden("ids.tsv")
        .lines()
        .map(|line| {
            let name = line.split('\t').next().unwrap().to_string();
            let content = reference(&format!("pages/{name}.html"));
            (name, content)
        })
        .collect();
    pages.push(("home".into(), reference("pages/banner.html")));
    pages.push(("search".into(), String::new()));
    pages
}

#[test]
fn every_page_loads_what_php_loaded() {
    let pages = pages();
    assert_eq!(pages.len(), 27);
    for (name, content) in pages {
        let host = site_for(&name);
        // A block theme renders its template before the head.
        let mut body = String::new();
        for block in rendered(&content) {
            let hook = format!("render_block_getwid/{block}");
            let html = host.filter(&hook, Value::from("<div></div>"), &[]);
            body.push_str(html.text().unwrap());
        }
        host.action("wp_enqueue_scripts", &[]);
        let recorded = golden(&format!("{name}.lines"));
        let (marks, assets): (Vec<&str>, Vec<&str>) = recorded
            .lines()
            .partition(|line| line.contains("block is disabled"));
        let printed = host.state(|state| printed(state));
        assert_eq!(printed, assets, "{name}");
        // A disabled block's notice, after the post content's opening tag.
        let marked = marks.join("\n");
        let notice = marked
            .find("<!-- getwid/")
            .and_then(|at| marked.get(at..))
            .unwrap_or_default();
        let notices = body.replace("<div></div>", "");
        assert_eq!(notices.trim_end_matches('\n'), notice, "{name}");
    }
}

#[test]
fn the_plugin_hooks_the_enqueue_and_its_blocks() {
    let host = Host::<BlockKit>::new();
    host.init().unwrap();
    let hooks: Vec<(String, i32, u32)> = host.state(|s| {
        s.hooks()
            .into_iter()
            .map(|h| (h.hook, h.priority, h.accepted_args))
            .collect()
    });
    assert_eq!(
        hooks,
        [
            ("wp_enqueue_scripts".to_string(), 10, 0),
            ("render_block_getwid/media-text-slider".to_string(), 10, 1),
            ("render_block_getwid/testimonial".to_string(), 10, 1),
            ("render_block_getwid/banner".to_string(), 10, 1),
            ("admin_notices".to_string(), 10, 0),
            ("update_option_getwid_instagram_token".to_string(), 10, 3),
        ]
    );
    assert_eq!(host.activate(), Ok(()));
    assert_eq!(host.deactivate(), Ok(()));
}

#[test]
fn a_callback_that_is_not_the_plugin_s_is_refused() {
    assert!(BlockKit::invoke(99, Vec::new()).is_err());
}

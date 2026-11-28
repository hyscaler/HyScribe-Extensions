// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

const NAMES: [&str; 10] = [
    "container",
    "section",
    "column",
    "heading",
    "text-editor",
    "image",
    "button",
    "spacer",
    "divider",
    "icon",
];

#[test]
fn every_element_has_its_recorded_controls_in_both_modes() {
    for mode in [Mode::Render, Mode::Css] {
        let mut registry = Registry::new(mode, "http://x.test/");
        let common = line(mode, "widget", "")
            .unwrap()
            .get("controls")
            .entries()
            .len();
        for name in NAMES {
            let found = line(mode, name, "").unwrap();
            let stack = registry.stack(name);
            let expected = if found.has("before") {
                found.get("before").entries().len() + common + found.get("after").entries().len()
            } else {
                found.get("controls").entries().len()
            };
            assert_eq!(stack.controls().len(), expected, "{name}");
            assert!(
                stack.get("_element_id").is_some() || mode == Mode::Css,
                "{name}"
            );
            assert!(Rc::ptr_eq(&stack, &registry.stack(name)));
        }
        assert!(registry.stack("video").controls().is_empty());
        assert!(registry.stack("heading").get("nothing").is_none());
    }
}

#[test]
fn the_site_s_assets_url_replaces_php_s_escaped() {
    let mut registry = Registry::new(Mode::Render, "http://x.test/a\"b/");
    let image = registry.stack("image");
    let url = image.get("image").unwrap().get("default").get("url");
    assert_eq!(
        url.as_str(),
        Some("http://x.test/a\"b/images/placeholder.png")
    );
}

/// The render controls have no classes dictionary and no `conditions`,
/// which the port's markup does not read; a recording with one fails here.
#[test]
fn the_render_controls_need_no_dictionary() {
    for line in RENDER.lines() {
        assert!(!line.contains("\"classes_dictionary\"") && !line.contains("\"conditions\""));
    }
}

#[test]
fn a_control_without_a_name_is_not_found_by_one() {
    let stack = Stack::new(alloc::vec![Value::Null]);
    assert_eq!(stack.controls().len(), 1);
    assert!(stack.get("").is_none());
}

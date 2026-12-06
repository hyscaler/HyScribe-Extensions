// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::Globals;
use crate::tests::{TestWp, site};

fn refused(data: &str) -> String {
    tree(&json::decode(data).unwrap()).unwrap_err().0
}

#[test]
fn data_elementor_cannot_build_is_refused() {
    assert_eq!(refused(r#"["x"]"#), "an element that is not an array");
    assert_eq!(refused(r#"[{"id":"a"}]"#), "an element without a type");
    assert_eq!(
        refused(r#"[{"elType":"widget"}]"#),
        "an element without a type"
    );
    assert_eq!(
        refused(r#"[{"elType":"section","elements":[{"elType":"widget"}]}]"#),
        "an element without a type"
    );
    assert_eq!(
        refused(r#"[{"elType":"e-flexbox"}]"#),
        "the element e-flexbox"
    );
    assert_eq!(
        refused(r#"[{"elType":"widget","widgetType":"audio"}]"#),
        "the element audio"
    );
    assert_eq!(
        refused(r#"[{"elType":"container","settings":"x"}]"#),
        "settings that are not an array"
    );
    assert_eq!(
        refused(r#"[{"elType":"container","settings":{"__dynamic__":{"a":"b"}}}]"#),
        "dynamic tags"
    );
    assert_eq!(
        refused(r#"[{"elType":"container","id":[1]}]"#),
        "an id that is an array"
    );
    let widget =
        r#"[{"elType":"widget","widgetType":"heading","elements":[{"elType":"container"}]}]"#;
    assert_eq!(refused(widget), "a widget with elements in it");
}

#[test]
fn children_are_made_as_their_parents_make_them() {
    let data = json::decode(
        r#"[{"elType":"container","elements":[{"elType":"column"},{"elType":"x"},{"elType":"x","widgetType":"icon"},false,
            {"elType":"section","elements":[{"elType":"widget","widgetType":"spacer"},{"elType":"column","elements":[
            {"elType":"x"},{"elType":"x","widgetType":"divider"},{"elType":"container"}]}]}]}]"#,
    )
    .unwrap();
    let nodes = tree(&data).unwrap();
    let names = |nodes: &[Node<'_>]| nodes.iter().map(|n| n.name).collect::<Vec<_>>();
    let container = &nodes[0];
    assert_eq!(names(&container.children), ["column", "icon", "section"]);
    let section = &container.children[2];
    assert_eq!(names(&section.children), ["column", "column"]);
    assert_eq!(
        names(&section.children[1].children),
        ["divider", "container"]
    );
}

#[test]
fn backgrounds_the_port_does_not_print_are_refused() {
    let globals = Globals::default_kit();
    let site = site(5, &globals);
    let mut printer = Printer::new(&site, &TestWp);
    for (data, reason) in [
        (
            r#"{"elType":"section","settings":{"shape_divider_top":"tilt"}}"#,
            "a shape divider",
        ),
        (
            r#"{"elType":"container","settings":{"shape_divider_bottom":"tilt"}}"#,
            "a shape divider",
        ),
        (
            r#"{"elType":"section","settings":{"background_background":"video","background_video_link":"v"}}"#,
            "a video background",
        ),
        (
            r#"{"elType":"container","settings":{"link":{"url":"x","custom_attributes":[1]},"html_tag":"a"}}"#,
            "custom link attributes that are not text",
        ),
        (
            r#"{"elType":"container","settings":{"animation":"none","_animation":"none"},"elements":[{"elType":"widget","widgetType":"icon","settings":{"selected_icon":{"value":"x","library":"svg"}}}]}"#,
            "icons of the svg library",
        ),
    ] {
        let data = json::decode(data).unwrap();
        let node = node(&data, Parent::Page).unwrap().unwrap();
        assert_eq!(printer.element(&node).unwrap_err().0, reason);
    }
    let data = json::decode(r#"{"elType":"section","settings":{"background_background":"video"}}"#)
        .unwrap();
    let node = node(&data, Parent::Page).unwrap().unwrap();
    assert!(
        printer
            .element(&node)
            .unwrap()
            .contains("elementor-section")
    );
}

#[test]
fn unknown_children_and_unencodable_settings_are_refused() {
    assert_eq!(
        refused(
            r#"[{"elType":"container","elements":[{"elType":"widget","widgetType":"audio"}]}]"#
        ),
        "the element audio"
    );
    let globals = Globals::default_kit();
    let site = site(5, &globals);
    let mut printer = Printer::new(&site, &TestWp);
    for data in [
        r#"{"elType":"container","settings":{"background_background":"slideshow","background_slideshow_slide_duration":1e400}}"#,
        r#"{"elType":"widget","widgetType":"heading","settings":{"_animation":"fadeIn","_animation_delay":1e400}}"#,
        r#"{"elType":"container","elements":[{"elType":"widget","widgetType":"heading","settings":{"_animation":"fadeIn","_animation_delay":1e400}}]}"#,
    ] {
        let data = json::decode(data).unwrap();
        let node = node(&data, Parent::Page).unwrap().unwrap();
        assert_eq!(
            printer.element(&node).unwrap_err().0,
            "front end settings JSON cannot encode"
        );
    }
}

#[test]
fn prefix_classes_map_through_their_dictionary_by_php_s_keys() {
    let control =
        json::decode(r#"{"classes_dictionary":{"left":"start","1":"one","x":null}}"#).unwrap();
    let mapped = |value: Value| classes_dictionary(&control, &value);
    assert_eq!(mapped(Value::from("left")), Ok(Value::from("start")));
    assert_eq!(mapped(Value::Int(1)), Ok(Value::from("one")));
    assert_eq!(mapped(Value::Bool(true)), Ok(Value::from("one")));
    assert_eq!(mapped(Value::from("x")), Ok(Value::from("x")));
    assert_eq!(mapped(Value::from("right")), Ok(Value::from("right")));
    assert_eq!(
        mapped(Value::Arr(Vec::new())).unwrap_err().0,
        "an array looked up in a classes dictionary"
    );
    assert_eq!(
        mapped(Value::Float(1.0)).unwrap_err().0,
        "a float looked up in a classes dictionary"
    );
    let plain = json::decode("{}").unwrap();
    assert_eq!(
        classes_dictionary(&plain, &Value::Float(1.5)),
        Ok(Value::Float(1.5))
    );
    let globals = Globals::default_kit();
    let site = site(5, &globals);
    let data = json::decode(
        r#"[{"id":"a","elType":"widget","widgetType":"icon-box","settings":{"position":["x"]}}]"#,
    )
    .unwrap();
    let nodes = tree(&data).unwrap();
    assert_eq!(
        Printer::new(&site, &TestWp)
            .element(&nodes[0])
            .unwrap_err()
            .0,
        "an array looked up in a classes dictionary"
    );
}

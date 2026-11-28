// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::elements::Printer;
use crate::tests::{TestWp, site};
use crate::{Globals, json};

fn print(widget: &str, settings: &str, globals: &Globals) -> Result<String, Refused> {
    let site = site(5, globals);
    let data = json::decode(&format!(
        r#"[{{"id":"w","elType":"widget","widgetType":"{widget}","settings":{settings}}}]"#
    ))
    .unwrap();
    let nodes = crate::elements::tree(&data).unwrap();
    Printer::new(&site, &TestWp).element(&nodes[0])
}

#[test]
fn lightbox_attributes_follow_the_kit_and_the_setting() {
    let off = Globals {
        lightbox: false,
        ..Globals::default_kit()
    };
    let image = |open: &str, globals: &Globals| {
        let settings = format!(
            r#"{{"image":{{"url":"http://x.test/a.png","id":""}},"link_to":"file","open_lightbox":"{open}"}}"#
        );
        print("image", &settings, globals).unwrap()
    };
    assert!(image("default", &off).contains(r#"<a href="http://x.test/a.png">"#));
    assert!(image("no", &off).contains(r#"<a href="http://x.test/a.png">"#));
    assert!(
        image("yes", &off).contains(r#"data-elementor-open-lightbox="yes" data-e-action-hash"#)
    );
    assert!(
        image("default", &Globals::default_kit()).contains(r#"data-elementor-open-lightbox="yes""#)
    );
}

#[test]
fn widgets_the_port_does_not_print_are_refused() {
    let globals = Globals::default_kit();
    for (widget, settings, reason) in [
        (
            "image",
            r#"{"image":{"url":"u","id":5}}"#,
            "an image from the media library",
        ),
        (
            "image",
            r#"{"image":{"url":"u","id":"","alt":"a<b>"}}"#,
            "an image alt text with tags",
        ),
        (
            "image",
            r#"{"image":{"url":"u","id":""},"link_to":"custom","link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "button",
            r#"{"text":"t","icon":"fa fa-star"}"#,
            "a Font Awesome 4 icon",
        ),
        (
            "button",
            r#"{"text":"t","link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "button",
            r#"{"selected_icon":{"value":"fas fa-ghost","library":"fa-solid"}}"#,
            "the icon fas fa-ghost",
        ),
        ("icon", r#"{"icon":"fa fa-star"}"#, "a Font Awesome 4 icon"),
        (
            "icon",
            r#"{"link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "heading",
            r#"{"link":{"url":"x","custom_attributes":[1]}}"#,
            "custom link attributes that are not text",
        ),
        (
            "divider",
            r#"{"look":"line_icon","icon":{"value":"x","library":"svg"}}"#,
            "icons of the svg library",
        ),
    ] {
        assert_eq!(
            print(widget, settings, &globals).unwrap_err().0,
            reason,
            "{widget} {settings}"
        );
    }
}

#[test]
fn a_line_style_has_no_pattern_even_typed_as_one() {
    let found = print(
        "divider",
        r#"{"separator_type":"pattern","style":"solid"}"#,
        &Globals::default_kit(),
    )
    .unwrap();
    assert!(found.contains("<div class=\"elementor-divider\">"));
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json;
use crate::tests::TestWp;

fn icon(value: &str, library: &str) -> Value {
    let mut icon = json::decode("{}").unwrap();
    icon.set("value", Value::from(value));
    icon.set("library", Value::from(library));
    icon
}

#[test]
fn font_awesome_icons_print_as_inline_svg() {
    let svg = render(&icon("fas fa-star", "fa-solid"), &TestWp).unwrap();
    assert!(svg.starts_with(r#"<svg aria-hidden="true" class="e-font-icon-svg e-fas-star" viewBox="0 0 576 512" xmlns="http://www.w3.org/2000/svg"><path d="M259.3"#));
    // Font_Awesome::get_config(): the name after the last ` fa-`, the file from the library.
    let svg = render(&icon("fas fa-x fa-star", "fa-regular"), &TestWp).unwrap();
    assert!(
        svg.contains(r#"class="e-font-icon-svg e-fas-x-star" viewBox="0 0 576 512""#)
            && svg.contains("M528.1")
    );
}

#[test]
fn an_icon_without_a_library_prints_nothing_and_others_are_refused() {
    assert_eq!(render(&icon("fas fa-star", ""), &TestWp), Ok(String::new()));
    assert_eq!(
        render(&icon("x", "svg"), &TestWp).unwrap_err().0,
        "icons of the svg library"
    );
    assert_eq!(
        render(&icon("eicon-star", "eicons"), &TestWp)
            .unwrap_err()
            .0,
        "icons of the eicons library"
    );
    for value in [
        "x fas fa-star",
        "fas fa-ghost",
        "star",
        "fa",
        "fas",
        "fafa-star",
    ] {
        assert_eq!(
            render(&icon(value, "fa-solid"), &TestWp).unwrap_err().0,
            format!("the icon {value}")
        );
    }
}

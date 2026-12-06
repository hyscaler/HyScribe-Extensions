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
    let svg = hidden(&icon("fas fa-star", "fa-solid"), &TestWp).unwrap();
    assert!(svg.starts_with(r#"<svg aria-hidden="true" class="e-font-icon-svg e-fas-star" viewBox="0 0 576 512" xmlns="http://www.w3.org/2000/svg"><path d="M259.3"#));
    // Font_Awesome::get_config(): the name after the last ` fa-`, the file from the library.
    let svg = hidden(&icon("fas fa-x fa-star", "fa-regular"), &TestWp).unwrap();
    assert!(
        svg.contains(r#"class="e-font-icon-svg e-fas-x-star" viewBox="0 0 576 512""#)
            && svg.contains("M528.1")
    );
}

#[test]
fn attributes_come_before_the_icon_s_own_and_eicons_have_their_value_as_key() {
    let svg = render(
        &icon("eicon-star", "eicons"),
        &[("class", "a"), ("data-x", "1")],
        &TestWp,
    )
    .unwrap();
    assert!(svg.starts_with(
        r#"<svg class="a e-font-icon-svg e-eicon-star" data-x="1" viewBox="0 0 1000 1000" xmlns"#
    ));
    assert!(
        render(&icon("fab fa-github", "fa-brands"), &[], &TestWp)
            .unwrap()
            .starts_with(r#"<svg class="e-font-icon-svg e-fab-github" viewBox="0 0 496 512""#)
    );
}

#[test]
fn an_icon_without_a_library_prints_nothing_and_unknown_ones_print_as_font_icons() {
    assert_eq!(hidden(&icon("fas fa-star", ""), &TestWp), Ok(String::new()));
    assert_eq!(
        hidden(&icon("x", "svg"), &TestWp).unwrap_err().0,
        "icons of the svg library"
    );
    for (value, library) in [
        ("eicon-ghost", "eicons"),
        ("x fas fa-star", "fa-solid"),
        ("fas fa-no-such-icon", "fa-solid"),
        ("star", "fa-solid"),
        ("fa", "fa-solid"),
        ("fafa-star", "fa-solid"),
        ("fas fa-star", "fa-other"),
        ("my-icon", "custom"),
    ] {
        assert_eq!(
            render(&icon(value, library), &[("aria-hidden", "true")], &TestWp),
            Ok(format!("<i aria-hidden=\"true\" class=\"{value}\"></i>")),
            "{value}"
        );
    }
}

#[test]
fn a_table_line_without_its_five_parts_finds_nothing() {
    for table in [
        "a\tb",
        "a\tb\t1",
        "a\tb\t1\t2",
        "x\tb\t1\t2\tp",
        "a\ty\t1\t2\tp",
    ] {
        assert_eq!(find(table, "a", "b"), None, "{table}");
    }
    assert_eq!(find("a\tb\t1\t2\tp", "a", "b"), Some(("1", "2", "p")));
}

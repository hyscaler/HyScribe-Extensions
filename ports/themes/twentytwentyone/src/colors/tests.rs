// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn luminance_matches_php() {
    let golden = include_str!("../../tests/golden/luminance.tsv");
    let mut cases = 0;
    for line in golden.lines() {
        let (input, expected) = line.split_once('\t').unwrap();
        assert_eq!(luminance(input).to_string(), expected, "{input:?}");
        cases += 1;
    }
    assert_eq!(cases, 4210);
}

#[test]
fn a_custom_background_sets_its_variables() {
    assert_eq!(variables(":root{", "D1e4dD"), ":root{}");
    assert_eq!(
        variables(":root{", "ffffff"),
        ":root{--global--color-background: #ffffff;--global--color-primary: #000;--global--color-secondary: #000;--button--color-background: #000;--button--color-text-hover: #000;}"
    );
    let dark = variables(":root .editor-styles-wrapper{", "000");
    assert!(dark.starts_with(":root .editor-styles-wrapper{--global--color-background: #000;--global--color-primary: #fff;"));
    assert!(dark.ends_with("--table--stripes-background-color: rgba(240, 240, 240, 0.15);}"));
    // 127 is not above 127: the readable colour is white.
    assert!(variables(":root{", "7f7f7f").contains("primary: #fff;"));
}

#[test]
fn the_body_gets_its_luminance_classes() {
    assert_eq!(body_classes(126), ["is-dark-theme"]);
    assert_eq!(body_classes(127), ["is-light-theme"]);
    assert_eq!(body_classes(224), ["is-light-theme"]);
    assert_eq!(
        body_classes(225),
        ["is-light-theme", "has-background-white"]
    );
}

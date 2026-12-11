// SPDX-License-Identifier: AGPL-3.0-or-later

//! The selector arrays and the helpers that print them.

use serde_json::json;

use super::*;

fn attr(value: Value) -> Attr {
    value.as_object().cloned().unwrap()
}

#[test]
fn declarations_keep_the_place_of_a_property_set_again() {
    let mut decls = Decls::of([("a", json!(1)), ("b", json!(2))]);
    decls.set("a", json!(3));
    decls.set("c", json!(4));
    assert_eq!(
        decls,
        Decls::of([("a", json!(3)), ("b", json!(2)), ("c", json!(4))])
    );
    assert_eq!(decls.get("b"), Some(&json!(2)));
    assert_eq!(decls.get("z"), None);
    assert!(!decls.is_empty());
    assert!(Decls::default().is_empty());
}

#[test]
fn array_merge_takes_the_later_value_in_the_earlier_place() {
    let mut decls = Decls::of([("a", json!(1)), ("b", json!(2))]);
    decls.merge(&Decls::of([("c", json!(3)), ("a", json!(9))]));
    assert_eq!(
        decls,
        Decls::of([("a", json!(9)), ("b", json!(2)), ("c", json!(3))])
    );
    let mut selectors = Selectors::default();
    selectors.set("x", Decls::of([("a", json!(1))]));
    selectors.set("y", Decls::of([("a", json!(2))]));
    let mut other = Selectors::default();
    other.set("z", Decls::of([("a", json!(3))]));
    other.set("x", Decls::of([("b", json!(4))]));
    selectors.merge(&other);
    assert_eq!(selectors.get("x"), Some(&Decls::of([("b", json!(4))])));
    assert_eq!(selectors.get("z"), Some(&Decls::of([("a", json!(3))])));
    assert_eq!(selectors.get("q"), None);
}

#[test]
fn a_selector_is_changed_in_place_or_made() {
    let mut selectors = Selectors::default();
    selectors.merge_into("a", &Decls::of([("x", json!(1))]));
    selectors.merge_into("b", &Decls::of([("y", json!(2))]));
    selectors.merge_into("a", &Decls::of([("z", json!(3))]));
    assert_eq!(
        selectors.get("a"),
        Some(&Decls::of([("x", json!(1)), ("z", json!(3))]))
    );
    assert_eq!(
        generate_css(&selectors, "#i").unwrap(),
        "#ia{x: 1;z: 3;}#ib{y: 2;}"
    );
}

#[test]
fn css_value_follows_get_css_value() {
    let v = |value: Value, unit: Value| css_value(&value, &unit).unwrap();
    assert_eq!(v(json!(10), json!("px")), json!("10px"));
    assert_eq!(v(json!("10"), json!("em")), json!("10em"));
    assert_eq!(v(json!(1.5), json!("%")), json!("1.5%"));
    assert_eq!(v(json!(" 5"), json!("vh")), json!(" 5vh"));
    assert_eq!(v(json!(10), json!("")), json!(10));
    assert_eq!(v(json!("10"), json!(null)), json!("10"));
    assert_eq!(v(json!(7), json!("0")), json!(7));
    assert_eq!(v(json!(7), json!([1])), json!(7));
    assert_eq!(v(json!(7), json!({"a": 1})), json!(7));
    assert_eq!(v(json!(7), json!(false)), json!(7));
    assert_eq!(v(json!(7), json!(true)), json!("71"));
    assert_eq!(v(json!(7), json!(5)), json!("75"));
    for value in [json!(""), json!("a"), json!(null), json!(true), json!([1])] {
        assert_eq!(v(value, json!("px")), json!(""));
    }
}

#[test]
fn a_unit_other_than_plain_letters_is_refused() {
    for unit in ["a b", "p<x", "p&x", "p\"x", "%ab", "%4F", "é", "px ", "p;x"] {
        assert!(css_value(&json!(1), &json!(unit)).is_err(), "{unit:?}");
    }
    assert_eq!(css_value(&json!(1), &json!("%a")).unwrap(), json!("1%a"));
    assert_eq!(css_value(&json!(1), &json!("%")).unwrap(), json!("1%"));
    assert_eq!(css_value(&json!(1), &json!("%5")).unwrap(), json!("1%5"));
    assert!(css_value(&json!(1e30), &json!("px")).is_err());
    assert_eq!(css_value(&json!("a"), &json!("a b")).unwrap(), json!(""));
}

#[test]
fn css_of_reads_the_value_and_its_unit_from_the_attributes() {
    let a = attr(json!({"w": 4, "u": "px"}));
    assert_eq!(css_of(&a, "w", "u").unwrap(), json!("4px"));
    assert_eq!(css_of(&a, "missing", "u").unwrap(), json!(""));
    assert_eq!(css_of(&a, "w", "missing").unwrap(), json!(4));
}

#[test]
fn rules_are_printed_as_generate_css_prints_them() {
    let mut selectors = Selectors::default();
    selectors.set(
        " .a",
        Decls::of([
            ("color", json!("red")),
            ("margin", json!(0)),
            ("zero", json!("0")),
            ("float", json!(0.0)),
            ("off", json!(false)),
            ("none", json!(null)),
            ("width", json!(1.5)),
            ("flag", json!(true)),
            ("evil", json!("a{b}c;d<e>f")),
            ("content", json!("")),
        ]),
    );
    selectors.set(" .empty", Decls::of([("color", json!(""))]));
    selectors.set(
        " .font",
        Decls::of([
            ("font-family", json!("Default")),
            ("font-weight", json!(700)),
        ]),
    );
    selectors.set(" .family", Decls::of([("font-family", json!("A;\"B"))]));
    selectors.set(
        " .list",
        Decls::of([("background", json!(["url(a)", 2, true]))]),
    );
    assert_eq!(
        generate_css(&selectors, "#id").unwrap(),
        "#id .a{color: red;margin: 0;width: 1.5;flag: 1;evil: abcdef;content: ;}\
         #id .font{font-weight: 700;}\
         #id .family{font-family: \"A\"B\";}\
         #id .list{background: url(a);background: 2;background: 1;}"
    );
    assert_eq!(generate_css(&Selectors::default(), "#id").unwrap(), "");
}

#[test]
fn an_array_inside_a_value_is_refused() {
    let mut selectors = Selectors::default();
    selectors.set(" .a", Decls::of([("x", json!([[1]]))]));
    assert!(generate_css(&selectors, "#id").is_err());
    let mut selectors = Selectors::default();
    selectors.set(" .a", Decls::of([("x", json!({"a": 1}))]));
    assert!(generate_css(&selectors, "#id").is_err());
}

#[test]
fn all_three_devices_are_printed() {
    let mut combined = Combined::default();
    combined.desktop.set(" .a", Decls::of([("x", json!(1))]));
    combined.tablet.set(" .a", Decls::of([("x", json!(2))]));
    combined.mobile.set(" .a", Decls::of([("x", json!(3))]));
    assert_eq!(
        generate_all_css(&combined, "#i").unwrap(),
        DeviceCss {
            desktop: "#i .a{x: 1;}".into(),
            tablet: "#i .a{x: 2;}".into(),
            mobile: "#i .a{x: 3;}".into(),
        }
    );
}

#[test]
fn typography_is_built_as_get_typography_css_builds_it() {
    let a = attr(json!({
        "headFontFamily": "Georgia", "headFontWeight": "700", "headFontStyle": "italic",
        "headTransform": "uppercase", "headDecoration": "underline",
        "headFontSize": 20, "headFontSizeType": "px", "headFontSizeTablet": 16,
        "headFontSizeTypeTablet": "em", "headFontSizeMobile": 12,
        "headLineHeight": 1.5, "headLineHeightType": "em", "headLineHeightTablet": 1.4,
        "headLetterSpacing": 2, "headLetterSpacingType": "px", "headLetterSpacingMobile": 1,
    }));
    let mut combined = Combined::default();
    combined.desktop.set(
        " .t",
        Decls::of([("color", json!("red")), ("font-weight", json!("bold"))]),
    );
    typography(&a, "head", " .t", &mut combined).unwrap();
    assert_eq!(
        generate_all_css(&combined, "#i").unwrap(),
        DeviceCss {
            desktop: "#i .t{font-family: \"Georgia\";text-transform: uppercase;\
                      text-decoration: underline;font-style: italic;font-weight: bold;\
                      font-size: 20px;line-height: 1.5em;letter-spacing: 2px;color: red;}"
                .into(),
            tablet: "#i .t{font-size: 16em;line-height: 1.4em;}".into(),
            mobile: "#i .t{font-size: 12px;letter-spacing: 1px;}".into(),
        }
    );
}

#[test]
fn typography_without_a_slug_uses_the_plain_names() {
    let a = attr(json!({
        "fontFamily": "Arial", "fontWeight": "300", "fontSize": 10, "fontSizeType": "rem",
        "fontSizeMobile": 8, "fontSizeTypeMobile": "vw", "fontTransform": "lowercase",
        "fontDecoration": "overline", "fontStyle": "oblique",
    }));
    let mut combined = Combined::default();
    typography(&a, "", " .t", &mut combined).unwrap();
    let css = generate_all_css(&combined, "#i").unwrap();
    assert_eq!(
        css.desktop,
        "#i .t{font-family: \"Arial\";text-transform: lowercase;text-decoration: overline;\
         font-style: oblique;font-weight: 300;font-size: 10rem;}"
    );
    assert_eq!(css.mobile, "#i .t{font-size: 8vw;}");
    assert_eq!(css.tablet, "");
}

#[test]
fn typography_defaults_and_refuses() {
    let mut combined = Combined::default();
    typography(&attr(json!({})), "x", " .t", &mut combined).unwrap();
    let css = generate_all_css(&combined, "#i").unwrap();
    assert_eq!(
        css.desktop,
        "#i .t{text-transform: normal;text-decoration: none;font-style: normal;}"
    );
    let bad = attr(json!({"xFontSize": 1, "xFontSizeType": "p x"}));
    assert!(typography(&bad, "x", " .t", &mut Combined::default()).is_err());
}

#[test]
fn a_border_is_built_as_uag_generate_border_css_builds_it() {
    let a = attr(json!({
        "bBorderStyle": "solid", "bBorderColor": "#f00",
        "bBorderTopWidth": 1, "bBorderLeftWidth": 2, "bBorderRightWidth": 3, "bBorderBottomWidth": 4,
        "bBorderTopLeftRadius": 5, "bBorderTopRightRadius": 6,
        "bBorderBottomLeftRadius": 7, "bBorderBottomRightRadius": 8,
        "bBorderRadiusUnit": "%",
        "bBorderTopWidthTablet": 9, "bBorderTopLeftRadiusTablet": 1,
    }));
    let mut s = Selectors::default();
    s.set(" .b", border(&a, "b", "").unwrap());
    assert_eq!(
        generate_css(&s, "#i").unwrap(),
        "#i .b{border-top-width: 1px;border-left-width: 2px;border-right-width: 3px;\
         border-bottom-width: 4px;border-top-left-radius: 5%;border-top-right-radius: 6%;\
         border-bottom-left-radius: 7%;border-bottom-right-radius: 8%;\
         border-style: solid;border-color: #f00;}"
    );
    let tablet = border(&a, "b", "Tablet").unwrap();
    assert_eq!(tablet.get("border-top-width"), Some(&json!("9px")));
    assert_eq!(tablet.get("border-top-left-radius"), Some(&json!("1px")));
}

#[test]
fn a_border_without_a_style_has_radii_only_and_default_has_nothing() {
    let none =
        attr(json!({"bBorderStyle": "none", "bBorderTopWidth": 1, "bBorderTopLeftRadius": 2}));
    let css = border(&none, "b", "").unwrap();
    assert_eq!(css.get("border-top-width"), None);
    assert_eq!(css.get("border-top-left-radius"), Some(&json!("2px")));
    let unset = border(&attr(json!({})), "b", "").unwrap();
    assert_eq!(unset.get("border-top-width"), None);
    let default = attr(json!({"bBorderStyle": "default", "bBorderTopLeftRadius": 2}));
    assert!(border(&default, "b", "").unwrap().is_empty());
    let bad = attr(
        json!({"bBorderStyle": "solid", "bBorderTopLeftRadius": 3, "bBorderRadiusUnit": "a b"}),
    );
    assert!(border(&bad, "b", "").is_err());
}

#[test]
fn a_property_is_put_in_an_existing_or_a_new_selector() {
    let mut selectors = Selectors::default();
    selectors.put("a", "x", json!(1));
    selectors.put("a", "y", json!(2));
    selectors.put("b", "x", json!(3));
    assert_eq!(
        selectors.get("a"),
        Some(&Decls::of([("x", json!(1)), ("y", json!(2))]))
    );
    assert_eq!(selectors.get("b"), Some(&Decls::of([("x", json!(3))])));
}

#[test]
fn a_length_in_pixels_and_the_first_value_set() {
    let attrs = attr(json!({"a": 5, "b": "x"}));
    assert_eq!(px(&attrs, "a").unwrap(), json!("5px"));
    assert_eq!(px(&attrs, "b").unwrap(), json!(""));
    assert_eq!(first_set(&json!(""), &json!("b")), json!("b"));
    assert_eq!(first_set(&json!("0"), &json!("b")), json!("b"));
    assert_eq!(first_set(&json!("a"), &json!("b")), json!("a"));
}

#[test]
fn a_shadow_needs_a_colour_and_some_size() {
    let none = json!("");
    let size =
        |h: Value, v: Value, b: Value, sp: Value, color: Value, position: Value, alt: Value| {
            shadow((&h, &v, &b, &sp), &color, &position, &alt).unwrap()
        };
    assert_eq!(
        size(
            json!(1),
            none.clone(),
            none.clone(),
            none.clone(),
            none.clone(),
            json!("outset"),
            none.clone()
        ),
        ""
    );
    assert_eq!(
        size(
            none.clone(),
            none.clone(),
            none.clone(),
            none.clone(),
            json!("red"),
            json!("outset"),
            none.clone()
        ),
        ""
    );
    assert_eq!(
        size(
            json!(1),
            json!(2),
            json!(3),
            json!(4),
            json!("red"),
            json!("inset"),
            none.clone()
        ),
        "1px 2px 3px 4px red inset"
    );
    assert_eq!(
        size(
            json!(1),
            none.clone(),
            none.clone(),
            none.clone(),
            none.clone(),
            Value::Null,
            json!("blue")
        ),
        "1px 0 0 blue"
    );
    assert_eq!(
        size(
            json!(0),
            json!("0"),
            none.clone(),
            none.clone(),
            json!("red"),
            json!("outset"),
            none.clone()
        ),
        "0px 0px 0 red"
    );
    assert!(
        shadow(
            (&json!(1e20), &none, &none, &none),
            &json!("red"),
            &none,
            &none
        )
        .is_err()
    );
}

#[test]
fn the_deprecated_border_fills_what_the_new_one_leaves() {
    let wide = json!(3);
    let radius = json!("x");
    let color = json!("#111");
    let style = json!("solid");
    let args = (&wide, &radius, &color, &style);
    assert!(
        deprecated_border(&Decls::default(), args)
            .unwrap()
            .is_empty()
    );
    let default = Decls::of([("border-style", json!("default"))]);
    assert!(deprecated_border(&default, args).unwrap().is_empty());
    let unset = Decls::of([("border-style", Value::Null)]);
    assert!(deprecated_border(&unset, args).unwrap().is_empty());
    let own = Decls::of([
        ("border-style", json!("dashed")),
        ("border-top-width", json!("1px")),
        ("border-left-width", json!(0)),
        ("border-color", json!("")),
    ]);
    let out = deprecated_border(&own, args).unwrap();
    assert_eq!(out.get("border-top-width"), Some(&json!("1px")));
    assert_eq!(out.get("border-left-width"), Some(&json!(0)));
    assert_eq!(out.get("border-right-width"), Some(&json!("3px")));
    assert_eq!(out.get("border-top-left-radius"), Some(&json!("")));
    assert_eq!(out.get("border-color"), Some(&json!("#111")));
    assert_eq!(out.get("border-style"), Some(&json!("dashed")));
}

#[test]
fn a_gradient_background_is_the_gradient_and_its_clip() {
    let (one, two, at1, at2, angle) = (json!("#1"), json!("#2"), json!(1), json!(2), json!(3));
    let make = |select: &str, kind: &str| {
        let (select, kind, value) = (json!(select), json!(kind), json!("v"));
        gradient_background(&Gradient {
            value: &value,
            colors: (&one, &two),
            kind: &kind,
            place: (&at1, &at2, &angle),
            select: &select,
        })
        .unwrap()
        .get("background")
        .cloned()
        .unwrap()
    };
    assert_eq!(make("basic", ""), json!("v;"));
    assert_eq!(
        make("advanced", "linear"),
        json!("linear-gradient(3deg, #1 1%, #2 2%);")
    );
    assert_eq!(
        make("advanced", "radial"),
        json!("radial-gradient( at center center, #1 1%, #2 2%);")
    );
    assert_eq!(make("advanced", "conic"), json!(";"));
    assert_eq!(make("", "linear"), json!(";"));
}

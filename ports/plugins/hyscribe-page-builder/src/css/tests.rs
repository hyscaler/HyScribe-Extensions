// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn media_queries_are_sorted_as_php_sorts_them() {
    let text = std::fs::read_to_string(concat!(
        env!("CARGO_MANIFEST_DIR"),
        "/tests/golden/stylesheet.tsv"
    ))
    .unwrap();
    let mut cases = 0;
    for line in text.lines() {
        let (hashes, expected) = line.split_once('\t').unwrap();
        let mut sheet = Stylesheet::default();
        for (n, hash) in hashes.split(',').enumerate() {
            let query: Vec<(&str, String)> = hash
                .split('-')
                .filter(|part| *part != "all")
                .map(|part| {
                    let (end, device) = part.split_once('_').unwrap();
                    (if end == "min" { "min" } else { "max" }, device.to_string())
                })
                .collect();
            sheet
                .add_rules(&format!(".r{n}"), &format!("top:{n}px"), &query)
                .unwrap();
        }
        assert_eq!(sheet.text(), expected, "{hashes}");
        cases += 1;
    }
    assert_eq!(cases, 804);
}

use crate::json;
use crate::settings::tests::stack;

fn value_of(text: &str) -> Value {
    json::decode(text).unwrap()
}

#[test]
fn the_kit_s_globals_are_looked_up_by_key() {
    let globals = Globals::default_kit();
    assert_eq!(
        globals.value("globals/colors?id=text"),
        Some(Value::from("#7A7A7A"))
    );
    for key in [
        "globals/fonts?id=text",
        "colors?id=text",
        "globals/colors",
        "globals/colors?id=none",
    ] {
        assert_eq!(globals.value(key), None, "{key}");
    }
    let color = value_of(r#"{"name":"c","type":"color"}"#);
    assert_eq!(
        globals
            .selector_value(&color, "globals/colors?id=accent")
            .unwrap(),
        "var( --e-global-color-accent )"
    );
    let size = value_of(
        r#"{"name":"t_font_size_tablet","type":"slider","groupType":"typography","groupPrefix":"t_"}"#,
    );
    assert_eq!(
        globals.selector_value(&size, "globals/typography?id=text"),
        None
    );
    let weight = value_of(
        r#"{"name":"font_weight_mobile","type":"select","groupType":"typography","groupPrefix":""}"#,
    );
    let found = globals
        .selector_value(&weight, "globals/typography?id=text")
        .unwrap();
    assert_eq!(found, "var( --e-global-typography-text-font-weight )");
    let family = value_of(
        r#"{"name":"x_font_family","type":"font","groupType":"typography","groupPrefix":"x_"}"#,
    );
    let bare = Globals {
        generic_fonts: String::new(),
        ..Globals::default_kit()
    };
    assert_eq!(
        bare.selector_value(&family, "globals/typography?id=text")
            .unwrap(),
        "var( --e-global-typography-text-font-family )"
    );
}

#[test]
fn queries_compare_as_the_stylesheet_s_sort_does() {
    assert_eq!(order("min_tablet", "min_tablet"), 0);
    assert_eq!(order("max_tablet-min_tablet", "min_tablet-max_tablet"), 0);
    assert_eq!(hash_query("max_desktop"), Vec::new());
    assert_eq!(hash_query("min_desktop"), [("min", 1025)]);
    let mut sheet = Stylesheet::default();
    for (n, device) in ["mobile", "tablet", "desktop"].iter().enumerate() {
        sheet
            .add_rules(".a", "x:1", &[("min", device.to_string())])
            .unwrap();
        sheet
            .add_rules(
                ".b",
                "x:1",
                &[("max", device.to_string()), ("min", "mobile".into())],
            )
            .ok();
        assert!(sheet.queries.len() > n);
    }
    let error = sheet
        .add_rules(".c", "x:1", &[("max", "laptop".into())])
        .unwrap_err();
    assert_eq!(
        error.0,
        "a media query of a breakpoint not in the default ones"
    );
    let error = sheet
        .add_rules(".c", "x:1", &[("max", "mobile".into())])
        .unwrap_err();
    assert_eq!(error.0, "more than five media queries");
}

#[test]
fn rules_parse_as_add_rules_parses_them() {
    let mut sheet = Stylesheet::default();
    sheet.add_rules(".z", "color: red ; ;", &[]).unwrap();
    sheet
        .add_rules(".a", " color: red ;0; color:blue;5: x ;", &[])
        .unwrap();
    sheet.add_rules(".a", "margin:0;color: ;", &[]).unwrap();
    sheet.add_rules(".b", "broken;color:red", &[]).unwrap();
    sheet.add_rules(".c", "", &[]).unwrap();
    assert_eq!(sheet.text(), ".a{0:x;margin:0;}");
}

#[test]
fn values_and_placeholders_are_found_as_elementor_finds_them() {
    assert_eq!(replace_values("a: b; c:; d:e", "V"), "a:V; c:; d:V");
    assert_eq!(replace_values("x::y;z", "V"), "x:V;z");
    let found = placeholders("{{A}} {{b.C}} {{.D}} {{E F}} {{G|H}} {{I}x}} {{J").unwrap();
    let names: Vec<_> = found.iter().map(|p| (p.control, p.name)).collect();
    assert_eq!(names, [(None, "A"), (Some("b"), "C"), (None, ".D")]);
    assert_eq!(found[1].start, 6);
    assert_eq!(found[1].end, 13);
    assert_eq!(
        placeholders("{{A || B}}").unwrap_err().0,
        "a placeholder with a fallback"
    );
    assert_eq!(placeholders("{{A").unwrap(), []);
    assert_eq!(
        device_rules("(tablet)(mobile){{WRAPPER}}"),
        ("{{WRAPPER}}", vec![("max", String::from("mobile"))])
    );
    assert_eq!(
        device_rules("(desktop+)(desktop) x"),
        (" x", vec![("min", String::from("desktop"))])
    );
    assert_eq!(device_rules("()x"), ("()x", Vec::new()));
    assert_eq!(device_rules("(x"), ("(x", Vec::new()));
    assert_eq!(
        sanitize("a</style>b</STYLE c</p>"),
        "a<\\/style>b<\\/STYLE c</p>"
    );
}

fn builder(globals: &Globals) -> Builder<'_> {
    Builder {
        sheet: Stylesheet::default(),
        fonts: Vec::new(),
        globals,
    }
}

#[test]
fn style_values_read_globals_and_dictionaries() {
    let globals = Globals::default_kit();
    let builder = builder(&globals);
    let values = value_of(
        r#"{"__globals__":{"c":"globals/colors?id=primary"},"c":"white","d":"left","e":[1],"f":2,"g":1.9,"h":true,"i":null,"z":"0"}"#,
    );
    let control = |name: &str| {
        value_of(&format!(
            r#"{{"name":"{name}","type":"color","selectors_dictionary":{{"left":"start","2":"two","1":"one","":"none"}}}}"#
        ))
    };
    assert_eq!(
        builder.style_value(&control("c"), &values).unwrap(),
        Some(Value::from("var( --e-global-color-primary )"))
    );
    assert_eq!(
        builder.style_value(&control("d"), &values).unwrap(),
        Some(Value::from("start"))
    );
    assert_eq!(
        builder.style_value(&control("e"), &values).unwrap_err().0,
        "an array looked up in a selectors dictionary"
    );
    assert_eq!(
        builder.style_value(&control("f"), &values).unwrap(),
        Some(Value::from("two"))
    );
    assert_eq!(
        builder.style_value(&control("g"), &values).unwrap(),
        Some(Value::from("one"))
    );
    assert_eq!(
        builder.style_value(&control("h"), &values).unwrap(),
        Some(Value::from("one"))
    );
    assert_eq!(
        builder.style_value(&control("i"), &values).unwrap(),
        Some(Value::from("none"))
    );
    assert_eq!(
        builder
            .style_value(&value_of(r#"{"name":"z"}"#), &values)
            .unwrap(),
        Some(Value::from("0"))
    );
    assert_eq!(
        builder
            .style_value(&value_of(r#"{"name":"i"}"#), &values)
            .unwrap(),
        None
    );
    let typography = value_of(
        r#"{"name":"t","type":"text","groupType":"typography","global":{"default":"globals/typography?id=text"}}"#,
    );
    assert_eq!(builder.global_default(&typography), None);
    assert_eq!(
        builder.global_default(&value_of(
            r#"{"type":"text","global":{"default":"globals/colors?id=text"}}"#
        )),
        None
    );
    assert_eq!(
        builder.global_default(&value_of(r#"{"type":"color"}"#)),
        None
    );
}

#[test]
fn placeholders_are_valued_by_their_control_s_type() {
    let globals = Globals::default_kit();
    let mut builder = builder(&globals);
    let controls = stack(
        r#"[{"name":"o","type":"select","responsive":{"max":"desktop"}},{"name":"o_tablet","type":"select","responsive":{"max":"tablet"}},
            {"name":"c","type":"color","global":{"default":"globals/colors?id=text"}},{"name":"f","type":"font"}]"#,
    );
    let values = value_of(r#"{"o":"desk","o_tablet":"tab","c":"","f":"Lato"}"#);
    let scope = Scope {
        stack: &controls,
        values: &values,
    };
    let place = |control: Option<&'static str>, name: &'static str| Placeholder {
        start: 0,
        end: 0,
        control,
        name,
    };
    let value = |builder: &mut Builder<'_>, control: &str, value: &str, found: Placeholder<'_>| {
        builder.placeholder(&value_of(control), &value_of(value), &scope, &found)
    };
    let tablet = r#"{"name":"x","type":"text","responsive":{"max":"tablet"}}"#;
    assert_eq!(
        value(&mut builder, tablet, "1", place(Some("o"), "VALUE")).unwrap(),
        "tab"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"text"}"#,
            "1",
            place(Some("o"), "VALUE")
        )
        .unwrap(),
        "desk"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"text"}"#,
            "1",
            place(Some("c"), "VALUE")
        )
        .unwrap(),
        "var( --e-global-color-text )"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"text"}"#,
            "1",
            place(Some("f"), "VALUE")
        )
        .unwrap(),
        "Lato"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"font"}"#,
            "\"Lato\"",
            place(None, "VALUE")
        )
        .unwrap(),
        "Lato"
    );
    assert_eq!(builder.fonts, ["Lato"]);
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"text","default":"d"}"#,
            "\"v\"",
            place(None, "DEFAULT")
        )
        .unwrap(),
        "d"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"text"}"#,
            "0",
            place(None, "VALUE")
        )
        .unwrap(),
        "0"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"text"}"#,
            "\"0\"",
            place(None, "VALUE")
        )
        .unwrap(),
        "0"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"slider"}"#,
            r#"{"unit":"custom"}"#,
            place(None, "UNIT")
        )
        .unwrap(),
        "__EMPTY__"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"url"}"#,
            r#"{"unit":"custom"}"#,
            place(None, "UNIT")
        )
        .unwrap(),
        "custom"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"slider"}"#,
            "5",
            place(None, "SIZE")
        )
        .unwrap(),
        ""
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"slider"}"#,
            "\"5\"",
            place(None, "SIZE")
        )
        .unwrap_err()
        .0,
        "an offset read from a string value"
    );
    let media = value(
        &mut builder,
        r#"{"type":"media"}"#,
        r#"{"url":"u","id":4}"#,
        place(None, "URL"),
    );
    assert_eq!(
        media.unwrap_err().0,
        "a background image from the media library"
    );
    assert_eq!(
        value(
            &mut builder,
            r#"{"type":"media"}"#,
            r#"{"url":"u","id":""}"#,
            place(None, "URL")
        )
        .unwrap(),
        "u"
    );
    for (default, given, answer) in [
        ("7", "\"x\"", "7"),
        ("\"\"", "\"x\"", ""),
        ("7", "\"\"", ""),
        ("7", "\"2\"", "2"),
        ("7", "null", ""),
    ] {
        let control = format!(r#"{{"type":"number","default":{default}}}"#);
        assert_eq!(
            value(&mut builder, &control, given, place(None, "VALUE")).unwrap(),
            answer,
            "{default} {given}"
        );
    }
}

#[test]
fn control_rules_follow_globals_units_and_failures() {
    let globals = Globals::default_kit();
    let mut builder = builder(&globals);
    let controls = stack(r#"[{"name":"o","type":"select"}]"#);
    let values = value_of(
        r#"{"s":{"unit":"custom","size":"3"},"t":"x","u":"y","__globals__":{"g":"globals/colors?id=none"}}"#,
    );
    let scope = Scope {
        stack: &controls,
        values: &values,
    };
    let wrapper = [("{{WRAPPER}}", ".w")];
    let rules = |builder: &mut Builder<'_>, control: &str, own: bool| {
        builder.control_rules(&value_of(control), &scope, &values, &wrapper, own)
    };
    rules(
        &mut builder,
        r#"{"name":"t","type":"text","selectors":{"{{WRAPPER}}":"a:{{VALUE}}"}}"#,
        false,
    )
    .unwrap();
    rules(&mut builder, r#"{"name":"s","type":"slider","selectors":{"{{WRAPPER}} s":"b:{{SIZE}}"},"unit_selectors_dictionary":{"custom":"c:{{SIZE}}x"}}"#, true).unwrap();
    let error = rules(
        &mut builder,
        r#"{"name":"t","type":"text","selectors":{"x":"y"},"unit_selectors_dictionary":{"custom":"z"}}"#,
        true,
    );
    assert_eq!(error.unwrap_err().0, "a unit read from a value without one");
    rules(&mut builder, r#"{"name":"t","type":"text","selectors":{"{{WRAPPER}} e":"e:{{missing.VALUE}}{{VALUE}}"}}"#, true).unwrap();
    rules(&mut builder, r#"{"name":"u","type":"text","selectors":{"{{WRAPPER}} f":"f:{{VALUE}}","{{WRAPPER}} g":"g:{{o.VALUE}}","{{WRAPPER}} h":"h:1"}}"#, true).unwrap();
    rules(
        &mut builder,
        r#"{"name":"g","type":"color","selectors":{"{{WRAPPER}} i":"i:{{VALUE}}"}}"#,
        true,
    )
    .unwrap();
    assert_eq!(builder.sheet.text(), ".w s{c:3x;}.w e{e:x;}.w f{f:y;}");
}

#[test]
fn an_element_s_refusal_stops_the_file() {
    let globals = Globals::default_kit();
    let site = crate::tests::site(5, &globals);
    let data = value_of(
        r#"[{"id":"a","elType":"container","settings":{"background_background":"classic","background_image":{"url":"u","id":7}}}]"#,
    );
    let nodes = crate::elements::tree(&data).unwrap();
    assert_eq!(
        post_css(&site, &nodes).unwrap_err().0,
        "a background image from the media library"
    );
    let data = value_of(
        r#"[{"id":"a","elType":"container","elements":[{"id":"b","elType":"container","settings":{"background_background":"classic","background_image":{"url":"u","id":7}}}]}]"#,
    );
    let nodes = crate::elements::tree(&data).unwrap();
    assert!(post_css(&site, &nodes).is_err());
    let data = value_of(
        r#"[{"id":"a","elType":"widget","widgetType":"heading","settings":{"align":["x"]}}]"#,
    );
    let nodes = crate::elements::tree(&data).unwrap();
    assert!(post_css(&site, &nodes).is_err());
}

#[test]
fn failures_inside_a_control_s_rules_stop_it() {
    assert_eq!(hash_query("x"), Vec::new());
    let globals = Globals::default_kit();
    let mut builder = builder(&globals);
    let controls = stack(
        r#"[{"name":"q","type":"select","responsive":{"max":"desktop"}},
            {"name":"d","type":"select","selectors_dictionary":{"a":"b"}},
            {"name":"k","type":"text","conditions":{"terms":[{"name":"q","operator":"in","value":["x"]}]},"selectors":{"x":"y:1"}}]"#,
    );
    let values = value_of(r#"{"q":"desk","d":["a"],"t":"v"}"#);
    let scope = Scope {
        stack: &controls,
        values: &values,
    };
    let found = Placeholder {
        start: 0,
        end: 0,
        control: Some("q"),
        name: "VALUE",
    };
    let tablet = value_of(r#"{"name":"x","type":"text","responsive":{"max":"tablet"}}"#);
    assert_eq!(
        builder
            .placeholder(&tablet, &Value::Null, &scope, &found)
            .unwrap(),
        "desk"
    );
    let found = Placeholder {
        start: 0,
        end: 0,
        control: Some("d"),
        name: "VALUE",
    };
    assert!(
        builder
            .placeholder(&tablet, &Value::Null, &scope, &found)
            .is_err()
    );
    let wrapper = [("{{WRAPPER}}", ".w")];
    for (control, reason) in [
        (
            r#"{"name":"t","type":"text","selectors":{"x":"a:{{A || B}}"}}"#,
            "a placeholder with a fallback",
        ),
        (
            r#"{"name":"t","type":"text","selectors":{"(laptop)x":"a:{{VALUE}}"}}"#,
            "a media query of a breakpoint not in the default ones",
        ),
    ] {
        let error = builder
            .control_rules(&value_of(control), &scope, &values, &wrapper, true)
            .unwrap_err();
        assert_eq!(error.0, reason);
    }
    let data = value_of(r#"[{"id":"n","elType":"container"}]"#);
    let nodes = crate::elements::tree(&data).unwrap();
    let node = &nodes[0];
    assert_eq!(
        builder.own_rules(node, &scope, 5).unwrap_err().0,
        "the condition operator in"
    );
}

#[test]
fn each_global_and_device_control_is_the_one_named() {
    let globals = Globals::default_kit();
    let accent = globals.value("globals/typography?id=accent").unwrap();
    assert_eq!(accent.get("typography_font_weight"), &Value::from("500"));
    let mut builder = builder(&globals);
    let controls = stack(
        r#"[{"name":"q","type":"select"},{"name":"q_tablet","type":"select"},
            {"name":"a","type":"text","global":{"active":true}},
            {"name":"b","type":"text","condition":{"a":"global"},"selectors":{"x":"b:1"}}]"#,
    );
    let values = value_of(r#"{"q":"desk","q_tablet":"tab","a":"","b":"v"}"#);
    let scope = Scope {
        stack: &controls,
        values: &values,
    };
    let found = Placeholder {
        start: 0,
        end: 0,
        control: Some("q"),
        name: "VALUE",
    };
    let tablet = value_of(r#"{"name":"x","type":"text","responsive":{"max":"tablet"}}"#);
    assert_eq!(
        builder
            .placeholder(&tablet, &Value::Null, &scope, &found)
            .unwrap(),
        "desk"
    );
    let data = value_of(r#"[{"id":"n","elType":"container"}]"#);
    let nodes = crate::elements::tree(&data).unwrap();
    builder.own_rules(&nodes[0], &scope, 5).unwrap();
    assert_eq!(builder.sheet.text(), "");
}

#[test]
fn a_repeater_s_items_write_their_rules_under_their_class_and_stop_at_a_failure() {
    let globals = Globals::default_kit();
    let mut builder = builder(&globals);
    let controls = stack(
        r#"[{"name":"r","type":"repeater","fields":[{"name":"c","type":"color","selectors":{"{{WRAPPER}} {{CURRENT_ITEM}}":"color:{{VALUE}}"}}]},
            {"name":"o","type":"repeater","fields":[{"name":"f","type":"text","selectors":{"x":"a:{{A || B}}"}}]}]"#,
    );
    let values = value_of(r#"{"r":[{"_id":"i1","c":"red"},{"c":""}],"o":[]}"#);
    let scope = Scope {
        stack: &controls,
        values: &values,
    };
    builder
        .stack_rules(&scope, &[("{{WRAPPER}}", ".w")])
        .unwrap();
    assert_eq!(
        builder.sheet.text(),
        ".w .elementor-repeater-item-i1{color:red;}"
    );
    let values = value_of(r#"{"r":[],"o":[{"f":"v"}]}"#);
    let scope = Scope {
        stack: &controls,
        values: &values,
    };
    assert_eq!(
        builder.stack_rules(&scope, &[]).unwrap_err().0,
        "a placeholder with a fallback"
    );
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json;

pub(crate) fn stack(controls: &str) -> Stack {
    Stack::new(
        json::decode(controls)
            .unwrap()
            .entries()
            .iter()
            .map(|(_, c)| c.clone())
            .collect(),
    )
}

fn value_of(text: &str) -> Value {
    json::decode(text).unwrap()
}

#[test]
fn arrays_merge_as_php_merges_them() {
    let merged = array_merge(
        &value_of(r#"{"a":1,"0":"x","b":2}"#),
        &value_of(r#"{"b":3,"5":"y","c":4}"#),
    );
    assert_eq!(
        json::encode(&merged).unwrap(),
        r#"{"a":1,"0":"x","b":3,"1":"y","c":4}"#
    );
    assert_eq!(multiple("slider"), (true, true));
    assert_eq!(multiple("url"), (true, false));
    assert_eq!(multiple("text"), (false, false));
}

#[test]
fn values_fill_in_as_get_value_gives_them() {
    let controls = stack(
        r#"[{"name":"s","type":"slider","default":{"unit":"px","size":5,"sizes":[]}},
            {"name":"g","type":"gaps","default":{"column":"","row":"","isLinked":true,"unit":"px"}},
            {"name":"h","type":"gaps","default":{"column":"1","row":"1","unit":"px"}},
            {"name":"n","type":"number","default":3},{"name":"m","type":"number","default":""},
            {"name":"t","type":"text","default":"d"}]"#,
    );
    let saved = value_of(
        r#"{"x":1,"s":{"size":7},"g":{"size":2.5,"column":""},"h":{"size":""},"n":"a","m":"b","t":null}"#,
    );
    let settings = init(&controls, &saved).unwrap();
    assert_eq!(
        json::encode(&settings).unwrap(),
        r#"{"x":1,"s":{"unit":"px","size":7,"sizes":[]},"g":{"column":"2.5","row":"2.5","isLinked":true,"unit":"px","size":2.5},"h":{"column":"1","row":"1","unit":"px","size":""},"n":3,"m":"","t":"d"}"#
    );
    let given = value_of(r#"{"s":"5px","n":"","g":{"size":2,"column":"5"}}"#);
    let settings = init(&controls, &given).unwrap();
    assert_eq!(settings.get("s").get("size"), &Value::Int(5));
    assert_eq!(settings.get("n"), &Value::from(""));
    assert_eq!(settings.get("g").get("column"), &Value::from("5"));
    assert_eq!(
        init(&controls, &value_of(r#"{"n":"4.5"}"#))
            .unwrap()
            .get("n"),
        &Value::from("4.5")
    );
}

#[test]
fn controls_show_and_hide_as_php_finds_them() {
    let root = env!("CARGO_MANIFEST_DIR");
    let input =
        value_of(&std::fs::read_to_string(format!("{root}/reference/visible.json")).unwrap());
    let answers = std::fs::read_to_string(format!("{root}/tests/golden/visible.txt")).unwrap();
    let controls = Stack::new(
        input
            .get("controls")
            .entries()
            .iter()
            .map(|(_, c)| c.clone())
            .collect(),
    );
    let cases = input.get("cases").entries();
    assert_eq!(cases.len(), answers.lines().count());
    for ((_, case), answer) in cases.iter().zip(answers.lines()) {
        let found = visible(case.get("control"), case.get("values"), &controls).unwrap();
        assert_eq!(found.to_string(), answer, "{}", json::encode(case).unwrap());
    }
}

#[test]
fn conditions_the_port_does_not_read_are_refused() {
    let controls = stack("[]");
    let check = |conditions: &str| {
        let mut control = value_of(r#"{"name":"c","type":"text","condition":{"a":"x"}}"#);
        control.set("conditions", value_of(conditions));
        visible(&control, &value_of(r#"{"a":"x"}"#), &controls)
            .unwrap_err()
            .0
    };
    assert_eq!(
        check(r#"{"terms":[{"name":"a","operator":"in","value":["x"]}]}"#),
        "the condition operator in"
    );
    assert_eq!(
        check(r#"{"terms":[{"name":"a[top]","value":""}]}"#),
        "a condition reads an offset of a string"
    );
    let nested = r#"{"terms":[{"terms":[{"name":"a","operator":"<","value":1}]}]}"#;
    assert_eq!(check(nested), "the condition operator <");
}

#[test]
fn hidden_settings_are_nulled_and_front_end_ones_kept() {
    let controls = stack(
        r#"[{"name":"a","type":"text","default":"","frontend_available":true},
            {"name":"b","type":"text","default":"","condition":{"a":"on"},"frontend_available":true},
            {"name":"c","type":"text","default":""},{"name":"d","type":"text","frontend_available":true}]"#,
    );
    let display = active(
        &value_of(r#"{"x":1,"a":"off","b":"y","c":"z","d":""}"#),
        &controls,
    )
    .unwrap();
    assert_eq!(
        json::encode(&display).unwrap(),
        r#"{"x":1,"a":"off","b":null,"c":"z","d":""}"#
    );
    assert_eq!(
        json::encode(&frontend(&display, &controls)).unwrap(),
        r#"{"a":"off"}"#
    );
    let mut control = value_of(r#"{"name":"b","type":"text"}"#);
    control.set(
        "conditions",
        value_of(r#"{"terms":[{"name":"a","operator":"in","value":"x"}]}"#),
    );
    let broken = Stack::new(alloc::vec![control]);
    assert!(active(&value_of(r#"{"b":1}"#), &broken).is_err());
    assert_eq!(
        device_suffix(&value_of(r#"{"responsive":{"min":"tablet"}}"#)),
        "_tablet"
    );
    assert_eq!(
        device_suffix(&value_of(
            r#"{"responsive":{"max":"desktop","min":"tablet"}}"#
        )),
        ""
    );
    assert_eq!(device_suffix(&value_of("{}")), "");
}

#[test]
fn repeater_items_fill_in_and_hide_as_their_fields_say() {
    let controls = stack(
        r#"[{"name":"r","type":"repeater","default":[],"fields":[
            {"name":"t","type":"text","default":"d"},
            {"name":"u","type":"text","default":"","condition":{"t":"on"}},
            {"name":"n","type":"repeater","default":[],"fields":[{"name":"m","type":"text","default":"e"}]}]}]"#,
    );
    let (raw, display) = for_display(
        &controls,
        &value_of(r#"{"r":[{"u":"x"},{"t":"on","u":"y","n":[{}]}]}"#),
    )
    .unwrap();
    assert_eq!(
        json::encode(&raw).unwrap(),
        r#"{"r":[{"u":"x","t":"d","n":[]},{"t":"on","u":"y","n":[{"m":"e"}]}]}"#
    );
    assert_eq!(
        json::encode(&display).unwrap(),
        r#"{"r":[{"u":null,"t":"d","n":[]},{"t":"on","u":"y","n":[{"m":"e"}]}]}"#
    );
    // An empty repeater shows as saved; items inside items are refused as at the top.
    let (_, display) = for_display(&controls, &value_of(r#"{"r":""}"#)).unwrap();
    assert_eq!(display.get("r"), &Value::from(""));
    for (saved, reason) in [
        (r#"{"r":"x"}"#, "a repeater that is not an array"),
        (r#"{"r":[1]}"#, "a repeater item that is not an array"),
        (r#"{"r":[{"__dynamic__":{"t":"x"}}]}"#, "dynamic tags"),
        (
            r#"{"r":[{"n":[2]}]}"#,
            "a repeater item that is not an array",
        ),
    ] {
        assert_eq!(
            for_display(&controls, &value_of(saved)).unwrap_err().0,
            reason,
            "{saved}"
        );
    }
    let mut field = value_of(r#"{"name":"b","type":"text","default":""}"#);
    field.set(
        "conditions",
        value_of(r#"{"terms":[{"name":"b","operator":"in","value":"x"}]}"#),
    );
    let mut repeater = value_of(r#"{"name":"r","type":"repeater","default":[{}]}"#);
    repeater.set("fields", Value::Arr(alloc::vec![(Key::Int(0), field)]));
    let broken = Stack::new(alloc::vec![repeater]);
    assert_eq!(
        for_display(&broken, &value_of("{}")).unwrap_err().0,
        "the condition operator in"
    );
}

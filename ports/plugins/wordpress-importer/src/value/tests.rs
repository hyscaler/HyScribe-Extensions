// SPDX-License-Identifier: AGPL-3.0-or-later

//! Meta values against the importer's own `maybe_unserialize()`.

use super::*;
use crate::php::tests::cases;

#[test]
fn is_serialized_answers_as_core_does() {
    for (input, php) in cases("serialized") {
        assert_eq!(is_serialized(&input), php[0] == "1", "{input:?}");
    }
}

#[test]
fn meta_values_read_as_the_importer_reads_them() {
    for (input, php) in cases("meta") {
        let value = maybe_unserialize(&input).unwrap();
        assert_eq!(value.serialize(), php[0], "{input:?}");
        assert_eq!(value.slashed().serialize(), php[1], "{input:?}");
        assert_eq!(value.int().to_string(), php[2], "{input:?}");
        assert_eq!(if value.truthy() { "1" } else { "0" }, php[3], "{input:?}");
    }
}

#[test]
fn references_custom_serialization_and_deep_nesting_are_refused() {
    for input in [
        "a:2:{i:0;s:1:\"a\";i:1;R:2;}",
        "a:1:{i:0;r:1;}",
        "a:1:{i:0;C:3:\"Foo\":0:{}}",
        "E:7:\"Foo:Bar\";",
        "a:1:{i:0;S:1:\"\\61\";}",
        "a:1:{S:1:\"\\61\";i:1;}",
    ] {
        assert_eq!(maybe_unserialize(input), Err(Unsupported), "{input}");
    }
    // Core's is_serialized() has no `C` token: the value stays a string.
    let custom = "C:3:\"Foo\":0:{}";
    assert_eq!(maybe_unserialize(custom), Ok(Value::Str(custom.into())));
    let deep = format!(
        "{}{}",
        "a:1:{i:0;".repeat(MAX_DEPTH + 1),
        "}".repeat(MAX_DEPTH + 1)
    );
    assert_eq!(maybe_unserialize(&deep), Err(Unsupported));
    let deep = format!(
        "{}N;{}",
        "a:1:{i:0;".repeat(MAX_DEPTH),
        "}".repeat(MAX_DEPTH)
    );
    assert!(maybe_unserialize(&deep).is_ok());
    let wide = format!(
        "a:100:{{{}}}",
        (0..100)
            .map(|i| format!("i:{i};a:0:{{}}"))
            .collect::<String>()
    );
    assert!(
        maybe_unserialize(&wide).is_ok(),
        "siblings stay one level deep"
    );
}

#[test]
fn floats_serialize_as_php_does() {
    for (float, text) in [
        (0.5, "0.5"),
        (-2.5, "-2.5"),
        (1e-4, "0.0001"),
        (1.25e-5, "1.25E-5"),
    ] {
        assert_eq!(float_text(float), text);
    }
}

fn float_text(f: f64) -> String {
    Value::Float(f)
        .serialize()
        .trim_start_matches("d:")
        .trim_end_matches(';')
        .to_string()
}

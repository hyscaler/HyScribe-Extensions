// SPDX-License-Identifier: AGPL-3.0-or-later

use serde_json::{Value as Json, json};

use super::*;
use crate::tests::unhex;

/// PHP's scans, `reference/scan-golden.php`: the input in hex, then the
/// form-tags as JSON.
const GOLDEN: &str = include_str!("../../tests/golden/scan.tsv");

fn as_json(tag: &FormTag) -> Json {
    let pipes = tag.pipes.as_ref().map(|pipes| {
        let pairs: Vec<Json> = pipes.iter().map(|(b, a)| json!([b, a])).collect();
        Json::Array(pairs)
    });
    json!({
        "type": tag.kind, "basetype": tag.basetype, "raw_name": tag.raw_name,
        "name": tag.name, "options": tag.options, "raw_values": tag.raw_values,
        "values": tag.values, "pipes": pipes, "labels": tag.labels,
        "attr": tag.attr, "content": tag.content,
    })
}

#[test]
fn scans_as_php_does() {
    let mut failures = Vec::new();
    for line in GOLDEN.lines() {
        let (input, expected) = line.split_once('\t').unwrap();
        let input = unhex(input);
        let expected: Json = serde_json::from_str(expected).unwrap();
        let got = Json::Array(scan(&input).iter().map(as_json).collect());
        if got != expected {
            failures.push(format!("{input:?}\n  PHP:  {expected}\n  port: {got}"));
        }
    }
    assert!(GOLDEN.lines().count() > 450);
    assert!(failures.is_empty(), "{}", failures.join("\n"));
}

#[test]
fn pieces_keep_the_text_around_form_tags() {
    let found = pieces("a [[text x]] [text y] [text 1] [[email z]");
    let texts = [
        (0, "a "),
        (1, "[text x]"),
        (2, " "),
        (4, " "),
        (5, "[text 1]"),
        (6, " "),
    ];
    for (at, text) in texts {
        assert_eq!(found[at], Piece::Text(text));
    }
    assert!(matches!(&found[3], Piece::Tag { before: "", after: "", tag } if tag.name == "y"));
    assert!(matches!(
        &found[7],
        Piece::Tag {
            before: "[",
            after: "",
            ..
        }
    ));
    assert_eq!(found.len(), 8);
    let stripe = pieces("[stripe a][stripe b]");
    assert_eq!(stripe[1], Piece::Text("[stripe b]"));
}

fn tag(options: &[&str]) -> FormTag {
    FormTag {
        options: options.iter().map(|o| String::from(*o)).collect(),
        ..FormTag::default()
    }
}

#[test]
fn options_read_as_php_reads_them() {
    let t = tag(&[
        "Size:12",
        "id:a_b-1",
        "id:bad!",
        "tabindex:-3",
        "min:-.5",
        "max:1.",
        "step:.25",
    ]);
    assert_eq!(t.get_option("size", Pattern::Int).as_deref(), Some("12"));
    assert_eq!(t.get_option("id", Pattern::Id).as_deref(), Some("a_b-1"));
    assert_eq!(t.get_options("id", Pattern::Any), ["a_b-1", "bad!"]);
    assert_eq!(
        t.get_option("tabindex", Pattern::SignedInt).as_deref(),
        Some("-3")
    );
    assert_eq!(t.get_option("tabindex", Pattern::Int), None);
    assert_eq!(
        t.get_option("min", Pattern::SignedNum).as_deref(),
        Some("-.5")
    );
    assert_eq!(t.get_option("min", Pattern::Num), None);
    assert_eq!(t.get_option("max", Pattern::Num), None);
    assert_eq!(t.get_option("step", Pattern::Num).as_deref(), Some(".25"));
    assert!(t.has_option("SIZE") && t.has_option("id") && !t.has_option("siz"));
    assert!(!tag(&["size:"]).has_option("size") && tag(&["size"]).has_option("size"));
    assert_eq!(tag(&["é"]).get_option("x", Pattern::Any), None);
    assert_eq!(tag(&["id:bad!"]).get_option("id", Pattern::Id), None);
    assert_eq!(tag(&["autocomplete:a_b"]).get_autocomplete_option(), None);
    assert_eq!(tag(&["ax/5", "1xb/6"]).get_maxlength_option(None), None);
}

#[test]
fn sizes_and_lengths_read_their_short_forms() {
    let t = tag(&["size:0", "30/", "40x5/200"]);
    assert_eq!(t.get_size_option(Some("40")).as_deref(), Some("30"));
    assert_eq!(t.get_maxlength_option(None).as_deref(), Some("200"));
    assert_eq!(t.get_cols_option("40"), "40");
    assert_eq!(t.get_rows_option("10"), "5");
    let t = tag(&["x7", "/9", "1/2/3", "1xx2/3", "1x2x3"]);
    assert_eq!(t.get_size_option(Some("40")).as_deref(), Some("40"));
    assert_eq!(t.get_maxlength_option(Some("400")).as_deref(), Some("9"));
    assert_eq!(t.get_cols_option("40"), "40");
    assert_eq!(t.get_rows_option("10"), "7");
    let t = tag(&["cols:3", "rows:4", "maxlength:05", "minlength:40"]);
    assert_eq!(
        (t.get_cols_option("1"), t.get_rows_option("1")),
        ("3".into(), "4".into())
    );
    assert_eq!(t.lengths(Some("400")), (None, None));
    let t = tag(&["minlength:4"]);
    assert_eq!(
        t.lengths(Some("400")),
        (Some("400".into()), Some("4".into()))
    );
    assert_eq!(
        tag(&["/0", "minlength:4"]).lengths(None),
        (Some("0".into()), Some("4".into()))
    );
    assert_eq!(
        tag(&["maxlength:400", "minlength:4"])
            .lengths(None)
            .0
            .as_deref(),
        Some("400")
    );
    assert_eq!(tag(&["cols:5x"]).get_cols_option("1"), "1");
}

#[test]
fn classes_and_autocomplete_read_as_php_reads_them() {
    let t = tag(&["class:a%41b", "class:0", "class:x", "class:"]);
    assert_eq!(
        t.get_class_option("x wpcf7 ").as_deref(),
        Some("x wpcf7 ab")
    );
    assert_eq!(tag(&[]).get_class_option(""), None);
    let t = tag(&[
        "autocomplete:Name|given-name",
        "autocomplete:bad_one",
        "autocomplete:a-1|-b|a-",
    ]);
    assert_eq!(
        t.get_autocomplete_option().as_deref(),
        Some("name given-name a-1")
    );
    assert_eq!(
        tag(&["autocomplete:on|x"])
            .get_autocomplete_option()
            .as_deref(),
        Some("on")
    );
    let both = tag(&["autocomplete:on", "autocomplete:off"]);
    assert_eq!(both.get_autocomplete_option().as_deref(), Some("off"));
    assert_eq!(tag(&["autocomplete:9"]).get_autocomplete_option(), None);
    assert!(
        FormTag {
            kind: "text*".into(),
            ..FormTag::default()
        }
        .is_required()
    );
}

#[test]
fn a_closing_slash_needs_space_before_it() {
    let names: Vec<String> = scan("[text a /][email b]x [text c/]")
        .into_iter()
        .map(|t| t.name)
        .collect();
    assert_eq!(names, ["a", "b"]);
    assert_eq!(pieces("[text a /]x").last(), Some(&Piece::Text("x")));
}

#[test]
fn runs_of_breaking_spaces_become_one() {
    let tag = scan("[select s \"a\u{a0}\u{200b}\u{a0}b\"]").remove(0);
    assert_eq!(tag.values, ["a b"]);
}

#[test]
fn line_breaks_end_lines_only() {
    assert_eq!(strip_line_breaks("a<br />\nb<br>\nc<br\n/>"), "a\nb\nc");
    assert_eq!(
        strip_line_breaks("a<br />b <brx> <br"),
        "a<br />b <brx> <br"
    );
}

/// The types of the test add-on of `reference/oracle.php`, and the
/// features `tag_type_supports()` answers for them, `reference/addon-golden.php`.
const ADDON: &str = include_str!("../../tests/golden/addon.tsv");

#[test]
fn added_types_have_the_features_php_registers() {
    let added = Added::of(&crate::json::Json::parse(crate::rest::tests::ADDED_TYPES).unwrap());
    let lines: Vec<Vec<&str>> = ADDON
        .lines()
        .filter_map(|line| line.strip_prefix("type\t"))
        .map(|line| line.split('\t').collect())
        .collect();
    let names: Vec<&str> = lines.iter().map(|f| f[0]).collect();
    assert_eq!(added.kinds()[TYPES.len()..], names);
    let features = [
        ("name-attr", Feature::NameAttr),
        ("singular", Feature::Singular),
        ("selectable-values", Feature::SelectableValues),
        ("multiple-controls-container", Feature::MultipleControls),
        ("zero-controls-container", Feature::ZeroControls),
        ("not-for-mail", Feature::NotForMail),
        ("do-not-store", Feature::DoNotStore),
        ("file-uploading", Feature::FileUploading),
    ];
    for f in &lines {
        let php: Vec<&str> = f[1].split(',').collect();
        for (name, feature) in features {
            assert_eq!(
                supported(f[0], feature, &added),
                php.contains(&name),
                "{f:?} {name}"
            );
        }
        let block = php.contains(&"display-block") || php.contains(&"display-hidden");
        assert_eq!(supported(f[0], Feature::Block, &added), block, "{f:?}");
    }
    assert!(
        !supported("text", Feature::Singular, &added),
        "Contact Form 7's own"
    );
}

#[test]
fn added_types_are_asked_for_once_and_kept_within_their_room() {
    use hyscribe_sdk::Value;
    use hyscribe_sdk::test::Host;
    let host = Host::<crate::ContactForm7>::new();
    let asked = std::rc::Rc::new(std::cell::Cell::new(0));
    let counting = asked.clone();
    let answer = std::rc::Rc::new(std::cell::RefCell::new(Value::Json(
        r#"{"wide":true}"#.into(),
    )));
    let given = answer.clone();
    host.add("hyscribe_wpcf7_form_tag_types", 10, move |args| {
        assert_eq!(args, [Value::Json("{}".into())]);
        counting.set(counting.get() + 1);
        given.borrow().clone()
    });
    forget_added();
    assert!(supports("wide", Feature::NameAttr));
    assert_eq!(scan("[wide w]")[0].name, "w");
    assert_eq!(asked.get(), 1);
    for kept in [
        Value::Text("x".into()),
        Value::Json("nope".into()),
        Value::Json("[1]".into()),
    ] {
        *answer.borrow_mut() = kept;
        forget_added();
        assert_eq!(Added::request(), Added::default());
    }
    let many: Vec<String> = (0..100).map(|n| format!("\"t{n}\":true")).collect();
    *answer.borrow_mut() = Value::Json(format!("{{{}}}", many.join(",")));
    forget_added();
    assert_eq!(Added::request().0.len(), MOST_ADDED);
    let long = "l".repeat(1000);
    let wide: Vec<String> = (0..9).map(|n| format!("\"{long}{n}\":true")).collect();
    *answer.borrow_mut() = Value::Json(format!("{{{}}}", wide.join(",")));
    forget_added();
    let kept = Added::request();
    assert_eq!(kept.0.len(), 4, "what fits in the room");
    assert!(
        kept.0
            .iter()
            .all(|(name, bits)| name.len() == 1001 && *bits == 1)
    );
    assert_eq!(Added::decode("not kept"), None);
    let odd = Added::decode("+\nno tab\nx\tnot bits\ny\t3").unwrap();
    assert_eq!(odd, Added(vec![("y".into(), 3)]));
    forget_added();
}

#[test]
fn type_names_are_sanitized_as_php_sanitizes_them() {
    for (given, sanitized) in [
        ("Golden Odd!", "golden_odd"),
        ("a--b**", "a_b**"),
        ("é-x", "_x"),
        ("__", ""),
        ("A_B", "a_b"),
    ] {
        assert_eq!(sanitize_tag_type(given), sanitized, "{given}");
    }
    let added = Added::of(
        &crate::json::Json::parse(r#"{"__":true,"x":1,"y":{"name-attr":"0","bogus":true}}"#)
            .unwrap(),
    );
    assert_eq!(added, Added(vec![("x".into(), 0), ("y".into(), 0)]));
    let given = r#"{"z":{"multiple-controls-container":true,"zero-controls-container":1,"do-not-store":"1","file-uploading":true,"display-hidden":true}}"#;
    let added = Added::of(&crate::json::Json::parse(given).unwrap());
    for feature in [
        Feature::MultipleControls,
        Feature::ZeroControls,
        Feature::DoNotStore,
        Feature::FileUploading,
        Feature::Block,
    ] {
        assert!(supported("z", feature, &added), "{feature:?}");
    }
    assert!(!supported("z", Feature::NameAttr, &added));
}

#[test]
fn the_services_types_take_the_place_of_another_extension_s() {
    let mut added = Added(Vec::from([("recaptcha".into(), 0), ("other".into(), 0)]));
    let keys = crate::services::Keys::default();
    let services = crate::services::Services {
        recaptcha: Some(keys.clone()),
        turnstile: Some(keys),
        ..Default::default()
    };
    added.serve(&services);
    let served = [
        ("recaptcha".into(), Feature::Block.bit()),
        ("other".into(), 0),
        ("turnstile".into(), Feature::Singular.bit()),
    ];
    assert_eq!(added.0, served);
}

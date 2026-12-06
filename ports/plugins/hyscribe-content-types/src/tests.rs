// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against what PHP answered (`tests/golden/`), and its edges.

use alloc::string::String;
use alloc::vec::Vec;

use crate::json::{ARGUMENTS, EXPORT, Json, encode, parse};
use crate::php;
use crate::register::{post_type_call, taxonomy_call};

const STRINGS_CASES: &str = include_str!("../tests/cases/strings.tsv");
const STRINGS: &str = include_str!("../tests/golden/strings.tsv");

fn unhex(text: &str) -> String {
    let digit = |b: u8| char::from(b).to_digit(16).unwrap();
    let bytes: Vec<u8> = text
        .as_bytes()
        .chunks(2)
        .map(|pair| u8::try_from(digit(pair[0]) * 16 + digit(pair[1])).unwrap())
        .collect();
    String::from_utf8(bytes).unwrap()
}

#[test]
fn string_functions_match_php() {
    assert_eq!(STRINGS_CASES.lines().count(), STRINGS.lines().count());
    for (case, line) in STRINGS_CASES.lines().zip(STRINGS.lines()) {
        let cols: Vec<String> = line.split('\t').map(unhex).collect();
        let s = unhex(case);
        assert_eq!(cols[0], s);
        let special = php::special_chars(&s);
        let checks = [
            ("special_chars", special.clone(), &cols[1]),
            (
                "sanitize_text_field",
                php::sanitize_text_field(&special),
                &cols[2],
            ),
            (
                "htmlspecialchars_decode",
                php::htmlspecialchars_decode(&s),
                &cols[3],
            ),
            ("htmlspecialchars", php::htmlspecialchars(&s), &cols[4]),
            ("html_entity_decode", php::html_entity_decode(&s), &cols[5]),
            ("ucwords", php::ucwords(&s.replace('_', " ")), &cols[6]),
            ("strtolower", php::strtolower(&s), &cols[7]),
            ("stripslashes", php::stripslashes(&s), &cols[8]),
            ("addslashes", php::addslashes(&s), &cols[9]),
            ("int", php::int_of(&s).to_string(), &cols[10]),
            ("trim", php::trim(&s).into(), &cols[11]),
            (
                "json",
                encode(&Json::Str(s.clone()), EXPORT).unwrap(),
                &cols[12],
            ),
            (
                "json plain",
                encode(&Json::Str(s.clone()), ARGUMENTS).unwrap(),
                &cols[13],
            ),
        ];
        for (what, got, want) in checks {
            assert_eq!(&got, want, "{what} of {s:?}");
        }
    }
}

const BASE: &str = include_str!("../tests/cases/base.json");
const REGISTER_CASES: &str = include_str!("../tests/cases/register-cases.tsv");
const REGISTER: &str = include_str!("../tests/golden/register.tsv");

/// An entry of the cases file with its base filled in.
fn expand(value: Json, base: &Json) -> Json {
    let Json::Map(mut fields) = value else {
        return value;
    };
    let Some(Json::Str(which)) = fields
        .iter()
        .find(|(k, _)| k == "@base")
        .map(|(_, v)| v.clone())
    else {
        return Json::Map(fields);
    };
    let Json::Map(mut entry) = base.get(&which).clone() else {
        unreachable!()
    };
    for (key, new) in fields.drain(..) {
        match (key.as_str(), new) {
            ("@set", Json::Map(set)) => {
                for (k, v) in set {
                    Json::set(&mut entry, &k, v);
                }
            }
            ("@remove", Json::List(gone)) => {
                for k in gone {
                    let Json::Str(k) = k else { unreachable!() };
                    entry.retain(|(have, _)| *have != k);
                }
            }
            _ => {}
        }
    }
    Json::Map(entry)
}

fn sha256_hex(text: &str) -> String {
    use core::fmt::Write;
    let mut out = String::new();
    for byte in sha256(text.as_bytes()) {
        write!(out, "{byte:02x}").unwrap();
    }
    out
}

/// SHA-256, for comparing against the goldens' digests.
fn sha256(data: &[u8]) -> [u8; 32] {
    const K: [u32; 64] = [
        0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4,
        0xab1c5ed5, 0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe,
        0x9bdc06a7, 0xc19bf174, 0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f,
        0x4a7484aa, 0x5cb0a9dc, 0x76f988da, 0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7,
        0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967, 0x27b70a85, 0x2e1b2138, 0x4d2c6dfc,
        0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85, 0xa2bfe8a1, 0xa81a664b,
        0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070, 0x19a4c116,
        0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
        0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7,
        0xc67178f2,
    ];
    let mut h: [u32; 8] = [
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab,
        0x5be0cd19,
    ];
    let mut message = data.to_vec();
    message.push(0x80);
    while message.len() % 64 != 56 {
        message.push(0);
    }
    message.extend_from_slice(&((data.len() as u64) * 8).to_be_bytes());
    for block in message.chunks(64) {
        let mut w = [0u32; 64];
        for (i, word) in block.chunks(4).enumerate() {
            w[i] = u32::from_be_bytes([word[0], word[1], word[2], word[3]]);
        }
        for i in 16..64 {
            let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
            let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
            w[i] = w[i - 16]
                .wrapping_add(s0)
                .wrapping_add(w[i - 7])
                .wrapping_add(s1);
        }
        let mut v = h;
        for i in 0..64 {
            let s1 = v[4].rotate_right(6) ^ v[4].rotate_right(11) ^ v[4].rotate_right(25);
            let ch = (v[4] & v[5]) ^ (!v[4] & v[6]);
            let t1 = v[7]
                .wrapping_add(s1)
                .wrapping_add(ch)
                .wrapping_add(K[i])
                .wrapping_add(w[i]);
            let s0 = v[0].rotate_right(2) ^ v[0].rotate_right(13) ^ v[0].rotate_right(22);
            let maj = (v[0] & v[1]) ^ (v[0] & v[2]) ^ (v[1] & v[2]);
            let t2 = s0.wrapping_add(maj);
            v = [
                t1.wrapping_add(t2),
                v[0],
                v[1],
                v[2],
                v[3].wrapping_add(t1),
                v[4],
                v[5],
                v[6],
            ];
        }
        for (slot, add) in h.iter_mut().zip(v) {
            *slot = slot.wrapping_add(add);
        }
    }
    let mut out = [0u8; 32];
    for (chunk, word) in out.chunks_mut(4).zip(h) {
        chunk.copy_from_slice(&word.to_be_bytes());
    }
    out
}

/// Whether a value holds a float, which the port refuses rather than print by PHP's rules.
fn has_float(value: &Json) -> bool {
    match value {
        Json::Float(_) => true,
        Json::List(items) => items.iter().any(has_float),
        Json::Map(entries) => entries.iter().any(|(_, v)| has_float(v)),
        _ => false,
    }
}

#[test]
fn registrations_match_php() {
    let base = parse(BASE).unwrap();
    let mut want = REGISTER.lines().peekable();
    let mut checked = 0;
    for line in REGISTER_CASES.lines() {
        let cols: Vec<&str> = line.split('\t').collect();
        for (kind, text) in [("post_types", cols[1]), ("taxonomies", cols[2])] {
            if text == "-" {
                continue;
            }
            let option = parse(text).unwrap();
            let option = match option {
                Json::Map(entries) => Json::Map(
                    entries
                        .into_iter()
                        .map(|(k, v)| (k, expand(v, &base)))
                        .collect(),
                ),
                other => other,
            };
            for (n, entry) in crate::register::stored(&option).into_iter().enumerate() {
                let line = want.next().expect("a golden line");
                let got = if kind == "post_types" {
                    post_type_call(entry).and_then(|c| {
                        let args = encode(&c.args, ARGUMENTS)?;
                        Some((c.name, String::from("\n") + &args))
                    })
                } else {
                    taxonomy_call(entry).and_then(|c| {
                        let kinds = encode(&c.object_type, ARGUMENTS)?;
                        let args = encode(&c.args, ARGUMENTS)?;
                        Some((c.name, kinds + "\n" + &args))
                    })
                };
                let g: Vec<&str> = line.split('\t').collect();
                assert_eq!(
                    (g[0], g[1], g[2]),
                    (cols[0], kind, n.to_string().as_str()),
                    "{line}"
                );
                match got {
                    None if has_float(entry) => {}
                    None => assert_eq!(g[4], "skip", "{} {kind} {n}", cols[0]),
                    Some((name, text)) => {
                        assert_eq!(unhex(g[3]), name, "{} {kind} {n}", cols[0]);
                        assert_eq!(g[4], sha256_hex(&text), "{} {kind} {n}: {text}", cols[0]);
                    }
                }
                checked += 1;
            }
        }
    }
    assert!(want.next().is_none());
    assert!(checked > 2000);
}

mod live {
    use hyscribe_sdk::test::Host;
    use hyscribe_sdk::{Plugin, Value};

    use crate::ContentTypes;
    use crate::json::{Json, parse};
    use crate::live::register_stored;

    /// Runs the registration over options, as `init` would with a host that could read them.
    fn register(types: &str, taxes: &str) -> (Host<ContentTypes>, Result<(), String>) {
        let host = Host::<ContentTypes>::new();
        host.state(|state| state.registering = true);
        let read = |name: &str| {
            let text = if name == "cptui_post_types" {
                types
            } else {
                taxes
            };
            Ok(parse(text).unwrap_or(Json::Null))
        };
        let result = register_stored(&read);
        (host, result)
    }

    #[test]
    fn registers_taxonomies_then_post_types() {
        let (host, result) = register(
            r#"{"movie":{"name":"movie","label":"Movies","singular_label":"Movie","public":"true"}}"#,
            r#"{"genre":{"name":"genre","label":"Genres","singular_label":"Genre","object_types":["movie"]}}"#,
        );
        result.unwrap();
        host.state(|state| {
            assert_eq!(state.taxonomies.len(), 1);
            assert_eq!(state.taxonomies[0].0, "genre");
            assert_eq!(state.taxonomies[0].1, ["movie"]);
            assert_eq!(state.post_types.len(), 1);
            assert!(state.post_types[0].1.contains(r#""public":true"#));
        });
    }

    #[test]
    fn nothing_stored_registers_nothing() {
        for (types, taxes) in [("[]", "{}"), ("\"x\"", "not json"), ("null", "0")] {
            let (host, result) = register(types, taxes);
            result.unwrap();
            host.state(|state| assert!(state.post_types.is_empty() && state.taxonomies.is_empty()));
        }
    }

    #[test]
    fn entries_php_stops_on_are_skipped() {
        let (host, result) = register(r#"{"a":"text","b":{"name":"ok"}}"#, "[]");
        result.unwrap();
        host.state(|state| assert_eq!(state.post_types.len(), 1));
    }

    #[test]
    fn a_float_is_refused() {
        assert!(
            register(r#"{"a":{"name":"a","label":1.5}}"#, "[]")
                .1
                .is_err()
        );
        assert!(
            register("[]", r#"{"a":{"name":"a","label":1.5}}"#)
                .1
                .is_err()
        );
    }

    #[test]
    fn refused_registrations_are_reported_and_the_rest_made() {
        let host = Host::<ContentTypes>::new();
        host.state(|state| {
            state.registering = true;
            state.fails.insert("content.register-post-type");
            state.fails.insert("content.register-taxonomy");
        });
        let read = |name: &str| {
            Ok(parse(if name == "cptui_post_types" {
                r#"{"a":{"name":"a"}}"#
            } else {
                r#"{"t":{"name":"t"}}"#
            })
            .unwrap())
        };
        let error = register_stored(&read).unwrap_err();
        assert!(error.contains("taxonomy t") && error.contains("post type a"));
    }

    #[test]
    fn a_stored_taxonomy_php_stops_on_is_skipped() {
        let (host, result) = register(
            "[]",
            r#"{"a":"text","b":{"name":"ok","object_types":["movie"]}}"#,
        );
        result.unwrap();
        host.state(|state| assert_eq!(state.taxonomies.len(), 1));
    }

    #[test]
    fn an_option_is_read_as_an_array_or_nothing() {
        use hyscribe_sdk::Value;
        let host = Host::<ContentTypes>::new();
        host.state(|state| {
            state
                .options
                .insert("array".into(), Value::Json(r#"{"a":1}"#.into()));
            state
                .options
                .insert("broken".into(), Value::Json("{".into()));
            state.options.insert("text".into(), Value::Text("x".into()));
        });
        assert_eq!(
            crate::live::option("array").unwrap(),
            parse(r#"{"a":1}"#).unwrap()
        );
        for name in ["broken", "text", "absent"] {
            assert_eq!(crate::live::option(name).unwrap(), Json::Null, "{name}");
        }
    }

    #[test]
    fn a_failed_read_of_either_option_is_reported() {
        let host = Host::<ContentTypes>::new();
        host.state(|state| state.registering = true);
        let only = |failing: &'static str| {
            register_stored(&move |name| {
                if name == failing {
                    Err(format!("no {name}"))
                } else {
                    Ok(Json::Null)
                }
            })
        };
        assert_eq!(only("cptui_taxonomies").unwrap_err(), "no cptui_taxonomies");
        assert_eq!(only("cptui_post_types").unwrap_err(), "no cptui_post_types");
    }

    #[test]
    fn the_host_without_options_in_init_is_named() {
        let host = Host::<ContentTypes>::new();
        let error = host.init().unwrap_err();
        let text = format!("{error:?}");
        assert!(text.contains("needs options::get in init"));
        assert!(text.contains("not in init"), "{text}");
        let _ = Value::Null;
        let _ = ContentTypes::deactivate();
    }
}

#[test]
fn no_callbacks_exist() {
    use hyscribe_sdk::Plugin;
    assert!(crate::ContentTypes::invoke(0, Vec::new()).is_err());
    assert!(crate::ContentTypes::activate().is_ok() && crate::ContentTypes::deactivate().is_ok());
}

const SAVE_CASES: &str = include_str!("../tests/cases/save-cases.tsv");
const SAVE: &str = include_str!("../tests/golden/save.tsv");

#[test]
fn saves_and_deletes_match_php() {
    use crate::save::{Failure, Site, delete, update_post_type, update_taxonomy};
    assert_eq!(SAVE_CASES.lines().count(), SAVE.lines().count());
    for (case, line) in SAVE_CASES.lines().zip(SAVE.lines()) {
        let cols: Vec<&str> = case.split('\t').collect();
        let g: Vec<&str> = line.split('\t').collect();
        assert_eq!(cols[0], g[0]);
        let stored = if cols[2] == "-" {
            Json::Null
        } else {
            parse(cols[2]).unwrap()
        };
        let form = parse(cols[3]).unwrap();
        let types = vec![String::from("book"), String::from("secret")];
        let taxes = vec![String::from("shelf"), String::from("hidden")];
        let pt = matches!(cols[1], "pt" | "ptdel");
        let description = unhex(g[6]);
        let page = |slug: &str| slug == "sample-page";
        let site = Site {
            option: &stored,
            taken: if pt { &types } else { &taxes },
            page_exists: &page,
            description: &description,
        };
        let outcome = match cols[1] {
            "pt" => update_post_type(&form, &site),
            "tax" => update_taxonomy(&form, &site),
            "ptdel" => delete(form.get("cpt_custom_post_type"), &site, false),
            _ => delete(form.get("cpt_custom_tax"), &site, true),
        };
        let label = cols[0];
        assert_eq!(outcome.result, unhex(g[1]), "{label} result");
        let failure = match g[2] {
            "" => None,
            "cptui_empty_cpt_on_taxonomy" => Some(Failure::Invalid),
            "cptui_slug_matches_page" => Some(Failure::PageSlug),
            _ => Some(Failure::SlugTaken),
        };
        if outcome.result == "error" {
            assert_eq!(outcome.failure, failure, "{label} failure");
        }
        assert_eq!(outcome.convert, g[3] == "convert", "{label} convert");
        assert_eq!(
            outcome.delete_option.as_deref() == Some("default_term_genre"),
            g[4] == "term-deleted",
            "{label} term"
        );
        assert_eq!(outcome.flush, g[5] == "flush", "{label} flush");
        let after = match (&outcome.option, &stored) {
            (Some(option), _) => Some(option),
            (None, Json::Null) => None,
            (None, option) => Some(option),
        };
        let text = after.map_or(String::from("absent"), |o| encode(o, ARGUMENTS).unwrap());
        let want = if g[7] == "absent" {
            "absent".into()
        } else {
            g[7].to_string()
        };
        let got = if text == "absent" {
            text.clone()
        } else {
            sha256_hex(&text)
        };
        assert_eq!(got, want, "{label} option: {text}");
    }
}

const IMPORT_CASES: &str = include_str!("../tests/cases/import-cases.tsv");
const IMPORT: &str = include_str!("../tests/golden/import.tsv");

/// Cases whose import PHP stores as it decodes it and this port refuses.
const REFUSED: [&str; 3] = ["string", "scalars", "nested"];

fn option_hash(option: &Json) -> String {
    sha256_hex(&encode(option, ARGUMENTS).unwrap())
}

#[test]
fn imports_match_php() {
    use crate::tools::{Change, Exists, import};
    assert_eq!(IMPORT_CASES.lines().count(), IMPORT.lines().count());
    let types = parse(r#"{"movie":{"name":"movie"}}"#).unwrap();
    let taxes = parse(r#"{"genre":{"name":"genre"}}"#).unwrap();
    for (case, line) in IMPORT_CASES.lines().zip(IMPORT.lines()) {
        let cols: Vec<&str> = case.split('\t').collect();
        let g: Vec<&str> = line.split('\t').collect();
        let label = cols[0];
        fn boxed(text: &str) -> Option<&str> {
            (text != "-").then_some(text)
        }
        let got = import(
            boxed(cols[1]),
            boxed(cols[2]),
            Exists {
                post_types: true,
                taxonomies: true,
            },
        );
        let hash = |change: &Option<Change>, was: &Json| match change {
            None => option_hash(was),
            Some(Change::Set(value)) => option_hash(value),
            Some(Change::Delete) => String::from("absent"),
        };
        if REFUSED.contains(&label) {
            assert_eq!(got.notice, Some("import_fail"), "{label}");
            assert!(
                got.post_types.is_none() && got.taxonomies.is_none() && !got.flush,
                "{label}"
            );
            continue;
        }
        assert_eq!(got.notice.unwrap_or("-"), g[1], "{label} notice");
        assert_eq!(hash(&got.post_types, &types), g[2], "{label} post types");
        assert_eq!(hash(&got.taxonomies, &taxes), g[3], "{label} taxonomies");
        assert_eq!(got.flush, g[4] == "flush", "{label} flush");
    }
}

#[test]
fn deleting_what_is_not_stored_fails_and_still_flushes() {
    use crate::tools::{Exists, import};
    let none = Exists {
        post_types: false,
        taxonomies: false,
    };
    let got = import(Some("{\"\"}"), None, none);
    assert_eq!(
        (got.notice, got.post_types, got.flush),
        (Some("import_fail"), None, true)
    );
    let got = import(None, Some("{\"\"}"), none);
    assert_eq!(
        (got.notice, got.taxonomies, got.flush),
        (Some("import_fail"), None, true)
    );
}

#[test]
fn an_import_shape_the_export_never_makes_is_refused() {
    use crate::tools::{Exists, TAXONOMY_NAME, import, valid};
    let there = Exists {
        post_types: true,
        taxonomies: true,
    };
    let refuse = |text: &str, tax: bool| {
        let got = if tax {
            import(None, Some(text), there)
        } else {
            import(Some(text), None, there)
        };
        assert_eq!(got.notice, Some("import_fail"), "{text}");
        assert!(
            got.post_types.is_none() && got.taxonomies.is_none() && !got.flush,
            "{text}"
        );
    };
    refuse(r#"{"a":{"name":"a","x":1.5}}"#, false);
    refuse(r#"{"a":{"name":"a","x":[[1]]}}"#, false);
    refuse(r#"{"a":{"x":"no name"}}"#, false);
    refuse(r#"{"a":{"name":5}}"#, false);
    refuse(r#"{"a":"text"}"#, false);
    refuse(r#"[{"name":"a"}]"#, false);
    refuse(
        r#"{"abcdefghijklmnopqrstuv":{"name":"abcdefghijklmnopqrstuv"}}"#,
        false,
    );
    refuse(r#"{"a":{"name":"abcdefghijklmnopqrstuv"}}"#, false);
    refuse(r#"{"":{"name":"a"}}"#, false);
    refuse(r#"{"a":{"name":"a\u0001"}}"#, false);
    refuse(r#"{"a":{"name":"a","labels":{"k":{"n":1}}}}"#, true);
    // A taxonomy name may be longer than a post type's.
    let long = "t".repeat(TAXONOMY_NAME);
    let text = format!("{{\"{long}\":{{\"name\":\"{long}\"}}}}");
    assert!(valid(&parse(&text).unwrap(), TAXONOMY_NAME));
    assert!(!valid(&parse(&text).unwrap(), 20));
    let many = format!(
        "{{{}}}",
        (0..1001)
            .map(|n| format!("\"k{n}\":{{\"name\":\"k{n}\"}}"))
            .collect::<Vec<_>>()
            .join(",")
    );
    refuse(&many, false);
    let wide = format!(
        "{{\"a\":{{\"name\":\"a\",\"s\":[{}]}}}}",
        vec!["1"; 257].join(",")
    );
    refuse(&wide, false);
    let wide = format!(
        "{{\"a\":{{\"name\":\"a\",\"s\":{{{}}}}}}}",
        (0..257)
            .map(|n| format!("\"k{n}\":1"))
            .collect::<Vec<_>>()
            .join(",")
    );
    refuse(&wide, false);
    let text = format!(
        "{{\"a\":{{\"name\":\"a\",\"s\":\"{}\"}}}}",
        "x".repeat(65_537)
    );
    refuse(&text, false);
    let key = format!(
        "{{\"a\":{{\"name\":\"a\",\"s\":{{\"{}\":1}}}}}}",
        "x".repeat(65_537)
    );
    refuse(&key, false);
}

#[test]
fn a_box_of_zero_or_nothing_does_nothing() {
    use crate::tools::{Exists, import};
    let there = Exists {
        post_types: true,
        taxonomies: true,
    };
    for (post, tax) in [
        (Some("0"), None),
        (Some(""), Some("0")),
        (None, None),
        (Some("null"), Some("null")),
    ] {
        let got = import(post, tax, there);
        assert_eq!((got.notice, got.flush), (None, false), "{post:?} {tax:?}");
    }
}

const TOOLS_CASES: &str = include_str!("../tests/cases/tools-cases.tsv");
const TOOLS: &str = include_str!("../tests/golden/tools.tsv");

#[test]
fn the_tools_screen_matches_php() {
    use crate::tools::{Screen, Tab, page};
    assert_eq!(TOOLS_CASES.lines().count(), TOOLS.lines().count());
    let base = "http://127.0.0.1:18075/wp-admin/admin.php?page=cptui_tools";
    let links = [
        base.to_string(),
        format!("{base}&#038;action=taxonomies"),
        format!("{base}&#038;action=get_code"),
        format!("{base}&#038;action=debuginfo"),
    ];
    for (case, line) in TOOLS_CASES.lines().zip(TOOLS.lines()) {
        let cols: Vec<&str> = case.split('\t').collect();
        let g: Vec<&str> = line.split('\t').collect();
        assert_eq!(cols[0], g[0]);
        let read = |text: &str| {
            if text == "-" {
                Json::Null
            } else {
                parse(text).unwrap()
            }
        };
        let tab = if cols[1] == "taxonomies" {
            Tab::Taxonomies
        } else {
            Tab::PostTypes
        };
        let referer = if tab == Tab::Taxonomies {
            "/wp-admin/admin.php?page=cptui_tools&#038;action=taxonomies"
        } else {
            "/wp-admin/admin.php?page=cptui_tools"
        };
        let stored = read(if tab == Tab::Taxonomies {
            cols[3]
        } else {
            cols[2]
        });
        let screen = Screen {
            tab,
            stored: &stored,
            links: [&links[0], &links[1], &links[2], &links[3]],
            nonce: "%nonce%",
            referer,
            title: "Custom Post Type UI tools",
        };
        assert_eq!(page(&screen).unwrap(), unhex(g[1]), "{}", cols[0]);
    }
}

#[test]
fn the_export_changes_descriptions_and_refuses_what_php_fails_on() {
    use crate::tools::export;
    let out = |text: &str| export(&parse(text).unwrap());
    assert_eq!(
        out(r#"{"a":{"name":"a","description":"It's &amp; 5"}}"#).unwrap(),
        r#"{"a":{"name":"a","description":"It\\'s & 5"}}"#
    );
    assert_eq!(
        out(r#"{"a":{"name":"a","description":7}}"#).unwrap(),
        r#"{"a":{"name":"a","description":"7"}}"#
    );
    assert_eq!(
        out(r#"{"a":{"name":"a","description":""}}"#).unwrap(),
        r#"{"a":{"name":"a","description":""}}"#
    );
    assert_eq!(
        out(r#"{"a":"text","b":{"name":"b"}}"#).unwrap(),
        r#"{"a":"text","b":{"name":"b"}}"#
    );
    assert_eq!(out(r#""text""#).unwrap(), r#""text""#);
    assert!(out(r#"{"a":{"description":["x"]}}"#).is_none());
    assert!(out(r#"{"a":{"description":{"k":1}}}"#).is_none());
    assert!(out(r#"{"a":{"description":1.5}}"#).is_none());
    assert!(out(r#"{"a":{"x":1.5}}"#).is_none());
}

#[test]
fn a_screen_cannot_print_an_export_php_fails_on() {
    use crate::tools::{Screen, Tab, page};
    let stored = parse(r#"{"a":{"description":["x"]}}"#).unwrap();
    let screen = Screen {
        tab: Tab::PostTypes,
        stored: &stored,
        links: [""; 4],
        nonce: "",
        referer: "",
        title: "",
    };
    assert!(page(&screen).is_none());
}

#[test]
fn the_reader_takes_what_json_decode_takes() {
    let text = |source: &str| match parse(source) {
        Some(Json::Str(text)) => text,
        other => panic!("{source}: {other:?}"),
    };
    assert_eq!(
        text(r#""\"\/\b\f\n\r\t\\\u00e9""#),
        "\"/\u{8}\u{c}\n\r\t\\\u{e9}"
    );
    assert_eq!(text(r#""\ud83d\ude00""#), "\u{1f600}");
    for bad in [
        r#""\ud83d""#,
        r#""\ud83d\u0041""#,
        r#""\udc00""#,
        r#""\x""#,
        r#""\ud83dx""#,
        "[1 2]",
        "[1,",
        "{1:2}",
        r#"{"a" 1}"#,
        r#"{"a":1 "b":2}"#,
        r#"{"a":1,"#,
        "\"\\",
        "tru",
        "nul",
        "fals",
        r#""\u12"#,
        r#""\u12zz""#,
        r#""\uzzzz""#,
        r#""\ud83d\uzzzz""#,
        r#"{"a"#,
        r#"{"a":}"#,
        "{",
        "[",
        r#"""#,
    ] {
        assert!(parse(bad).is_none(), "{bad}");
    }
    assert_eq!(Json::Str("x".into()).into_map(), Vec::new());
    assert_eq!(
        Json::List(vec![Json::Int(1)]).into_map(),
        vec![("0".to_string(), Json::Int(1))]
    );
    let sequential = Json::Map(vec![("0".into(), Json::Int(1)), ("1".into(), Json::Int(2))]);
    assert_eq!(encode(&sequential, ARGUMENTS).unwrap(), "[1,2]");
    assert!(encode(&Json::List(vec![Json::Float(1.5)]), ARGUMENTS).is_none());
    assert_eq!(
        encode(&Json::text("\u{8}\u{c}\u{1}"), ARGUMENTS).unwrap(),
        r#""\b\f\u0001""#
    );
}

#[test]
fn integers_are_cast_as_php_casts_them() {
    let cast = |json: Json| php::to_int(&json);
    assert_eq!(cast(Json::Null), Some(0));
    assert_eq!(cast(Json::Bool(true)), Some(1));
    assert_eq!(cast(Json::Bool(false)), Some(0));
    assert_eq!(cast(Json::Int(7)), Some(7));
    assert_eq!(cast(Json::Float(1.5)), None);
    assert_eq!(cast(Json::text("12abc")), Some(12));
    assert_eq!(cast(Json::List(Vec::new())), Some(0));
    assert_eq!(cast(Json::List(vec![Json::Null])), Some(1));
    assert_eq!(cast(Json::Map(Vec::new())), Some(0));
    assert_eq!(cast(Json::Map(vec![("a".into(), Json::Null)])), Some(1));
}

#[test]
fn an_import_may_hold_null_booleans_and_whole_numbers() {
    use crate::tools::{TAXONOMY_NAME, valid};
    let entry = parse(r#"{"a":{"name":"a","x":null,"y":true,"z":7,"w":[null,false,2]}}"#).unwrap();
    assert!(valid(&entry, TAXONOMY_NAME));
}

#[test]
fn nesting_stops_at_the_depth_limit() {
    let list = |n: usize| "[".repeat(n) + &"]".repeat(n);
    let map = |n: usize| r#"{"a":"#.repeat(n) + "1" + &"}".repeat(n);
    assert!(parse(&list(32)).is_some());
    assert!(parse(&list(33)).is_none());
    assert!(parse(&map(32)).is_some());
    assert!(parse(&map(33)).is_none());
}

#[test]
fn the_reader_walks_whitespace_numbers_and_strings_exactly() {
    let read = parse(" [ 1 ,\n-2 ,\t\"a\\nb\" , { \"k\" : \"\\u00e9\" } , 1.5 ] ").unwrap();
    assert_eq!(
        read,
        Json::List(vec![
            Json::Int(1),
            Json::Int(-2),
            Json::text("a\nb"),
            Json::Map(vec![("k".into(), Json::text("\u{e9}"))]),
            Json::Float(1.5),
        ])
    );
    assert_eq!(parse(r#""\u00e9\u00e9""#), Some(Json::text("\u{e9}\u{e9}")));
    assert!(parse("\"\\u+123\"").is_none());
    assert!(parse("12 x").is_none());
}

#[test]
fn texts_are_cast_to_integers_as_php_does() {
    for (text, want) in [
        ("1.5", 1),
        ("1.", 1),
        ("1.e3", 1000),
        ("1.5e2", 150),
        ("-1.5e2", -150),
        (".5", 0),
        (".5e1", 5),
        ("1e3", 1000),
        ("1e+3", 1000),
        ("1e", 1),
        ("1e+", 1),
        ("-", 0),
        ("+7", 7),
        ("-7", -7),
        ("1e30", 0),
        ("1e400", 0),
        ("9223372036854775808", i64::MAX),
        ("-9223372036854775809", i64::MIN),
        ("  12", 12),
    ] {
        assert_eq!(php::int_of(text), want, "{text}");
    }
}

#[test]
fn an_entity_without_its_semicolon_stays_text() {
    assert_eq!(php::html_entity_decode("&#65"), "&#65");
    assert_eq!(php::html_entity_decode("&#65;"), "A");
    assert_eq!(php::html_entity_decode("&#x41"), "&#x41");
    assert_eq!(php::html_entity_decode("&#;"), "&#;");
}

#[test]
fn percent_octets_are_removed_until_none_is_left() {
    assert_eq!(php::sanitize_text_field("a%41b"), "ab");
    assert_eq!(php::sanitize_text_field("%%4141"), "");
    assert_eq!(php::sanitize_text_field("x %4a  y"), "x y");
    assert_eq!(php::sanitize_text_field("100%"), "100%");
}

#[test]
fn an_empty_list_of_object_types_is_none_as_in_php() {
    let base = parse(BASE).unwrap();
    let Json::Map(mut entry) = base.get("taxonomy").clone() else {
        unreachable!()
    };
    let kinds = |value: Json, entry: &mut Vec<(String, Json)>| {
        Json::set(entry, "object_types", value);
        let call = taxonomy_call(&Json::Map(entry.clone())).unwrap();
        assert_eq!(call.object_types, vec![String::new()]);
        encode(&call.object_type, ARGUMENTS).unwrap()
    };
    let none = kinds(Json::text(""), &mut entry);
    assert_eq!(kinds(Json::List(Vec::new()), &mut entry), none);
    assert_eq!(kinds(Json::Map(Vec::new()), &mut entry), none);
    assert_eq!(kinds(Json::Null, &mut entry), none);
}

#[test]
fn a_status_with_octets_is_cleaned_and_a_refused_rename_still_converts() {
    use crate::save::{Site, update_post_type};
    let cases = SAVE_CASES
        .lines()
        .find(|l| l.starts_with("pt.plain\t"))
        .unwrap();
    let form = parse(cases.split('\t').nth(3).unwrap()).unwrap();
    let set = |key: &str, value: Json| {
        let mut entries = form.clone().into_map();
        Json::set(&mut entries, key, value);
        Json::Map(entries)
    };
    let none = Json::Null;
    let page = |_: &str| false;
    let site = Site {
        option: &none,
        taken: &[],
        page_exists: &page,
        description: "",
    };
    let added = update_post_type(&set("cpt_type_status", Json::text("new%41")), &site);
    assert_eq!(added.result, "add_success");
    let mut renamed = set("cpt_original", Json::text("old"));
    let Json::Map(entries) = &mut renamed else {
        unreachable!()
    };
    Json::set(
        entries,
        "update_post_types",
        Json::Map(vec![("0".into(), Json::text("1"))]),
    );
    let mut section = renamed.get("cpt_custom_post_type").clone().into_map();
    Json::set(
        &mut section,
        "rewrite_slug",
        Json::List(vec![Json::text("x")]),
    );
    let Json::Map(entries) = &mut renamed else {
        unreachable!()
    };
    Json::set(entries, "cpt_custom_post_type", Json::Map(section));
    let refused = update_post_type(&renamed, &site);
    assert_eq!(refused.result, "fatal");
    assert!(refused.convert);
}

#[test]
fn the_entry_limit_of_an_import_is_inclusive() {
    use crate::tools::{TAXONOMY_NAME, valid};
    let many = |n: usize| {
        Json::Map(
            (0..n)
                .map(|i| {
                    let name = alloc::format!("t{i}");
                    (
                        name.clone(),
                        Json::Map(vec![("name".into(), Json::Str(name))]),
                    )
                })
                .collect(),
        )
    };
    assert!(valid(&many(1000), TAXONOMY_NAME));
    assert!(!valid(&many(1001), TAXONOMY_NAME));
}

#[test]
fn boxes_that_decode_to_nothing_do_not_fail_the_import() {
    use crate::tools::{Exists, import};
    let there = Exists {
        post_types: true,
        taxonomies: true,
    };
    let got = import(Some("{}"), Some("[]"), there);
    assert_eq!((got.notice, got.flush), (None, false));
    let got = import(Some("{}"), None, there);
    assert_eq!(got.notice, Some("import_fail"));
}

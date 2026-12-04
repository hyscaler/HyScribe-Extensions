// SPDX-License-Identifier: AGPL-3.0-or-later

use std::fmt::Write as _;
use std::path::{Path, PathBuf};

use super::*;

/// Cases PHP keeps that this port refuses, with the refusal, sorted. The
/// CSS and namespace refusals are holes PHP leaves open (README).
const DIFFERENCES: &[(&str, &str)] = &[
    (
        "editors/illustrator-doctype.svg",
        "document encoding other than UTF-8",
    ),
    ("gen:over-limit", "SVG larger than 10,000,000 bytes"),
    (
        "hostile/css-binding-attribute.svg",
        "CSS with a script URL, expression(), a binding, a data URL other than an image or an escape",
    ),
    (
        "hostile/css-comment-split.svg",
        "CSS with a script URL, expression(), a binding, a data URL other than an image or an escape",
    ),
    (
        "hostile/css-data-import.svg",
        "CSS with a script URL, expression(), a binding, a data URL other than an image or an escape",
    ),
    (
        "hostile/css-nested-text.svg",
        "CSS with a script URL, expression(), a binding, a data URL other than an image or an escape",
    ),
    (
        "hostile/css.svg",
        "CSS with a script URL, expression(), a binding, a data URL other than an image or an escape",
    ),
    (
        "hostile/namespace-style-breakout.svg",
        "namespace URI holding a \"<\"",
    ),
    (
        "hostile/namespace-uri-markup.svg",
        "namespace URI holding a \"<\"",
    ),
    (
        "hostile/xlink-default-namespace.svg",
        "XLink declared as the default namespace",
    ),
    (
        "xml/attr-ns-duplicate.svg",
        "attribute repeated under two prefixes of one namespace",
    ),
    ("xml/decl-ascii.svg", "document encoding other than UTF-8"),
    ("xml/decl-latin1.svg", "document encoding other than UTF-8"),
    ("xml/decl-version-11.svg", "XML version other than 1.0"),
    ("xml/latin1-bytes.svg", "document encoding other than UTF-8"),
    (
        "xml/names-colon-end.svg",
        "name that is not a qualified name",
    ),
    (
        "xml/names-colon-start.svg",
        "name that is not a qualified name",
    ),
    ("xml/names-qname.svg", "name that is not a qualified name"),
    ("xml/utf16be-no-bom.svg", "UTF-16 or UTF-32 document"),
    ("xml/utf16le.svg", "UTF-16 or UTF-32 document"),
];

fn crate_path(path: &str) -> PathBuf {
    Path::new(env!("CARGO_MANIFEST_DIR")).join(path)
}

/// `\\`, `\t`, `\n`, `\r` and `\xHH` as the golden scripts write them.
fn unescape(field: &str) -> Vec<u8> {
    let bytes = field.as_bytes();
    let mut out = Vec::with_capacity(bytes.len());
    let mut i = 0;
    while i < bytes.len() {
        if bytes[i] != b'\\' {
            out.push(bytes[i]);
            i += 1;
            continue;
        }
        match bytes[i + 1] {
            b't' => out.push(b'\t'),
            b'n' => out.push(b'\n'),
            b'r' => out.push(b'\r'),
            b'\\' => out.push(b'\\'),
            b'x' => {
                let hex = std::str::from_utf8(&bytes[i + 2..i + 4]).unwrap();
                out.push(u8::from_str_radix(hex, 16).unwrap());
                i += 2;
            }
            other => panic!("escape {other}"),
        }
        i += 2;
    }
    out
}

/// The input of a recipe of `generated.tsv`.
fn generated(recipes: &str, name: &str) -> Vec<u8> {
    let line = recipes
        .lines()
        .find(|line| line.split('\t').next() == Some(name))
        .unwrap();
    let fields: Vec<Vec<u8>> = line.split('\t').map(unescape).collect();
    let count: usize = std::str::from_utf8(&fields[3]).unwrap().parse().unwrap();
    let unit = |template: &[u8], i: usize| {
        String::from_utf8(template.to_vec())
            .unwrap()
            .replace("{i}", &i.to_string())
            .replace("{j}", &(i + 1).to_string())
            .into_bytes()
    };
    let mut svg = fields[1].clone();
    (0..count).for_each(|i| svg.extend(unit(&fields[2], i)));
    svg.extend(&fields[4]);
    (0..count)
        .rev()
        .for_each(|i| svg.extend(unit(&fields[5], i)));
    svg.extend(&fields[6]);
    svg
}

fn crc32(bytes: &[u8]) -> u32 {
    !bytes.iter().fold(!0u32, |crc, &byte| {
        (0..8).fold(crc ^ u32::from(byte), |crc, _| {
            if crc & 1 == 1 {
                crc >> 1 ^ 0xEDB8_8320
            } else {
                crc >> 1
            }
        })
    })
}

/// The markup as the golden script writes it.
fn markup(clean: &str) -> String {
    if clean.len() > 4000 {
        return format!("crc32:{:08x}:{}", crc32(clean.as_bytes()), clean.len());
    }
    let mut out = String::from("out:");
    for byte in clean.bytes() {
        match byte {
            b'\\' => out.push_str("\\\\"),
            b'\t' => out.push_str("\\t"),
            b'\n' => out.push_str("\\n"),
            b'\r' => out.push_str("\\r"),
            0x20..=0x7E => out.push(char::from(byte)),
            _ => write!(out, "\\x{byte:02x}").unwrap(),
        }
    }
    out
}

/// The dimensions as the golden script writes them.
fn size(clean: &str) -> String {
    dimensions(clean.as_bytes()).map_or("false".to_owned(), |found| {
        let (width, height) = found.metadata();
        format!(
            "{:016x} {:016x} {} {width} {height}",
            found.width.to_bits(),
            found.height.to_bits(),
            found.orientation()
        )
    })
}

#[test]
fn sanitizes_the_corpus_as_php_safe_svg_does() {
    let golden = std::fs::read_to_string(crate_path("tests/golden/sanitize.tsv")).unwrap();
    let recipes = std::fs::read_to_string(crate_path("tests/corpus/generated.tsv")).unwrap();
    let mut failures = Vec::new();
    let mut differences = Vec::new();
    for line in golden.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        let [name, expected, expected_size] = fields[..] else {
            panic!("{line}")
        };
        let input = match name.strip_prefix("gen:") {
            Some(recipe) => generated(&recipes, recipe),
            None => std::fs::read(crate_path("tests/corpus").join(name)).unwrap(),
        };
        match (sanitize(&input), expected) {
            (Err(_), "false" | "error") => {}
            (Err(Refusal::Unsupported(reason)), _) => differences.push((name, reason)),
            (Ok(clean), _) if markup(&clean) == expected && size(&clean) == expected_size => {}
            (Ok(clean), _) => failures.push(format!(
                "{name}\n  php  {expected}\t{expected_size}\n  port {}\t{}",
                markup(&clean),
                size(&clean)
            )),
            (Err(refusal), _) => {
                failures.push(format!("{name}\n  php  {expected}\n  port {refusal:?}"))
            }
        }
    }
    assert!(
        failures.is_empty(),
        "{} differ:\n{}",
        failures.len(),
        failures.join("\n")
    );
    differences.sort_unstable();
    assert_eq!(differences, DIFFERENCES);
}

#[test]
fn the_golden_covers_the_whole_corpus() {
    let golden = std::fs::read_to_string(crate_path("tests/golden/sanitize.tsv")).unwrap();
    let mut recorded: Vec<&str> = golden
        .lines()
        .filter_map(|line| line.split('\t').next())
        .collect();
    let corpus = crate_path("tests/corpus");
    let mut cases = Vec::new();
    let mut pending = vec![corpus.clone()];
    while let Some(dir) = pending.pop() {
        for entry in std::fs::read_dir(dir).unwrap() {
            let path = entry.unwrap().path();
            if path.is_dir() {
                pending.push(path);
            } else if path.file_name().is_some_and(|name| name != "generated.tsv") {
                cases.push(
                    path.strip_prefix(&corpus)
                        .unwrap()
                        .to_string_lossy()
                        .into_owned(),
                );
            }
        }
    }
    let recipes = std::fs::read_to_string(corpus.join("generated.tsv")).unwrap();
    cases.extend(
        recipes
            .lines()
            .filter(|line| !line.starts_with('#'))
            .map(|line| format!("gen:{}", line.split('\t').next().unwrap())),
    );
    cases.sort();
    recorded.sort();
    assert_eq!(recorded, cases);
}

#[test]
fn refuses_what_it_does_not_read() {
    assert_eq!(sanitize(b""), Err(Refusal::Rejected));
    assert_eq!(
        sanitize(b"\x1f\x8b\x08\0"),
        Err(Refusal::Unsupported("gzip-compressed SVG (svgz)"))
    );
    assert_eq!(sanitize(&vec![b' '; MAX_INPUT]), Err(Refusal::Rejected));
    assert_eq!(
        sanitize(&vec![b' '; MAX_INPUT + 1]),
        Err(Refusal::Unsupported("SVG larger than 10,000,000 bytes"))
    );
}

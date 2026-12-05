// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::Refusal;

fn round_trip(input: &str) -> Result<String, Refusal> {
    parse(input.as_bytes(), Blanks::Keep).map(|doc| save(&doc))
}

#[test]
fn documents_are_written_back_as_libxml2_writes_them() {
    assert_eq!(
        round_trip("<!--c--><svg xmlns='http://www.w3.org/2000/svg' a=\"&lt;&#9;'\"><g/>\u{e9}<?pi x?><![CDATA[<]]></svg>").as_deref(),
        Ok("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n\n<svg xmlns=\"http://www.w3.org/2000/svg\" a=\"&lt;&#9;'\"><g></g>\u{e9}&lt;</svg>\n")
    );
    assert_eq!(
        round_trip("<?xml version='1.0' encoding='utf8' standalone='no'?><svg a='&quot;\u{e9}'>\u{e9}&#13;</svg>").as_deref(),
        Ok("<?xml version=\"1.0\" encoding=\"utf8\" standalone=\"no\"?>\n<svg a=\"&quot;\u{e9}\">\u{e9}&#13;</svg>\n")
    );
    assert_eq!(
        round_trip("<svg a='&#10;'><b:g/>\u{e9}\r\nx</svg>").as_deref(),
        Ok(
            "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<svg a=\"&#10;\"><b:g></b:g>\u{e9}\nx</svg>\n"
        )
    );
}

#[test]
fn malformed_documents_are_rejected() {
    for input in [
        "<svg/><!-- a -- b -->",
        "<!-- a -- b --><svg/>",
        "<?xml version\"1.0\"?><svg/>",
        "<?xml version=1.0?><svg/>",
        "<?xml version=\"1.0",
        "<?xml version=\"1.x\"?><svg/>",
        "<?xml version=\"1.0\" encoding=UTF-8?><svg/>",
        "<?xml version=\"1.0\" encoding=\"8bit\"?><svg/>",
        "<?xml version=\"1.0\" encoding=\"a$b\"?><svg/>",
        "<?xml version=\"1.0\" encoding=\"UTF-8\"standalone=\"yes\"?><svg/>",
        "<?xml version=\"1.0\" standalone=yes?><svg/>",
        "<?xml version=\"1.0\" standalone=\"maybe\"?><svg/>",
        "<?xml version=\"1.0\" other?><svg/>",
        "<svg><![CDATA[x</svg>",
        "<svg></svgx>",
        "<svg></svg x>",
        "<svg>&#;</svg>",
        "<svg>&#12</svg>",
        "<svg>&amp</svg>",
        "<svg>\u{e9}]]></svg>",
        "<?1x?><svg/>",
        "<svg><?pi x</svg>",
        "<svg a=\"x",
    ] {
        assert_eq!(
            parse(input.as_bytes(), Blanks::Drop).err(),
            Some(Refusal::Rejected),
            "{input}"
        );
    }
    assert_eq!(
        parse(b"<svg :a=\"1\"/>", Blanks::Drop).err(),
        Some(Refusal::Unsupported("name that is not a qualified name"))
    );
    assert_eq!(
        parse(b"<?xml version=\"1.\"?><svg/>", Blanks::Drop).err(),
        Some(Refusal::Unsupported("XML version other than 1.0"))
    );
    assert_eq!(
        parse(
            b"<?xml version=\"1.0\" encoding=\"x.y_z\"?><svg/>",
            Blanks::Drop
        )
        .err(),
        Some(Refusal::Unsupported("document encoding other than UTF-8"))
    );
}

#[test]
fn text_runs_keep_what_libxml2_keeps() {
    assert_eq!(
        round_trip("<svg>\n \nx\u{e9}]y</svg>").as_deref(),
        Ok("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<svg>\n \nx\u{e9}]y</svg>\n")
    );
}

#[test]
fn names_take_every_range_of_xml_name_characters() {
    let starts = [
        '\u{C0}',
        '\u{D8}',
        '\u{F8}',
        '\u{370}',
        '\u{37F}',
        '\u{200C}',
        '\u{2070}',
        '\u{2C00}',
        '\u{3001}',
        '\u{F900}',
        '\u{FDF0}',
        '\u{10000}',
    ];
    let mut svg = String::from("<svg>");
    for c in starts {
        svg.push_str(&format!("<{c}/>"));
    }
    svg.push_str("<a\u{B7}\u{300}\u{203F}-.0/></svg>");
    let doc = parse(svg.as_bytes(), Blanks::Keep).unwrap();
    assert_eq!(doc.children(doc.root().unwrap()).count(), starts.len() + 1);
}

#[test]
fn the_tree_survives_ids_outside_it() {
    let mut doc = parse(b"<a><b/></a>", Blanks::Keep).unwrap();
    assert!(doc.element(99).is_none() && doc.element_mut(99).is_none());
    doc.unlink(99);
    let b = doc.children(1).next().unwrap();
    doc.unlink(b);
    doc.unlink(b);
    doc.unlink(0);
    let orphan = doc.insert(99, Kind::Text("x".to_owned()), None);
    assert_eq!(doc.node(orphan).and_then(|node| node.parent), Some(99));
    assert_eq!(doc.climb(Some(99), 0), None);
}

#[test]
fn namespace_values_are_quoted_as_they_come() {
    let doc = |uri: &str| format!("<svg xmlns:a=\"{uri}\"/>");
    assert_eq!(
        round_trip(&doc("x&quot;y")).as_deref(),
        Ok("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<svg xmlns:a='x\"y'></svg>\n")
    );
    assert_eq!(
        round_trip(&doc("x&quot;'y")).as_deref(),
        Ok("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<svg xmlns:a=\"x&quot;'y\"></svg>\n")
    );
}

#[test]
fn walking_skips_what_is_taken_out() {
    let mut doc = parse(b"<a><b><c/></b><d/></a>", Blanks::Keep).unwrap();
    let mut seen = Vec::new();
    doc.walk(0, |doc, id| {
        let name = doc.element(id).map(|element| element.name.clone()).unwrap();
        if name == "b" {
            doc.unlink(id);
        }
        seen.push(name);
    });
    assert_eq!(seen, ["a", "b", "d"]);
}

fn dropped(input: &str) -> String {
    let doc = parse(input.as_bytes(), Blanks::Drop).unwrap();
    let saved = save(&doc);
    saved
        .strip_prefix("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
        .unwrap()
        .trim_end()
        .to_owned()
}

#[test]
fn blanks_go_as_libxml2_guesses_them_ignorable() {
    for (input, kept) in [
        ("<svg> x<g> <a/></g></svg>", "<svg> x<g><a></a></g></svg>"),
        (
            "<svg><g space=\"preserve\"> <a/></g></svg>",
            "<svg><g space=\"preserve\"><a></a></g></svg>",
        ),
        (
            "<svg xml:space=\"preserve\"><g xml:space=\"default\"> <a/></g></svg>",
            "<svg xml:space=\"preserve\"><g xml:space=\"default\"><a></a></g></svg>",
        ),
        ("<svg><g/>\r<g/></svg>", "<svg><g></g><g></g></svg>"),
        (
            "<svg><g/>x<g/> <g/></svg>",
            "<svg><g></g>x<g></g><g></g></svg>",
        ),
        (
            "<svg><g/> x<g/> <g/></svg>",
            "<svg><g></g> x<g></g> <g></g></svg>",
        ),
        (
            "<svg a=\"x\r\ny\">a\tb\r\nc>a]]b]x>\u{e9}]x>\u{e9}]]x</svg>",
            "<svg a=\"x y\">a\tb\nc&gt;a]]b]x&gt;\u{e9}]x&gt;\u{e9}]]x</svg>",
        ),
    ] {
        assert_eq!(dropped(input), kept, "{input}");
    }
    assert_eq!(
        parse(b"<svg><!ab-->x</svg>", Blanks::Drop).err(),
        Some(Refusal::Rejected)
    );
}

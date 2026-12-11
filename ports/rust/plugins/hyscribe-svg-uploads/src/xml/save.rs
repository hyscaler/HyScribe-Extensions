// SPDX-License-Identifier: AGPL-3.0-or-later

//! `saveXML($document, LIBXML_NOEMPTYTAG)` without formatting: libxml2
//! 2.9.14's serializer, as PHP calls it, which names UTF-8 as the encoding
//! of a document that declares none.

use std::fmt::Write as _;

use super::{Doc, Id, Kind};

pub(crate) fn save(doc: &Doc) -> String {
    let mut out = String::from("<?xml version=\"1.0\" encoding=");
    quoted(&mut out, doc.encoding.as_deref().unwrap_or("UTF-8"));
    match doc.standalone {
        Some(true) => out.push_str(" standalone=\"yes\""),
        Some(false) => out.push_str(" standalone=\"no\""),
        None => {}
    }
    out.push_str("?>\n");
    for child in doc.children(0) {
        node(doc, child, &mut out);
        out.push('\n');
    }
    out
}

/// A node and its subtree; elements with no children as a start and an
/// end tag, comments and processing instructions not at all.
fn node(doc: &Doc, top: Id, out: &mut String) {
    let mut stack: Vec<(Id, &Kind, bool)> = doc
        .node(top)
        .map(|node| (top, &node.kind, false))
        .into_iter()
        .collect();
    while let Some((id, kind, closing)) = stack.pop() {
        match kind {
            Kind::Element(element) => {
                let name = doc.qualified(element.namespace, &element.name);
                if closing {
                    let _ = write!(out, "</{name}>");
                    continue;
                }
                let _ = write!(out, "<{name}");
                for namespace in element
                    .declarations
                    .iter()
                    .filter_map(|&index| doc.namespaces.get(index))
                {
                    out.push_str(" xmlns");
                    if let Some(prefix) = &namespace.prefix {
                        let _ = write!(out, ":{prefix}");
                    }
                    out.push('=');
                    quoted(out, &namespace.uri);
                }
                for attribute in &element.attributes {
                    let _ = write!(
                        out,
                        " {}=\"",
                        doc.qualified(attribute.namespace, &attribute.name)
                    );
                    escape(out, &attribute.value, true);
                    out.push('"');
                }
                out.push('>');
                stack.push((id, kind, true));
                let children: Vec<(Id, &Kind, bool)> = doc
                    .children(id)
                    .filter_map(|child| doc.node(child).map(|node| (child, &node.kind, false)))
                    .collect();
                stack.extend(children.into_iter().rev());
            }
            Kind::Text(text) | Kind::CData(text) => escape(out, text, false),
            Kind::Document | Kind::Other => {}
        }
    }
}

/// `xmlEscapeContent()` for text, `xmlBufAttrSerializeTxtContent()` for
/// attribute values.
fn escape(out: &mut String, text: &str, attribute: bool) {
    for c in text.chars() {
        match c {
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '&' => out.push_str("&amp;"),
            '\r' => out.push_str("&#13;"),
            '"' if attribute => out.push_str("&quot;"),
            '\n' if attribute => out.push_str("&#10;"),
            '\t' if attribute => out.push_str("&#9;"),
            _ => out.push(c),
        }
    }
}

/// `xmlBufWriteQuotedString()`: double quotes, or single ones around a
/// value with a double quote, and `&quot;` only when it holds both.
fn quoted(out: &mut String, value: &str) {
    if !value.contains('"') {
        let _ = write!(out, "\"{value}\"");
    } else if !value.contains('\'') {
        let _ = write!(out, "'{value}'");
    } else {
        let _ = write!(out, "\"{}\"", value.replace('"', "&quot;"));
    }
}

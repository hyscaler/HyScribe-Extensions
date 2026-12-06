// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Sanitizer::sanitizeDocument()` after loading: the root checks, white
//! space collapsed, then `startClean()` over every node.

use crate::Refusal;
use crate::allowed::{ATTRIBUTES, TAGS, contains};
use crate::prepass::find_ci;
use crate::xml::{Attribute, Doc, Element, Id, Kind, XLINK};

const SVG: &str = "http://www.w3.org/2000/svg";

/// `$inertAttributes`: attributes that never hold a URL.
const INERT: [&str; 14] = [
    "alt",
    "class",
    "for",
    "id",
    "label",
    "name",
    "pattern",
    "placeholder",
    "role",
    "summary",
    "title",
    "value",
    "style",
    "xmlns",
];

/// Checks the root, collapses white space and cleans the tree.
pub(crate) fn clean(doc: &mut Doc) -> Result<(), Refusal> {
    let root = doc.root().ok_or(Refusal::Rejected)?;
    let (name, namespace) = doc
        .element(root)
        .map(|element| {
            (
                doc.qualified(element.namespace, &element.name),
                doc.uri(element.namespace).map(str::to_owned),
            )
        })
        .unwrap_or_default();
    if name != "svg" || namespace.as_deref().is_some_and(|uri| uri != SVG) {
        return Err(Refusal::Rejected);
    }
    collapse_values(doc);
    let mut pending: Vec<Id> = doc.children(0).collect();
    while let Some(id) = pending.pop() {
        match take(doc, id) {
            Kind::Element(mut element) => {
                let keep = clean_element(doc, id, &mut element, namespace.as_deref())?;
                put(doc, id, Kind::Element(element));
                if keep {
                    pending.extend(doc.children(id));
                } else {
                    doc.unlink(id);
                }
            }
            Kind::CData(text) => {
                let parent = doc
                    .node(id)
                    .and_then(|node| node.parent)
                    .unwrap_or_default();
                doc.insert(parent, Kind::Text(text), Some(id));
                doc.unlink(id);
            }
            Kind::Other => doc.unlink(id),
            kind @ (Kind::Text(_) | Kind::Document) => put(doc, id, kind),
        }
    }
    Ok(())
}

fn take(doc: &mut Doc, id: Id) -> Kind {
    doc.nodes
        .get_mut(id)
        .map(|node| std::mem::replace(&mut node.kind, Kind::Document))
        .unwrap_or(Kind::Document)
}

fn put(doc: &mut Doc, id: Id, kind: Kind) {
    let _ = doc
        .nodes
        .get_mut(id)
        .map(|node| std::mem::replace(&mut node.kind, kind));
}

/// `collapseWhitespace()`: runs of white space in text and attribute
/// values become one space before anything is checked.
fn collapse_values(doc: &mut Doc) {
    for node in &mut doc.nodes {
        match &mut node.kind {
            Kind::Element(element) => {
                for attribute in &mut element.attributes {
                    attribute.value = collapse(&attribute.value);
                }
            }
            Kind::Text(text) | Kind::CData(text) => *text = collapse(text),
            Kind::Document | Kind::Other => {}
        }
    }
}

/// PCRE's `\s+` replaced by a space, over ASCII white space.
pub(crate) fn collapse(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut space = false;
    for c in text.chars() {
        let white = matches!(c, ' ' | '\t' | '\n' | '\r' | '\u{B}' | '\u{C}');
        if !white {
            out.push(c);
        } else if !space {
            out.push(' ');
        }
        space = white;
    }
    out
}

/// One element of `startClean()`; false when it is to be taken out.
fn clean_element(
    doc: &Doc,
    id: Id,
    element: &mut Element,
    root_namespace: Option<&str>,
) -> Result<bool, Refusal> {
    let tag = doc.qualified(element.namespace, &element.name);
    let lower = tag.to_ascii_lowercase();
    let stray_use = element.name.eq_ignore_ascii_case("use")
        && (tag != "use" || doc.uri(element.namespace) != root_namespace);
    if !contains(TAGS, &lower) || stray_use {
        return Ok(false);
    }
    clean_hrefs(doc, id, element, "").and_then(|()| {
        element.attributes.retain(|attribute| {
            !doc.qualified(attribute.namespace, &attribute.name)
                .eq_ignore_ascii_case("xlink:href")
                || doc.uri(attribute.namespace) == Some(XLINK)
        });
        clean_hrefs(doc, id, element, "xlink")
    })?;
    clean_attributes(doc, element);
    let dirty_use = lower == "use"
        && href(doc, element).is_some_and(|href| truthy(href) && !href.starts_with('#'));
    let breaking_font = lower == "font"
        && element.attributes.iter().any(|attribute| {
            matches!(
                doc.qualified(attribute.namespace, &attribute.name)
                    .to_ascii_lowercase()
                    .as_str(),
                "face" | "color" | "size"
            )
        });
    Ok(!dirty_use && !breaking_font)
}

/// `cleanHrefAttributes()`: unsafe `href` (or `xlink:href`) values go,
/// and a name in another case is set again in lower case at the end.
fn clean_hrefs(doc: &Doc, id: Id, element: &mut Element, prefix: &str) -> Result<(), Refusal> {
    let relevant: Vec<Attribute> = element
        .attributes
        .iter()
        .filter(|attribute| {
            attribute.name.eq_ignore_ascii_case("href")
                && doc
                    .prefix(attribute.namespace)
                    .unwrap_or("")
                    .eq_ignore_ascii_case(prefix)
        })
        .cloned()
        .collect();
    for attribute in relevant {
        let name = doc.qualified(attribute.namespace, &attribute.name);
        let canonical = name.to_ascii_lowercase();
        let safe = href_safe(&attribute.value);
        if safe && (contains(ATTRIBUTES, &name) || !contains(ATTRIBUTES, &canonical)) {
            continue;
        }
        element
            .attributes
            .retain(|other| other.name != attribute.name || other.namespace != attribute.namespace);
        if !safe {
            continue;
        }
        if prefix.is_empty() {
            if element.plain(&canonical).is_none() {
                element.attributes.push(Attribute {
                    name: canonical,
                    namespace: None,
                    value: attribute.value,
                });
            }
        } else if !element
            .attributes
            .iter()
            .any(|other| other.name == "href" && doc.uri(other.namespace) == Some(XLINK))
        {
            let namespace = xlink_namespace(doc, id, element).ok_or(Refusal::Unsupported(
                "XLink declared as the default namespace",
            ))?;
            element.attributes.push(Attribute {
                name: "href".to_owned(),
                namespace: Some(namespace),
                value: attribute.value,
            });
        }
    }
    Ok(())
}

/// The namespace `setAttributeNS()` finds for XLink: the nearest
/// declaration in scope (`xmlSearchNsByHref()`), if it has a prefix.
fn xlink_namespace(doc: &Doc, id: Id, element: &Element) -> Option<usize> {
    let mut redeclared: Vec<Option<&str>> = Vec::new();
    let ancestors = std::iter::successors(doc.node(id).and_then(|node| node.parent), |&node| {
        doc.node(node).and_then(|node| node.parent)
    });
    std::iter::once(element.declarations.as_slice())
        .chain(
            ancestors
                .filter_map(|node| doc.element(node))
                .map(|ancestor| ancestor.declarations.as_slice()),
        )
        .find_map(|declarations| {
            let namespaces: Vec<(usize, Option<&str>, &str)> = declarations
                .iter()
                .filter_map(|&index| {
                    doc.namespaces.get(index).map(|namespace| {
                        (index, namespace.prefix.as_deref(), namespace.uri.as_str())
                    })
                })
                .collect();
            let found = namespaces
                .iter()
                .find(|(_, prefix, uri)| *uri == XLINK && !redeclared.contains(prefix))
                .copied();
            redeclared.extend(namespaces.iter().map(|(_, prefix, _)| *prefix));
            found
        })
        .and_then(|(index, prefix, _)| prefix.map(|_| index))
}

/// `cleanAttributesOnWhitelist()`.
fn clean_attributes(doc: &Doc, element: &mut Element) {
    element.attributes.retain(|attribute| {
        let name = doc.qualified(attribute.namespace, &attribute.name);
        let lower = name.to_ascii_lowercase();
        let marked = lower.starts_with("aria-") || lower.starts_with("data-");
        let unsafe_ = (!contains(ATTRIBUTES, &lower) && !marked)
            || (lower == "id" && name != "id")
            || (!INERT.contains(&lower.as_str())
                && !marked
                && unsafe_scheme(&attribute.value, lower == "srcset"))
            || (lower == "attributename"
                && find_ci(attribute.value.as_bytes(), b"href", 0).is_some())
            || (find_ci(name.as_bytes(), b"href", 0).is_some() && !href_safe(&attribute.value));
        !unsafe_
    });
}

/// `isHrefSafeValue()`.
fn href_safe(value: &str) -> bool {
    const STARTS: [&str; 14] = [
        "#",
        "/",
        "https://",
        "http://",
        "data:image/png",
        "data:image/gif",
        "data:image/jpg",
        "data:image/jpe",
        "data:image/pjp",
        "data:img/png",
        "data:img/gif",
        "data:img/jpg",
        "data:img/jpe",
        "data:img/pjp",
    ];
    !truthy(value) || STARTS.iter().any(|start| value.starts_with(start))
}

/// `hasUnsafeUrlScheme()`: a script URL, or a data URL other than an
/// image, at the start (or, for a list, after any comma), control
/// characters ignored.
fn unsafe_scheme(value: &str, list: bool) -> bool {
    let value: Vec<u8> = value
        .bytes()
        .filter(|byte| !byte.is_ascii_control())
        .collect();
    let commas = value
        .iter()
        .enumerate()
        .filter(|(_, byte)| list && **byte == b',')
        .map(|(at, _)| at + 1);
    std::iter::once(0).chain(commas).any(|start| {
        let rest = value.get(start..).unwrap_or_default();
        let rest = rest
            .get(rest.iter().take_while(|byte| **byte == b' ').count()..)
            .unwrap_or_default();
        let starts = |prefix: &[u8]| {
            rest.get(..prefix.len())
                .is_some_and(|head| head.eq_ignore_ascii_case(prefix))
        };
        starts(b"javascript:")
            || starts(b"vbscript:")
            || (starts(b"data:")
                && !rest.get(5..).is_some_and(|tail| {
                    tail.get(..6)
                        .is_some_and(|head| head.eq_ignore_ascii_case(b"image/"))
                }))
    })
}

/// The port's own check after cleaning: PHP keeps style sheets and `style`
/// attributes whole, so CSS that could run script is refused instead.
pub(crate) fn check_css(doc: &Doc) -> Result<(), Refusal> {
    let mut pending: Vec<(Id, bool)> = vec![(0, false)];
    while let Some((id, in_style)) = pending.pop() {
        let in_style = match doc.node(id).map(|node| &node.kind) {
            Some(Kind::Element(element)) => {
                let styled = element.attributes.iter().any(|attribute| {
                    attribute.name.eq_ignore_ascii_case("style") && risky_css(&attribute.value)
                });
                if styled {
                    return Err(Refusal::Unsupported(RISKY_CSS));
                }
                in_style || element.name.eq_ignore_ascii_case("style")
            }
            Some(Kind::Text(text)) if in_style && risky_css(text) => {
                return Err(Refusal::Unsupported(RISKY_CSS));
            }
            _ => in_style,
        };
        pending.extend(doc.children(id).map(|child| (child, in_style)));
    }
    Ok(())
}

const RISKY_CSS: &str =
    "CSS with a script URL, expression(), a binding, a data URL other than an image or an escape";

/// CSS with comments, white space and case set aside that holds what old
/// engines ran as script, or a backslash escape that could hide it.
fn risky_css(css: &str) -> bool {
    let lower = css.to_ascii_lowercase();
    let mut plain = String::with_capacity(lower.len());
    let mut rest = lower.as_str();
    while let Some(start) = rest.find("/*") {
        plain.push_str(rest.get(..start).unwrap_or_default());
        rest = rest
            .get(start + 2..)
            .and_then(|tail| tail.find("*/").and_then(|end| tail.get(end + 2..)))
            .unwrap_or_default();
    }
    plain.push_str(rest);
    plain.retain(|c| c > ' ' && c != '\u{7F}');
    let data_not_image = plain.match_indices("data:").any(|(at, _)| {
        !plain
            .get(at + 5..)
            .is_some_and(|tail| tail.starts_with("image/"))
    });
    data_not_image
        || plain.contains('\\')
        || [
            "expression(",
            "javascript:",
            "vbscript:",
            "-moz-binding",
            "behavior:",
        ]
        .iter()
        .any(|needle| plain.contains(needle))
}

/// A PHP string's truth: neither empty nor `"0"`.
fn truthy(value: &str) -> bool {
    !value.is_empty() && value != "0"
}

/// `Helper::getElementHref()` on a cleaned element: `href`, else XLink's.
/// Its last case, an `href` spelled otherwise, cannot remain after cleaning.
pub(crate) fn href<'a>(doc: &Doc, element: &'a Element) -> Option<&'a str> {
    element
        .plain("href")
        .or_else(|| {
            element.attributes.iter().find(|attribute| {
                attribute.name == "href" && doc.uri(attribute.namespace) == Some(XLINK)
            })
        })
        .map(|attribute| attribute.value.as_str())
}

#[cfg(test)]
mod tests;

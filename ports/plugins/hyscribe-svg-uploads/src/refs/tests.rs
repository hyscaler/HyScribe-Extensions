// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn references_are_trimmed_and_percent_decoded() {
    assert_eq!(
        id_reference(Some(" \t#a%41%4g%\n%2 ")),
        Some(b"aA%4g%%2".to_vec())
    );
    assert_eq!(id_reference(Some("#%FF")), Some(vec![0xFF]));
    assert_eq!(id_reference(Some("a#b")), None);
    assert_eq!(id_reference(Some("   ")), None);
    assert_eq!(id_reference(None), None);
}

fn resolver(body: &str) -> Resolver {
    let svg = format!("<svg xmlns=\"http://www.w3.org/2000/svg\">{body}</svg>");
    let mut doc = crate::xml::parse(svg.as_bytes(), crate::xml::Blanks::Drop).unwrap();
    let mut resolver = Resolver::default();
    resolver.collect(&mut doc);
    resolver
}

/// Subjects `g0` to `g{last}`, each using the one before; `g0` uses `g{first}`.
fn chain(last: usize, first: Option<usize>) -> String {
    let head = first.map_or(String::new(), |first| format!("<use href=\"#g{first}\"/>"));
    let mut body = format!("<g id=\"g0\">{head}</g>");
    for i in 1..=last {
        body.push_str(&format!("<g id=\"g{i}\"><use href=\"#g{}\"/></g>", i - 1));
    }
    body
}

#[test]
fn loops_are_found_on_the_path_within_the_limit() {
    assert_eq!(resolver(&chain(1, Some(1))).has_loop(0), Ok(true));
    assert_eq!(resolver(&chain(13, Some(13))).has_loop(0), Ok(true));
    assert_eq!(resolver(&chain(14, None)).has_loop(14), Ok(false));
    assert_eq!(resolver(&chain(15, None)).has_loop(15), Err(()));
}

#[test]
fn rendered_uses_count_each_subject_once() {
    let mut body = String::from("<g id=\"n0\"/>");
    for k in 1..=60 {
        let before = k - 1;
        body.push_str(&format!(
            "<g id=\"a{k}\"><use href=\"#n{before}\"/></g><g id=\"b{k}\"><use href=\"#n{before}\"/></g><g id=\"n{k}\"><use href=\"#a{k}\"/><use href=\"#b{k}\"/></g>"
        ));
    }
    let mut resolver = resolver(&body);
    let last = resolver.subjects.len() - 1;
    assert_eq!(resolver.rendered_uses(last), 4_611_686_018_427_387_900);
}

#[test]
fn wide_reference_graphs_are_searched_once() {
    let mut body = String::new();
    for level in 0..15 {
        for node in 0..10 {
            body.push_str(&format!("<g id=\"l{level}n{node}\">"));
            if level > 0 {
                for used in 0..10 {
                    body.push_str(&format!("<use href=\"#l{}n{used}\"/>", level - 1));
                }
            }
            body.push_str("</g>");
        }
    }
    let mut resolver = resolver(&body);
    resolver.determine_invalid();
    assert!(!resolver.marked);
}

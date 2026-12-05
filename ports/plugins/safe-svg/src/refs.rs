// SPDX-License-Identifier: AGPL-3.0-or-later

//! The `<use>` limits of svg-sanitize: duplicate ids that `<use>` points
//! at, then `ElementReference\Resolver` and `Subject` measuring the
//! reference graph, and `removeUnsafeUseElements()`.
//!
//! PHP compares DOM nodes with `in_array()`'s loose `==`, under which any
//! two elements are equal: once one element is marked for removal, every
//! `<use>` is removed and no further subject is checked. This keeps that.

use std::collections::{HashMap, HashSet};

use crate::clean::href;
use crate::xml::{Doc, Element, Id};

/// `$useNestingLimit`.
const NESTING_LIMIT: i64 = 15;
/// `$useThreshold`.
const USE_THRESHOLD: u64 = 1000;

/// An element with an id, with the subjects it uses (with how often) and
/// the subjects nested in it.
struct Subject {
    element: Id,
    uses: Vec<(usize, u64)>,
    contained: Vec<usize>,
    loop_free_depth: Option<i64>,
    rendered: Option<u64>,
    counting: bool,
}

/// A subject being searched for loops: its level, next edge and the
/// deepest loop-free nesting found below it.
#[derive(Clone, Copy)]
struct Frame {
    subject: usize,
    level: i64,
    edge: usize,
    depth: i64,
}

#[derive(Default)]
struct Resolver {
    subjects: Vec<Subject>,
    by_id: HashMap<Vec<u8>, usize>,
    /// Where a subject's use of another sits in its `uses`.
    use_slots: HashMap<(usize, usize), usize>,
    /// Some element is marked for removal.
    marked: bool,
    /// The subjects on the current loop search's path, by search.
    generation: u32,
    on_path: Vec<u32>,
}

/// `removeDuplicateIds()`, then the reference checks.
pub(crate) fn check(doc: &mut Doc) {
    remove_duplicate_ids(doc);
    let mut resolver = Resolver::default();
    resolver.collect(doc);
    resolver.determine_invalid();
    doc.walk(0, |doc, id| {
        let remove = doc
            .element(id)
            .filter(|element| doc.qualified(element.namespace, &element.name) == "use")
            .is_some_and(|element| resolver.marked || resolver.exceeds_threshold(doc, element));
        if remove {
            doc.unlink(id);
        }
    });
}

/// `removeDuplicateIds()`: of elements sharing an id some `<use>` points
/// at, only the first keeps it.
fn remove_duplicate_ids(doc: &mut Doc) {
    let mut referenced = HashSet::new();
    doc.walk(0, |doc, id| {
        if let Some(reference) = doc
            .element(id)
            .filter(|element| doc.qualified(element.namespace, &element.name) == "use")
            .and_then(|element| id_reference(href(doc, element)))
        {
            referenced.insert(reference);
        }
    });
    let mut seen = HashSet::new();
    doc.walk(0, |doc, id| {
        if let Some(element) = doc.element_mut(id)
            && let Some(key) = element
                .plain("id")
                .map(|attribute| attribute.value.as_bytes().to_vec())
            && referenced.contains(&key)
            && !seen.insert(key)
        {
            element
                .attributes
                .retain(|attribute| attribute.namespace.is_some() || attribute.name != "id");
        }
    });
}

/// `Helper::extractIdReferenceFromHref()`: the id after `#`, percent
/// decoded as `rawurldecode()` does.
fn id_reference(href: Option<&str>) -> Option<Vec<u8>> {
    let href = href?.as_bytes();
    let start = href
        .iter()
        .position(|byte| *byte > 0x20)
        .unwrap_or(href.len());
    let end = href
        .iter()
        .rposition(|byte| *byte > 0x20)
        .map_or(start, |end| end + 1);
    let href: Vec<u8> = href
        .get(start..end)
        .unwrap_or_default()
        .iter()
        .copied()
        .filter(|byte| !matches!(byte, b'\t' | b'\n' | b'\r'))
        .collect();
    let rest = href.strip_prefix(b"#")?;
    let mut decoded = Vec::with_capacity(rest.len());
    let mut i = 0;
    while let Some(&byte) = rest.get(i) {
        let hex = rest
            .get(i + 1..i + 3)
            .and_then(|digits| std::str::from_utf8(digits).ok())
            .and_then(|digits| {
                digits
                    .bytes()
                    .all(|digit| digit.is_ascii_hexdigit())
                    .then(|| u8::from_str_radix(digits, 16).ok())
                    .flatten()
            });
        match hex.filter(|_| byte == b'%') {
            Some(value) => {
                decoded.push(value);
                i += 3;
            }
            None => {
                decoded.push(byte);
                i += 1;
            }
        }
    }
    Some(decoded)
}

impl Resolver {
    /// `collectIdentifiedElements()` and `processReferences()`.
    fn collect(&mut self, doc: &mut Doc) {
        doc.walk(0, |doc, id| {
            if let Some(key) = doc
                .element(id)
                .and_then(|element| element.plain("id"))
                .map(|attribute| attribute.value.as_bytes().to_vec())
                && !self.by_id.contains_key(&key)
            {
                self.by_id.insert(key, self.subjects.len());
                self.subjects.push(Subject {
                    element: id,
                    uses: Vec::new(),
                    contained: Vec::new(),
                    loop_free_depth: None,
                    rendered: None,
                    counting: false,
                });
            }
        });
        self.on_path = vec![0; self.subjects.len()];
        let namespace = doc
            .root()
            .and_then(|root| doc.element(root))
            .and_then(|element| doc.uri(element.namespace))
            .unwrap_or("");
        self.walk_references(doc, 0, None, &mut HashSet::new(), namespace);
    }

    /// `walkReferences()`: each subject's nearest enclosing subject, and
    /// each `<use>`'s reference from its nearest subject.
    fn walk_references(
        &mut self,
        doc: &Doc,
        id: Id,
        mut nearest: Option<usize>,
        ancestors: &mut HashSet<Vec<u8>>,
        namespace: &str,
    ) {
        let element = doc.element(id);
        let mut own = None;
        if let Some(key) = element
            .and_then(|element| element.plain("id"))
            .map(|attribute| attribute.value.as_bytes().to_vec())
        {
            if let Some(&subject) = self
                .by_id
                .get(&key)
                .filter(|&&subject| self.subjects.get(subject).is_some_and(|s| s.element == id))
            {
                if let Some(outer) = nearest.and_then(|outer| self.subjects.get_mut(outer)) {
                    outer.contained.push(subject);
                }
                nearest = Some(subject);
            }
            if ancestors.insert(key.clone()) {
                own = Some(key);
            }
        }
        if let Some(element) = element.filter(|element| {
            element.name == "use" && doc.uri(element.namespace).unwrap_or("") == namespace
        }) {
            self.add_reference(doc, element, nearest, ancestors);
        }
        for child in doc.children(id) {
            self.walk_references(doc, child, nearest, ancestors, namespace);
        }
        if let Some(key) = own {
            ancestors.remove(&key);
        }
    }

    /// `addReference()`: a `<use>` of an ancestor's id is marked; any other
    /// counts for its nearest subject.
    fn add_reference(
        &mut self,
        doc: &Doc,
        element: &Element,
        nearest: Option<usize>,
        ancestors: &HashSet<Vec<u8>>,
    ) {
        let Some((key, referenced)) = id_reference(href(doc, element))
            .and_then(|key| self.by_id.get(&key).map(|&subject| (key, subject)))
        else {
            return;
        };
        if ancestors.contains(&key) {
            self.marked = true;
            return;
        }
        if let Some(nearest) = nearest {
            let slot = *self
                .use_slots
                .entry((nearest, referenced))
                .or_insert_with(|| {
                    self.subjects
                        .get(nearest)
                        .map_or(0, |subject| subject.uses.len())
                });
            self.subjects
                .get_mut(nearest)
                .into_iter()
                .for_each(|subject| match subject.uses.get_mut(slot) {
                    Some(usage) => usage.1 += 1,
                    None => subject.uses.push((referenced, 1)),
                });
        }
    }

    /// `determineInvalidSubjects()`: a loop (which runs through a `<use>`) or
    /// nesting past the limit marks every `<use>` for removal.
    fn determine_invalid(&mut self) {
        for subject in 0..self.subjects.len() {
            if self.marked {
                return;
            }
            self.marked = self.has_loop(subject).unwrap_or(true);
        }
    }

    /// A subject's edge: the subject it uses (with how often) or nests.
    fn edge(&self, subject: usize, edge: usize) -> Option<(usize, Option<u64>)> {
        self.subjects
            .get(subject)
            .and_then(|found| match found.uses.get(edge) {
                Some(&(child, times)) => Some((child, Some(times))),
                None => found
                    .contained
                    .get(edge - found.uses.len())
                    .map(|&child| (child, None)),
            })
    }

    fn set_path(&mut self, subject: usize, generation: u32) {
        self.on_path
            .get_mut(subject)
            .into_iter()
            .for_each(|mark| *mark = generation);
    }

    /// `hasInfiniteLoop()`: whether a subject reaches itself through uses and
    /// nesting; `Err` where uses nest past the limit.
    fn has_loop(&mut self, start: usize) -> Result<bool, ()> {
        self.generation += 1;
        let generation = self.generation;
        let mut frames: Vec<Frame> = Vec::new();
        let mut entering = Some((start, 1));
        loop {
            if let Some((subject, level)) = entering.take() {
                if level > NESTING_LIMIT || self.on_path.get(subject) == Some(&generation) {
                    for frame in &frames {
                        self.set_path(frame.subject, 0);
                    }
                    return if level > NESTING_LIMIT {
                        Err(())
                    } else {
                        Ok(true)
                    };
                }
                let memo = self
                    .subjects
                    .get(subject)
                    .and_then(|found| found.loop_free_depth);
                if !memo.is_some_and(|depth| level + depth - 1 <= NESTING_LIMIT) {
                    self.set_path(subject, generation);
                    frames.push(Frame {
                        subject,
                        level,
                        edge: 0,
                        depth: 1,
                    });
                }
            }
            let Some(mut frame) = frames.last().copied() else {
                return Ok(false);
            };
            if let Some((child, times)) = frame
                .edge
                .checked_sub(1)
                .and_then(|edge| self.edge(frame.subject, edge))
            {
                let child_depth = self
                    .subjects
                    .get(child)
                    .and_then(|found| found.loop_free_depth)
                    .unwrap_or(0);
                frame.depth = frame.depth.max(child_depth + i64::from(times.is_some()));
            }
            let next = self.edge(frame.subject, frame.edge);
            frame.edge += 1;
            match next {
                Some((child, times)) => {
                    entering = Some((child, frame.level + i64::from(times.is_some())));
                    frames.last_mut().into_iter().for_each(|top| *top = frame);
                }
                None => {
                    frames.pop();
                    self.subjects
                        .get_mut(frame.subject)
                        .into_iter()
                        .for_each(|found| found.loop_free_depth = Some(frame.depth));
                    self.set_path(frame.subject, 0);
                }
            }
        }
    }

    /// `isUseTagExceedingThreshold()`.
    fn exceeds_threshold(&mut self, doc: &Doc, element: &Element) -> bool {
        id_reference(href(doc, element))
            .and_then(|key| self.by_id.get(&key).copied())
            .is_some_and(|subject| self.rendered_uses(subject) >= USE_THRESHOLD)
    }

    /// `countRenderedUse()`: every `<use>` a subject renders, at every
    /// level, saturating where PHP's integer would overflow.
    fn rendered_uses(&mut self, start: usize) -> u64 {
        // A frame: subject, next edge, count so far.
        let mut frames: Vec<(usize, usize, u64)> = Vec::new();
        let mut entering = Some(start);
        let mut returned = 0;
        loop {
            if let Some(subject) = entering.take() {
                match self.subjects.get_mut(subject) {
                    Some(found) if found.rendered.is_none() && !found.counting => {
                        found.counting = true;
                        frames.push((subject, 0, 0));
                    }
                    found => returned = found.and_then(|found| found.rendered).unwrap_or(0),
                }
            }
            let Some(mut frame) = frames.last().copied() else {
                return returned;
            };
            if let Some((_, times)) = frame
                .1
                .checked_sub(1)
                .and_then(|edge| self.edge(frame.0, edge))
            {
                let added = times.map_or(returned, |times| {
                    times.saturating_mul(returned.saturating_add(1))
                });
                frame.2 = frame.2.saturating_add(added);
            }
            let next = if frame.2 == u64::MAX {
                None
            } else {
                self.edge(frame.0, frame.1)
            };
            frame.1 += 1;
            match next {
                Some((child, _)) => {
                    entering = Some(child);
                    frames.last_mut().into_iter().for_each(|top| *top = frame);
                }
                None => {
                    frames.pop();
                    returned = frame.2;
                    self.subjects
                        .get_mut(frame.0)
                        .into_iter()
                        .for_each(|found| {
                            found.counting = false;
                            found.rendered = Some(returned);
                        });
                }
            }
        }
    }
}

#[cfg(test)]
mod tests;

// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Red_Regex`'s `preg_match()` and `preg_replace()` on a Pike VM, linear in
//! the subject; past PCRE2's match limit PHP finds nothing, this finds the match.

use alloc::vec;
use alloc::vec::Vec;

mod parse;

use parse::{Look, Node, Set};

/// Why a pattern has no answer here.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Error {
    /// PCRE2 refuses it, so PHP answers no match and no replacement.
    Invalid,
    /// PCRE2 compiles it but this engine does not run it.
    Unsupported,
}

/// Instructions past which a pattern is left unsupported, which bounds a
/// match's time by this times the subject's length.
const MAX_PROGRAM: usize = 4096;

/// Slot value of a group that took no part.
const UNSET: usize = usize::MAX;

static EMPTY: Node = Node::EMPTY;

#[derive(Clone, Copy, Debug)]
enum Inst {
    Bytes(Set),
    Split(usize, usize),
    Jmp(usize),
    Save(usize),
    Look(Look),
    Match,
}

/// A compiled pattern.
#[derive(Debug)]
pub struct Regex {
    program: Vec<Inst>,
    slots: usize,
}

impl Regex {
    /// `Red_Regex::get_regex()` of an already decoded pattern: `@` escaped,
    /// between `@` delimiters, with `s` and, when `caseless`, `i`.
    pub fn redirection(pattern: &[u8], caseless: bool) -> Result<Regex, Error> {
        let mut escaped = Vec::with_capacity(pattern.len());
        for &byte in pattern {
            if byte == b'@' {
                escaped.push(b'\\');
            }
            escaped.push(byte);
        }
        // PHP ends the pattern at the first `@` not after a backslash; any
        // earlier than the last leaves `@` among the modifiers.
        let mut at = 0;
        while let Some(&byte) = escaped.get(at) {
            match byte {
                b'\\' => at += 2,
                b'@' => return Err(Error::Invalid),
                _ => at += 1,
            }
        }
        let (node, groups) = parse::parse(&escaped, caseless)?;
        let mut compiler = Compiler {
            program: vec![Inst::Save(0)],
            full: false,
        };
        compiler.node(&node);
        compiler.push(Inst::Save(1));
        compiler.push(Inst::Match);
        if compiler.full {
            return Err(Error::Unsupported);
        }
        Ok(Regex {
            program: compiler.program,
            slots: 2 * (groups + 1),
        })
    }

    /// `preg_match( $regex, $subject ) > 0`.
    pub fn is_match(&self, subject: &[u8]) -> bool {
        self.search(subject, 0, false, false).is_some()
    }

    /// `preg_replace( $regex, $replacement, $subject )`.
    pub fn replace(&self, replacement: &[u8], subject: &[u8]) -> Vec<u8> {
        let mut out = Vec::new();
        let mut start = 0;
        let mut copied = 0;
        let mut not_empty = false;
        loop {
            match self.search(subject, start, not_empty, true) {
                Some(slots) => {
                    let (begin, end) = (slot(&slots, 0), slot(&slots, 1));
                    out.extend_from_slice(subject.get(copied..begin).unwrap_or_default());
                    expand(replacement, &slots, subject, &mut out);
                    copied = end;
                    start = end;
                    not_empty = begin == end;
                }
                None if not_empty => {
                    // After an empty match PHP tries again there for a
                    // longer one, then steps one byte on.
                    start += 1;
                    not_empty = false;
                }
                None => {
                    out.extend_from_slice(subject.get(copied..).unwrap_or_default());
                    return out;
                }
            }
        }
    }

    /// The leftmost first match from `start`, as PCRE2 backtracks to it;
    /// `not_empty` is `PCRE2_ANCHORED | PCRE2_NOTEMPTY_ATSTART`.
    fn search(
        &self,
        subject: &[u8],
        start: usize,
        not_empty: bool,
        captures: bool,
    ) -> Option<Vec<usize>> {
        let size = self.program.len();
        let slots = if captures { self.slots } else { 0 };
        let mut current = Threads::new(size, slots);
        let mut next = Threads::new(size, slots);
        let mut found: Option<Vec<usize>> = None;
        let mut scratch = vec![UNSET; slots];
        for at in start..=subject.len() {
            if found.is_none() && (at == start || !not_empty) {
                scratch.fill(UNSET);
                self.add(
                    &mut current,
                    0,
                    Context { subject, at, start },
                    &mut scratch,
                );
            }
            // No thread left: done once found, or when anchored at `start`.
            if current.pcs.is_empty() {
                if found.is_some() {
                    break;
                }
                if not_empty {
                    break;
                }
            }
            next.clear();
            for index in 0..current.pcs.len() {
                let pc = current.pcs.get(index).copied().unwrap_or_default();
                let saved = current.slots(index);
                match self.program.get(pc) {
                    Some(Inst::Bytes(set)) => {
                        if subject.get(at).is_some_and(|&byte| set.has(byte)) {
                            scratch.copy_from_slice(saved);
                            self.add(
                                &mut next,
                                pc + 1,
                                Context {
                                    subject,
                                    at: at + 1,
                                    start,
                                },
                                &mut scratch,
                            );
                        }
                    }
                    Some(Inst::Match) if !(not_empty && at == start) => {
                        found = Some(saved.to_vec());
                        if !captures {
                            return found;
                        }
                        break;
                    }
                    _ => {}
                }
            }
            core::mem::swap(&mut current, &mut next);
        }
        found
    }

    /// Follows `pc`'s jumps, splits, saves and assertions at `at`, adding
    /// each byte test and match it reaches to `threads` in priority order.
    fn add(&self, threads: &mut Threads, pc: usize, context: Context, slots: &mut [usize]) {
        enum Step {
            Visit(usize),
            Restore(usize, usize),
        }
        let mut stack = vec![Step::Visit(pc)];
        while let Some(step) = stack.pop() {
            let pc = match step {
                Step::Visit(pc) => pc,
                Step::Restore(slot, value) => {
                    slots
                        .get_mut(slot)
                        .into_iter()
                        .for_each(|place| *place = value);
                    continue;
                }
            };
            if !threads.mark(pc) {
                continue;
            }
            match self.program.get(pc) {
                Some(Inst::Jmp(to)) => stack.push(Step::Visit(*to)),
                Some(Inst::Split(first, second)) => {
                    stack.push(Step::Visit(*second));
                    stack.push(Step::Visit(*first));
                }
                Some(Inst::Save(slot)) => {
                    if let Some(place) = slots.get_mut(*slot) {
                        stack.push(Step::Restore(*slot, *place));
                        *place = context.at;
                    }
                    stack.push(Step::Visit(pc + 1));
                }
                Some(Inst::Look(look)) => {
                    if context.holds(*look) {
                        stack.push(Step::Visit(pc + 1));
                    }
                }
                _ => threads.push(pc, slots),
            }
        }
    }
}

#[derive(Clone, Copy)]
struct Context<'a> {
    subject: &'a [u8],
    at: usize,
    start: usize,
}

impl Context<'_> {
    fn holds(&self, look: Look) -> bool {
        let before = self
            .at
            .checked_sub(1)
            .and_then(|i| self.subject.get(i))
            .copied();
        let here = self.subject.get(self.at).copied();
        let end = self.subject.len();
        let word = |byte: Option<u8>| byte.is_some_and(|b| parse::word().has(b));
        match look {
            Look::Start => self.at == 0,
            Look::StartLine => self.at == 0 || (before == Some(b'\n') && self.at < end),
            Look::EndOrNewline => self.at == end || (self.at + 1 == end && here == Some(b'\n')),
            Look::EndLine => self.at == end || here == Some(b'\n'),
            Look::End => self.at == end,
            Look::Here => self.at == self.start,
            Look::Word => word(before) != word(here),
            Look::NotWord => word(before) == word(here),
        }
    }
}

/// A Pike VM's thread list: each program counter once, in priority order,
/// with its group slots.
struct Threads {
    seen: Vec<bool>,
    marked: Vec<usize>,
    pcs: Vec<usize>,
    slots: Vec<usize>,
    width: usize,
}

impl Threads {
    fn new(size: usize, width: usize) -> Threads {
        Threads {
            seen: vec![false; size],
            marked: Vec::new(),
            pcs: Vec::new(),
            slots: Vec::new(),
            width,
        }
    }

    fn clear(&mut self) {
        for &pc in &self.marked {
            self.seen
                .get_mut(pc)
                .into_iter()
                .for_each(|seen| *seen = false);
        }
        self.marked.clear();
        self.pcs.clear();
        self.slots.clear();
    }

    /// Whether `pc` is new to the list, marking it.
    fn mark(&mut self, pc: usize) -> bool {
        match self.seen.get_mut(pc) {
            Some(seen) if !*seen => {
                *seen = true;
                self.marked.push(pc);
                true
            }
            _ => false,
        }
    }

    fn push(&mut self, pc: usize, slots: &[usize]) {
        self.pcs.push(pc);
        self.slots.extend_from_slice(slots);
    }

    fn slots(&self, index: usize) -> &[usize] {
        let from = index * self.width;
        self.slots.get(from..from + self.width).unwrap_or_default()
    }
}

struct Compiler {
    program: Vec<Inst>,
    /// Set once the program reached `MAX_PROGRAM`; later instructions are
    /// dropped and loops stop, so the work stays bounded.
    full: bool,
}

impl Compiler {
    fn push(&mut self, inst: Inst) -> usize {
        if self.program.len() >= MAX_PROGRAM {
            self.full = true;
        } else {
            self.program.push(inst);
        }
        self.program.len() - 1
    }

    fn patch(&mut self, at: usize, inst: Inst) {
        self.program
            .get_mut(at)
            .into_iter()
            .for_each(|place| *place = inst);
    }

    fn repeat(&mut self, node: &Node, times: u32) {
        for _ in 0..times {
            if self.full {
                break;
            }
            self.node(node);
        }
    }

    fn node(&mut self, node: &Node) {
        match node {
            Node::Bytes(set) => {
                self.push(Inst::Bytes(*set));
            }
            Node::Look(look) => {
                self.push(Inst::Look(*look));
            }
            Node::Group(Some(number), inner) => {
                self.push(Inst::Save(2 * number));
                self.node(inner);
                self.push(Inst::Save(2 * number + 1));
            }
            Node::Group(None, inner) => self.node(inner),
            Node::Concat(nodes) => {
                for node in nodes {
                    self.node(node);
                }
            }
            Node::Alt(branches) => {
                let mut jumps = Vec::new();
                let (last, rest) = branches.split_last().unwrap_or((&EMPTY, &[]));
                for branch in rest {
                    let split = self.push(Inst::Match);
                    self.node(branch);
                    jumps.push(self.push(Inst::Match));
                    let after = self.program.len();
                    self.patch(split, Inst::Split(split + 1, after));
                }
                self.node(last);
                let end = self.program.len();
                for jump in jumps {
                    self.patch(jump, Inst::Jmp(end));
                }
            }
            Node::Repeat {
                node,
                min,
                max,
                greedy,
            } => {
                self.repeat(node, *min);
                let order = |body: usize, out: usize| {
                    if *greedy {
                        Inst::Split(body, out)
                    } else {
                        Inst::Split(out, body)
                    }
                };
                match max {
                    None => {
                        let split = self.push(Inst::Match);
                        self.node(node);
                        self.push(Inst::Jmp(split));
                        let out = self.program.len();
                        self.patch(split, order(split + 1, out));
                    }
                    Some(max) => {
                        let mut splits = Vec::new();
                        for _ in *min..*max {
                            if self.full {
                                break;
                            }
                            splits.push(self.push(Inst::Match));
                            self.node(node);
                        }
                        let out = self.program.len();
                        for split in splits {
                            self.patch(split, order(split + 1, out));
                        }
                    }
                }
            }
        }
    }
}

fn slot(slots: &[usize], index: usize) -> usize {
    slots.get(index).copied().unwrap_or(UNSET)
}

/// PHP's replacement: `\n`, `$n` and `${n}` up to 99, a group that took no
/// part as nothing, and a backslash before `\` or `$` dropped.
fn expand(replacement: &[u8], slots: &[usize], subject: &[u8], out: &mut Vec<u8>) {
    let mut walk = 0;
    let mut last = 0u8;
    while let Some(&byte) = replacement.get(walk) {
        if byte == b'\\' || byte == b'$' {
            if last == b'\\' {
                out.last_mut()
                    .into_iter()
                    .for_each(|previous| *previous = byte);
                walk += 1;
                last = 0;
                continue;
            }
            if let Some((group, length)) = backref(replacement.get(walk..).unwrap_or_default()) {
                // A group that took no part, or none at all, reads as nothing.
                let (begin, end) = (slot(slots, 2 * group), slot(slots, 2 * group + 1));
                out.extend_from_slice(subject.get(begin..end).unwrap_or_default());
                walk += length;
                continue;
            }
        }
        out.push(byte);
        walk += 1;
        last = byte;
    }
}

/// `preg_get_backref()`: the group number and length of a reference at
/// the start of `text`, read as C reads it, a NUL ending it.
fn backref(text: &[u8]) -> Option<(usize, usize)> {
    let at = |index: usize| text.get(index).copied().unwrap_or(0);
    if at(1) == 0 {
        return None;
    }
    let brace = at(0) == b'$' && at(1) == b'{';
    let mut walk = usize::from(brace) + 1;
    if !at(walk).is_ascii_digit() {
        return None;
    }
    let mut group = usize::from(at(walk) - b'0');
    walk += 1;
    if at(walk).is_ascii_digit() {
        group = group * 10 + usize::from(at(walk) - b'0');
        walk += 1;
    }
    if brace {
        if at(walk) != b'}' {
            return None;
        }
        walk += 1;
    }
    Some((group, walk))
}

#[cfg(test)]
mod tests;

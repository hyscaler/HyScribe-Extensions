// SPDX-License-Identifier: AGPL-3.0-or-later

//! PCRE2 10.44's syntax without `u`, read into a `Node`: what PCRE2 refuses is
//! `Invalid`, what it runs and a linear matcher cannot (lookaround and so on) `Unsupported`.

use alloc::boxed::Box;
use alloc::vec::Vec;

use super::Error;

/// PCRE2's largest count in `{}`.
const MAX_COUNT: u32 = 65535;

/// Nesting depth past which the pattern is left to PCRE2, whose limit is 250.
const MAX_DEPTH: usize = 200;

/// PCRE2's longest group name.
const MAX_NAME: usize = 32;

/// A set of bytes.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) struct Set(pub(crate) [u64; 4]);

impl Set {
    pub(crate) const EMPTY: Set = Set([0; 4]);

    pub(crate) fn has(&self, byte: u8) -> bool {
        self.0
            .get(usize::from(byte >> 6))
            .is_some_and(|word| (word >> (byte & 63)) & 1 == 1)
    }

    fn add(&mut self, byte: u8) {
        let word = self.0.get_mut(usize::from(byte >> 6));
        word.into_iter().for_each(|word| *word |= 1 << (byte & 63));
    }

    fn of(test: impl Fn(u8) -> bool) -> Set {
        let mut set = Set::EMPTY;
        for byte in 0..=255u8 {
            if test(byte) {
                set.add(byte);
            }
        }
        set
    }

    fn union(&mut self, other: Set) {
        for (word, more) in self.0.iter_mut().zip(other.0) {
            *word |= more;
        }
    }

    fn not(self) -> Set {
        Set(self.0.map(|word| !word))
    }

    /// The set with each ASCII letter's other case, as PCRE2's default
    /// tables fold without `u`.
    fn folded(self) -> Set {
        Set::of(|byte| self.has(byte) || self.has(other_case(byte)))
    }
}

fn other_case(byte: u8) -> u8 {
    if byte.is_ascii_alphabetic() {
        byte ^ 0x20
    } else {
        byte
    }
}

/// A zero width assertion.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum Look {
    /// `^`, `\A`.
    Start,
    /// `^` under `m`: also after a newline that does not end the subject.
    StartLine,
    /// `$`, `\Z`: the end, or before a newline that ends the subject.
    EndOrNewline,
    /// `$` under `m`: the end, or before any newline.
    EndLine,
    /// `\z`.
    End,
    /// `\G`: where this match attempt started.
    Here,
    /// `\b`.
    Word,
    /// `\B`.
    NotWord,
}

/// A parsed pattern.
#[derive(Debug, PartialEq, Eq)]
pub(crate) enum Node {
    Bytes(Set),
    Look(Look),
    /// A group, capturing into the numbered slot pair or not.
    Group(Option<usize>, Box<Node>),
    Concat(Vec<Node>),
    Alt(Vec<Node>),
    Repeat {
        node: Box<Node>,
        min: u32,
        max: Option<u32>,
        greedy: bool,
    },
}

impl Node {
    pub(crate) const EMPTY: Node = Node::Concat(Vec::new());

    /// Whether the node can match the empty string.
    pub(crate) fn nullable(&self) -> bool {
        match self {
            Node::Look(_) => true,
            Node::Bytes(_) => false,
            Node::Group(_, node) => node.nullable(),
            Node::Concat(nodes) => nodes.iter().all(Node::nullable),
            Node::Alt(nodes) => nodes.iter().any(Node::nullable),
            Node::Repeat { node, min, .. } => *min == 0 || node.nullable(),
        }
    }
}

#[derive(Clone, Copy)]
struct Flags {
    caseless: bool,
    multiline: bool,
    dotall: bool,
}

/// What a backslash sequence stands for.
enum Escape {
    Byte(u8),
    Set(Set),
    Look(Look),
    Quote,
    EndQuote,
}

/// What came before a quantifier.
enum Last {
    /// Nothing that can repeat: the start of a branch or an assertion.
    Nothing,
    /// An option setting, a comment or an empty quote, which PCRE2 skips.
    Skipped,
    /// A quantifier, `true` with a `?` or `+` after it.
    Quantifier(bool),
    Atom,
}

struct Parser<'a> {
    pattern: &'a [u8],
    at: usize,
    flags: Flags,
    groups: usize,
    names: Vec<&'a [u8]>,
    /// Whether the pattern has a `(` anywhere, for `\1` to `\9`.
    parens: usize,
}

/// Reads a pattern compiled with `s` and, for `caseless`, `i`.
pub(crate) fn parse(pattern: &[u8], caseless: bool) -> Result<(Node, usize), Error> {
    let mut parser = Parser {
        pattern,
        at: 0,
        flags: Flags {
            caseless,
            multiline: false,
            dotall: true,
        },
        groups: 0,
        names: Vec::new(),
        parens: pattern.iter().filter(|&&byte| byte == b'(').count(),
    };
    let node = parser.alternation(MAX_DEPTH)?;
    if parser.at < pattern.len() {
        // Only an unmatched `)` stops the top level early.
        return Err(Error::Invalid);
    }
    Ok((node, parser.groups))
}

impl<'a> Parser<'a> {
    fn peek(&self) -> Option<u8> {
        self.pattern.get(self.at).copied()
    }

    fn peek_at(&self, ahead: usize) -> Option<u8> {
        self.pattern.get(self.at + ahead).copied()
    }

    fn next(&mut self) -> Option<u8> {
        let byte = self.peek()?;
        self.at += 1;
        Some(byte)
    }

    fn eat(&mut self, byte: u8) -> bool {
        let found = self.peek() == Some(byte);
        if found {
            self.at += 1;
        }
        found
    }

    fn rest(&self) -> &'a [u8] {
        self.pattern.get(self.at..).unwrap_or_default()
    }

    /// Branches up to a `)` or the end; an option setting lasts to the end
    /// of the group, across its later branches.
    /// `room` is how many more groups may nest inside.
    fn alternation(&mut self, room: usize) -> Result<Node, Error> {
        let flags = self.flags;
        let mut branches = Vec::new();
        loop {
            branches.push(self.branch(room)?);
            if !self.eat(b'|') {
                break;
            }
        }
        self.flags = flags;
        Ok(if branches.len() == 1 {
            branches.pop().unwrap_or(Node::EMPTY)
        } else {
            Node::Alt(branches)
        })
    }

    fn branch(&mut self, room: usize) -> Result<Node, Error> {
        let mut nodes: Vec<Node> = Vec::new();
        let mut last = Last::Nothing;
        while let Some(byte) = self.peek() {
            match byte {
                b'|' | b')' => break,
                b'*' | b'+' | b'?' | b'{' => {
                    if let Some((min, max)) = self.quantifier(byte)? {
                        match last {
                            Last::Atom => {}
                            Last::Nothing => return Err(Error::Invalid),
                            Last::Quantifier(false) => return Err(Error::Invalid),
                            Last::Quantifier(true) | Last::Skipped => {
                                return Err(Error::Unsupported);
                            }
                        }
                        let greedy = !self.eat(b'?');
                        if self.peek() == Some(b'+') {
                            return Err(Error::Unsupported);
                        }
                        let node = nodes.pop().unwrap_or(Node::EMPTY);
                        let bounded_once = max.is_some_and(|max| max - min <= 1);
                        if node.nullable() && !bounded_once {
                            // PCRE2 ends a loop on an empty iteration.
                            return Err(Error::Unsupported);
                        }
                        nodes.push(Node::Repeat {
                            node: Box::new(node),
                            min,
                            max,
                            greedy,
                        });
                        last = Last::Quantifier(!greedy);
                        continue;
                    }
                    self.at += 1;
                    nodes.push(self.literal(b'{'));
                    last = Last::Atom;
                }
                b'(' => {
                    self.at += 1;
                    match self.group(room)? {
                        Some(node) => {
                            nodes.push(node);
                            last = Last::Atom;
                        }
                        None => last = Last::Skipped,
                    }
                }
                b'[' => {
                    self.at += 1;
                    nodes.push(Node::Bytes(self.class()?));
                    last = Last::Atom;
                }
                b'\\' => {
                    self.at += 1;
                    match self.escape(false)? {
                        Escape::Byte(byte) => {
                            nodes.push(self.literal(byte));
                            last = Last::Atom;
                        }
                        Escape::Set(set) => {
                            nodes.push(Node::Bytes(set));
                            last = Last::Atom;
                        }
                        Escape::Look(look) => {
                            nodes.push(Node::Look(look));
                            last = Last::Nothing;
                        }
                        Escape::Quote => {
                            let before = nodes.len();
                            self.quoted(&mut nodes);
                            last = if nodes.len() > before {
                                Last::Atom
                            } else {
                                Last::Skipped
                            };
                        }
                        Escape::EndQuote => last = Last::Skipped,
                    }
                }
                b'.' => {
                    self.at += 1;
                    nodes.push(Node::Bytes(if self.flags.dotall {
                        Set::of(|_| true)
                    } else {
                        Set::of(|byte| byte != b'\n')
                    }));
                    last = Last::Atom;
                }
                b'^' => {
                    self.at += 1;
                    let look = if self.flags.multiline {
                        Look::StartLine
                    } else {
                        Look::Start
                    };
                    nodes.push(Node::Look(look));
                    last = Last::Nothing;
                }
                b'$' => {
                    self.at += 1;
                    let look = if self.flags.multiline {
                        Look::EndLine
                    } else {
                        Look::EndOrNewline
                    };
                    nodes.push(Node::Look(look));
                    last = Last::Nothing;
                }
                _ => {
                    self.at += 1;
                    nodes.push(self.literal(byte));
                    last = Last::Atom;
                }
            }
        }
        Ok(Node::Concat(nodes))
    }

    fn literal(&self, byte: u8) -> Node {
        let mut set = Set::EMPTY;
        set.add(byte);
        Node::Bytes(if self.flags.caseless {
            set.folded()
        } else {
            set
        })
    }

    /// The bytes after `\Q`, up to `\E` or the end.
    fn quoted(&mut self, nodes: &mut Vec<Node>) {
        while let Some(byte) = self.next() {
            if byte == b'\\' && self.eat(b'E') {
                return;
            }
            nodes.push(self.literal(byte));
        }
    }

    /// A quantifier at the parser, or none for a `{` that is a literal.
    fn quantifier(&mut self, byte: u8) -> Result<Option<(u32, Option<u32>)>, Error> {
        let simple = match byte {
            b'*' => (0, None),
            b'+' => (1, None),
            b'?' => (0, Some(1)),
            _ => return self.braces(),
        };
        self.at += 1;
        Ok(Some(simple))
    }

    /// `{n}`, `{n,}`, `{n,m}` and `{,m}`, spaces among the digits read as
    /// Perl reads them since PCRE2 10.43; any other `{` is a literal.
    fn braces(&mut self) -> Result<Option<(u32, Option<u32>)>, Error> {
        let body = self.rest().get(1..).unwrap_or_default();
        let Some(end) = body.iter().position(|&byte| byte == b'}') else {
            return Ok(None);
        };
        let inside = body.get(..end).unwrap_or_default();
        let number = |digits: &[u8]| -> Result<Option<u32>, Error> {
            if digits.is_empty() || !digits.iter().all(u8::is_ascii_digit) {
                return Ok(None);
            }
            let mut value: u32 = 0;
            for &digit in digits {
                value = value * 10 + u32::from(digit - b'0');
                if value > MAX_COUNT {
                    return Err(Error::Invalid);
                }
            }
            Ok(Some(value))
        };
        let parsed = match inside.iter().position(|&byte| byte == b',') {
            None => number(inside)?.map(|n| (n, Some(n))),
            Some(comma) => {
                let low = inside.get(..comma).unwrap_or_default();
                let high = inside.get(comma + 1..).unwrap_or_default();
                match (low.is_empty(), number(low)?, high.is_empty(), number(high)?) {
                    (false, Some(min), true, _) => Some((min, None)),
                    (false, Some(min), false, Some(max)) => Some((min, Some(max))),
                    (true, _, false, Some(max)) => Some((0, Some(max))),
                    _ => None,
                }
            }
        };
        match parsed {
            Some((min, Some(max))) if max < min => Err(Error::Invalid),
            Some(found) => {
                self.at += end + 2;
                Ok(Some(found))
            }
            None if inside.contains(&b' ')
                && inside
                    .iter()
                    .all(|&b| b == b' ' || b == b',' || b.is_ascii_digit()) =>
            {
                Err(Error::Unsupported)
            }
            None => Ok(None),
        }
    }

    /// The group after `(`; none for an option setting or a comment.
    fn group(&mut self, room: usize) -> Result<Option<Node>, Error> {
        let mut number = None;
        let flags = self.flags;
        if self.eat(b'*') {
            return Err(Error::Unsupported);
        }
        if self.eat(b'?') {
            match self.next() {
                Some(b':') => {}
                Some(b'#') => {
                    let close = self.rest().iter().position(|&byte| byte == b')');
                    let close = close.ok_or(Error::Invalid)?;
                    self.at += close + 1;
                    return Ok(None);
                }
                Some(b'P') if self.eat(b'<') => number = Some(self.named(b'>')?),
                Some(b'P') => return Err(Error::Unsupported),
                Some(b'<') if !matches!(self.peek(), Some(b'=' | b'!')) => {
                    number = Some(self.named(b'>')?);
                }
                Some(b'\'') => number = Some(self.named(b'\'')?),
                Some(byte) if byte == b'-' || byte.is_ascii_alphabetic() => {
                    self.at -= 1;
                    if !self.options()? {
                        return Ok(None);
                    }
                }
                None => return Err(Error::Invalid),
                Some(_) => return Err(Error::Unsupported),
            }
        } else {
            self.groups += 1;
            number = Some(self.groups);
        }
        let node = self.alternation(room.checked_sub(1).ok_or(Error::Unsupported)?)?;
        self.flags = flags;
        if !self.eat(b')') {
            return Err(Error::Invalid);
        }
        Ok(Some(Node::Group(number, Box::new(node))))
    }

    /// A group's name up to `close`, numbered as the next group.
    fn named(&mut self, close: u8) -> Result<usize, Error> {
        let rest = self.rest();
        let length = rest
            .iter()
            .position(|&byte| !(byte.is_ascii_alphanumeric() || byte == b'_'))
            .unwrap_or(rest.len());
        let name = rest.get(..length).unwrap_or_default();
        match name.first() {
            None => return Err(Error::Invalid),
            Some(first) if first.is_ascii_digit() => return Err(Error::Invalid),
            _ => {}
        }
        if length > MAX_NAME || rest.get(length) != Some(&close) {
            return Err(Error::Unsupported);
        }
        if self.names.contains(&name) {
            return Err(Error::Invalid);
        }
        self.names.push(name);
        self.at += length + 1;
        self.groups += 1;
        Ok(self.groups)
    }

    /// Option letters after `(?`: true for a group, `(?i:`, false for a
    /// setting, `(?i)`, which lasts to the end of the enclosing group.
    fn options(&mut self) -> Result<bool, Error> {
        let mut on = true;
        loop {
            match self.next() {
                Some(b'-') if on => on = false,
                Some(b'i') => self.flags.caseless = on,
                Some(b'm') => self.flags.multiline = on,
                Some(b's') => self.flags.dotall = on,
                Some(b'n' | b'x' | b'J' | b'U') => return Err(Error::Unsupported),
                Some(b')') => return Ok(false),
                Some(b':') => return Ok(true),
                _ => return Err(Error::Invalid),
            }
        }
    }

    /// A class after `[`.
    fn class(&mut self) -> Result<Set, Error> {
        let negated = self.eat(b'^');
        let mut set = Set::EMPTY;
        let mut first = true;
        let mut quoting = false;
        loop {
            let at_start = first;
            first = false;
            let item = if quoting {
                match self.next().ok_or(Error::Invalid)? {
                    b'\\' if self.eat(b'E') => {
                        quoting = false;
                        first = at_start;
                        continue;
                    }
                    byte => Escape::Byte(byte),
                }
            } else {
                match self.next().ok_or(Error::Invalid)? {
                    b']' if !at_start => break,
                    b'[' => match self.posix()? {
                        Some(posix) => Escape::Set(posix),
                        None => Escape::Byte(b'['),
                    },
                    b'\\' => self.escape(true)?,
                    byte => Escape::Byte(byte),
                }
            };
            match item {
                Escape::Quote => {
                    quoting = true;
                    first = at_start;
                }
                Escape::EndQuote | Escape::Look(_) => first = at_start,
                Escape::Set(more) => {
                    if self.peek() == Some(b'-') && self.peek_at(1) != Some(b']') {
                        return Err(Error::Invalid);
                    }
                    set.union(more);
                }
                Escape::Byte(low) => {
                    if !quoting
                        && self.peek() == Some(b'-')
                        && let Some(first) = self.peek_at(1).filter(|&b| b != b']')
                    {
                        self.at += 2;
                        let high = self.range_end(first)?;
                        if high < low {
                            return Err(Error::Invalid);
                        }
                        for byte in low..=high {
                            set.add(byte);
                        }
                    } else {
                        set.add(low);
                    }
                }
            }
        }
        if self.flags.caseless {
            set = set.folded();
        }
        Ok(if negated { set.not() } else { set })
    }

    /// The byte that ends a range, from `first` after the `-`.
    fn range_end(&mut self, first: u8) -> Result<u8, Error> {
        match first {
            b'[' => match self.posix()? {
                Some(_) => Err(Error::Invalid),
                None => Ok(b'['),
            },
            b'\\' => match self.escape(true)? {
                Escape::Byte(byte) => Ok(byte),
                Escape::Set(_) => Err(Error::Invalid),
                Escape::Quote => match (self.next(), self.peek_at(0), self.peek_at(1)) {
                    (Some(byte), Some(b'\\'), Some(b'E')) if byte != b'\\' => {
                        self.at += 2;
                        Ok(byte)
                    }
                    _ => Err(Error::Unsupported),
                },
                Escape::EndQuote | Escape::Look(_) => Err(Error::Unsupported),
            },
            byte => Ok(byte),
        }
    }

    /// A POSIX class after `[` inside a class, or none for a plain `[`.
    fn posix(&mut self) -> Result<Option<Set>, Error> {
        let Some(kind @ (b':' | b'.' | b'=')) = self.peek() else {
            return Ok(None);
        };
        let rest = self.rest().get(1..).unwrap_or_default();
        let negated = kind == b':' && rest.first() == Some(&b'^');
        let name_start = usize::from(negated);
        let tail = rest.get(name_start..).unwrap_or_default();
        let length = tail.iter().take_while(|b| b.is_ascii_lowercase()).count();
        if tail.get(length) != Some(&kind) || tail.get(length + 1) != Some(&b']') {
            // PCRE2 reads more forms of `[:` than these as POSIX names.
            return if rest.contains(&b']') {
                Err(Error::Unsupported)
            } else {
                Ok(None)
            };
        }
        if kind != b':' {
            return Err(Error::Invalid);
        }
        let set = match tail.get(..length).unwrap_or_default() {
            b"alpha" => Set::of(|b| b.is_ascii_alphabetic()),
            b"digit" => Set::of(|b| b.is_ascii_digit()),
            b"alnum" => Set::of(|b| b.is_ascii_alphanumeric()),
            b"space" => space(),
            b"upper" => Set::of(|b| b.is_ascii_uppercase()),
            b"lower" => Set::of(|b| b.is_ascii_lowercase()),
            b"punct" => Set::of(|b| b.is_ascii_punctuation()),
            b"print" => Set::of(|b| (0x20..0x7f).contains(&b)),
            b"graph" => Set::of(|b| b.is_ascii_graphic()),
            b"cntrl" => Set::of(|b| b.is_ascii_control()),
            b"xdigit" => Set::of(|b| b.is_ascii_hexdigit()),
            b"word" => word(),
            b"blank" => Set::of(|b| b == b' ' || b == b'\t'),
            b"ascii" => Set::of(|b| b.is_ascii()),
            _ => return Err(Error::Invalid),
        };
        self.at += 1 + name_start + length + 2;
        Ok(Some(if negated { set.not() } else { set }))
    }

    /// The sequence after a backslash.
    fn escape(&mut self, in_class: bool) -> Result<Escape, Error> {
        let byte = self.next().ok_or(Error::Invalid)?;
        let set = |set: Set| Ok(Escape::Set(set));
        let look = |look: Look| {
            if in_class {
                Err(Error::Unsupported)
            } else {
                Ok(Escape::Look(look))
            }
        };
        match byte {
            b'a' => Ok(Escape::Byte(0x07)),
            b'e' => Ok(Escape::Byte(0x1b)),
            b'f' => Ok(Escape::Byte(0x0c)),
            b'n' => Ok(Escape::Byte(b'\n')),
            b'r' => Ok(Escape::Byte(b'\r')),
            b't' => Ok(Escape::Byte(b'\t')),
            b'b' if in_class => Ok(Escape::Byte(0x08)),
            b'b' => look(Look::Word),
            b'B' | b'R' | b'X' if in_class => Err(Error::Invalid),
            b'B' => look(Look::NotWord),
            b'A' => look(Look::Start),
            b'z' => look(Look::End),
            b'Z' => look(Look::EndOrNewline),
            b'G' => look(Look::Here),
            b'd' => set(Set::of(|b| b.is_ascii_digit())),
            b'D' => set(Set::of(|b| b.is_ascii_digit()).not()),
            b'w' => set(word()),
            b'W' => set(word().not()),
            b's' => set(space()),
            b'S' => set(space().not()),
            b'h' => set(horizontal()),
            b'H' => set(horizontal().not()),
            b'v' => set(vertical()),
            b'V' => set(vertical().not()),
            b'N' if in_class || self.peek() == Some(b'{') => {
                if in_class {
                    Err(Error::Invalid)
                } else {
                    Err(Error::Unsupported)
                }
            }
            b'N' => set(Set::of(|b| b != b'\n')),
            b'Q' => Ok(Escape::Quote),
            b'E' => Ok(Escape::EndQuote),
            b'c' => match self.next() {
                Some(byte @ 0x20..=0x7e) => Ok(Escape::Byte(byte.to_ascii_uppercase() ^ 0x40)),
                _ => Err(Error::Invalid),
            },
            b'x' => self.hex(),
            b'o' => self.octal_braces(),
            b'0' => Ok(Escape::Byte(self.octal(0, 2))),
            b'1'..=b'9' => self.digits(byte, in_class),
            b'R' | b'X' | b'K' | b'C' | b'p' | b'P' | b'g' | b'k' => Err(Error::Unsupported),
            byte if byte.is_ascii_alphanumeric() => Err(Error::Invalid),
            byte => Ok(Escape::Byte(byte)),
        }
    }

    /// Up to `more` octal digits after `value`'s first.
    fn octal(&mut self, mut value: u32, more: usize) -> u8 {
        for _ in 0..more {
            match self.peek() {
                Some(digit @ b'0'..=b'7') => {
                    value = value * 8 + u32::from(digit - b'0');
                    self.at += 1;
                }
                _ => break,
            }
        }
        u8::try_from(value).unwrap_or(u8::MAX)
    }

    /// `\1` to `\9`: octal in a class; outside, a backreference unless it
    /// is three octal digits past any group number.
    fn digits(&mut self, first: u8, in_class: bool) -> Result<Escape, Error> {
        let octal = |byte: Option<u8>| byte.is_some_and(|b| (b'0'..=b'7').contains(&b));
        if in_class {
            if first > b'7' {
                return Ok(Escape::Byte(first));
            }
            let start = self.at;
            let value = self.octal_value(u32::from(first - b'0'), start);
            return u8::try_from(value)
                .map(Escape::Byte)
                .map_err(|_| Error::Invalid);
        }
        if first <= b'7' && octal(self.peek()) && octal(self.peek_at(1)) && self.parens < 100 {
            let start = self.at;
            let value = self.octal_value(u32::from(first - b'0'), start);
            return u8::try_from(value)
                .map(Escape::Byte)
                .map_err(|_| Error::Invalid);
        }
        if self.parens == 0 && !self.peek().is_some_and(|b| b.is_ascii_digit()) {
            return Err(Error::Invalid);
        }
        Err(Error::Unsupported)
    }

    /// Up to two more octal digits after `value`, not cut to a byte.
    fn octal_value(&mut self, mut value: u32, start: usize) -> u32 {
        while self.at < start + 2 {
            match self.peek() {
                Some(digit @ b'0'..=b'7') => {
                    value = value * 8 + u32::from(digit - b'0');
                    self.at += 1;
                }
                _ => break,
            }
        }
        value
    }

    /// `\x` with up to two hex digits, or `\x{...}`.
    fn hex(&mut self) -> Result<Escape, Error> {
        if self.eat(b'{') {
            let rest = self.rest();
            let digits = rest.iter().take_while(|b| b.is_ascii_hexdigit()).count();
            return match (digits, rest.get(digits)) {
                (0, Some(b'}') | None) => Err(Error::Invalid),
                (_, Some(b'}')) => {
                    let value = rest.get(..digits).unwrap_or_default().iter().try_fold(
                        0u32,
                        |value, &digit| {
                            let value = value * 16 + hex_value(digit);
                            (value <= 0xff).then_some(value)
                        },
                    );
                    self.at += digits + 1;
                    value
                        .and_then(|value| u8::try_from(value).ok())
                        .map(Escape::Byte)
                        .ok_or(Error::Invalid)
                }
                _ => Err(Error::Unsupported),
            };
        }
        let mut value = 0;
        for _ in 0..2 {
            match self.peek() {
                Some(digit) if digit.is_ascii_hexdigit() => {
                    value = value * 16 + hex_value(digit);
                    self.at += 1;
                }
                _ => break,
            }
        }
        Ok(Escape::Byte(u8::try_from(value).unwrap_or(u8::MAX)))
    }

    /// `\o{...}`.
    fn octal_braces(&mut self) -> Result<Escape, Error> {
        if !self.eat(b'{') {
            return Err(Error::Invalid);
        }
        let rest = self.rest();
        let Some(close) = rest.iter().position(|&b| b == b'}') else {
            return Err(Error::Unsupported);
        };
        let digits = rest.get(..close).unwrap_or_default();
        if digits.is_empty() || !digits.iter().all(|b| (b'0'..=b'7').contains(b)) {
            return Err(Error::Invalid);
        }
        let value = digits.iter().try_fold(0u32, |value, &digit| {
            let value = value * 8 + u32::from(digit - b'0');
            (value <= 0xff).then_some(value)
        });
        self.at += close + 1;
        value
            .and_then(|value| u8::try_from(value).ok())
            .map(Escape::Byte)
            .ok_or(Error::Invalid)
    }
}

fn hex_value(digit: u8) -> u32 {
    u32::from(match digit {
        b'0'..=b'9' => digit - b'0',
        _ => (digit | 0x20) - b'a' + 10,
    })
}

pub(crate) fn word() -> Set {
    Set::of(|b| b.is_ascii_alphanumeric() || b == b'_')
}

fn space() -> Set {
    Set::of(|b| matches!(b, b'\t' | b'\n' | 0x0b | 0x0c | b'\r' | b' '))
}

fn horizontal() -> Set {
    Set::of(|b| matches!(b, b'\t' | b' ' | 0xa0))
}

fn vertical() -> Set {
    Set::of(|b| matches!(b, b'\n' | 0x0b | 0x0c | b'\r' | 0x85))
}

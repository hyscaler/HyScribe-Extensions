// SPDX-License-Identifier: AGPL-3.0-or-later

//! libxml2 2.9.14's parser as `loadXML()` runs it, without a DTD. Where
//! libxml2 reports a well-formedness error the document is rejected; where
//! it only reports a namespace error and goes on, the port keeps what
//! libxml2 keeps, or refuses the few shapes it does not model.

use std::collections::HashSet;

use super::{Attribute, Doc, Element, Id, Kind, Namespace, XML_NAMESPACE};
use crate::Refusal;

/// `xmlParserMaxDepth`: elements open around a new one.
const MAX_DEPTH: usize = 256;
/// `XML_MAX_NAME_LENGTH`, in bytes.
const MAX_NAME: usize = 50_000;
/// `XML_PARSER_BIG_BUFFER_SIZE`: the slow path hands text over in pieces.
const PIECE: usize = 300;
const XMLNS_NAMESPACE: &str = "http://www.w3.org/2000/xmlns/";

/// Whether white space between elements is dropped as libxml2's
/// `keepBlanks = 0` guesses (`preserveWhiteSpace = false`) or kept.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub(crate) enum Blanks {
    Drop,
    Keep,
}

/// How a piece of text reached the tree, which decides whether
/// `areBlanks()` is asked and what it checks.
#[derive(Clone, Copy, PartialEq, Eq)]
enum Piece {
    /// Spaces and line feeds up to a `<`.
    Spaces,
    /// Text that starts with white space.
    Checked,
    /// Text that starts with anything else.
    Plain,
}

struct Parser<'a> {
    text: &'a str,
    bytes: &'a [u8],
    pos: usize,
    doc: Doc,
    blanks: Blanks,
    /// Open elements: the node, its qualified name and the scope length
    /// before its declarations.
    open: Vec<(Id, &'a str, usize)>,
    /// Declarations in scope, innermost last.
    scope: Vec<(Option<&'a str>, usize)>,
    /// libxml2's `spaceTab`: -1 unknown, -2 has text, 0 default, 1 preserve.
    spaces: Vec<i8>,
}

/// Parses a document. Input stops at its first NUL byte, as libxml2's does.
pub(crate) fn parse(input: &[u8], blanks: Blanks) -> Result<Doc, Refusal> {
    let input = input.split(|byte| *byte == 0).next().unwrap_or_default();
    let input = input.strip_prefix(b"\xEF\xBB\xBF").unwrap_or(input);
    let mut doc = Doc {
        nodes: vec![super::Node {
            parent: None,
            first: None,
            last: None,
            prev: None,
            next: None,
            kind: Kind::Document,
        }],
        namespaces: vec![Namespace {
            prefix: Some("xml".to_owned()),
            uri: XML_NAMESPACE.to_owned(),
        }],
        encoding: None,
        standalone: None,
    };
    let mut pos = 0;
    if input.starts_with(b"<?xml") && input.get(5).is_some_and(|byte| is_blank(*byte)) {
        pos = declaration(input, &mut doc)?;
    }
    let text = std::str::from_utf8(input).map_err(|_| Refusal::Rejected)?;
    let mut parser = Parser {
        text,
        bytes: input,
        pos,
        doc,
        blanks,
        open: Vec::new(),
        scope: Vec::new(),
        spaces: vec![-1],
    };
    parser.misc()?;
    if parser.at(parser.pos) != b'<' {
        return Err(Refusal::Rejected);
    }
    parser.root()?;
    parser.misc()?;
    if parser.pos < parser.bytes.len() {
        return Err(Refusal::Rejected);
    }
    Ok(parser.doc)
}

/// `xmlParseXMLDecl()`: the version, encoding and standalone status; the
/// position after it.
fn declaration(bytes: &[u8], doc: &mut Doc) -> Result<usize, Refusal> {
    let at = |i: usize| bytes.get(i).copied().unwrap_or(0);
    let skip = |mut i: usize| {
        while is_blank(at(i)) {
            i += 1;
        }
        i
    };
    let quoted = |mut i: usize, keyword: &[u8]| -> Result<(usize, &[u8]), Refusal> {
        if !bytes.get(i..).is_some_and(|rest| rest.starts_with(keyword)) {
            return Err(Refusal::Rejected);
        }
        i = skip(i + keyword.len());
        if at(i) != b'=' {
            return Err(Refusal::Rejected);
        }
        i = skip(i + 1);
        let quote = at(i);
        if quote != b'"' && quote != b'\'' {
            return Err(Refusal::Rejected);
        }
        let start = i + 1;
        let end = start
            + bytes
                .get(start..)
                .unwrap_or_default()
                .iter()
                .take_while(|byte| **byte != quote)
                .count();
        if end >= bytes.len() {
            return Err(Refusal::Rejected);
        }
        Ok((end + 1, bytes.get(start..end).unwrap_or_default()))
    };
    let (mut i, version) = quoted(skip(5), b"version")?;
    if version != b"1.0" {
        let numeric = version
            .get(2..)
            .is_some_and(|rest| rest.iter().all(u8::is_ascii_digit));
        return Err(match version.get(..2) {
            Some(b"1.") if numeric => Refusal::Unsupported("XML version other than 1.0"),
            _ => Refusal::Rejected,
        });
    }
    let after_version = skip(i);
    if after_version == i && !bytes.get(i..).is_some_and(|rest| rest.starts_with(b"?>")) {
        return Err(Refusal::Rejected);
    }
    i = after_version;
    if bytes
        .get(i..)
        .is_some_and(|rest| rest.starts_with(b"encoding"))
    {
        let (end, name) = quoted(i, b"encoding")?;
        let valid = name.first().is_some_and(u8::is_ascii_alphabetic)
            && name
                .iter()
                .all(|byte| byte.is_ascii_alphanumeric() || matches!(byte, b'.' | b'_' | b'-'));
        if !valid {
            return Err(Refusal::Rejected);
        }
        if !name.eq_ignore_ascii_case(b"UTF-8") && !name.eq_ignore_ascii_case(b"UTF8") {
            return Err(Refusal::Unsupported("document encoding other than UTF-8"));
        }
        doc.encoding = Some(String::from_utf8_lossy(name).into_owned());
        i = skip(end);
        if i == end && !bytes.get(i..).is_some_and(|rest| rest.starts_with(b"?>")) {
            return Err(Refusal::Rejected);
        }
    }
    if bytes
        .get(i..)
        .is_some_and(|rest| rest.starts_with(b"standalone"))
    {
        let (end, value) = quoted(i, b"standalone")?;
        doc.standalone = Some(match value {
            b"yes" => true,
            b"no" => false,
            _ => return Err(Refusal::Rejected),
        });
        i = skip(end);
    }
    if bytes.get(i..i + 2) != Some(b"?>") {
        return Err(Refusal::Rejected);
    }
    Ok(i + 2)
}

impl<'a> Parser<'a> {
    fn at(&self, i: usize) -> u8 {
        self.bytes.get(i).copied().unwrap_or(0)
    }

    fn starts(&self, prefix: &str) -> bool {
        self.bytes
            .get(self.pos..)
            .is_some_and(|rest| rest.starts_with(prefix.as_bytes()))
    }

    fn char_at(&self, i: usize) -> Option<char> {
        self.text.get(i..).and_then(|rest| rest.chars().next())
    }

    fn skip_blanks(&mut self) -> usize {
        let start = self.pos;
        while is_blank(self.at(self.pos)) {
            self.pos += 1;
        }
        self.pos - start
    }

    /// The node new content goes under.
    fn parent(&self) -> Id {
        self.open.last().map_or(0, |open| open.0)
    }

    /// Comments, processing instructions and white space outside the root.
    fn misc(&mut self) -> Result<(), Refusal> {
        loop {
            self.skip_blanks();
            if self.starts("<?") {
                self.pi()?;
            } else if self.starts("<!--") {
                self.comment()?;
            } else {
                return Ok(());
            }
        }
    }

    /// The root element and everything in it.
    fn root(&mut self) -> Result<(), Refusal> {
        self.start_tag()?;
        while let Some(&(_, qualified, scope_start)) = self.open.last() {
            if self.pos >= self.bytes.len() {
                return Err(Refusal::Rejected);
            }
            match (self.at(self.pos), self.at(self.pos + 1)) {
                (b'<', b'/') => self.end_tag(qualified, scope_start)?,
                (b'<', b'?') => self.pi()?,
                (b'<', b'!') if self.starts("<![CDATA[") => self.cdata()?,
                (b'<', b'!') if self.starts("<!--") => self.comment()?,
                (b'<', _) => self.start_tag()?,
                (b'&', _) => self.reference()?,
                _ => self.char_data()?,
            }
        }
        Ok(())
    }

    /// A name of NCName characters, or of Name characters with `colon`.
    fn name(&mut self, colon: bool) -> Result<&'a str, Refusal> {
        let start = self.pos;
        let mut end = start;
        for (offset, c) in self.text.get(start..).unwrap_or_default().char_indices() {
            let fits = if offset == 0 {
                is_name_start(c)
            } else {
                is_name_char(c)
            };
            if !fits || (c == ':' && !colon) {
                break;
            }
            end = start + offset + c.len_utf8();
        }
        if end == start || end - start > MAX_NAME {
            return Err(Refusal::Rejected);
        }
        self.pos = end;
        Ok(self.text.get(start..end).unwrap_or_default())
    }

    /// `xmlParseQName()` for `prefix:local` or `local`; the other shapes
    /// libxml2 recovers from with a namespace error are refused.
    fn qname(&mut self) -> Result<(Option<&'a str>, &'a str), Refusal> {
        if self.at(self.pos) == b':' {
            return Err(Refusal::Unsupported("name that is not a qualified name"));
        }
        let first = self.name(false)?;
        if self.at(self.pos) != b':' {
            return Ok((None, first));
        }
        self.pos += 1;
        let local = self
            .name(false)
            .map_err(|_| Refusal::Unsupported("name that is not a qualified name"))?;
        if self.at(self.pos) == b':' {
            return Err(Refusal::Unsupported("name that is not a qualified name"));
        }
        Ok((Some(first), local))
    }

    /// The namespace a prefix (none for the default) resolves to here.
    fn lookup(&self, prefix: Option<&str>) -> Option<usize> {
        if prefix == Some("xml") {
            return Some(0);
        }
        let &(_, index) = self
            .scope
            .iter()
            .rev()
            .find(|(declared, _)| *declared == prefix)?;
        let empty = self
            .doc
            .namespaces
            .get(index)
            .is_none_or(|namespace| namespace.uri.is_empty());
        (!empty).then_some(index)
    }

    /// `xmlParseStartTag2()`: an element, its declarations and attributes.
    fn start_tag(&mut self) -> Result<(), Refusal> {
        if self.open.len() > MAX_DEPTH {
            return Err(Refusal::Rejected);
        }
        let space = self.spaces.last().copied().unwrap_or_default();
        self.spaces.push(if space == -2 { -1 } else { space });
        self.pos += 1;
        let name_start = self.pos;
        let (prefix, local) = self.qname()?;
        let qualified = self.text.get(name_start..self.pos).unwrap_or_default();
        let mut raw: Vec<(Option<&'a str>, &'a str, String)> = Vec::new();
        let empty = loop {
            let blanks = self.skip_blanks();
            match (self.at(self.pos), self.at(self.pos + 1)) {
                (b'>', _) => {
                    self.pos += 1;
                    break false;
                }
                (b'/', b'>') => {
                    self.pos += 2;
                    break true;
                }
                _ if blanks == 0 => return Err(Refusal::Rejected),
                _ => {}
            }
            let (attribute_prefix, attribute_local) = self.qname()?;
            self.skip_blanks();
            if self.at(self.pos) != b'=' {
                return Err(Refusal::Rejected);
            }
            self.pos += 1;
            self.skip_blanks();
            let value = self.attribute_value()?;
            if attribute_prefix == Some("xml") && attribute_local == "space" {
                let mode = match value.as_str() {
                    "default" => Some(0),
                    "preserve" => Some(1),
                    _ => None,
                };
                if let (Some(mode), Some(top)) = (mode, self.spaces.last_mut()) {
                    *top = mode;
                }
            }
            raw.push((attribute_prefix, attribute_local, value));
        };
        let scope_start = self.scope.len();
        let mut declarations = Vec::new();
        let mut attributes = Vec::new();
        for (attribute_prefix, attribute_local, value) in raw {
            let declared = match (attribute_prefix, attribute_local) {
                (None, "xmlns") => None,
                (Some("xmlns"), declared) => Some(declared),
                _ => {
                    attributes.push((attribute_prefix, attribute_local, value));
                    continue;
                }
            };
            let skipped = match declared {
                None => value == XML_NAMESPACE || value == XMLNS_NAMESPACE,
                Some(declared) => {
                    declared == "xml"
                        || declared == "xmlns"
                        || value.is_empty()
                        || value == XML_NAMESPACE
                        || value == XMLNS_NAMESPACE
                }
            };
            if skipped {
                continue;
            }
            // libxml2 writes a namespace URI back unescaped: a `<` in one could
            // close a raw text element where the SVG is inlined in HTML.
            if value.contains('<') {
                return Err(Refusal::Unsupported("namespace URI holding a \"<\""));
            }
            if self
                .scope
                .get(scope_start..)
                .unwrap_or_default()
                .iter()
                .any(|(prefix, _)| *prefix == declared)
            {
                return Err(Refusal::Rejected);
            }
            // libxml2 keeps a declaration's value as it read it, where an `&`
            // from a reference is still `&#38;`.
            let index = self.doc.namespaces.len();
            self.doc.namespaces.push(Namespace {
                prefix: declared.map(str::to_owned),
                uri: value.replace('&', "&#38;"),
            });
            self.scope.push((declared, index));
            declarations.push(index);
        }
        let namespace = self.lookup(prefix);
        let name = match (prefix, namespace) {
            (Some(_), None) => qualified.to_owned(),
            _ => local.to_owned(),
        };
        let attributes = self.attributes(attributes)?;
        let parent = self.parent();
        let node = self.doc.insert(
            parent,
            Kind::Element(Box::new(Element {
                name,
                namespace,
                declarations,
                attributes,
            })),
            None,
        );
        if empty {
            self.spaces.pop();
            self.scope.truncate(scope_start);
        } else {
            self.open.push((node, qualified, scope_start));
        }
        Ok(())
    }

    /// The attributes' namespaces, and the unique attribute check. Two
    /// prefixes of one namespace are only a namespace error: both are kept.
    fn attributes(
        &self,
        raw: Vec<(Option<&'a str>, &'a str, String)>,
    ) -> Result<Vec<Attribute>, Refusal> {
        let mut names = HashSet::new();
        let mut expanded = HashSet::new();
        let mut attributes = Vec::with_capacity(raw.len());
        for (prefix, local, value) in raw {
            if !names.insert((prefix, local)) {
                return Err(Refusal::Rejected);
            }
            let namespace = prefix.and_then(|prefix| self.lookup(Some(prefix)));
            let name = match (prefix, namespace) {
                (Some(prefix), None) => format!("{prefix}:{local}"),
                _ => local.to_owned(),
            };
            if let Some(uri) = self.doc.uri(namespace)
                && !expanded.insert((uri, local))
            {
                return Err(Refusal::Unsupported(
                    "attribute repeated under two prefixes of one namespace",
                ));
            }
            attributes.push(Attribute {
                name,
                namespace,
                value,
            });
        }
        Ok(attributes)
    }

    /// `xmlParseEndTag2()`: the end tag must repeat the start tag's name.
    fn end_tag(&mut self, qualified: &str, scope_start: usize) -> Result<(), Refusal> {
        self.pos += 2;
        if !self.starts(qualified) {
            return Err(Refusal::Rejected);
        }
        self.pos += qualified.len();
        if self.at(self.pos) != b'>' && !is_blank(self.at(self.pos)) {
            return Err(Refusal::Rejected);
        }
        self.skip_blanks();
        if self.at(self.pos) != b'>' {
            return Err(Refusal::Rejected);
        }
        self.pos += 1;
        self.open.pop();
        self.spaces.pop();
        self.scope.truncate(scope_start);
        Ok(())
    }

    /// `xmlParseAttValueInternal()`: references replaced, and tabs, line
    /// ends and line feeds as spaces.
    fn attribute_value(&mut self) -> Result<String, Refusal> {
        let quote = self.at(self.pos);
        if quote != b'"' && quote != b'\'' {
            return Err(Refusal::Rejected);
        }
        self.pos += 1;
        let mut value = String::new();
        loop {
            let c = self
                .char_at(self.pos)
                .filter(|c| *c != '<' && is_char(*c))
                .ok_or(Refusal::Rejected)?;
            if u32::from(c) == u32::from(quote) {
                self.pos += 1;
                return Ok(value);
            }
            if c == '&' {
                value.push(self.reference_char()?);
                continue;
            }
            self.pos += c.len_utf8();
            if c == '\r' && self.at(self.pos) == b'\n' {
                self.pos += 1;
            }
            value.push(if matches!(c, '\t' | '\n' | '\r') {
                ' '
            } else {
                c
            });
        }
    }

    /// A character or predefined entity reference, as its character.
    fn reference_char(&mut self) -> Result<char, Refusal> {
        if self.at(self.pos + 1) == b'#' {
            let hex = self.at(self.pos + 2) == b'x';
            self.pos += if hex { 3 } else { 2 };
            let text = self.until(";")?;
            if text.is_empty() {
                return Err(Refusal::Rejected);
            }
            let value = if hex {
                text.bytes()
                    .all(|byte| byte.is_ascii_hexdigit())
                    .then(|| u32::from_str_radix(text, 16).ok())
                    .flatten()
            } else {
                text.bytes()
                    .all(|byte| byte.is_ascii_digit())
                    .then(|| text.parse::<u32>().ok())
                    .flatten()
            };
            return value
                .and_then(char::from_u32)
                .filter(|c| is_char(*c))
                .ok_or(Refusal::Rejected);
        }
        self.pos += 1;
        let name = self.name(true)?;
        if self.at(self.pos) != b';' {
            return Err(Refusal::Rejected);
        }
        self.pos += 1;
        match name {
            "lt" => Ok('<'),
            "gt" => Ok('>'),
            "amp" => Ok('&'),
            "apos" => Ok('\''),
            "quot" => Ok('"'),
            _ => Err(Refusal::Rejected),
        }
    }

    /// `xmlParseReference()` in content: always text, never a blank.
    fn reference(&mut self) -> Result<(), Refusal> {
        let c = self.reference_char()?;
        self.characters(c.encode_utf8(&mut [0; 4]));
        Ok(())
    }

    /// `xmlParseCharData()`'s fast path over ASCII, which hands text over
    /// at each line end, then its slow path for the rest of the run.
    fn char_data(&mut self) -> Result<(), Refusal> {
        let mut start = self.pos;
        let mut i = start;
        loop {
            loop {
                while self.at(i) == b' ' {
                    i += 1;
                }
                if self.at(i) != b'\n' {
                    break;
                }
                while self.at(i) == b'\n' {
                    i += 1;
                }
            }
            if self.at(i) == b'<' {
                // Never empty: the run starts at text or after a line end.
                self.pos = i;
                self.deliver(start, i, Piece::Spaces);
                return Ok(());
            }
            loop {
                while is_char_data(self.at(i)) {
                    i += 1;
                }
                if self.at(i) == b'\n' {
                    while self.at(i) == b'\n' {
                        i += 1;
                    }
                    continue;
                }
                if self.at(i) != b']' {
                    break;
                }
                if self.at(i + 1) == b']' && self.at(i + 2) == b'>' {
                    return Err(Refusal::Rejected);
                }
                i += 1;
            }
            self.pos = i;
            if i > start {
                let piece = if is_blank(self.at(start)) {
                    Piece::Checked
                } else {
                    Piece::Plain
                };
                self.deliver(start, i, piece);
            }
            start = i;
            if self.at(i) == b'\r' && self.at(i + 1) == b'\n' {
                // libxml2 goes round again after a line end without its
                // loop's test, so the next `\r` is read here too.
                start = i + 1;
                self.pos = start;
                i += 2;
                continue;
            }
            if matches!(self.at(i), b'<' | b'&') {
                return Ok(());
            }
            break;
        }
        self.pos = start;
        self.char_data_slow()
    }

    /// `xmlParseCharDataComplex()`: up to the next `<` or `&`, in pieces of
    /// 300 bytes, line ends read as line feeds.
    fn char_data_slow(&mut self) -> Result<(), Refusal> {
        let mut piece = String::new();
        while let Some(mut c) = self.char_at(self.pos) {
            if c == '\r' {
                if self.at(self.pos + 1) == b'\n' {
                    self.pos += 1;
                }
                c = '\n';
            }
            if c == '<' || c == '&' {
                break;
            }
            if !is_char(c) {
                return Err(Refusal::Rejected);
            }
            if c == ']' && self.at(self.pos + 1) == b']' && self.at(self.pos + 2) == b'>' {
                return Err(Refusal::Rejected);
            }
            piece.push(c);
            if piece.len() >= PIECE {
                self.deliver_text(&std::mem::take(&mut piece), Piece::Checked);
            }
            self.pos += c.len_utf8();
        }
        if !piece.is_empty() {
            self.deliver_text(&piece, Piece::Checked);
        }
        Ok(())
    }

    fn deliver(&mut self, start: usize, end: usize, piece: Piece) {
        let text = self.text.get(start..end).unwrap_or_default();
        self.deliver_text(text, piece);
    }

    /// Text as the parser hands it to SAX: kept, or dropped as ignorable
    /// white space, which also tells later text of the element apart.
    fn deliver_text(&mut self, text: &str, piece: Piece) {
        if self.blanks == Blanks::Keep || piece == Piece::Plain {
            self.characters(text);
            return;
        }
        if self.are_blanks(text, piece) {
            return;
        }
        self.characters(text);
        if let Some(space) = self.spaces.last_mut().filter(|space| **space == -1) {
            *space = -2;
        }
    }

    /// `areBlanks()` without a DTD: white space before a tag that is not
    /// the element's only content, and not next to text.
    fn are_blanks(&self, text: &str, piece: Piece) -> bool {
        if matches!(self.spaces.last(), Some(1 | -2)) {
            return false;
        }
        if piece == Piece::Checked && !text.bytes().all(is_blank) {
            return false;
        }
        let (raw, next) = (self.at(self.pos), self.at(self.pos + 1));
        if raw != b'<' && raw != b'\r' {
            return false;
        }
        let is_text = |id: Option<Id>| {
            matches!(
                id.and_then(|id| self.doc.node(id)).map(|node| &node.kind),
                Some(Kind::Text(_))
            )
        };
        self.doc.node(self.parent()).is_some_and(|parent| {
            !(parent.first.is_none() && raw == b'<' && next == b'/')
                && !is_text(parent.last)
                && !is_text(parent.first)
        })
    }

    /// `xmlSAX2Characters()`: text joins a text node before it.
    fn characters(&mut self, text: &str) {
        let parent = self.parent();
        let last = self.doc.node(parent).and_then(|node| node.last);
        if let Some(Kind::Text(existing)) = last
            .and_then(|last| self.doc.nodes.get_mut(last))
            .map(|node| &mut node.kind)
        {
            existing.push_str(text);
            return;
        }
        self.doc.insert(parent, Kind::Text(text.to_owned()), None);
    }

    /// A CDATA section, its line ends read as line feeds.
    fn cdata(&mut self) -> Result<(), Refusal> {
        self.pos += 9;
        let content = self.until("]]>")?.replace("\r\n", "\n").replace('\r', "\n");
        let parent = self.parent();
        self.doc.insert(parent, Kind::CData(content), None);
        Ok(())
    }

    /// A comment, which may not hold `--`.
    fn comment(&mut self) -> Result<(), Refusal> {
        self.pos += 4;
        self.until("--")?;
        if self.at(self.pos) != b'>' {
            return Err(Refusal::Rejected);
        }
        self.pos += 1;
        let parent = self.parent();
        self.doc.insert(parent, Kind::Other, None);
        Ok(())
    }

    /// A processing instruction; its target may not be `xml` in any case.
    fn pi(&mut self) -> Result<(), Refusal> {
        self.pos += 2;
        let target = self.name(true)?;
        if target.eq_ignore_ascii_case("xml") {
            return Err(Refusal::Rejected);
        }
        if !self.starts("?>") && self.skip_blanks() == 0 {
            return Err(Refusal::Rejected);
        }
        self.until("?>")?;
        let parent = self.parent();
        self.doc.insert(parent, Kind::Other, None);
        Ok(())
    }

    /// The text up to `end`, which must all be XML characters; the
    /// position after `end`.
    fn until(&mut self, end: &str) -> Result<&'a str, Refusal> {
        let rest = self.text.get(self.pos..).unwrap_or_default();
        let length = rest.find(end).ok_or(Refusal::Rejected)?;
        let content = rest.get(..length).unwrap_or_default();
        if !content.chars().all(is_char) {
            return Err(Refusal::Rejected);
        }
        self.pos += length + end.len();
        Ok(content)
    }
}

/// libxml2's `IS_BLANK_CH`.
fn is_blank(byte: u8) -> bool {
    matches!(byte, b' ' | b'\t' | b'\n' | b'\r')
}

/// The bytes of `test_char_data`: printable ASCII and tab, less `<`, `&`
/// and `]`.
fn is_char_data(byte: u8) -> bool {
    matches!(byte, b'\t' | 0x20..=0x7F) && !matches!(byte, b'<' | b'&' | b']')
}

/// XML 1.0's `Char`.
pub(crate) fn is_char(c: char) -> bool {
    matches!(c, '\t' | '\n' | '\r' | '\u{20}'..='\u{D7FF}' | '\u{E000}'..='\u{FFFD}' | '\u{10000}'..)
}

/// XML 1.0 fifth edition's `NameStartChar`.
fn is_name_start(c: char) -> bool {
    matches!(c,
        ':' | 'A'..='Z' | '_' | 'a'..='z' | '\u{C0}'..='\u{D6}' | '\u{D8}'..='\u{F6}' | '\u{F8}'..='\u{2FF}'
        | '\u{370}'..='\u{37D}' | '\u{37F}'..='\u{1FFF}' | '\u{200C}'..='\u{200D}' | '\u{2070}'..='\u{218F}'
        | '\u{2C00}'..='\u{2FEF}' | '\u{3001}'..='\u{D7FF}' | '\u{F900}'..='\u{FDCF}' | '\u{FDF0}'..='\u{FFFD}'
        | '\u{10000}'..='\u{EFFFF}')
}

/// XML 1.0 fifth edition's `NameChar`.
fn is_name_char(c: char) -> bool {
    is_name_start(c)
        || matches!(c, '-' | '.' | '0'..='9' | '\u{B7}' | '\u{300}'..='\u{36F}' | '\u{203F}'..='\u{2040}')
}

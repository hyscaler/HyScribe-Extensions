// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WPSEO_Sitemap_Image_Parser`: the images a sitemap lists for a post or
//! a term. The img tags are found as PHP's `DOMDocument::loadHTML()` with
//! libxml2 2.9.14 finds them; markup whose reading the port is not sure of
//! (raw text elements, declarations, named entities other than the four of
//! XML) is refused. Attachments, their files and the uploads folder are
//! the host's ([`Media`]).

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::sitemap::Error;
use crate::url::wp_parse_url;

/// An img tag's `src` and `class`, as `getAttribute()` answers them.
#[derive(Debug, PartialEq)]
pub struct Img {
    /// `src`.
    pub src: String,
    /// `class`.
    pub class: String,
}

fn refused(why: &str) -> Error {
    Error::Unported(format!("{why} is not ported in an image's markup"))
}

/// `IS_BLANK_CH()`.
fn blank(byte: u8) -> bool {
    matches!(byte, b' ' | b'\t' | b'\n' | b'\r')
}

/// Elements libxml2 or a browser reads as raw text, and the document's own.
const REFUSED: [&str; 13] = [
    "script",
    "style",
    "textarea",
    "title",
    "xmp",
    "plaintext",
    "iframe",
    "noembed",
    "noframes",
    "noscript",
    "html",
    "head",
    "body",
];

/// libxml2's empty elements, which never stay open.
const VOID: [&str; 13] = [
    "area", "base", "basefont", "br", "col", "frame", "hr", "img", "input", "isindex", "link",
    "meta", "param",
];

/// How many elements may be open; deeper markup is refused.
const DEPTH: usize = 200;

struct Reader<'a> {
    html: &'a [u8],
    at: usize,
}

impl Reader<'_> {
    fn peek(&self, ahead: usize) -> Option<u8> {
        self.html.get(self.at + ahead).copied()
    }

    fn skip_blanks(&mut self) {
        while self.peek(0).is_some_and(blank) {
            self.at += 1;
        }
    }

    /// `htmlParseHTMLName()`, in lower case.
    fn name(&mut self) -> Result<Option<String>, Error> {
        let first = |b: u8| b.is_ascii_alphabetic() || matches!(b, b'_' | b':' | b'.');
        if !self.peek(0).is_some_and(first) {
            return Ok(None);
        }
        let rest = |b: &u8| b.is_ascii_alphanumeric() || matches!(b, b':' | b'-' | b'_' | b'.');
        let length = self
            .html
            .get(self.at..)
            .map_or(0, |tail| tail.iter().take_while(|b| rest(b)).count());
        // libxml2 cuts a name at 100 bytes.
        if length >= 100 {
            return Err(refused("a name of 100 bytes"));
        }
        let name = self.html.get(self.at..self.at + length).unwrap_or_default();
        self.at += length;
        Ok(Some(String::from_utf8_lossy(name).to_ascii_lowercase()))
    }

    /// `htmlParseHTMLAttribute()`: a value up to `stop`, or an unquoted one
    /// up to a blank or `>`, its references decoded.
    fn value(&mut self, stop: Option<u8>) -> Result<String, Error> {
        let mut out = Vec::new();
        loop {
            let Some(byte) = self.peek(0) else {
                return Err(refused("an unclosed tag"));
            };
            let ends = match stop {
                Some(stop) => byte == stop,
                None => byte == b'>' || blank(byte),
            };
            if ends {
                break;
            }
            match byte {
                b'\r' => return Err(refused("a carriage return in a value")),
                b'&' => self.reference(&mut out)?,
                byte => {
                    out.push(byte);
                    self.at += 1;
                }
            }
        }
        if stop.is_some() {
            self.at += 1;
        }
        Ok(String::from_utf8_lossy(&out).into_owned())
    }

    /// A reference at `&`: a character reference or one of XML's four
    /// named ones decoded, a name without `;` or no name kept as written.
    fn reference(&mut self, out: &mut Vec<u8>) -> Result<(), Error> {
        self.at += 1;
        if self.peek(0) == Some(b'#') {
            self.at += 1;
            let hex = matches!(self.peek(0), Some(b'x' | b'X'));
            self.at += usize::from(hex);
            let radix = if hex { 16 } else { 10 };
            let tail = self.html.get(self.at..).unwrap_or_default();
            let digits = tail
                .iter()
                .take_while(|b| (**b as char).is_digit(radix))
                .count();
            let text = core::str::from_utf8(tail.get(..digits).unwrap_or_default()).unwrap_or("");
            let value = match (digits, tail.get(digits)) {
                (1..=7, Some(b';')) => u32::from_str_radix(text, radix).ok(),
                _ => None,
            };
            let c = value
                .filter(|&v| matches!(v, 0x9 | 0xA | 0xD) || v >= 0x20)
                .and_then(char::from_u32)
                .filter(|&c| !matches!(c, '\u{FFFE}' | '\u{FFFF}'))
                .ok_or_else(|| refused("a character reference"))?;
            self.at += digits + 1;
            let mut buffer = [0; 4];
            out.extend_from_slice(c.encode_utf8(&mut buffer).as_bytes());
            return Ok(());
        }
        let tail = self.html.get(self.at..).unwrap_or_default();
        let start = tail
            .first()
            .is_some_and(|b| b.is_ascii_alphabetic() || matches!(b, b'_' | b':'));
        let length = match start {
            true => tail
                .iter()
                .take_while(|b| b.is_ascii_alphanumeric() || matches!(b, b'_' | b':' | b'.' | b'-'))
                .count(),
            false => 0,
        };
        let name = tail.get(..length).unwrap_or_default();
        out.push(b'&');
        if tail.get(length).is_some_and(|b| *b >= 0x80) {
            return Err(refused("a reference with a name past ASCII"));
        }
        if length > 0 && tail.get(length) == Some(&b';') {
            let decoded = match name {
                b"amp" => b'&',
                b"lt" => b'<',
                b"gt" => b'>',
                b"quot" => b'"',
                _ => return Err(refused("a named reference")),
            };
            out.pop();
            out.push(decoded);
            self.at += length + 1;
        }
        Ok(())
    }

    /// `htmlParseStartTag()` after the `<`: the element's name and
    /// attributes, the first of a name kept, and whether it closed itself.
    fn start_tag(&mut self) -> Result<(String, Vec<(String, String)>), Error> {
        let name = self.name()?.unwrap_or_default();
        let mut attributes: Vec<(String, String)> = Vec::new();
        self.skip_blanks();
        loop {
            match (self.peek(0), self.peek(1)) {
                (None, _) => return Err(refused("an unclosed tag")),
                (Some(b'>'), _) => {
                    self.at += 1;
                    break;
                }
                (Some(b'/'), Some(b'>')) => {
                    self.at += 2;
                    break;
                }
                _ => {}
            }
            match self.name()? {
                Some(attribute) => {
                    self.skip_blanks();
                    let mut value = String::new();
                    if self.peek(0) == Some(b'=') {
                        self.at += 1;
                        self.skip_blanks();
                        value = match self.peek(0) {
                            Some(quote @ (b'"' | b'\'')) => {
                                self.at += 1;
                                self.value(Some(quote))?
                            }
                            _ => self.value(None)?,
                        };
                    }
                    if !attributes.iter().any(|(held, _)| *held == attribute) {
                        attributes.push((attribute, value));
                    }
                }
                // A bogus attribute is dropped up to a blank or the tag's end.
                None => {
                    while let Some(byte) = self.peek(0) {
                        if blank(byte)
                            || byte == b'>'
                            || (byte == b'/' && self.peek(1) == Some(b'>'))
                        {
                            break;
                        }
                        self.at += 1;
                    }
                }
            }
            self.skip_blanks();
        }
        Ok((name, attributes))
    }
}

/// The img tags of `html` in the order `getElementsByTagName( 'img' )`
/// gives them.
pub fn img_tags(html: &str) -> Result<Vec<Img>, Error> {
    if html.contains('\0') {
        return Err(refused("a NUL byte"));
    }
    let mut reader = Reader {
        html: html.as_bytes(),
        at: 0,
    };
    let mut open: Vec<String> = Vec::new();
    let mut found = Vec::new();
    while let Some(start) = reader
        .html
        .get(reader.at..)
        .and_then(|tail| tail.iter().position(|b| *b == b'<'))
    {
        reader.at += start + 1;
        match reader.peek(0) {
            Some(b'!') if reader.html.get(reader.at..reader.at + 3) == Some(b"!--") => {
                let body = reader.html.get(reader.at + 3..).unwrap_or_default();
                let end = body
                    .windows(3)
                    .position(|w| w == b"-->")
                    .ok_or_else(|| refused("an unclosed comment"))?;
                reader.at += 3 + end + 3;
            }
            Some(b'!' | b'?') => return Err(refused("a declaration")),
            Some(b'/') => {
                reader.at += 1;
                let name = reader.name()?.ok_or_else(|| refused("a bad end tag"))?;
                reader.skip_blanks();
                if reader.peek(0) != Some(b'>') || REFUSED.contains(&name.as_str()) {
                    return Err(refused("an end tag of this form"));
                }
                reader.at += 1;
                if let Some(at) = open.iter().rposition(|held| *held == name) {
                    open.truncate(at);
                }
            }
            Some(byte) if byte.is_ascii_alphabetic() => {
                let (name, attributes) = reader.start_tag()?;
                if REFUSED.contains(&name.as_str()) {
                    return Err(refused("this element"));
                }
                let get = |key: &str| {
                    let found = attributes.iter().find(|(name, _)| name == key);
                    found.map(|(_, value)| value.clone()).unwrap_or_default()
                };
                if name == "img" {
                    found.push(Img {
                        src: get("src"),
                        class: get("class"),
                    });
                } else if !VOID.contains(&name.as_str()) {
                    open.push(name);
                    if open.len() > DEPTH {
                        return Err(refused("deep nesting"));
                    }
                }
            }
            _ => {}
        }
    }
    Ok(found)
}

/// PHP's `empty()` of a string.
pub(crate) fn empty(text: &str) -> bool {
    text.is_empty() || text == "0"
}

/// `\s` of PCRE without `u`.
fn space(byte: u8) -> bool {
    matches!(byte, b' ' | b'\t' | b'\n' | 0x0B | 0x0C | b'\r')
}

fn word(byte: u8) -> bool {
    byte.is_ascii_alphanumeric() || byte == b'_'
}

/// The attributes of each `[gallery]` shortcode in `content`
/// (`get_content_galleries()`, through `get_shortcode_regex()`).
pub fn galleries(content: &str) -> Result<Vec<Vec<(String, String)>>, Error> {
    let bytes = content.as_bytes();
    let mut galleries = Vec::new();
    let mut at = 0;
    while let Some(found) = content.get(at..).and_then(|tail| tail.find("[gallery")) {
        let open = at + found;
        let mut end = open + "[gallery".len();
        if bytes.get(end).is_some_and(|b| word(*b) || *b == b'-') {
            at = open + 1;
            continue;
        }
        let close = bytes
            .get(end..)
            .and_then(|tail| tail.iter().position(|b| *b == b']'));
        let Some(close) = close else {
            break;
        };
        let mut attributes_end = end + close;
        let self_closing = attributes_end > end && bytes.get(attributes_end - 1) == Some(&b'/');
        if self_closing {
            attributes_end -= 1;
        }
        let attributes = content.get(end..attributes_end).unwrap_or_default();
        end += close + 1;
        if !self_closing
            && let Some(closing) = content.get(end..).and_then(|tail| tail.find("[/gallery]"))
        {
            end += closing + "[/gallery]".len();
        }
        if bytes.get(end) == Some(&b']') {
            end += 1;
        }
        galleries.push(shortcode_parse_atts(attributes)?);
        at = end;
    }
    Ok(galleries)
}

/// `stripcslashes()`.
fn stripcslashes(text: &str) -> Result<String, Error> {
    let bytes = text.as_bytes();
    let mut out = Vec::with_capacity(bytes.len());
    let mut i = 0;
    while let Some(&byte) = bytes.get(i) {
        i += 1;
        let Some(&next) = bytes.get(i).filter(|_| byte == b'\\') else {
            out.push(byte);
            continue;
        };
        i += 1;
        let digits = |from: usize, max: usize, radix: u32| {
            bytes
                .get(from..)
                .unwrap_or_default()
                .iter()
                .take(max)
                .take_while(|b| (**b as char).is_digit(radix))
                .fold((0u32, 0usize), |(value, n), b| {
                    (
                        value * radix + (*b as char).to_digit(radix).unwrap_or(0),
                        n + 1,
                    )
                })
        };
        match next {
            b'n' => out.push(b'\n'),
            b't' => out.push(b'\t'),
            b'r' => out.push(b'\r'),
            b'a' => out.push(0x07),
            b'v' => out.push(0x0B),
            b'b' => out.push(0x08),
            b'f' => out.push(0x0C),
            b'x' => match digits(i, 2, 16) {
                (_, 0) => out.push(b'x'),
                (value, n) => {
                    out.push(value as u8);
                    i += n;
                }
            },
            b'0'..=b'7' => {
                let (value, n) = digits(i - 1, 3, 8);
                out.push(value as u8);
                i += n - 1;
            }
            other => out.push(other),
        }
    }
    String::from_utf8(out)
        .map_err(|_| Error::Unported("a shortcode value that is not UTF-8 is not ported".into()))
}

/// Whether `shortcode_parse_atts()` keeps a value with `<`: each `<` closed
/// by a later `>`.
fn closed(value: &str) -> bool {
    let mut rest = value;
    while let Some(open) = rest.find('<') {
        match rest
            .get(open + 1..)
            .and_then(|tail| tail.find('>').map(|close| (tail, close)))
        {
            Some((tail, close)) => rest = tail.get(close + 1..).unwrap_or_default(),
            None => return false,
        }
    }
    true
}

/// `shortcode_parse_atts()`: the attributes by lower case name, the
/// positional ones under their index.
pub fn shortcode_parse_atts(text: &str) -> Result<Vec<(String, String)>, Error> {
    let mut squeezed = String::with_capacity(text.len());
    let mut in_run = false;
    for c in text.chars() {
        let spaced = matches!(c, '\u{a0}' | '\u{200b}');
        match (spaced, in_run) {
            (true, true) => {}
            (true, false) => squeezed.push(' '),
            (false, _) => squeezed.push(c),
        }
        in_run = spaced;
    }
    let text = squeezed;
    let bytes = text.as_bytes();
    let mut attributes: Vec<(String, String)> = Vec::new();
    let mut positional = 0;
    let mut at = 0;
    // `(?:\s|$)` after a match: a blank taken, or the end (or a final `\n`).
    let after = |end: usize| match bytes.get(end) {
        None => Some(end),
        Some(b) if space(*b) => Some(end + 1),
        Some(_) => None,
    };
    let run = |from: usize, keep: &dyn Fn(u8) -> bool| {
        bytes
            .get(from..)
            .unwrap_or_default()
            .iter()
            .take_while(|b| keep(**b))
            .count()
    };
    let slice = |from: usize, to: usize| text.get(from..to).unwrap_or_default().to_string();
    while at < bytes.len() {
        let name = run(at, &|b| word(b) || b == b'-');
        let mut matched: Option<(usize, Option<String>, String)> = None;
        if name > 0 {
            let equals = at + name + run(at + name, &space);
            if bytes.get(equals) == Some(&b'=') {
                let value = equals + 1 + run(equals + 1, &space);
                matched = match bytes.get(value) {
                    Some(&quote @ (b'"' | b'\'')) => {
                        let length = run(value + 1, &|b| b != quote);
                        let close = value + 1 + length;
                        (bytes.get(close) == Some(&quote))
                            .then(|| after(close + 1))
                            .flatten()
                            .map(|end| (end, Some(slice(at, at + name)), slice(value + 1, close)))
                    }
                    _ => {
                        let length = run(value, &|b| !space(b) && b != b'\'' && b != b'"');
                        (length > 0)
                            .then(|| after(value + length))
                            .flatten()
                            .map(|end| {
                                (
                                    end,
                                    Some(slice(at, at + name)),
                                    slice(value, value + length),
                                )
                            })
                    }
                };
            }
        }
        if matched.is_none()
            && let Some(&quote @ (b'"' | b'\'')) = bytes.get(at)
        {
            let length = run(at + 1, &|b| b != quote);
            let close = at + 1 + length;
            matched = (bytes.get(close) == Some(&quote))
                .then(|| after(close + 1))
                .flatten()
                .map(|end| (end, None, slice(at + 1, close)));
        }
        if matched.is_none() {
            let length = run(at, &|b| !space(b));
            if length > 0 {
                let end = after(at + length).unwrap_or(at + length);
                matched = Some((end, None, slice(at, at + length)));
            }
        }
        let Some((end, key, value)) = matched else {
            at += 1;
            continue;
        };
        at = end;
        // PHP's `empty()` passes over a name of `0`, `strlen()` an empty value.
        if key.as_deref() == Some("0") || (key.is_none() && value.is_empty()) {
            continue;
        }
        let value = stripcslashes(&value)?;
        let key = match key {
            Some(key) => key.to_ascii_lowercase(),
            None => {
                positional += 1;
                (positional - 1).to_string()
            }
        };
        match attributes.iter_mut().find(|(held, _)| *held == key) {
            Some((_, held)) => *held = value,
            None => attributes.push((key, value)),
        }
    }
    for (_, value) in &mut attributes {
        if !closed(value) {
            value.clear();
        }
    }
    Ok(attributes)
}

/// The attachments of a gallery, as `get_gallery_attachments()` asks for
/// them: image attachments in the order of their dates, the latest first.
#[derive(Clone, Debug, PartialEq)]
pub enum Gallery {
    /// Those of the post `id` but `exclude`.
    Parent {
        /// `post_parent`.
        id: i64,
        /// `post__not_in`.
        exclude: Vec<u64>,
    },
    /// Those of `post__in`.
    Included(Vec<u64>),
}

/// What the parser asks WordPress.
pub trait Media {
    /// `esc_url( $url, null, 'attribute' )`.
    fn esc_url(&self, url: &str) -> Result<String, Error>;
    /// Whether `get_post_status( $id )` answers a status.
    fn has_status(&self, id: u64) -> Result<bool, Error>;
    /// `image_url( $id )`: the attachment's URL from its
    /// `_wp_attached_file` and the uploads folder ([`attachment_url`]).
    fn image_url(&self, id: u64) -> Result<String, Error>;
    /// The IDs of a gallery's attachments.
    fn attachments(&self, gallery: &Gallery) -> Result<Vec<u64>, Error>;
}

/// `image_url()` given the attachment's `_wp_attached_file` and the
/// uploads folder's `basedir` and `baseurl`.
pub fn attachment_url(file: &str, basedir: &str, baseurl: &str) -> String {
    if empty(file) {
        return String::new();
    }
    if file.starts_with(basedir) {
        return file.replace(basedir, baseurl);
    }
    match file.find("wp-content/uploads") {
        Some(at) => format!("{baseurl}{}", file.get(at + 18..).unwrap_or_default()),
        None => format!("{baseurl}/{file}"),
    }
}

/// PHP's `(int)` of a string, which reads a number with an exponent or a
/// fraction in a way the port does not.
pub(crate) fn php_int(text: &str) -> Result<i64, Error> {
    let trimmed = text.trim_start_matches([' ', '\t', '\n', '\r', '\x0B', '\x0C']);
    let (negative, digits) = match trimmed.as_bytes().first() {
        Some(b'-') => (true, trimmed.get(1..).unwrap_or_default()),
        Some(b'+') => (false, trimmed.get(1..).unwrap_or_default()),
        _ => (false, trimmed),
    };
    let length = digits.bytes().take_while(u8::is_ascii_digit).count();
    if length > 0 && matches!(digits.as_bytes().get(length), Some(b'.' | b'e' | b'E')) {
        return Err(Error::Unported(format!("the number {text} is not ported")));
    }
    let value = digits.bytes().take(length).fold(0i64, |n, b| {
        n.saturating_mul(10).saturating_add(i64::from(b - b'0'))
    });
    Ok(if negative { -value } else { value })
}

/// `wp_parse_id_list()`.
fn id_list(text: &str) -> Result<Vec<u64>, Error> {
    let mut ids = Vec::new();
    for item in text.split(|c: char| c == ',' || c.is_ascii() && space(c as u8)) {
        if item.is_empty() {
            continue;
        }
        let id = php_int(item)?.unsigned_abs();
        if !ids.contains(&id) {
            ids.push(id);
        }
    }
    Ok(ids)
}

/// The parser, for the site at `home_url()`.
pub struct Parser<'a> {
    home: &'a str,
    host: String,
    scheme: String,
}

impl<'a> Parser<'a> {
    /// `WPSEO_Sitemap_Image_Parser::__construct()`.
    pub fn new(home: &'a str) -> Parser<'a> {
        let parts = wp_parse_url(home).unwrap_or_default();
        Parser {
            home,
            host: parts.host.unwrap_or_default().replace("www.", ""),
            scheme: parts
                .scheme
                .filter(|s| !empty(s))
                .unwrap_or_else(|| "http".into()),
        }
    }

    /// `get_absolute_url()`.
    fn absolute(&self, src: String) -> String {
        if empty(&src) {
            return src;
        }
        if !src.starts_with("http") && !src.starts_with("//") {
            return match src.starts_with('/') {
                true => format!("{}{src}", self.home),
                false => src,
            };
        }
        match src.starts_with("http") {
            true => src,
            false => format!("{}:{src}", self.scheme),
        }
    }

    /// `parse_html_images()`.
    pub fn html_images(&self, content: &str, media: &dyn Media) -> Result<Vec<String>, Error> {
        let mut images = Vec::new();
        if empty(content) {
            return Ok(images);
        }
        for img in img_tags(content)? {
            let mut src = img.src;
            if empty(&src) {
                continue;
            }
            if let Some(id) = wp_image(&img.class)?
                && media.has_status(id)?
            {
                let query = wp_parse_url(&src).and_then(|parts| parts.query);
                src = media.image_url(id)?;
                if let Some(query) = query.filter(|q| !empty(q)) {
                    src = format!("{src}?{query}");
                }
            }
            let src = self.absolute(src);
            if src.contains(self.host.as_str()) && src == media.esc_url(&src)? {
                images.push(src);
            }
        }
        Ok(images)
    }

    /// `parse_galleries()`'s images, for the post `post` or none (0).
    fn gallery_images(
        &self,
        content: &str,
        post: u64,
        media: &dyn Media,
    ) -> Result<Vec<String>, Error> {
        let mut attachments: Vec<u64> = Vec::new();
        for gallery in galleries(content)? {
            let get = |key: &str| {
                let found = gallery.iter().find(|(name, _)| name == key);
                found.map_or("", |(_, value)| value.as_str())
            };
            let id = match get("id") {
                id if !empty(id) => php_int(id)?,
                _ => i64::try_from(post).unwrap_or(i64::MAX),
            };
            let include = match get("ids") {
                ids if !empty(ids) => ids,
                _ => get("include"),
            };
            let gallery = if !empty(include) {
                Gallery::Included(id_list(include)?)
            } else if id == 0 {
                continue;
            } else {
                let exclude = match get("exclude") {
                    exclude if !empty(exclude) => id_list(exclude)?,
                    _ => Vec::new(),
                };
                Gallery::Parent { id, exclude }
            };
            for found in media.attachments(&gallery)? {
                if !attachments.contains(&found) {
                    attachments.push(found);
                }
            }
        }
        attachments
            .into_iter()
            .map(|id| media.image_url(id).map(|url| self.absolute(url)))
            .collect()
    }

    /// `get_images()` of a post that is not an attachment, with its
    /// featured image `thumbnail` (0 for none): the empty URLs left out.
    pub fn post_images(
        &self,
        post: u64,
        thumbnail: u64,
        content: &str,
        media: &dyn Media,
    ) -> Result<Vec<String>, Error> {
        let mut images = Vec::new();
        if thumbnail != 0 {
            images.push(self.absolute(media.image_url(thumbnail)?));
        }
        images.extend(self.html_images(content, media)?);
        images.extend(self.gallery_images(content, post, media)?);
        images.retain(|src| !empty(src));
        Ok(images)
    }

    /// `get_term_images()` of a term's description.
    pub fn term_images(&self, description: &str, media: &dyn Media) -> Result<Vec<String>, Error> {
        let mut images = self.html_images(description, media)?;
        images.extend(self.gallery_images(description, 0, media)?);
        Ok(images)
    }
}

/// The attachment a WordPress inserted image names in its `class`
/// (`wp-image-<id>`), which Yoast upsizes unless it is `size-full`.
fn wp_image(class: &str) -> Result<Option<u64>, Error> {
    if empty(class) || class.contains("size-full") {
        return Ok(None);
    }
    for (at, _) in class.match_indices("wp-image-") {
        let digits = class.get(at + 9..).unwrap_or_default();
        let length = digits.bytes().take_while(u8::is_ascii_digit).count();
        if length > 0 {
            let id = digits.get(..length).unwrap_or_default();
            // `get_post_status()` reads the digits as an integer; 0 is the global post.
            return match id.parse() {
                Ok(0) | Err(_) => Err(Error::Unported(format!(
                    "the attachment {id} is not ported"
                ))),
                Ok(id) => Ok(Some(id)),
            };
        }
    }
    Ok(None)
}

#[cfg(test)]
mod tests;

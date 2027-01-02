// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WPCF7_HTMLFormatter` (`includes/html-formatter.php`) and
//! `wpcf7_autop()`: paragraphs and line breaks for a form's template, the
//! indented markup of the hidden fields and the admin screens. Its HTML
//! disallowance notices print nothing and are left out.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::admin::kses::{Screen, allowed_html};
use crate::text::{Att, format_atts, is_space, strip_ws, strip_ws_end, strip_ws_start};

/// `placeholder_block`.
pub(crate) const PLACEHOLDER_BLOCK: &str = "placeholder:block";
/// `placeholder_inline`.
pub(crate) const PLACEHOLDER_INLINE: &str = "placeholder:inline";

const VOID: [&str; 17] = [
    "area",
    "base",
    "br",
    "col",
    "embed",
    "hr",
    "img",
    "input",
    "keygen",
    "link",
    "meta",
    "param",
    "source",
    "track",
    "wbr",
    PLACEHOLDER_BLOCK,
    PLACEHOLDER_INLINE,
];

const NESTABLE: [&str; 7] = [
    "article",
    "aside",
    "blockquote",
    "div",
    "fieldset",
    "section",
    "span",
];

const P_PARENT: [&str; 23] = [
    "address",
    "article",
    "aside",
    "blockquote",
    "body",
    "caption",
    "dd",
    "details",
    "dialog",
    "div",
    "dt",
    "fieldset",
    "figcaption",
    "figure",
    "footer",
    "form",
    "header",
    "li",
    "main",
    "nav",
    "section",
    "td",
    "th",
];

const P_NONPARENT: [&str; 25] = [
    "colgroup", "dl", "h1", "h2", "h3", "h4", "h5", "h6", "head", "hgroup", "html", "legend",
    "menu", "ol", "pre", "style", "summary", "table", "tbody", "template", "tfoot", "thead",
    "title", "tr", "ul",
];

const P_CHILD: [&str; 57] = [
    "a", "abbr", "area", "audio", "b", "bdi", "bdo", "br", "button", "canvas", "cite", "code",
    "data", "datalist", "del", "dfn", "em", "embed", "i", "iframe", "img", "input", "ins", "kbd",
    "keygen", "label", "link", "map", "mark", "meta", "meter", "noscript", "object", "output",
    "picture", "progress", "q", "ruby", "s", "samp", "script", "select", "slot", "small", "span",
    "strong", "sub", "sup", "textarea", "time", "u", "var", "video", "wbr", "optgroup", "option",
    "rp",
];

/// `p_child_elements`' last two, kept apart for the array's length.
const P_CHILD_MORE: [&str; 2] = ["rt", PLACEHOLDER_INLINE];

const BR_PARENT: [&str; 71] = [
    "a",
    "abbr",
    "address",
    "article",
    "aside",
    "audio",
    "b",
    "bdi",
    "bdo",
    "blockquote",
    "button",
    "canvas",
    "caption",
    "cite",
    "code",
    "data",
    "datalist",
    "dd",
    "del",
    "details",
    "dfn",
    "dialog",
    "div",
    "dt",
    "em",
    "fieldset",
    "figcaption",
    "figure",
    "footer",
    "form",
    "h1",
    "h2",
    "h3",
    "h4",
    "h5",
    "h6",
    "header",
    "i",
    "ins",
    "kbd",
    "label",
    "legend",
    "li",
    "main",
    "map",
    "mark",
    "meter",
    "nav",
    "noscript",
    "object",
    "output",
    "p",
    "progress",
    "q",
    "rt",
    "ruby",
    "s",
    "samp",
    "section",
    "slot",
    "small",
    "span",
    "strong",
    "sub",
    "summary",
    "sup",
    "td",
    "th",
    "time",
    "u",
    "var",
];

/// `br_parent_elements`' last one.
const BR_PARENT_MORE: &str = "video";

fn p_child(name: &str) -> bool {
    P_CHILD.contains(&name) || P_CHILD_MORE.contains(&name)
}

fn br_parent(name: &str) -> bool {
    BR_PARENT.contains(&name) || name == BR_PARENT_MORE
}

/// A chunk's kind.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Kind {
    Text,
    Start,
    End,
    Comment,
}

/// The next tag or comment at or after `from`:
/// `/(?:<!--.*?-->|<(?:\/?)[a-z].*?>)/is`.
fn next_tag(input: &str, from: usize) -> Option<(usize, usize)> {
    let bytes = input.as_bytes();
    let mut at = from;
    loop {
        at += input.get(at..).unwrap_or_default().find('<')?;
        let rest = input.get(at..).unwrap_or_default();
        if let Some(close) = rest
            .get(4..)
            .filter(|_| rest.starts_with("<!--"))
            .and_then(|r| r.find("-->"))
        {
            return Some((at, at + 4 + close + 3));
        }
        // A letter after `<` or `</`; the `>` closing it is the first.
        let slash = usize::from(bytes.get(at + 1) == Some(&b'/'));
        let letter = bytes
            .get(at + 1 + slash)
            .is_some_and(u8::is_ascii_alphabetic);
        if let Some(close) = rest.find('>').filter(|_| letter) {
            return Some((at, at + close + 1));
        }
        at += 1;
    }
}

/// `separate_into_chunks()`.
fn chunks<'a>(input: &'a str) -> Vec<(Kind, &'a str)> {
    let mut chunks = Vec::new();
    let mut at = 0;
    let text = |chunks: &mut Vec<(Kind, &'a str)>, text: Option<&'a str>| {
        if let Some(text) = text.filter(|text| !text.is_empty()) {
            chunks.push((Kind::Text, text));
        }
    };
    loop {
        let Some((start, end)) = next_tag(input, at) else {
            text(&mut chunks, input.get(at..));
            break;
        };
        text(&mut chunks, input.get(at..start));
        let tag = input.get(start..end).unwrap_or_default();
        let kind = if tag.starts_with("<!") {
            Kind::Comment
        } else if tag.starts_with("</") {
            Kind::End
        } else {
            Kind::Start
        };
        chunks.push((kind, tag));
        at = end;
    }
    chunks
}

/// The name a tag's `<(.+?)<end>` finds after its first `<` that can
/// start one: one character but a line feed, then up to one `ends` takes.
fn tag_name(tag: &str, open: &str, ends: fn(u8) -> bool) -> Option<String> {
    tag.match_indices(open).find_map(|(at, _)| {
        let (_, name) = tag.split_at(at + open.len());
        let mut chars = name.chars();
        chars.next().filter(|c| *c != '\n')?;
        let end = chars.as_str().bytes().position(ends)?;
        let (name, _) = name.split_at(name.len() - chars.as_str().len() + end);
        Some(name.to_ascii_lowercase())
    })
}

/// `normalize_start_tag( $tag )`: the tag and its name.
pub(crate) fn normalize_start_tag(tag: &str) -> (String, String) {
    let ends = |b: u8| is_space(b) || b == b'/' || b == b'>';
    let (tag, name) = match tag_name(tag, "<", ends) {
        Some(name) => (tag.to_string(), name),
        None => {
            let name = tag.to_ascii_lowercase();
            (format!("<{name}>"), name)
        }
    };
    if VOID.contains(&name.as_str()) {
        return (close_void(&tag), name);
    }
    (tag, name)
}

/// `preg_replace( '/\s*\/?>/', ' />', $tag )`.
fn close_void(tag: &str) -> String {
    let bytes = tag.as_bytes();
    let mut out = String::with_capacity(tag.len() + 2);
    let mut at = 0;
    let mut kept = 0;
    while bytes.get(at).is_some() {
        let mut end = at;
        while bytes.get(end).is_some_and(|b| is_space(*b)) {
            end += 1;
        }
        end += usize::from(bytes.get(end) == Some(&b'/'));
        if bytes.get(end) == Some(&b'>') {
            out.push_str(tag.get(kept..at).unwrap_or_default());
            out.push_str(" />");
            at = end + 1;
            kept = at;
        } else {
            at += 1;
        }
    }
    out.push_str(tag.get(kept..).unwrap_or_default());
    out
}

/// A run of PCRE's `\s` in `text` from byte `at`: its end and how many
/// line feeds it has.
fn space_run(text: &[u8], at: usize) -> (usize, usize) {
    let mut end = at;
    let mut feeds = 0;
    while let Some(b) = text.get(end).filter(|b| is_space(**b)) {
        feeds += usize::from(*b == b'\n');
        end += 1;
    }
    (end, feeds)
}

/// `text` cut at each run of `\s` with at least `feeds` line feeds, the
/// runs replaced by `with`.
fn replace_runs(text: &str, feeds: usize, with: &str) -> String {
    split_runs(text, feeds).join(with)
}

/// `text` split at each run of `\s` with at least `feeds` line feeds.
fn split_runs(text: &str, feeds: usize) -> Vec<&str> {
    let bytes = text.as_bytes();
    let mut pieces = Vec::new();
    let (mut at, mut kept) = (0, 0);
    // `feeds` is at least one, so a run that has them is not empty.
    while bytes.get(at).is_some() {
        let (end, found) = space_run(bytes, at);
        if found >= feeds {
            pieces.push(text.get(kept..at).unwrap_or_default());
            kept = end;
        }
        at = end.max(at + 1);
    }
    pieces.push(text.get(kept..).unwrap_or_default());
    pieces
}

/// Whether `text` ends with a run of `\s` holding at least `feeds` line feeds.
fn ends_with_run(text: &str, feeds: usize) -> bool {
    let kept = text.trim_end_matches(|c: char| c.is_ascii() && is_space(c as u8));
    text.get(kept.len()..)
        .is_some_and(|run| run.matches('\n').count() >= feeds)
}

/// Whether `text` starts with a run of `\s` holding at least `feeds` line feeds.
fn starts_with_run(text: &str, feeds: usize) -> bool {
    space_run(text.as_bytes(), 0).1 >= feeds
}

/// `normalize_paragraph( $paragraph, $auto_br )`.
fn normalize_paragraph(paragraph: &str, auto_br: bool) -> String {
    let paragraph = if auto_br {
        replace_runs(paragraph, 1, "<br />\n")
    } else {
        paragraph.into()
    };
    let mut out = String::with_capacity(paragraph.len());
    for c in paragraph.chars() {
        if c != ' ' || !out.ends_with(' ') {
            out.push(c);
        }
    }
    out
}

/// `validate_tag_name( $tag_name )`.
fn valid_name(name: &str) -> bool {
    let part = |part: &str| {
        let mut bytes = part.bytes();
        bytes.next().is_some_and(|b| b.is_ascii_lowercase())
            && bytes.all(|b| b.is_ascii_lowercase() || b.is_ascii_digit())
    };
    match name.split_once(':') {
        Some((first, second)) => part(first) && part(second),
        None => part(name),
    }
}

/// `str_repeat( "\t", $level )`.
fn indent(level: usize) -> String {
    "\t".repeat(level)
}

/// The formatter, `auto_br` and `auto_indent` on as every caller has them.
pub(crate) struct Formatter {
    /// The open elements, innermost last.
    stack: Vec<String>,
    output: String,
    /// The elements the screen adds to `allowed_html`.
    screen: Screen,
}

impl Formatter {
    /// `new WPCF7_HTMLFormatter()`.
    pub(crate) fn new() -> Formatter {
        Formatter::with(&[])
    }

    /// `new WPCF7_HTMLFormatter()` with `allowed_html` the list and the
    /// screen's elements.
    pub(crate) fn with(screen: Screen) -> Formatter {
        Formatter {
            stack: Vec::new(),
            output: String::new(),
            screen,
        }
    }

    fn is_inside(&self, names: &[&str]) -> bool {
        self.stack.iter().any(|open| names.contains(&open.as_str()))
    }

    fn has_parent(&self, names: &[&str]) -> bool {
        self.stack
            .last()
            .is_some_and(|open| names.contains(&open.as_str()))
    }

    fn parent_is(&self, test: fn(&str) -> bool) -> bool {
        self.stack.last().is_some_and(|open| test(open))
    }

    /// `format( $chunks )`, from `pre_format()` and `concatenate_texts()`.
    pub(crate) fn format(&mut self, input: &str) -> String {
        let mut text: Option<String> = None;
        let mut steps: Vec<(Kind, String)> = Vec::new();
        for (kind, content) in chunks(input) {
            let content = content.replace("\r\n", "\n").replace('\r', "\n");
            let (kind, content) = match kind {
                Kind::Start => {
                    let (tag, _) = normalize_start_tag(&content);
                    if is_br(&tag) {
                        (Kind::Text, "\n".into())
                    } else {
                        (Kind::Start, tag)
                    }
                }
                other => (other, content),
            };
            if kind == Kind::Text {
                text.get_or_insert_with(String::new).push_str(&content);
                continue;
            }
            if let Some(text) = text.take() {
                steps.push((Kind::Text, text));
            }
            steps.push((kind, content));
        }
        if let Some(text) = text {
            steps.push((Kind::Text, text));
        }
        self.output.clear();
        self.stack.clear();
        for (kind, content) in steps {
            match kind {
                Kind::Text => self.append_text(&content),
                Kind::Start => self.start_tag(&content),
                Kind::End => self.end_tag(&content),
                Kind::Comment => self.output.push_str(&content),
            }
        }
        self.output()
    }

    fn append_text(&mut self, content: &str) {
        if self.is_inside(&["pre", "template"]) {
            self.output.push_str(content);
            return;
        }
        if !(self.stack.is_empty() || self.has_parent(&["p"]) || self.has_parent(&P_PARENT)) {
            let auto_br = self.parent_is(br_parent);
            self.output.push_str(&normalize_paragraph(content, auto_br));
            return;
        }
        if starts_with_run(content, 2) {
            self.end_tag("p");
        }
        let mut paragraphs = split_runs(content, 2)
            .into_iter()
            .filter(|p| !strip_ws(p).is_empty());
        if self.is_inside(&["p"])
            && let Some(first) = paragraphs.next()
        {
            self.output.push_str(&normalize_paragraph(first, true));
        }
        for paragraph in paragraphs {
            self.start_tag("p");
            let paragraph = strip_ws_start(paragraph);
            self.output.push_str(&normalize_paragraph(paragraph, true));
        }
        if ends_with_run(content, 2) {
            self.end_tag("p");
        }
        let all_space = content.bytes().all(is_space) && content.contains('\n');
        if all_space {
            let auto_br = self.is_inside(&["p"]);
            self.output.push_str(&normalize_paragraph(content, auto_br));
        }
    }

    fn start_tag(&mut self, tag: &str) {
        let (tag, name) = normalize_start_tag(tag);
        let inside_child = self.stack.iter().any(|open| p_child(open));
        if p_child(&name)
            && !self.is_inside(&["p"])
            && !inside_child
            && !self.has_parent(&P_NONPARENT)
        {
            self.start_tag("p");
        }
        self.append_start_tag(&name, &[], &tag);
    }

    /// `append_start_tag( $tag_name, $atts, $tag )`.
    pub(crate) fn append_start_tag(&mut self, name: &str, atts: &[(&str, Att)], tag: &str) {
        if !valid_name(name) {
            return;
        }
        if name == "p" || P_PARENT.contains(&name) || P_NONPARENT.contains(&name) {
            self.end_tag("p");
        }
        let omitted: &[&str] = match name {
            "dd" | "dt" => &["dd", "dt"],
            "li" => &["li"],
            "optgroup" => &["option", "optgroup"],
            "option" => &["option"],
            "rp" | "rt" => &["rp", "rt"],
            "td" | "th" => &["td", "th"],
            "tr" => &["tr"],
            "tbody" => &["thead"],
            "tfoot" => &["thead", "tbody"],
            _ => &[],
        };
        for closed in omitted {
            self.end_tag(closed);
        }
        if self.has_parent(&[name]) && !NESTABLE.contains(&name) {
            self.end_tag(name);
        }
        let void = VOID.contains(&name);
        if !void {
            self.stack.push(name.into());
        }
        if !p_child(name) {
            if !self.output.is_empty() {
                let kept = strip_ws_end(&self.output).len();
                self.output.truncate(kept);
                self.output.push('\n');
            }
            self.output
                .push_str(&indent(self.stack.len().saturating_sub(1)));
        }
        let built;
        let tag = if !tag.is_empty() {
            tag
        } else {
            let close = if void { " />" } else { ">" };
            built = match atts {
                [] => format!("<{name}{close}"),
                atts => format!("<{name} {}{close}", format_atts(atts)),
            };
            &built
        };
        self.output.push_str(tag);
    }

    /// `end_tag( $tag )`.
    pub(crate) fn end_tag(&mut self, tag: &str) {
        let ends = |b: u8| is_space(b) || b == b'>';
        let name = tag_name(tag, "</", ends).unwrap_or_else(|| tag.to_ascii_lowercase());
        let Some(at) = self.stack.iter().rposition(|open| *open == name) else {
            return;
        };
        // From the element itself, which is never its own ancestor.
        let above = self.stack.get(at..).unwrap_or_default();
        let families: [(&[&str], &[&str]); 3] = [
            (&["dl"], &["dd", "dt"]),
            (&["ol", "ul", "menu"], &["li"]),
            (&["table"], &["td", "th", "tr", "thead", "tbody", "tfoot"]),
        ];
        for (ancestors, descendants) in families {
            let nested = above.iter().any(|open| ancestors.contains(&open.as_str()));
            if descendants.contains(&name.as_str()) && nested {
                return;
            }
        }
        while let Some(open) = self.stack.pop() {
            self.append_end_tag(&open);
            if open == name {
                break;
            }
        }
    }

    fn append_end_tag(&mut self, name: &str) {
        if !p_child(name) {
            let trimmed = self
                .output
                .trim_end_matches(|c: char| c.is_ascii() && is_space(c as u8));
            if let Some(before) = trimmed.strip_suffix("<br />") {
                let before = before.trim_end_matches(|c: char| c.is_ascii() && is_space(c as u8));
                let kept = before.len();
                self.output.truncate(kept);
            }
            let kept = strip_ws_end(&self.output).len();
            self.output.truncate(kept);
            self.output.push('\n');
            self.output.push_str(&indent(self.stack.len()));
        }
        self.output.push_str("</");
        self.output.push_str(name);
        self.output.push('>');
        if let Some(before) = self.output.strip_suffix("</p>") {
            let before = before.trim_end_matches(|c: char| c.is_ascii() && is_space(c as u8));
            if let Some(kept) = before.strip_suffix("<p>").map(str::len) {
                self.output.truncate(kept);
            }
        }
    }

    /// `append_start_tag( $tag_name, $atts )`.
    pub(crate) fn start(&mut self, name: &str, atts: &[(&str, Att)]) {
        self.append_start_tag(name, atts, "");
    }

    /// `append_preformatted( $content )`.
    pub(crate) fn append_preformatted(&mut self, content: &str) {
        self.output.push_str(content);
    }

    /// `call_user_func( $callback )` of a callback that printed `printed`.
    pub(crate) fn call(&mut self, printed: &str) {
        self.output.push('\n');
        self.output.push_str(printed);
        self.output.push('\n');
    }

    /// `close_all_tags()`.
    pub(crate) fn close_all(&mut self) {
        while let Some(open) = self.stack.pop() {
            self.append_end_tag(&open);
        }
    }

    /// `print()`: the output through the host's `wp_kses()`, nothing where
    /// the host refuses it.
    pub(crate) fn print(&mut self) -> String {
        let html = self.output();
        #[cfg(test)]
        if let Some(raw) = tests::unsanitized(&html) {
            return raw;
        }
        hyscribe_sdk::wp::wp_kses(&html, &allowed_html(self.screen)).unwrap_or_default()
    }

    /// `output()`: every element closed.
    pub(crate) fn output(&mut self) -> String {
        self.close_all();
        core::mem::take(&mut self.output)
    }
}

/// `/^<br\s*\/?>$/i` on a normalized start tag.
fn is_br(tag: &str) -> bool {
    if !tag
        .get(..3)
        .is_some_and(|head| head.eq_ignore_ascii_case("<br"))
    {
        return false;
    }
    let after = tag.get(3..).unwrap_or_default();
    let after = after.trim_start_matches(|c: char| c.is_ascii() && is_space(c as u8));
    after.strip_prefix('/').unwrap_or(after) == ">"
}

/// `wpcf7_autop( $input )`: `<math>` and `<svg>` kept aside, the rest
/// formatted.
pub(crate) fn autop(input: &str) -> String {
    let mut kept: Vec<(String, &str)> = Vec::new();
    let mut held = String::with_capacity(input.len());
    let mut rest = input;
    while let Some((start, end)) = embedded(rest) {
        held.push_str(rest.get(..start).unwrap_or_default());
        let placeholder = format!("<{PLACEHOLDER_INLINE} id=\"svg-{}\" />", kept.len());
        held.push_str(&placeholder);
        kept.push((placeholder, rest.get(start..end).unwrap_or_default()));
        rest = rest.get(end..).unwrap_or_default();
    }
    held.push_str(rest);
    let mut output = Formatter::new().format(&held);
    for (placeholder, original) in kept {
        output = output.replace(&placeholder, original);
    }
    output
}

/// `/<(math|svg).*?<\/\1>/is`: the first such element.
fn embedded(text: &str) -> Option<(usize, usize)> {
    let lower = text.to_ascii_lowercase();
    let mut from = 0;
    loop {
        let at = from + lower.get(from..).unwrap_or_default().find('<')?;
        let rest = lower.get(at..).unwrap_or_default();
        for name in ["<math", "<svg"] {
            let close = format!("</{}>", name.trim_start_matches('<'));
            let found = rest.find(&close).filter(|_| rest.starts_with(name));
            if let Some(found) = found {
                return Some((at, at + found + close.len()));
            }
        }
        from = at + 1;
    }
}

#[cfg(test)]
mod tests;

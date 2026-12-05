// SPDX-License-Identifier: AGPL-3.0-or-later

//! The WXR reader: `WXR_Parser_SimpleXML::parse()`, the reader PHP's
//! importer uses when SimpleXML is loaded, as libxml2 and SimpleXML read
//! a well-formed UTF-8 document. A document libxml2 would not read (not
//! well-formed, a DOCTYPE, past its depth or text limits) is refused: PHP
//! then tries its fallback reader, which the port does not follow.
//! Nothing is fetched: external entities are never read.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use roxmltree::{Document, Node, ParsingOptions};

use crate::php;
use crate::value::{self, Value};

/// The largest file read, in bytes.
pub const MAX_BYTES: usize = 128 << 20;
/// The most nodes a document may have.
const MAX_NODES: u32 = 8_000_000;
/// libxml2's element depth limit without `XML_PARSE_HUGE`.
const MAX_DEPTH: usize = 256;
/// libxml2's text node limit without `XML_PARSE_HUGE`.
const MAX_TEXT: usize = 10_000_000;

const DC: &str = "http://purl.org/dc/elements/1.1/";
const CONTENT: &str = "http://purl.org/rss/1.0/modules/content/";
const EXCERPT_DEFAULT: &str = "http://wordpress.org/export/1.1/excerpt/";

/// Why a file is not read.
#[derive(Clone, Debug, PartialEq)]
pub enum Error {
    /// libxml2 would not read it (`SimpleXML_parse_error`), or its
    /// encoding is not UTF-8; PHP would go on to its fallback reader.
    Xml,
    /// No WXR version, or not one (`WXR_parse_error`).
    NotWxr,
    /// Larger than [`MAX_BYTES`] or [`MAX_NODES`].
    TooLarge,
}

/// What `parse()` returns.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Wxr {
    /// The `wp:author` entries by login, each in its first place.
    pub authors: Vec<Author>,
    /// The items.
    pub posts: Vec<Post>,
    /// The `wp:category` entries.
    pub categories: Vec<Category>,
    /// The `wp:tag` entries.
    pub tags: Vec<Tag>,
    /// The `wp:term` entries.
    pub terms: Vec<Term>,
    /// `wp:base_site_url`.
    pub base_url: String,
    /// `wp:base_blog_url`, else the site URL.
    pub base_blog_url: String,
    /// `wp:wxr_version`.
    pub version: String,
}

/// A `wp:author`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Author {
    /// `author_id`.
    pub id: i64,
    /// `author_login`.
    pub login: String,
    /// `author_email`.
    pub email: String,
    /// `author_display_name`.
    pub display_name: String,
    /// `author_first_name`.
    pub first_name: String,
    /// `author_last_name`.
    pub last_name: String,
}

/// A `wp:termmeta`, `wp:postmeta` or `wp:commentmeta`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Meta {
    /// `meta_key`.
    pub key: String,
    /// `meta_value`.
    pub value: String,
    /// The value as the importer's `maybe_unserialize()` reads it; `None`
    /// when the port refuses it ([`value::Unsupported`]).
    pub php: Option<Value>,
}

/// A `wp:category`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Category {
    /// `term_id`.
    pub term_id: i64,
    /// `category_nicename`.
    pub nicename: String,
    /// `category_parent`, the parent's name.
    pub parent: String,
    /// `cat_name`.
    pub name: String,
    /// `category_description`.
    pub description: String,
    /// Its meta.
    pub meta: Vec<Meta>,
}

/// A `wp:tag`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Tag {
    /// `term_id`.
    pub term_id: i64,
    /// `tag_slug`.
    pub slug: String,
    /// `tag_name`.
    pub name: String,
    /// `tag_description`.
    pub description: String,
    /// Its meta.
    pub meta: Vec<Meta>,
}

/// A `wp:term`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Term {
    /// `term_id`.
    pub term_id: i64,
    /// `term_taxonomy`.
    pub taxonomy: String,
    /// `term_slug`.
    pub slug: String,
    /// `term_parent`, the parent's slug.
    pub parent: String,
    /// `term_name`.
    pub name: String,
    /// `term_description`.
    pub description: String,
    /// Its meta.
    pub meta: Vec<Meta>,
}

/// An item's `category` with a `nicename`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct PostTerm {
    /// The element's text.
    pub name: String,
    /// `nicename`.
    pub slug: String,
    /// `domain`, the taxonomy.
    pub domain: String,
}

/// A `wp:comment`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Comment {
    /// `comment_id`.
    pub id: i64,
    /// `comment_author`.
    pub author: String,
    /// `comment_author_email`.
    pub author_email: String,
    /// `comment_author_IP`.
    pub author_ip: String,
    /// `comment_author_url`.
    pub author_url: String,
    /// `comment_date`.
    pub date: String,
    /// `comment_date_gmt`.
    pub date_gmt: String,
    /// `comment_content`.
    pub content: String,
    /// `comment_approved`.
    pub approved: String,
    /// `comment_type`.
    pub comment_type: String,
    /// `comment_parent`, kept as text as PHP keeps it.
    pub parent: String,
    /// `comment_user_id`.
    pub user_id: i64,
    /// Its meta.
    pub meta: Vec<Meta>,
}

/// An `item`.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Post {
    /// `title`.
    pub title: String,
    /// `guid`.
    pub guid: String,
    /// `dc:creator`, the author's login.
    pub author: String,
    /// `content:encoded`.
    pub content: String,
    /// `excerpt:encoded`.
    pub excerpt: String,
    /// `post_id`.
    pub id: i64,
    /// `post_date`.
    pub date: String,
    /// `post_date_gmt`.
    pub date_gmt: String,
    /// `comment_status`.
    pub comment_status: String,
    /// `ping_status`.
    pub ping_status: String,
    /// `post_name`.
    pub name: String,
    /// `status`.
    pub status: String,
    /// `post_parent`.
    pub parent: i64,
    /// `menu_order`.
    pub menu_order: i64,
    /// `post_type`.
    pub post_type: String,
    /// `post_password`.
    pub password: String,
    /// `is_sticky`.
    pub is_sticky: i64,
    /// `attachment_url`, when the element is there.
    pub attachment_url: Option<String>,
    /// Its terms.
    pub terms: Vec<PostTerm>,
    /// Its meta.
    pub meta: Vec<Meta>,
    /// Its comments.
    pub comments: Vec<Comment>,
}

/// Which children a step matches, as SimpleXML and XPath match them.
#[derive(Clone, Copy)]
enum Ns<'a> {
    /// An XPath name without a prefix: no namespace.
    None,
    /// A SimpleXML property: no namespace, or one without a prefix.
    Unprefixed,
    /// `children( $uri )`.
    Uri(&'a str),
}

struct Reader<'a> {
    input: &'a str,
}

impl<'a> Reader<'a> {
    fn matches(&self, node: Node, ns: Ns, name: &str) -> bool {
        if !node.is_element() || node.tag_name().name() != name {
            return false;
        }
        let uri = node.tag_name().namespace();
        match ns {
            Ns::None => uri.is_none(),
            Ns::Unprefixed => uri.is_none() || !self.prefixed(node),
            Ns::Uri(want) => uri == Some(want),
        }
    }

    /// Whether the element's name in the source has a prefix.
    fn prefixed(&self, node: Node) -> bool {
        let tag = self.input.get(node.range().start..).unwrap_or_default();
        let end = tag.find(|c: char| c.is_whitespace() || c == '>' || c == '/');
        tag.get(..end.unwrap_or(tag.len()))
            .unwrap_or_default()
            .contains(':')
    }

    fn all<'n>(
        &self,
        node: Node<'n, 'a>,
        ns: Ns<'n>,
        name: &'n str,
    ) -> impl Iterator<Item = Node<'n, 'a>> {
        let this = Reader { input: self.input };
        node.children()
            .filter(move |child| this.matches(*child, ns, name))
    }

    fn first<'n>(&self, node: Node<'n, 'a>, ns: Ns<'n>, name: &'n str) -> Option<Node<'n, 'a>> {
        self.all(node, ns, name).next()
    }

    /// `(string) $node->name`: the first match's own text.
    fn text(&self, node: Node, ns: Ns, name: &str) -> String {
        self.first(node, ns, name).map(own_text).unwrap_or_default()
    }

    fn meta(&self, node: Node, wp: &str, name: &str) -> Vec<Meta> {
        self.all(node, Ns::Uri(wp), name)
            .map(|meta| {
                let value = self.text(meta, Ns::Uri(wp), "meta_value");
                Meta {
                    key: self.text(meta, Ns::Uri(wp), "meta_key"),
                    php: value::maybe_unserialize(&value).ok(),
                    value,
                }
            })
            .collect()
    }
}

/// An element's text: its own text and CDATA children, not its descendants'.
fn own_text(node: Node) -> String {
    node.children()
        .filter(Node::is_text)
        .filter_map(|t| t.text())
        .collect()
}

/// `WXR_Parser_SimpleXML::parse()` of a file's bytes.
pub fn parse(bytes: &[u8]) -> Result<Wxr, Error> {
    if bytes.len() > MAX_BYTES {
        return Err(Error::TooLarge);
    }
    let input = core::str::from_utf8(bytes).map_err(|_| Error::Xml)?;
    if !declares_utf8(input.strip_prefix('\u{feff}').unwrap_or(input)) {
        return Err(Error::Xml);
    }
    let options = ParsingOptions {
        allow_dtd: false,
        nodes_limit: MAX_NODES,
        entity_resolver: None,
    };
    let doc = Document::parse_with_options(input, options).map_err(|e| match e {
        roxmltree::Error::NodesLimitReached => Error::TooLarge,
        _ => Error::Xml,
    })?;
    if beyond_limits(&doc) {
        return Err(Error::Xml);
    }
    let r = Reader { input };
    let root = doc.root_element();
    let wp = root
        .namespaces()
        .find(|ns| ns.name() == Some("wp"))
        .map(|ns| ns.uri())
        .ok_or(Error::NotWxr)?;
    let excerpt = root
        .namespaces()
        .find(|ns| ns.name() == Some("excerpt"))
        .map_or(EXCERPT_DEFAULT, |ns| ns.uri());
    let channels: Vec<Node> = if r.matches(root, Ns::None, "rss") {
        r.all(root, Ns::None, "channel").collect()
    } else {
        Vec::new()
    };
    let xpath = |name: &'static str| -> Vec<Node> {
        channels
            .iter()
            .flat_map(|c| r.all(*c, Ns::Uri(wp), name))
            .collect()
    };
    let version = xpath("wxr_version")
        .first()
        .map(|n| php::trim(&own_text(*n)).to_string());
    let version = version.filter(|v| is_version(v)).ok_or(Error::NotWxr)?;
    let base_url = xpath("base_site_url")
        .first()
        .map(|n| php::trim(&own_text(*n)).to_string())
        .unwrap_or_default();
    let base_blog_url = xpath("base_blog_url").first().map_or_else(
        || base_url.clone(),
        |n| php::trim(&own_text(*n)).to_string(),
    );

    let mut wxr = Wxr {
        base_url,
        base_blog_url,
        version,
        ..Wxr::default()
    };
    let w = Ns::Uri(wp);
    for a in xpath("author") {
        let author = Author {
            id: php::int(&r.text(a, w, "author_id")),
            login: r.text(a, w, "author_login"),
            email: r.text(a, w, "author_email"),
            display_name: r.text(a, w, "author_display_name"),
            first_name: r.text(a, w, "author_first_name"),
            last_name: r.text(a, w, "author_last_name"),
        };
        match wxr
            .authors
            .iter_mut()
            .find(|known| known.login == author.login)
        {
            Some(known) => *known = author,
            None => wxr.authors.push(author),
        }
    }
    for t in xpath("category") {
        wxr.categories.push(Category {
            term_id: php::int(&r.text(t, w, "term_id")),
            nicename: r.text(t, w, "category_nicename"),
            parent: r.text(t, w, "category_parent"),
            name: r.text(t, w, "cat_name"),
            description: r.text(t, w, "category_description"),
            meta: r.meta(t, wp, "termmeta"),
        });
    }
    for t in xpath("tag") {
        wxr.tags.push(Tag {
            term_id: php::int(&r.text(t, w, "term_id")),
            slug: r.text(t, w, "tag_slug"),
            name: r.text(t, w, "tag_name"),
            description: r.text(t, w, "tag_description"),
            meta: r.meta(t, wp, "termmeta"),
        });
    }
    for t in xpath("term") {
        wxr.terms.push(Term {
            term_id: php::int(&r.text(t, w, "term_id")),
            taxonomy: r.text(t, w, "term_taxonomy"),
            slug: r.text(t, w, "term_slug"),
            parent: r.text(t, w, "term_parent"),
            name: r.text(t, w, "term_name"),
            description: r.text(t, w, "term_description"),
            meta: r.meta(t, wp, "termmeta"),
        });
    }
    let channel = r.first(root, Ns::Unprefixed, "channel");
    for item in channel
        .into_iter()
        .flat_map(|c| r.all(c, Ns::Unprefixed, "item"))
    {
        wxr.posts.push(post(&r, item, wp, excerpt));
    }
    Ok(wxr)
}

fn post(r: &Reader, item: Node, wp: &str, excerpt: &str) -> Post {
    let w = Ns::Uri(wp);
    let terms = r
        .all(item, Ns::Unprefixed, "category")
        .filter_map(|c| {
            let attribute = |name| {
                c.attributes()
                    .find(|a| a.namespace().is_none() && a.name() == name)
            };
            attribute("nicename").map(|slug| PostTerm {
                name: own_text(c),
                slug: slug.value().to_string(),
                domain: attribute("domain")
                    .map(|d| d.value().to_string())
                    .unwrap_or_default(),
            })
        })
        .collect();
    let comments = r
        .all(item, w, "comment")
        .map(|c| Comment {
            id: php::int(&r.text(c, w, "comment_id")),
            author: r.text(c, w, "comment_author"),
            author_email: r.text(c, w, "comment_author_email"),
            author_ip: r.text(c, w, "comment_author_IP"),
            author_url: r.text(c, w, "comment_author_url"),
            date: r.text(c, w, "comment_date"),
            date_gmt: r.text(c, w, "comment_date_gmt"),
            content: r.text(c, w, "comment_content"),
            approved: r.text(c, w, "comment_approved"),
            comment_type: r.text(c, w, "comment_type"),
            parent: r.text(c, w, "comment_parent"),
            user_id: php::int(&r.text(c, w, "comment_user_id")),
            meta: r.meta(c, wp, "commentmeta"),
        })
        .collect();
    Post {
        title: r.text(item, Ns::Unprefixed, "title"),
        guid: r.text(item, Ns::Unprefixed, "guid"),
        author: r.text(item, Ns::Uri(DC), "creator"),
        content: r.text(item, Ns::Uri(CONTENT), "encoded"),
        excerpt: r.text(item, Ns::Uri(excerpt), "encoded"),
        id: php::int(&r.text(item, w, "post_id")),
        date: r.text(item, w, "post_date"),
        date_gmt: r.text(item, w, "post_date_gmt"),
        comment_status: r.text(item, w, "comment_status"),
        ping_status: r.text(item, w, "ping_status"),
        name: r.text(item, w, "post_name"),
        status: r.text(item, w, "status"),
        parent: php::int(&r.text(item, w, "post_parent")),
        menu_order: php::int(&r.text(item, w, "menu_order")),
        post_type: r.text(item, w, "post_type"),
        password: r.text(item, w, "post_password"),
        is_sticky: php::int(&r.text(item, w, "is_sticky")),
        attachment_url: r.first(item, w, "attachment_url").map(own_text),
        terms,
        meta: r.meta(item, wp, "postmeta"),
        comments,
    }
}

/// `preg_match( '/^\d+\.\d+$/', $version )`.
fn is_version(version: &str) -> bool {
    version.split_once('.').is_some_and(|(major, minor)| {
        let digits = |s: &str| !s.is_empty() && s.bytes().all(|b| b.is_ascii_digit());
        digits(major) && digits(minor)
    })
}

/// Whether the XML declaration, if any, names UTF-8: libxml2 would
/// decode any other encoding it names, which the port does not.
fn declares_utf8(input: &str) -> bool {
    let Some(decl) = input.strip_prefix("<?xml") else {
        return true;
    };
    let decl = decl
        .get(..decl.find("?>").unwrap_or(decl.len()))
        .unwrap_or_default();
    let Some(at) = decl.find("encoding") else {
        return true;
    };
    let value = decl.get(at + "encoding".len()..).unwrap_or_default();
    let value = value
        .trim_start()
        .strip_prefix('=')
        .unwrap_or_default()
        .trim_start();
    let name = value
        .strip_prefix(['"', '\''])
        .map(|v| v.split(['"', '\'']).next().unwrap_or_default())
        .unwrap_or_default();
    name.eq_ignore_ascii_case("utf-8") || name.eq_ignore_ascii_case("utf8")
}

/// libxml2's limits without `XML_PARSE_HUGE`: element depth and text length.
fn beyond_limits(doc: &Document) -> bool {
    let mut stack = Vec::from([(doc.root(), 0usize)]);
    while let Some((node, depth)) = stack.pop() {
        if node.is_element() && depth > MAX_DEPTH
            || node.is_text() && node.text().is_some_and(|t| t.len() > MAX_TEXT)
        {
            return true;
        }
        let deeper = depth + usize::from(node.is_element());
        stack.extend(node.children().map(|child| (child, deeper)));
    }
    false
}

#[cfg(test)]
mod tests;

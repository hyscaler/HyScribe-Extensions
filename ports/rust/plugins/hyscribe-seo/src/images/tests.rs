// SPDX-License-Identifier: AGPL-3.0-or-later

//! The image parser against Yoast's over `reference/sitemaps-images.list`
//! (`reference/sitemaps.sh images`).

use std::collections::BTreeMap;

use super::*;
use crate::json::{Parsed, parse};
use crate::tests::unescape;

const GOLDEN: &str = include_str!("../../tests/golden/sitemap-images.tsv");
const CASES: &str = include_str!("../../reference/sitemaps-images.list");

/// What WordPress answered the recording, by the golden's lines.
struct Recorded {
    esc: BTreeMap<String, String>,
    /// ID, MIME type, file and date of each attachment of the post 9001.
    attachments: Vec<(u64, String, String, String)>,
    basedir: String,
    baseurl: String,
}

impl Media for Recorded {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        Ok(self.esc[url].clone())
    }

    fn has_status(&self, id: u64) -> Result<bool, Error> {
        Ok((9001..=9005).contains(&id))
    }

    fn image_url(&self, id: u64) -> Result<String, Error> {
        let file = self.attachments.iter().find(|a| a.0 == id);
        let file = file.map_or("", |a| a.2.as_str());
        Ok(attachment_url(file, &self.basedir, &self.baseurl))
    }

    fn attachments(&self, gallery: &Gallery) -> Result<Vec<u64>, Error> {
        let mut found: Vec<&(u64, String, String, String)> = self
            .attachments
            .iter()
            .filter(|a| a.1.starts_with("image/"))
            .filter(|a| match gallery {
                Gallery::Parent { id, exclude } => *id == 9001 && !exclude.contains(&a.0),
                Gallery::Included(ids) => ids.contains(&a.0),
            })
            .collect();
        found.sort_by(|a, b| b.3.cmp(&a.3));
        Ok(found.iter().map(|a| a.0).collect())
    }
}

fn recorded() -> (Recorded, Vec<Vec<String>>) {
    let mut media = Recorded {
        esc: BTreeMap::new(),
        attachments: Vec::new(),
        basedir: String::new(),
        baseurl: String::new(),
    };
    let mut cases = Vec::new();
    for line in GOLDEN.lines() {
        let f: Vec<String> = line.split('\t').map(unescape).collect();
        match f[0].as_str() {
            "esc" => drop(media.esc.insert(f[1].clone(), f[2].clone())),
            "uploads" => (media.basedir, media.baseurl) = (f[1].clone(), f[2].clone()),
            "attachment" => media.attachments.push((
                f[1].parse().unwrap(),
                f[2].clone(),
                f[3].clone(),
                f[4].clone(),
            )),
            "case" => cases.push(f),
            _ => {}
        }
    }
    (media, cases)
}

/// The contents of the list with their flags, the ids put in.
fn contents() -> Vec<(bool, String)> {
    let ids = [
        ("%P%", "9001"),
        ("%A%", "9002"),
        ("%B%", "9003"),
        ("%C%", "9004"),
        ("%D%", "9005"),
    ];
    CASES
        .lines()
        .filter(|line| !line.is_empty() && !line.starts_with('#'))
        .map(|line| {
            let (flag, content) = line.split_once('\t').unwrap();
            let content = ids
                .iter()
                .fold(unescape(content), |text, (from, to)| text.replace(from, to));
            (flag == "ok", content)
        })
        .collect()
}

fn pairs(gallery: &Parsed) -> Vec<(String, String)> {
    match gallery {
        Parsed::List(items) => items
            .iter()
            .enumerate()
            .map(|(i, v)| (i.to_string(), field(v)))
            .collect(),
        Parsed::Map(items) => items.iter().map(|(k, v)| (k.clone(), field(v))).collect(),
        other => panic!("{other:?}"),
    }
}

fn field(value: &Parsed) -> String {
    match value {
        Parsed::Str(text) => text.clone(),
        other => panic!("{other:?}"),
    }
}

#[test]
fn images_are_yoast_s() {
    let (media, cases) = recorded();
    let contents = contents();
    assert_eq!(cases.len(), contents.len());
    let parser = Parser::new("http://127.0.0.1:8081");
    let joined = |images: Vec<String>| images.join("\x1f");
    let mut matched = 0;
    for (f, (ok, content)) in cases.iter().zip(&contents) {
        if !ok {
            let refused = parser.post_images(9001, 0, content, &media);
            assert!(refused.is_err(), "{content}");
            continue;
        }
        let tags = img_tags(content).unwrap();
        let tags: Vec<String> = tags
            .iter()
            .map(|t| format!("{}\x1f{}", t.src, t.class))
            .collect();
        assert_eq!(tags.join("\x1e"), f[2], "{content}");
        let Some(Parsed::List(expected)) = parse(&f[3]) else {
            panic!("{}", f[3])
        };
        let expected: Vec<Vec<(String, String)>> = expected.iter().map(pairs).collect();
        assert_eq!(galleries(content).unwrap(), expected, "{content}");
        assert_eq!(
            joined(parser.html_images(content, &media).unwrap()),
            f[4],
            "{content}"
        );
        assert_eq!(
            joined(parser.term_images(content, &media).unwrap()),
            f[5],
            "{content}"
        );
        let post = parser.post_images(9001, 9004, content, &media).unwrap();
        assert_eq!(joined(post), f[6], "{content}");
        matched += 1;
    }
    assert_eq!(matched, 62);
}

/// A host that fails every call.
struct Failing;

impl Media for Failing {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        Ok(url.into())
    }

    fn has_status(&self, _: u64) -> Result<bool, Error> {
        Err(Error::NotFound)
    }

    fn image_url(&self, _: u64) -> Result<String, Error> {
        Err(Error::NotFound)
    }

    fn attachments(&self, _: &Gallery) -> Result<Vec<u64>, Error> {
        Err(Error::NotFound)
    }
}

#[test]
fn markup_the_port_is_not_sure_of_is_refused() {
    let long = format!("<{}>", "a".repeat(100));
    let deep = "<div>".repeat(201);
    for html in [
        "a\0b",
        long.as_str(),
        deep.as_str(),
        "<img src=\"x",
        "<img src=x",
        "<img",
        "<img src=\"a\rb\">",
        "<img src=\"&#;\">",
        "<img src=\"&#x110000;\">",
        "<img src=\"&#1;\">",
        "<img src=\"&#xFFFE;\">",
        "<img src=\"&#12345678;\">",
        "<img src=\"&#65\">",
        "<img src=\"&nbsp;\">",
        "<img src=\"&amp\u{e9};\">",
        "<!-- open",
        "<!DOCTYPE html>",
        "<?x?>",
        "</ x>",
        "</div x>",
        "</body>",
        "<SCRIPT>",
    ] {
        assert!(img_tags(html).is_err(), "{html:?}");
    }
    assert!(img_tags("<div><p></div>").unwrap().is_empty());
    let parser = Parser::new("http://127.0.0.1:8081");
    for content in [
        "<img src=\"/a.png\" class=\"wp-image-99999999999999999999\">",
        "<img src=\"/a.png\" class=\"wp-image-0\">",
        "[gallery ids=\"\\xff\"]",
        "[gallery id=\"1.5\"]",
    ] {
        assert!(
            parser.post_images(1, 0, content, &Failing).is_err(),
            "{content}"
        );
    }
}

#[test]
fn the_host_s_failures_are_kept() {
    let parser = Parser::new("https://www.example.com");
    let tagged = "<img src=\"/a.png\" class=\"wp-image-5\">";
    assert!(parser.html_images(tagged, &Failing).is_err());
    assert!(parser.post_images(1, 5, "", &Failing).is_err());
    assert!(parser.term_images("[gallery ids=\"5\"]", &Failing).is_err());
    let images = parser.html_images("<img src=\"//example.com/b.png\">", &Failing);
    assert_eq!(images.unwrap(), ["https://example.com/b.png"]);
    let bare = Parser::new("example.com");
    assert_eq!(bare.absolute("//x/y".into()), "http://x/y");
}

/// A host with every attachment present, whose URLs are numbered or, when
/// `blank`, empty, and which fails them when `unserved`.
struct Numbered {
    blank: bool,
    unserved: bool,
}

impl Media for Numbered {
    fn esc_url(&self, url: &str) -> Result<String, Error> {
        Ok(url.into())
    }

    fn has_status(&self, _: u64) -> Result<bool, Error> {
        Ok(true)
    }

    fn image_url(&self, id: u64) -> Result<String, Error> {
        match (self.unserved, self.blank) {
            (true, _) => Err(Error::NotFound),
            (_, true) => Ok(String::new()),
            _ => Ok(format!("http://127.0.0.1:8081/{id}.png")),
        }
    }

    fn attachments(&self, gallery: &Gallery) -> Result<Vec<u64>, Error> {
        Ok(match gallery {
            Gallery::Included(ids) => ids.clone(),
            Gallery::Parent { id, .. } => vec![id.unsigned_abs()],
        })
    }
}

#[test]
fn references_and_void_elements_are_read_as_libxml2_reads_them() {
    let src = |html: &str| img_tags(html).unwrap().remove(0).src;
    assert_eq!(src("<img src=\"a&lt;b&gt;c&quot;d&amp;e\">"), "a<b>c\"d&e");
    assert_eq!(src("<img src=\"a&1;b\">"), "a&1;b");
    for html in ["<img src=\"&_x;\">", "<img src=\"&:x;\">"] {
        assert!(img_tags(html).is_err(), "{html}");
    }
    assert!(img_tags("<br><hr>").unwrap().is_empty());
    let long = "a".repeat(100);
    for html in [format!("<img {long}=1>"), format!("</{long}>")] {
        assert!(img_tags(&html).is_err(), "{html}");
    }
}

#[test]
fn galleries_and_urls_follow_the_host() {
    let parser = Parser::new("http://127.0.0.1:8081");
    let media = Numbered {
        blank: false,
        unserved: false,
    };
    let twice = parser.post_images(1, 0, "[gallery ids=\"1\" ids=\"2\"]", &media);
    assert_eq!(twice.unwrap(), ["http://127.0.0.1:8081/2.png"]);
    let exclude = parser.post_images(1, 0, "[gallery id=\"5\" exclude=\"1.5\"]", &media);
    assert!(exclude.is_err());
    let blank = Numbered {
        blank: true,
        unserved: false,
    };
    assert!(parser.post_images(1, 5, "", &blank).unwrap().is_empty());
    let unserved = Numbered {
        blank: false,
        unserved: true,
    };
    let tagged = "<img src=\"/a.png\" class=\"wp-image-5\">";
    assert!(parser.html_images(tagged, &unserved).is_err());
    assert!(parser.term_images("<!DOCTYPE html>", &media).is_err());
    assert_eq!(attachment_url("", "/up", "http://x/up"), "");
}

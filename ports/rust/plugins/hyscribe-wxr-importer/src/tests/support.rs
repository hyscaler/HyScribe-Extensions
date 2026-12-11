// SPDX-License-Identifier: AGPL-3.0-or-later

//! The goldens' formats: reference/trace.php's dump of a read file and its
//! lines for each WordPress call, a replaying [`Site`], and SHA-256 for the
//! goldens kept as sums.

use crate::import::{
    AuthorForm, CommentData, MenuItem, NewCategory, NewUser, PostData, Sideloaded, Site, TermArgs,
};
use crate::value::Value;
use crate::wxr::{Meta, Wxr};

/// trace.php's `esc()`.
pub fn esc(text: &str) -> String {
    text.replace('\\', "\\\\")
        .replace('\t', "\\t")
        .replace('\n', "\\n")
        .replace('\r', "\\r")
}

/// The text `esc()` was given.
pub fn unesc(text: &str) -> String {
    let mut out = String::new();
    let mut chars = text.chars();
    while let Some(c) = chars.next() {
        out.push(match (c, c == '\\') {
            (_, true) => match chars.next() {
                Some('t') => '\t',
                Some('n') => '\n',
                Some('r') => '\r',
                other => other.unwrap(),
            },
            (c, false) => c,
        });
    }
    out
}

fn opt(value: &Option<String>) -> String {
    value.as_deref().map_or_else(|| "\\N".to_string(), esc)
}

/// The author form of cases.list.
pub fn form(json: &str) -> Vec<AuthorForm> {
    let rows: Vec<Vec<String>> = serde_json::from_str(json).unwrap();
    rows.into_iter()
        .map(|row| AuthorForm {
            login: row[0].clone(),
            user_map: row[1].clone(),
            user_new: row[2].clone(),
        })
        .collect()
}

struct Dump(String);

impl Dump {
    fn line(&mut self, path: &str, value: &str) {
        self.0.push_str(&format!("{path}\t{value}\n"));
    }
    fn s(&mut self, path: &str, key: &str, value: &str) {
        self.line(&format!("{path}.{key}"), &format!("s:{}", esc(value)));
    }
    fn i(&mut self, path: &str, key: &str, value: i64) {
        self.line(&format!("{path}.{key}"), &format!("i:{value}"));
    }
    fn array(&mut self, path: &str, len: usize) {
        self.line(path, &format!("[{len}]"));
    }
    fn meta(&mut self, path: &str, key: &str, meta: &[Meta], always: bool) {
        if meta.is_empty() && !always {
            return;
        }
        let path = format!("{path}.{key}");
        self.array(&path, meta.len());
        for (n, m) in meta.iter().enumerate() {
            let at = format!("{path}.{n}");
            self.array(&at, 2);
            self.s(&at, "key", &m.key);
            self.s(&at, "value", &m.value);
        }
    }
}

/// trace.php's `dump()` of what `WXR_Parser` returns.
pub fn dump(wxr: &Wxr) -> String {
    let mut d = Dump(String::new());
    d.array("authors", wxr.authors.len());
    for a in &wxr.authors {
        let at = format!("authors.{}", esc(&a.login));
        d.array(&at, 6);
        d.i(&at, "author_id", a.id);
        d.s(&at, "author_login", &a.login);
        d.s(&at, "author_email", &a.email);
        d.s(&at, "author_display_name", &a.display_name);
        d.s(&at, "author_first_name", &a.first_name);
        d.s(&at, "author_last_name", &a.last_name);
    }
    d.array("posts", wxr.posts.len());
    for (n, p) in wxr.posts.iter().enumerate() {
        let at = format!("posts.{n}");
        let keys = 17
            + usize::from(p.attachment_url.is_some())
            + usize::from(!p.terms.is_empty())
            + usize::from(!p.meta.is_empty())
            + usize::from(!p.comments.is_empty());
        d.array(&at, keys);
        d.s(&at, "post_title", &p.title);
        d.s(&at, "guid", &p.guid);
        d.s(&at, "post_author", &p.author);
        d.s(&at, "post_content", &p.content);
        d.s(&at, "post_excerpt", &p.excerpt);
        d.i(&at, "post_id", p.id);
        d.s(&at, "post_date", &p.date);
        d.s(&at, "post_date_gmt", &p.date_gmt);
        d.s(&at, "comment_status", &p.comment_status);
        d.s(&at, "ping_status", &p.ping_status);
        d.s(&at, "post_name", &p.name);
        d.s(&at, "status", &p.status);
        d.i(&at, "post_parent", p.parent);
        d.i(&at, "menu_order", p.menu_order);
        d.s(&at, "post_type", &p.post_type);
        d.s(&at, "post_password", &p.password);
        d.i(&at, "is_sticky", p.is_sticky);
        if let Some(url) = &p.attachment_url {
            d.s(&at, "attachment_url", url);
        }
        if !p.terms.is_empty() {
            d.array(&format!("{at}.terms"), p.terms.len());
            for (k, t) in p.terms.iter().enumerate() {
                let tt = format!("{at}.terms.{k}");
                d.array(&tt, 3);
                d.s(&tt, "name", &t.name);
                d.s(&tt, "slug", &t.slug);
                d.s(&tt, "domain", &t.domain);
            }
        }
        d.meta(&at, "postmeta", &p.meta, false);
        if !p.comments.is_empty() {
            d.array(&format!("{at}.comments"), p.comments.len());
            for (k, c) in p.comments.iter().enumerate() {
                let cc = format!("{at}.comments.{k}");
                d.array(&cc, 13);
                d.i(&cc, "comment_id", c.id);
                d.s(&cc, "comment_author", &c.author);
                d.s(&cc, "comment_author_email", &c.author_email);
                d.s(&cc, "comment_author_IP", &c.author_ip);
                d.s(&cc, "comment_author_url", &c.author_url);
                d.s(&cc, "comment_date", &c.date);
                d.s(&cc, "comment_date_gmt", &c.date_gmt);
                d.s(&cc, "comment_content", &c.content);
                d.s(&cc, "comment_approved", &c.approved);
                d.s(&cc, "comment_type", &c.comment_type);
                d.s(&cc, "comment_parent", &c.parent);
                d.i(&cc, "comment_user_id", c.user_id);
                d.meta(&cc, "commentmeta", &c.meta, true);
            }
        }
    }
    d.array("categories", wxr.categories.len());
    for (n, c) in wxr.categories.iter().enumerate() {
        let at = format!("categories.{n}");
        d.array(&at, 5 + usize::from(!c.meta.is_empty()));
        d.i(&at, "term_id", c.term_id);
        d.s(&at, "category_nicename", &c.nicename);
        d.s(&at, "category_parent", &c.parent);
        d.s(&at, "cat_name", &c.name);
        d.s(&at, "category_description", &c.description);
        d.meta(&at, "termmeta", &c.meta, false);
    }
    d.array("tags", wxr.tags.len());
    for (n, t) in wxr.tags.iter().enumerate() {
        let at = format!("tags.{n}");
        d.array(&at, 4 + usize::from(!t.meta.is_empty()));
        d.i(&at, "term_id", t.term_id);
        d.s(&at, "tag_slug", &t.slug);
        d.s(&at, "tag_name", &t.name);
        d.s(&at, "tag_description", &t.description);
        d.meta(&at, "termmeta", &t.meta, false);
    }
    d.array("terms", wxr.terms.len());
    for (n, t) in wxr.terms.iter().enumerate() {
        let at = format!("terms.{n}");
        d.array(&at, 6 + usize::from(!t.meta.is_empty()));
        d.i(&at, "term_id", t.term_id);
        d.s(&at, "term_taxonomy", &t.taxonomy);
        d.s(&at, "slug", &t.slug);
        d.s(&at, "term_parent", &t.parent);
        d.s(&at, "term_name", &t.name);
        d.s(&at, "term_description", &t.description);
        d.meta(&at, "termmeta", &t.meta, false);
    }
    d.line("base_url", &format!("s:{}", esc(&wxr.base_url)));
    d.line("base_blog_url", &format!("s:{}", esc(&wxr.base_blog_url)));
    d.line("version", &format!("s:{}", esc(&wxr.version)));
    d.0
}

/// A [`Site`] answering each call as PHP answered it: from the whole trace,
/// checking each call against PHP's, or from its answers alone.
pub struct Replay {
    expected: Option<Vec<String>>,
    answers: Vec<String>,
    at: usize,
    trace: String,
}

impl Replay {
    pub fn calls(trace: &str) -> Replay {
        let lines: Vec<String> = trace
            .lines()
            .filter(|l| !l.is_empty())
            .map(String::from)
            .collect();
        let answers = lines
            .iter()
            .map(|l| {
                l.rsplit_once("\t=>\t")
                    .map(|(_, a)| a.to_string())
                    .unwrap_or_default()
            })
            .collect();
        Replay {
            expected: Some(lines),
            answers,
            at: 0,
            trace: String::new(),
        }
    }

    pub fn answers(answers: &str) -> Replay {
        Replay {
            expected: None,
            answers: answers.lines().map(String::from).collect(),
            at: 0,
            trace: String::new(),
        }
    }

    /// Checks every expected call was made, and gives the trace as PHP prints it.
    pub fn finish(self, case: &str) -> String {
        assert_eq!(
            self.at,
            self.answers.len(),
            "{case}: calls missing after {}",
            self.trace
        );
        if self.trace.is_empty() {
            "\n".to_string()
        } else {
            self.trace
        }
    }

    fn call(&mut self, call: String, answers: bool) -> String {
        let answer = self.answers.get(self.at).cloned().unwrap_or_default();
        let line = if answers {
            format!("{call}\t=>\t{answer}")
        } else {
            call
        };
        if let Some(expected) = &self.expected {
            assert_eq!(
                Some(&line),
                expected.get(self.at),
                "call {} after:\n{}",
                self.at,
                self.trace
            );
        }
        self.at += 1;
        self.trace.push_str(&line);
        self.trace.push('\n');
        answer
    }

    fn id(&mut self, call: String) -> Option<u64> {
        let answer = self.call(call, true);
        (answer != "\\N").then(|| answer.parse().unwrap())
    }
}

fn line(name: &str, fields: &[String]) -> String {
    std::iter::once(name.to_string())
        .chain(fields.iter().cloned())
        .collect::<Vec<_>>()
        .join("\t")
}

fn pair(key: &str, value: &str) -> String {
    format!("{}={value}", esc(key))
}

impl Site for Replay {
    fn sanitize_user(&mut self, username: &str) -> String {
        let answer = self.call(line("sanitize_user", &[esc(username)]), true);
        unesc(&answer)
    }
    fn get_userdata(&mut self, id: i64) -> Option<u64> {
        self.id(line("get_userdata", &[id.to_string()]))
    }
    fn wp_create_user(&mut self, login: &str) -> Option<u64> {
        self.id(line("wp_create_user", &[esc(login)]))
    }
    fn wp_insert_user(&mut self, user: &NewUser) -> Option<u64> {
        self.id(line(
            "wp_insert_user",
            &[
                pair("user_login", &esc(&user.login)),
                pair("user_email", &esc(&user.email)),
                pair("display_name", &opt(&user.display_name)),
                pair("first_name", &esc(&user.first_name)),
                pair("last_name", &esc(&user.last_name)),
            ],
        ))
    }
    fn get_current_user_id(&mut self) -> u64 {
        self.id(line("get_current_user_id", &[]))
            .unwrap_or_default()
    }
    fn term_exists(&mut self, term: &str, taxonomy: &str) -> Option<u64> {
        self.id(line("term_exists", &[esc(term), esc(taxonomy)]))
    }
    fn category_exists(&mut self, name: &str) -> Option<u64> {
        self.id(line("category_exists", &[esc(name)]))
    }
    fn wp_insert_category(&mut self, c: &NewCategory) -> Option<u64> {
        let parent = c
            .parent
            .map_or_else(|| "\\N".to_string(), |p| p.to_string());
        self.id(line(
            "wp_insert_category",
            &[
                pair("category_nicename", &esc(&c.nicename)),
                pair("category_parent", &parent),
                pair("cat_name", &esc(&c.name)),
                pair("category_description", &esc(&c.description)),
            ],
        ))
    }
    fn wp_insert_term(&mut self, name: &str, taxonomy: &str, args: &TermArgs) -> Option<u64> {
        let mut fields = vec![esc(name), esc(taxonomy), pair("slug", &esc(&args.slug))];
        fields.extend(
            args.description
                .as_deref()
                .map(|d| pair("description", &esc(d))),
        );
        fields.extend(args.parent.map(|p| pair("parent", &p.to_string())));
        self.id(line("wp_insert_term", &fields))
    }
    fn add_term_meta(&mut self, term: u64, key: &str, value: &Value) {
        self.call(
            line(
                "add_term_meta",
                &[term.to_string(), esc(key), esc(&value.serialize())],
            ),
            false,
        );
    }
    fn post_type_exists(&mut self, post_type: &str) -> bool {
        self.call(line("post_type_exists", &[esc(post_type)]), true) == "1"
    }
    fn post_exists(&mut self, title: &str, date: &str, post_type: &str) -> u64 {
        self.id(line(
            "post_exists",
            &[esc(title), String::new(), esc(date), esc(post_type)],
        ))
        .unwrap_or_default()
    }
    fn get_post_type(&mut self, post: u64) -> Option<String> {
        let answer = self.call(line("get_post_type", &[post.to_string()]), true);
        (answer != "\\N").then_some(answer)
    }
    fn wp_insert_post(&mut self, p: &PostData) -> Option<u64> {
        self.id(line(
            "wp_insert_post",
            &[
                pair("import_id", &p.import_id.to_string()),
                pair("post_author", &p.author.to_string()),
                pair("post_date", &esc(&p.date)),
                pair("post_date_gmt", &esc(&p.date_gmt)),
                pair("post_content", &esc(&p.content)),
                pair("post_excerpt", &esc(&p.excerpt)),
                pair("post_title", &esc(&p.title)),
                pair("post_status", &esc(&p.status)),
                pair("post_name", &esc(&p.name)),
                pair("comment_status", &esc(&p.comment_status)),
                pair("ping_status", &esc(&p.ping_status)),
                pair("guid", &esc(&p.guid)),
                pair("post_parent", &p.parent.to_string()),
                pair("menu_order", &p.menu_order.to_string()),
                pair("post_type", &esc(&p.post_type)),
                pair("post_password", &esc(&p.password)),
            ],
        ))
    }
    fn esc_url(&mut self, url: &str) -> String {
        self.call(line("esc_url", &[esc(url)]), true)
    }
    fn sideload(&mut self, post: &PostData, upload_date: &str, url: &str) -> Option<Sideloaded> {
        let answer = self.call(
            line(
                "sideload",
                &[post.import_id.to_string(), esc(upload_date), esc(url)],
            ),
            true,
        );
        let mut parts = answer.split(' ');
        let id = parts.next()?.parse().ok()?;
        Some(Sideloaded {
            id,
            url: parts.next()?.to_string(),
            mime: parts.next()?.to_string(),
        })
    }
    fn stick_post(&mut self, post: u64) {
        self.call(line("stick_post", &[post.to_string()]), false);
    }
    fn wp_set_post_terms(&mut self, post: u64, terms: &[u64], taxonomy: &str) {
        let ids: Vec<String> = terms.iter().map(u64::to_string).collect();
        self.call(
            line(
                "wp_set_post_terms",
                &[post.to_string(), ids.join(","), esc(taxonomy)],
            ),
            false,
        );
    }
    fn comment_exists(&mut self, author: &str, date: &str) -> bool {
        self.call(line("comment_exists", &[esc(author), esc(date)]), true) == "1"
    }
    fn wp_insert_comment(&mut self, c: &CommentData) -> Option<u64> {
        let mut fields = vec![
            pair("comment_post_ID", &c.post_id.to_string()),
            pair("comment_author", &esc(&c.author)),
            pair("comment_author_email", &esc(&c.author_email)),
            pair("comment_author_IP", &esc(&c.author_ip)),
            pair("comment_author_url", &esc(&c.author_url)),
            pair("comment_date", &esc(&c.date)),
            pair("comment_date_gmt", &esc(&c.date_gmt)),
            pair("comment_content", &esc(&c.content)),
            pair("comment_approved", &esc(&c.approved)),
            pair("comment_type", &esc(&c.comment_type)),
            pair("comment_parent", &esc(&c.parent)),
        ];
        fields.extend(c.user_id.map(|u| pair("user_id", &u.to_string())));
        self.id(line("wp_insert_comment", &fields))
    }
    fn add_comment_meta(&mut self, comment: u64, key: &str, value: &Value) {
        self.call(
            line(
                "add_comment_meta",
                &[comment.to_string(), esc(key), esc(&value.serialize())],
            ),
            false,
        );
    }
    fn add_post_meta(&mut self, post: u64, key: &str, value: &Value) {
        self.call(
            line(
                "add_post_meta",
                &[post.to_string(), esc(key), esc(&value.serialize())],
            ),
            false,
        );
    }
    fn update_post_meta(&mut self, post: u64, key: &str, value: &Value) {
        self.call(
            line(
                "update_post_meta",
                &[post.to_string(), esc(key), esc(&value.serialize())],
            ),
            false,
        );
    }
    fn wp_update_nav_menu_item(&mut self, menu: u64, m: &MenuItem) -> Option<u64> {
        self.id(line(
            "wp_update_nav_menu_item",
            &[
                menu.to_string(),
                pair("menu-item-object-id", &opt(&m.object_id)),
                pair("menu-item-object", &opt(&m.object)),
                pair("menu-item-parent-id", &opt(&m.parent_id)),
                pair("menu-item-position", &m.position.to_string()),
                pair("menu-item-type", &opt(&m.item_type)),
                pair("menu-item-title", &esc(&m.title)),
                pair("menu-item-url", &opt(&m.url)),
                pair("menu-item-description", &esc(&m.description)),
                pair("menu-item-attr-title", &esc(&m.attr_title)),
                pair("menu-item-target", &opt(&m.target)),
                pair("menu-item-classes", &opt(&m.classes)),
                pair("menu-item-xfn", &opt(&m.xfn)),
                pair("menu-item-status", &esc(&m.status)),
            ],
        ))
    }
    fn set_post_parent(&mut self, post: u64, parent: u64) {
        self.call(
            line("set_post_parent", &[post.to_string(), parent.to_string()]),
            false,
        );
    }
    fn replace_url(&mut self, from: &str, to: &str) {
        self.call(line("replace_url", &[esc(from), esc(to)]), false);
    }
}

/// SHA-256 of a text, in hex.
pub fn sha256(text: &str) -> String {
    const K: [u32; 64] = [
        0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4,
        0xab1c5ed5, 0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe,
        0x9bdc06a7, 0xc19bf174, 0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f,
        0x4a7484aa, 0x5cb0a9dc, 0x76f988da, 0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7,
        0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967, 0x27b70a85, 0x2e1b2138, 0x4d2c6dfc,
        0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85, 0xa2bfe8a1, 0xa81a664b,
        0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070, 0x19a4c116,
        0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
        0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7,
        0xc67178f2,
    ];
    let mut h: [u32; 8] = [
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab,
        0x5be0cd19,
    ];
    let mut data = text.as_bytes().to_vec();
    let bits = (data.len() as u64) * 8;
    data.push(0x80);
    while data.len() % 64 != 56 {
        data.push(0);
    }
    data.extend_from_slice(&bits.to_be_bytes());
    for chunk in data.chunks(64) {
        let mut w = [0u32; 64];
        for i in 0..16 {
            w[i] = u32::from_be_bytes([
                chunk[i * 4],
                chunk[i * 4 + 1],
                chunk[i * 4 + 2],
                chunk[i * 4 + 3],
            ]);
        }
        for i in 16..64 {
            let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
            let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
            w[i] = w[i - 16]
                .wrapping_add(s0)
                .wrapping_add(w[i - 7])
                .wrapping_add(s1);
        }
        let mut v = h;
        for i in 0..64 {
            let s1 = v[4].rotate_right(6) ^ v[4].rotate_right(11) ^ v[4].rotate_right(25);
            let ch = (v[4] & v[5]) ^ (!v[4] & v[6]);
            let t1 = v[7]
                .wrapping_add(s1)
                .wrapping_add(ch)
                .wrapping_add(K[i])
                .wrapping_add(w[i]);
            let s0 = v[0].rotate_right(2) ^ v[0].rotate_right(13) ^ v[0].rotate_right(22);
            let maj = (v[0] & v[1]) ^ (v[0] & v[2]) ^ (v[1] & v[2]);
            let t2 = s0.wrapping_add(maj);
            v = [
                t1.wrapping_add(t2),
                v[0],
                v[1],
                v[2],
                v[3].wrapping_add(t1),
                v[4],
                v[5],
                v[6],
            ];
        }
        for (a, b) in h.iter_mut().zip(v) {
            *a = a.wrapping_add(b);
        }
    }
    h.iter().map(|x| format!("{x:08x}")).collect()
}

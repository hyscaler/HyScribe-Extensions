// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP's recorded answers (`reference/golden.php`) and a [`Site`] over
//! them: the run's forms and entries, the request of a case, and the
//! filters its variant adds, as the oracle added them.

use std::cell::{Cell, RefCell};
use std::collections::BTreeMap;

use crate::php::{Key, Val};
use crate::site::{Entry, Order, Site};
use crate::url::{Url, esc_url, urldecode};

/// A golden file's rows of `kind`, their columns after the first.
pub fn rows(file: &str, kind: &str) -> Vec<Vec<String>> {
    let path = format!("{}/tests/golden/{file}", env!("CARGO_MANIFEST_DIR"));
    let text = std::fs::read_to_string(path).unwrap();
    let lines = text
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>());
    let kinds = lines.filter(|cols| cols[0] == kind);
    kinds
        .map(|cols| cols[1..].iter().map(|c| c.to_string()).collect())
        .collect()
}

/// `{prefix}db7_forms` as activation makes it.
pub fn columns() -> Vec<(String, String, Option<String>)> {
    let collation = Some("utf8mb4_unicode_520_ci".to_string());
    Vec::from([
        ("form_id".into(), "bigint(20)".into(), None),
        ("form_post_id".into(), "bigint(20)".into(), None),
        ("form_value".into(), "longtext".into(), collation),
        ("form_date".into(), "datetime".into(), None),
    ])
}

/// A hex column as text.
pub fn hex(column: &str) -> String {
    String::from_utf8(hex_bytes(column)).unwrap()
}

/// A hex column as bytes.
pub fn hex_bytes(column: &str) -> Vec<u8> {
    let pairs = column.as_bytes().chunks(2);
    pairs
        .map(|pair| u8::from_str_radix(std::str::from_utf8(pair).unwrap(), 16).unwrap())
        .collect()
}

/// The site the oracle's setup made, a case's request on it.
pub struct Fake {
    /// The forms: ID, title and form-tag names.
    pub forms: Vec<(u64, String, Vec<String>)>,
    /// The table.
    pub entries: RefCell<Vec<Entry>>,
    /// `$_GET`.
    pub get: Vec<(String, String)>,
    /// `$_POST`, `contact_form` as its list.
    pub post: Vec<(String, String)>,
    /// `$_POST['contact_form']`.
    pub checked: Vec<String>,
    /// The query string.
    pub query: String,
    /// The case's variant.
    pub variant: String,
    /// The `cfdb7_csv_delimiter` option.
    pub delimiter: String,
    /// What `sanitize_text_field()` answers, by text.
    pub sanitized: BTreeMap<String, String>,
    /// `current_time()`.
    pub now: String,
    /// The save case's filters.
    pub filters: Val,
    /// The actions fired, with their arguments.
    pub fired: RefCell<Vec<(String, Vec<Val>)>>,
    /// Whether the user has every capability.
    pub capable: bool,
    /// The user acting.
    pub user: u64,
    /// `time()`.
    pub clock: Cell<i64>,
    /// The tokens made.
    pub tokens: Cell<u64>,
    /// Whether no token can be made.
    pub no_token: bool,
    /// The kept files, each with its modification time.
    pub kept: RefCell<BTreeMap<String, (Vec<u8>, i64)>>,
    /// The appends taken before the rest are refused.
    pub appends: Cell<u64>,
    /// Statements of `below` that fail before one answers.
    pub failing: Cell<u32>,
    /// Rows a statement of `below` may answer before it fails.
    pub too_large: Cell<u64>,
    /// The transients.
    pub transients: RefCell<BTreeMap<String, Val>>,
    /// Whether transients are refused.
    pub refuse_transients: bool,
}

impl Fake {
    /// The setup's forms and entries.
    pub fn new() -> Fake {
        let forms = rows("setup.tsv", "form").into_iter().map(|cols| {
            let names = Val::parse_json(&cols[2]).unwrap();
            let names = names.entries().iter().map(|(_, n)| n.text()).collect();
            (cols[0].parse().unwrap(), hex(&cols[1]), names)
        });
        let entries = rows("setup.tsv", "entry").into_iter().map(|cols| Entry {
            id: cols[0].parse().unwrap(),
            form: cols[1].parse().unwrap(),
            value: hex(&cols[2]),
            date: cols[3].clone(),
        });
        Fake {
            forms: forms.collect(),
            entries: RefCell::new(entries.collect()),
            get: Vec::new(),
            post: Vec::new(),
            checked: Vec::new(),
            query: String::new(),
            variant: String::new(),
            delimiter: ",".into(),
            sanitized: BTreeMap::new(),
            now: String::new(),
            filters: Val::Arr(Vec::new()),
            fired: RefCell::new(Vec::new()),
            capable: true,
            user: 1,
            clock: Cell::new(1_798_000_000),
            tokens: Cell::new(0),
            no_token: false,
            kept: RefCell::new(BTreeMap::new()),
            appends: Cell::new(u64::MAX),
            failing: Cell::new(0),
            too_large: Cell::new(u64::MAX),
            transients: RefCell::new(BTreeMap::new()),
            refuse_transients: false,
        }
    }

    /// The kept file `path`.
    pub fn file(&self, path: &str) -> Option<Vec<u8>> {
        self.kept.borrow().get(path).map(|(bytes, _)| bytes.clone())
    }

    /// The request of `query`, as `parse_str()` reads it.
    pub fn at(mut self, query: &str) -> Fake {
        self.query = query.into();
        self.get = query
            .split('&')
            .filter(|pair| !pair.is_empty())
            .map(|pair| {
                let (name, value) = pair.split_once('=').unwrap_or((pair, ""));
                (urldecode(name), urldecode(value))
            })
            .collect();
        self
    }

    /// A posted form, given as the oracle's JSON.
    pub fn posting(mut self, json: &Val) -> Fake {
        for (key, value) in json.entries() {
            match value {
                Val::Arr(ids) => self.checked = ids.iter().map(|(_, id)| id.text()).collect(),
                value => self.post.push((key.text(), value.text())),
            }
        }
        self
    }

    /// Form 7004 with one entry holding the fields the list treats apart.
    pub fn odd() -> Fake {
        let fake = Fake::new().at("page=cfdb7-list.php&fid=7004");
        let value = "a:4:{s:12:\"cfdb7_status\";s:6:\"unread\";s:7:\"form_id\";s:1:\"x\";s:5:\"posts\";s:1:\"3\";s:4:\"list\";a:2:{i:0;s:1:\"A\";i:1;s:1:\"B\";}}";
        fake.insert(7004, value, "2026-12-19 10:00:00");
        fake
    }

    /// The setup's site with the batch forms and their generated entries,
    /// as `fe_batches()` adds them.
    pub fn batches() -> Fake {
        let mut fake = Fake::new();
        let mut entries = fake.entries.borrow_mut();
        for form in rows("batches.tsv", "bform") {
            let (id, kind) = (form[0].parse().unwrap(), form[1].as_str());
            let n: i64 = form[3].parse().unwrap();
            let first: u64 = form[4].parse().unwrap();
            for i in 1..=n {
                entries.push(Entry {
                    id: first + i as u64 - 1,
                    form: id,
                    value: batch_value(kind, i, n).serialize(),
                    date: batch_date(kind, i),
                });
            }
            fake.forms.push((id, hex(&form[2]), Vec::new()));
        }
        drop(entries);
        fake
    }

    /// The entries of form `form`, as the oracle printed them.
    pub fn rows_of(&self, form: u64) -> Vec<Entry> {
        let entries = self.entries.borrow();
        entries.iter().filter(|e| e.form == form).cloned().collect()
    }

    fn like(value: &str, pattern: &str) -> bool {
        let needle = pattern
            .trim_matches('%')
            .replace("\\\\", "\\")
            .to_lowercase();
        value.to_lowercase().contains(&needle)
    }
}

/// `fe_w()`.
fn word(n: i64) -> &'static str {
    const WORDS: [&str; 23] = [
        "alpha",
        "beta",
        "Zoë",
        "日本",
        "✓ ok",
        "a,b",
        "x;y",
        "p|q",
        "tab\tin",
        "\"quoted\"",
        "line\nbreak",
        "cr\rhere",
        " lead",
        "=1+1",
        "+plus",
        "-minus",
        "@at",
        ";semi",
        "&quot;ent&quot;",
        "&#039;s&#039;",
        "a&#047;b",
        "c&#092;d",
        "",
    ];
    WORDS[n as usize % WORDS.len()]
}

/// `fe_batch_value()`.
pub fn batch_value(kind: &str, i: i64, n: i64) -> Val {
    let mut v = Val::Arr(Vec::new());
    let list = |a: &str, b: &str| Val::Arr(crate::php::list(vec![Val::str(a), Val::str(b)]));
    match kind {
        "mixed" if i == n => {
            v.set("cfdb7_status", Val::str("unread"));
            v.set("your-name", Val::str(word(i)));
            v.set("your-email", Val::Str(format!("p{i}@example.test")));
            v.set("notes", Val::str(word(i + 1)));
            v.set("choices", list(word(i + 2), word(i + 3)));
            v.set("_hidden", Val::str("underscore"));
            v.set("your-file-1cfdb7_file", Val::Str(format!("f{i}.pdf")));
            v.set("7", Val::Int(i));
        }
        "mixed" => {
            if i % 7 != 3 {
                let status = if i % 2 == 1 { "unread" } else { "read" };
                v.set("cfdb7_status", Val::str(status));
            }
            match i % 4 {
                0 => {
                    v.set("your-name", Val::str(word(i)));
                    v.set("your-email", Val::Str(format!("p{i}@example.test")));
                }
                1 => {
                    v.set("your-email", Val::Str(format!("p{i}@example.test")));
                    v.set("your-name", Val::str(word(i + 3)));
                }
                2 => v.set("notes", Val::Str(format!("{} {}", word(i), word(i + 5)))),
                _ => {
                    v.set("extra", Val::str("not in newest"));
                    v.set("your-name", Val::str(word(i + 1)));
                }
            }
            if i % 3 == 0 {
                v.set("choices", list(word(i), word(i + 2)));
            }
            if i % 5 == 0 {
                v.set("_hidden", Val::Str(format!("underscore {i}")));
            }
            if i % 6 == 1 {
                let file = if i % 12 == 1 {
                    format!("f{i}.pdf")
                } else {
                    String::new()
                };
                v.set("your-file-1cfdb7_file", Val::Str(file));
            }
            if i % 8 == 0 {
                v.set("7", Val::Int(i));
            }
            if i % 9 == 0 {
                v.set("notes", Val::str(word(i + 7)));
            }
        }
        "boundary" if i == n => {
            v.set("cfdb7_status", Val::str("unread"));
            for key in ["a", "b", "c", "d"] {
                v.set(key, Val::Str(format!("{key}{i}")));
            }
        }
        "boundary" => {
            v.set("cfdb7_status", Val::str("unread"));
            if i % 500 < 250 {
                v.set("c", Val::Str(format!("c{i}")));
            }
            v.set("a", Val::Str(format!("a{i}")));
            if i % 3 == 0 {
                v.set("b", Val::Str(format!("b, {i}")));
            }
            if i % 1000 == 400 {
                v.set("d", Val::Str(format!("d \"{i}\"")));
            }
        }
        _ => {
            let status = if i % 4 != 0 { "unread" } else { "read" };
            v.set("cfdb7_status", Val::str(status));
            v.set("your-name", Val::Str(format!("Person {i}")));
            v.set("your-email", Val::Str(format!("person{i}@example.test")));
            v.set("your-subject", Val::Str(format!("{} subject {i}", word(i))));
            let message = format!("Message text {}, more words. ", word(i * 3));
            v.set("your-message", Val::Str(message.repeat(20)));
        }
    }
    v
}

/// `fe_batch_date()`.
pub fn batch_date(kind: &str, i: i64) -> String {
    match kind {
        "mixed" => format!("2026-12-{:02} {:02}:00:00", 1 + i % 28, i % 24),
        "boundary" => format!("2026-11-{:02} 12:00:00", 1 + i / 700),
        _ => format!(
            "2026-{:02}-{:02} {:02}:00:00",
            1 + (i / 2000) % 12,
            1 + (i / 100) % 28,
            (i / 10) % 24
        ),
    }
}

fn find<'a>(pairs: &'a [(String, String)], name: &str) -> Option<&'a String> {
    pairs.iter().rev().find(|(n, _)| n == name).map(|(_, v)| v)
}

impl Site for Fake {
    fn get(&self, name: &str) -> Option<String> {
        find(&self.get, name).cloned()
    }

    fn request(&self, name: &str) -> Option<String> {
        find(&self.post, name)
            .or_else(|| find(&self.get, name))
            .cloned()
    }

    fn checked(&self) -> Vec<String> {
        self.checked.clone()
    }

    fn request_uri(&self) -> String {
        format!("/wp-admin/admin.php?{}", self.query)
    }

    fn origin(&self) -> String {
        "http://example.test".into()
    }

    fn nonce(&self, action: &str) -> String {
        format!("%nonce:{action}%")
    }

    fn verify_nonce(&self, nonce: &str, action: &str) -> bool {
        nonce == self.nonce(action)
    }

    fn can(&self, _: &str) -> bool {
        self.capable
    }

    fn title(&self, id: u64) -> String {
        let form = self.forms.iter().find(|form| form.0 == id);
        form.map(|form| form.1.clone()).unwrap_or_default()
    }

    /// No label the goldens list holds markup.
    fn strip_tags(&self, text: &str) -> String {
        text.into()
    }

    fn esc_url(&self, url: &str) -> String {
        esc_url(&Url::parse(url).text())
    }

    fn uploads_url(&self) -> String {
        "http://127.0.0.1:18077/wp-content/uploads".into()
    }

    fn sanitize(&self, text: &str) -> String {
        self.sanitized
            .get(text)
            .cloned()
            .unwrap_or_else(|| text.into())
    }

    fn now(&self) -> String {
        self.now.clone()
    }

    fn gmdate(&self, format: &str) -> String {
        assert_eq!(format, "Y-m-d");
        "2026-12-19".into()
    }

    fn filter(&self, hook: &str, value: Val, args: &[Val]) -> Val {
        let names = |key: &str| self.filters.get(key).cloned();
        match (hook, self.variant.as_str()) {
            ("cfdb7_remove_underscore_data", "underscore") => Val::Bool(false),
            ("cfdb7_admin_subpage_columns", "columns") => {
                let kept = value
                    .entries()
                    .iter()
                    .filter(|(key, _)| *key != Key::of("menu-1"));
                let mut columns = Val::Arr(kept.cloned().collect());
                columns.set("extra", Val::Str(format!("Extra {}", args[0].text())));
                columns
            }
            ("cfdb7_bulk_actions-toplevel_page_cfdb7-list", "bulk") => {
                let mut actions = Val::Arr(Vec::new());
                for (key, label) in value.entries() {
                    if *key != Key::of("read") {
                        actions.set(&key.text(), label.clone());
                    }
                }
                actions.set("archive", Val::str("Archive <em>all</em>"));
                actions
            }
            ("cfdb7_bulk_actions-toplevel_page_cfdb7-list", "edit") => {
                Val::Arr(Vec::from([(Key::of("edit"), Val::str("Edit"))]))
            }
            ("cfdb7_bulk_actions-toplevel_page_cfdb7-list", "none") => Val::Arr(Vec::new()),
            ("cfdb7_csv_delimiter", "filter") => Val::str("|"),
            ("cfdb7_csv_delimiter", _) => Val::Str(self.delimiter.clone()),
            ("cfdb7_strict_keys", _) if self.filters.get("strict").is_some() => Val::Bool(false),
            ("cfdb7_not_allowed_tags", _) => match names("not_allowed") {
                Some(more) => {
                    let mut all: Vec<Val> = value.entries().iter().map(|e| e.1.clone()).collect();
                    all.extend(more.entries().iter().map(|e| e.1.clone()));
                    Val::Arr(crate::php::list(all))
                }
                None => value,
            },
            ("cfdb7_allowed_tags", _) => names("allowed").unwrap_or(value),
            ("cfdb7_before_save_data", _) if self.filters.get("before_save").is_some() => {
                let mut data = Val::Arr(Vec::new());
                for (key, field) in value.entries() {
                    if *key != Key::of("your-email") {
                        data.set(&key.text(), field.clone());
                    }
                }
                data.set("extra", Val::str("added"));
                data.set("count", Val::Int(3));
                data
            }
            _ => value,
        }
    }

    fn fire(&self, hook: &str, args: &[Val]) {
        self.fired.borrow_mut().push((hook.into(), args.to_vec()));
    }

    fn counts(&self, forms: &[u64]) -> Vec<(u64, u64)> {
        let counts = forms.iter().map(|form| (*form, self.count(*form, None)));
        counts.filter(|(_, count)| *count > 0).collect()
    }

    fn below(&self, form: u64, below: u64, from: u64, limit: u64) -> Option<Vec<Entry>> {
        if self.failing.get() > 0 {
            self.failing.set(self.failing.get() - 1);
            return None;
        }
        if limit > self.too_large.get() {
            return None;
        }
        let entries = self.entries.borrow();
        let mut rows: Vec<&Entry> = entries
            .iter()
            .filter(|e| e.form == form && e.id < below && e.id >= from)
            .collect();
        rows.sort_by_key(|entry| core::cmp::Reverse(entry.id));
        Some(rows.into_iter().take(limit as usize).cloned().collect())
    }

    fn user(&self) -> u64 {
        self.user
    }

    fn time(&self) -> i64 {
        self.clock.get()
    }

    fn hrtime(&self) -> u64 {
        0
    }

    fn token(&self) -> Option<String> {
        if self.no_token {
            return None;
        }
        self.tokens.set(self.tokens.get() + 1);
        Some(format!("{:032x}", self.tokens.get()))
    }

    fn transient(&self, name: &str) -> Option<Val> {
        self.transients.borrow().get(name).cloned()
    }

    fn set_transient(&self, name: &str, value: &Val, expiration: i64) -> bool {
        assert_eq!(expiration, 3600);
        let json = Val::parse_json(&value.json()).unwrap();
        if !self.refuse_transients {
            self.transients.borrow_mut().insert(name.into(), json);
        }
        !self.refuse_transients
    }

    fn delete_transient(&self, name: &str) {
        self.transients.borrow_mut().remove(name);
    }

    fn files(&self) -> Vec<(String, u64, u64)> {
        let kept = self.kept.borrow();
        let files = kept.iter().map(|(path, (bytes, modified))| {
            let name = path.strip_prefix("cfdb7_exports/").unwrap().to_string();
            (name, bytes.len() as u64, *modified as u64)
        });
        files.collect()
    }

    fn append(&self, path: &str, bytes: &[u8], restart: bool) -> Option<u64> {
        if self.appends.get() == 0 {
            return None;
        }
        self.appends.set(self.appends.get() - 1);
        let mut kept = self.kept.borrow_mut();
        let file = kept.entry(path.into()).or_default();
        if restart {
            file.0.clear();
        }
        file.0.extend_from_slice(bytes);
        file.1 = self.clock.get();
        Some(file.0.len() as u64)
    }

    fn remove(&self, path: &str) {
        self.kept.borrow_mut().remove(path);
    }

    fn forms(&self, offset: u64) -> (Vec<(u64, String)>, u64) {
        let forms = self.forms.iter().skip(offset as usize).take(10);
        let forms = forms.map(|form| (form.0, form.1.clone()));
        (forms.collect(), self.forms.len() as u64)
    }

    fn latest(&self, form: u64) -> Option<Entry> {
        self.rows_of(form).into_iter().max_by_key(|entry| entry.id)
    }

    fn count(&self, form: u64, like: Option<&str>) -> u64 {
        self.entries(
            form,
            like,
            Order {
                by_date: false,
                asc: false,
            },
            0,
            u64::MAX,
        )
        .len() as u64
    }

    fn entries(
        &self,
        form: u64,
        like: Option<&str>,
        order: Order,
        start: u64,
        limit: u64,
    ) -> Vec<Entry> {
        let mut rows = self.rows_of(form);
        rows.retain(|entry| like.is_none_or(|like| Fake::like(&entry.value, like)));
        match order.by_date {
            true => rows.sort_by(|a, b| a.date.cmp(&b.date)),
            false => rows.sort_by_key(|entry| entry.id),
        }
        if !order.asc {
            rows.reverse();
        }
        rows.into_iter()
            .skip(start as usize)
            .take(limit as usize)
            .collect()
    }

    fn entry(&self, form: Option<u64>, id: u64) -> Option<Entry> {
        let entries = self.entries.borrow();
        let mut found = entries.iter().filter(|e| e.id == id);
        found
            .find(|e| form.is_none_or(|form| e.form == form))
            .cloned()
    }

    fn set_value(&self, id: u64, value: &str) {
        let mut entries = self.entries.borrow_mut();
        for entry in entries.iter_mut().filter(|e| e.id == id) {
            entry.value = value.into();
        }
    }

    fn delete(&self, id: u64) {
        self.entries.borrow_mut().retain(|entry| entry.id != id);
    }

    fn insert(&self, form: u64, value: &str, date: &str) -> u64 {
        let mut entries = self.entries.borrow_mut();
        let id = entries.iter().map(|e| e.id).max().unwrap_or_default() + 1;
        let (value, date) = (value.into(), date.into());
        entries.push(Entry {
            id,
            form,
            value,
            date,
        });
        id
    }
}

/// SHA-256 of bytes, in hex.
pub fn sha256(bytes: &[u8]) -> String {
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
    let mut data = bytes.to_vec();
    let bits = (data.len() as u64) * 8;
    data.push(0x80);
    while data.len() % 64 != 56 {
        data.push(0);
    }
    data.extend_from_slice(&bits.to_be_bytes());
    for chunk in data.chunks(64) {
        let mut w = [0u32; 64];
        for (i, word) in chunk.chunks(4).enumerate() {
            w[i] = u32::from_be_bytes([word[0], word[1], word[2], word[3]]);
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

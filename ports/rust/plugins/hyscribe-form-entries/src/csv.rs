// SPDX-License-Identifier: AGPL-3.0-or-later

//! `CFDB7_Export_CSV::download_csv_file()`: a form's entries, newest
//! first, a thousand at a time, each thousand with its own byte order mark
//! and heading, as PHP writes them, built into a file of the extension's
//! own over as many requests as it takes and sent from there.
//!
//! PHP writes the whole file in one request. Here each request does what
//! fits in a short budget and the next one carries on: a thousand of PHP's
//! is read once for the columns it has (its heading is the union of its
//! entries' fields), then again to write its lines, each time in statements
//! sized by the bytes the entries hold, below the last entry read, so that
//! nothing drifts when entries are added. The file and the state of the
//! export are named by a random token; the state names the user who
//! started it, and every request checks the nonce and the capability again.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::esc_attr;

use crate::admin::{self, Load, hidden};
use crate::php::{self, Key, Val};
use crate::site::{Entry, Site};

/// The entries PHP writes under one heading.
const PER_QUERY: u64 = 1000;

/// The folder the exports are kept in and sent from.
pub const FOLDER: &str = "cfdb7_exports";

/// How long an export not taken further is kept, in seconds.
const STALE: i64 = 3600;

/// The rows the first statement of an export reads.
const FIRST_ROWS: u64 = 100;

/// The bytes of values a statement is sized to read.
const STATEMENT_BYTES: u64 = 256 << 10;

/// What one request does before it leaves the rest to the next.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Budget {
    /// Nanoseconds of the wall clock, which bounds the time of its own.
    pub nanos: u64,
    /// Bytes of values read.
    pub bytes: u64,
}

/// A request's budget: well inside the host's 50 ms of a call.
pub const STEP: Budget = Budget {
    nanos: 20_000_000,
    bytes: 2 << 20,
};

/// The entities a stored value holds, as the export writes them back.
const PLAIN: [(&str, &str); 4] = [
    ("&quot;", "\""),
    ("&#039;", "'"),
    ("&#047;", "/"),
    ("&#092;", "\\"),
];

/// `escape_data()`: a value a spreadsheet would run as a formula, quoted.
fn escape(data: String) -> String {
    match data.starts_with(['=', '+', '-', '@', ';']) {
        true => format!("\"{data}\""),
        false => data,
    }
}

/// `fputcsv( $df, $fields, $delimiter, '"', '' )`.
fn line(out: &mut Vec<u8>, fields: &[String], delimiter: u8) {
    for (n, field) in fields.iter().enumerate() {
        if n > 0 {
            out.push(delimiter);
        }
        let special = [delimiter, b'"', b'\n', b'\r', b'\t', b' '];
        match field.bytes().any(|b| special.contains(&b)) {
            true => {
                out.push(b'"');
                out.extend(field.replace('"', "\"\"").bytes());
                out.push(b'"');
            }
            false => out.extend(field.bytes()),
        }
    }
    out.push(b'\n');
}

/// A column's heading.
fn heading(key: &str) -> String {
    let key = match key {
        "form_date" => "Date",
        "form_id" => "Id",
        key => key,
    };
    let key = php::str_replace(&[("cfdb7_file", ""), ("cfdb7_", ""), ("your-", "")], key);
    php::ucwords(&php::str_replace(&[("-", " "), ("_", " ")], &key))
}

/// Where an export is within one of PHP's thousands.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Phase {
    /// Reading the entries below `cursor` for the columns they have.
    Scan {
        /// The last entry read; the next are below it.
        cursor: u64,
        /// The entries read.
        seen: u64,
        /// The columns, in the order PHP meets them.
        columns: Vec<String>,
    },
    /// Writing the lines of the thousand's `size` entries, down to `bottom`.
    Write {
        /// The last entry written; the next are below it.
        cursor: u64,
        /// The thousand's oldest entry.
        bottom: u64,
        /// Its entries.
        size: u64,
        /// The entries written.
        written: u64,
        /// Its columns.
        columns: Vec<String>,
    },
}

/// An export under way, kept between its requests.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Export {
    /// The random token its file and state are named by.
    pub token: String,
    /// The user who started it.
    pub user: u64,
    /// The form.
    pub form: u64,
    /// The form's newest entry when it started: no later one is written.
    pub newest: u64,
    /// The newest entry's fields, the only ones written.
    pub keys: Vec<Key>,
    /// `cfdb7_remove_underscore_data`.
    pub remove: bool,
    /// `cfdb7_csv_delimiter`.
    pub delimiter: u8,
    /// The form's entries when it started.
    pub total: u64,
    /// The entries written in whole thousands.
    pub done: u64,
    /// The entry below which the next thousand starts.
    pub top: u64,
    /// Where it is in the thousand.
    pub phase: Phase,
    /// The rows the next statement reads.
    pub rows: u64,
    /// The file's size after the last request.
    pub size: u64,
    /// Whether the file is whole.
    pub finished: bool,
}

/// The file of an export.
pub fn path(token: &str) -> String {
    format!("{FOLDER}/{token}.csv")
}

/// The transient an export's state is kept in.
fn state_name(token: &str) -> String {
    format!("cfdb7_export_{token}")
}

/// A token as [`Site::token`] makes them.
fn plain_token(token: &str) -> bool {
    token.len() == 32
        && token
            .bytes()
            .all(|b| matches!(b, b'0'..=b'9' | b'a'..=b'f'))
}

fn list(names: &[String]) -> Val {
    Val::Arr(php::list(names.iter().map(|n| Val::str(n)).collect()))
}

impl Export {
    /// The state as the transient keeps it.
    pub fn to_val(&self) -> Val {
        let mut val = Val::Arr(Vec::new());
        let int = |n: u64| Val::Int(i64::try_from(n).unwrap_or(i64::MAX));
        let keys = self.keys.iter().map(|key| match key {
            Key::Int(n) => Val::Int(*n),
            Key::Str(text) => Val::str(text),
        });
        val.set("token", Val::str(&self.token));
        val.set("user", int(self.user));
        val.set("form", int(self.form));
        val.set("newest", int(self.newest));
        val.set("keys", Val::Arr(php::list(keys.collect())));
        val.set("remove", Val::Bool(self.remove));
        val.set("delimiter", Val::Int(i64::from(self.delimiter)));
        val.set("total", int(self.total));
        val.set("done", int(self.done));
        val.set("top", int(self.top));
        val.set("rows", int(self.rows));
        val.set("size", int(self.size));
        let (phase, cursor, columns) = match &self.phase {
            Phase::Scan {
                cursor,
                seen,
                columns,
            } => {
                val.set("seen", int(*seen));
                ("scan", cursor, columns)
            }
            Phase::Write {
                cursor,
                bottom,
                size,
                written,
                columns,
            } => {
                val.set("bottom", int(*bottom));
                val.set("batch", int(*size));
                val.set("written", int(*written));
                ("write", cursor, columns)
            }
        };
        val.set("phase", Val::str(phase));
        val.set("cursor", int(*cursor));
        val.set("columns", list(columns));
        val
    }

    /// The state the transient kept; none for anything else.
    pub fn from_val(val: &Val) -> Option<Export> {
        let int = |name: &str| match val.get(name)? {
            Val::Int(n) => u64::try_from(*n).ok(),
            _ => None,
        };
        let keys = val.get("keys")?.entries().iter().map(|(_, key)| match key {
            Val::Int(n) => Some(Key::Int(*n)),
            Val::Str(text) => Some(Key::Str(text.clone())),
            _ => None,
        });
        let columns = val.get("columns")?.entries().iter();
        let columns = columns.map(|(_, name)| name.text()).collect();
        let phase = match val.get("phase")?.text().as_str() {
            "scan" => Phase::Scan {
                cursor: int("cursor")?,
                seen: int("seen")?,
                columns,
            },
            "write" => Phase::Write {
                cursor: int("cursor")?,
                bottom: int("bottom")?,
                size: int("batch")?,
                written: int("written")?,
                columns,
            },
            _ => return None,
        };
        Some(Export {
            token: val.get("token")?.text(),
            user: int("user")?,
            form: int("form")?,
            newest: int("newest")?,
            keys: keys.collect::<Option<Vec<Key>>>()?,
            remove: val.get("remove")?.truthy(),
            delimiter: u8::try_from(int("delimiter")?).ok()?,
            total: int("total")?,
            done: int("done")?,
            top: int("top")?,
            rows: int("rows")?,
            size: int("size")?,
            finished: false,
            phase,
        })
    }

    /// The entries written so far.
    pub fn written(&self) -> u64 {
        match self.phase {
            Phase::Scan { .. } => self.done,
            Phase::Write { written, .. } => self.done + written,
        }
    }

    /// Back to its start with the file empty.
    fn restart(&mut self) {
        self.done = 0;
        self.top = self.newest + 1;
        self.phase = Phase::Scan {
            cursor: self.top,
            seen: 0,
            columns: Vec::new(),
        };
        self.size = 0;
    }
}

/// What ends a request for an export that cannot go on.
pub fn broken() -> Load {
    admin::die("The export could not be written. Please try again.")
}

/// An export that finished, expired or is someone else's.
pub fn expired() -> Load {
    let message = "This export has finished or expired. Start it again with Export CSV.";
    Load::Die(message.into(), String::new(), 410)
}

/// The fields of an entry the export writes, by column, in the order PHP
/// sets them: its ID and date, then the newest entry's fields it has.
fn fields(entry: &Entry, export: &Export, uploads: &str) -> Vec<(String, String)> {
    let mut out = Vec::from([
        ("form_id".to_string(), entry.id.to_string()),
        ("form_date".to_string(), entry.date.clone()),
    ]);
    for (key, value) in entry.fields().entries() {
        let name = key.text();
        if !export.keys.contains(key) || export.remove && hidden(&name) {
            continue;
        }
        let value = php::str_replace_val(&PLAIN, value);
        let text = match &value {
            _ if name.contains("cfdb7_file") => match value.truthy() {
                true => format!("{uploads}/{}", value.text()),
                false => String::new(),
            },
            Val::Arr(_) => value.implode(),
            value => escape(value.text()),
        };
        out.push((name, text));
    }
    out
}

/// Starts the export of form `form`: a PHP fatal error for a form with no
/// entry or a delimiter that is not one byte, as `fputcsv()` takes no
/// other. Exports nobody took further for an hour are removed first.
pub fn start(site: &dyn Site, form: u64) -> Result<Export, Load> {
    let Some(newest) = site.latest(form) else {
        return Err(admin::fatal());
    };
    let Some(Val::Arr(fields)) = Val::unserialize(&newest.value) else {
        return Err(admin::fatal());
    };
    let keys: Vec<Key> = fields.into_iter().map(|(key, _)| key).collect();
    let remove = site
        .filter("cfdb7_remove_underscore_data", Val::Bool(true), &[])
        .truthy();
    let total = site.count(form, None);
    let delimiter = site
        .filter("cfdb7_csv_delimiter", Val::str(","), &[])
        .text();
    let &[delimiter] = delimiter.as_bytes() else {
        return Err(admin::fatal());
    };
    let now = site.time();
    for (name, _, modified) in site.files() {
        if i64::try_from(modified)
            .unwrap_or(i64::MAX)
            .saturating_add(STALE)
            <= now
        {
            site.remove(&format!("{FOLDER}/{name}"));
        }
    }
    let token = site.token().ok_or_else(broken)?;
    site.append(&path(&token), &[], true).ok_or_else(broken)?;
    let mut export = Export {
        token,
        user: site.user(),
        form,
        newest: newest.id,
        keys,
        remove,
        delimiter,
        total,
        done: 0,
        top: 0,
        phase: Phase::Scan {
            cursor: 0,
            seen: 0,
            columns: Vec::new(),
        },
        rows: FIRST_ROWS,
        size: 0,
        finished: false,
    };
    export.restart();
    Ok(export)
}

/// The export of `token` the user started, as kept.
pub fn kept(site: &dyn Site, token: &str) -> Option<Export> {
    if !plain_token(token) {
        return None;
    }
    let export = Export::from_val(&site.transient(&state_name(token))?)?;
    (export.token == token && export.user == site.user()).then_some(export)
}

/// What one statement read: its entries, the bytes of their values and
/// the rows it asked for.
struct Read {
    entries: Vec<Entry>,
    bytes: u64,
    limit: u64,
}

impl Read {
    /// Whether it read fewer than it asked for, so none is left below.
    fn short(&self) -> bool {
        (self.entries.len() as u64) < self.limit
    }
}

/// Up to `want` entries below `below` and from `from`, the statement
/// halved while it fails, and the next sized by what this one read.
fn read(
    site: &dyn Site,
    export: &mut Export,
    below: u64,
    from: u64,
    want: u64,
) -> Result<Read, Load> {
    loop {
        let limit = export.rows.min(want).max(1);
        let Some(entries) = site.below(export.form, below, from, limit) else {
            match export.rows > 1 {
                true => export.rows /= 2,
                false => return Err(broken()),
            }
            continue;
        };
        let bytes: u64 = entries.iter().map(|e| e.value.len() as u64).sum();
        if let Some(per) = bytes.checked_div(entries.len() as u64) {
            export.rows = (STATEMENT_BYTES / per.max(1)).clamp(1, PER_QUERY);
        }
        return Ok(Read {
            entries,
            bytes,
            limit,
        });
    }
}

fn append(site: &dyn Site, export: &mut Export, bytes: &[u8]) -> Result<(), Load> {
    export.size = site
        .append(&path(&export.token), bytes, false)
        .ok_or_else(broken)?;
    Ok(())
}

/// One statement's worth of the export: the bytes of values it read.
fn advance(site: &dyn Site, export: &mut Export, uploads: &str) -> Result<u64, Load> {
    match export.phase.clone() {
        Phase::Scan {
            cursor,
            seen,
            mut columns,
        } => {
            let read = read(site, export, cursor, 0, PER_QUERY - seen)?;
            for entry in &read.entries {
                for (name, _) in fields(entry, export, uploads) {
                    if !columns.contains(&name) {
                        columns.push(name);
                    }
                }
            }
            let seen = seen + read.entries.len() as u64;
            let cursor = read.entries.last().map_or(cursor, |entry| entry.id);
            export.phase = match seen == PER_QUERY || read.short() {
                true if seen == 0 => {
                    export.finished = true;
                    return Ok(read.bytes);
                }
                true => {
                    let mut out = Vec::from([0xEF, 0xBB, 0xBF]);
                    let headings: Vec<String> = columns.iter().map(|key| heading(key)).collect();
                    line(&mut out, &headings, export.delimiter);
                    append(site, export, &out)?;
                    Phase::Write {
                        cursor: export.top,
                        bottom: cursor,
                        size: seen,
                        written: 0,
                        columns,
                    }
                }
                false => Phase::Scan {
                    cursor,
                    seen,
                    columns,
                },
            };
            Ok(read.bytes)
        }
        Phase::Write {
            cursor,
            bottom,
            size,
            written,
            columns,
        } => {
            let read = read(site, export, cursor, bottom, size - written)?;
            let mut out = Vec::new();
            for entry in &read.entries {
                let fields = fields(entry, export, uploads);
                let row: Vec<String> = columns
                    .iter()
                    .map(|column| {
                        let found = fields.iter().rev().find(|(name, _)| name == column);
                        found.map(|(_, text)| text.clone()).unwrap_or_default()
                    })
                    .collect();
                line(&mut out, &row, export.delimiter);
            }
            append(site, export, &out)?;
            let written = written + read.entries.len() as u64;
            let cursor = read.entries.last().map_or(cursor, |entry| entry.id);
            export.phase = match written == size || read.short() {
                true => {
                    export.done += written;
                    export.top = bottom;
                    export.finished = size < PER_QUERY;
                    Phase::Scan {
                        cursor: bottom,
                        seen: 0,
                        columns: Vec::new(),
                    }
                }
                false => Phase::Write {
                    cursor,
                    bottom,
                    size,
                    written,
                    columns,
                },
            };
            Ok(read.bytes)
        }
    }
}

/// Takes the export as far as `budget` lets one request take it: at least
/// one statement, then more while the clock and the bytes read allow. A
/// file that is not as long as the state says (a request stopped between
/// writing it and keeping the state) starts the export over.
pub fn run(site: &dyn Site, export: &mut Export, budget: Budget) -> Result<(), Load> {
    let started = site.hrtime();
    let file = path(&export.token);
    if site.append(&file, &[], false).ok_or_else(broken)? != export.size {
        site.append(&file, &[], true).ok_or_else(broken)?;
        export.restart();
    }
    let uploads = format!("{}/cfdb7_uploads", site.uploads_url());
    let mut bytes = 0;
    while !export.finished {
        bytes += advance(site, export, &uploads)?;
        let spent = site.hrtime().saturating_sub(started);
        if spent >= budget.nanos || bytes >= budget.bytes {
            break;
        }
    }
    Ok(())
}

/// The answer once a request has taken an export as far as it goes: the
/// file when it is whole, else the state kept for the next request, which
/// the first request sends the browser to and the others show.
fn answer(site: &dyn Site, export: &Export, first: bool) -> Load {
    let name = state_name(&export.token);
    if export.finished {
        site.delete_transient(&name);
        let file = format!("cfdb7-{}.csv", site.gmdate("Y-m-d"));
        return Load::Serve(path(&export.token), file);
    }
    if !site.set_transient(&name, &export.to_val(), STALE) {
        return broken();
    }
    match first {
        true => Load::Redirect(format!("{}&export={}", site.request_uri(), export.token)),
        false => Load::Show,
    }
}

/// The export's first request: started, and sent whole when it fits in
/// one request.
pub fn export(site: &dyn Site, form: u64, budget: Budget) -> Load {
    let mut export = match start(site, form) {
        Ok(export) => export,
        Err(load) => return load,
    };
    match run(site, &mut export, budget) {
        Ok(()) => answer(site, &export, true),
        Err(load) => load,
    }
}

/// A later request of the export `token` of form `form`.
pub fn resume(site: &dyn Site, form: u64, token: &str, budget: Budget) -> Load {
    let Some(mut export) = kept(site, token).filter(|export| export.form == form) else {
        return expired();
    };
    match run(site, &mut export, budget) {
        Ok(()) => answer(site, &export, false),
        Err(load) => load,
    }
}

/// The page a request of an export under way shows: how far it is, and a
/// link to the next request, which its script follows at once and a
/// browser without scripts follows by the button.
pub fn progress(site: &dyn Site, slug: &str, token: &str) -> String {
    let Some(export) = kept(site, token) else {
        return "<div class=\"wrap\">\n<h1>Export CSV</h1>\n<p>This export has finished or expired.</p>\n</div>\n".into();
    };
    let back = admin::link(slug, &format!("&fid={}", export.form));
    let done = export.written();
    let total = export.total.max(done);
    format!(
        "<div class=\"wrap\">\n<h1>Preparing your export</h1>\n<p>{done} of {total} entries written. The download starts when it is ready.</p>\n<p><progress max=\"{total}\" value=\"{done}\"></progress></p>\n<p><a id=\"cfdb7-export-next\" class=\"button button-primary\" href=\"{}\">Continue</a> <a class=\"button\" href=\"{}\">Cancel</a></p>\n<script>window.location.replace(document.getElementById('cfdb7-export-next').href);</script>\n</div>\n",
        esc_attr(&site.request_uri()),
        esc_attr(&back)
    )
}

#[cfg(test)]
mod tests;

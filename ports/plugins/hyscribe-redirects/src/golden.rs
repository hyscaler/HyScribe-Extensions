// SPDX-License-Identifier: AGPL-3.0-or-later

//! Reads the goldens `reference/pure.php` writes: tab separated cells of
//! printable ASCII, other bytes and the backslash as `\xHH`.

/// A cell's bytes.
pub(crate) fn bytes(text: &str) -> Vec<u8> {
    let raw = text.as_bytes();
    let mut out = Vec::new();
    let mut at = 0;
    while at < raw.len() {
        if raw[at] == b'\\' {
            out.push(u8::from_str_radix(text.get(at + 2..at + 4).unwrap(), 16).unwrap());
            at += 4;
        } else {
            out.push(raw[at]);
            at += 1;
        }
    }
    out
}

/// The golden's rows, each a list of its raw cells.
pub(crate) fn rows(golden: &str) -> impl Iterator<Item = Vec<&str>> {
    golden.lines().map(|line| line.split('\t').collect())
}

/// A golden cell of these bytes, as `e()` writes it.
pub(crate) fn escape(bytes: &[u8]) -> String {
    bytes
        .iter()
        .map(|&b| {
            if b > 32 && b < 127 && b != b'\\' {
                (b as char).to_string()
            } else {
                format!("\\x{b:02x}")
            }
        })
        .collect()
}

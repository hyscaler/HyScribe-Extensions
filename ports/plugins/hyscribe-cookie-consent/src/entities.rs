// SPDX-License-Identifier: AGPL-3.0-or-later

//! `wp_kses_normalize_entities()` (WordPress 7.1.3): every `&` disarmed,
//! then the numeric references of valid code points and the named ones of
//! KSES's list put back.

use alloc::string::String;

/// `$allowedentitynames`.
const NAMES: [&str; 253] = [
    "nbsp", "iexcl", "cent", "pound", "curren", "yen", "brvbar", "sect", "uml", "copy", "ordf",
    "laquo", "not", "shy", "reg", "macr", "deg", "plusmn", "acute", "micro", "para", "middot",
    "cedil", "ordm", "raquo", "iquest", "Agrave", "Aacute", "Acirc", "Atilde", "Auml", "Aring",
    "AElig", "Ccedil", "Egrave", "Eacute", "Ecirc", "Euml", "Igrave", "Iacute", "Icirc", "Iuml",
    "ETH", "Ntilde", "Ograve", "Oacute", "Ocirc", "Otilde", "Ouml", "times", "Oslash", "Ugrave",
    "Uacute", "Ucirc", "Uuml", "Yacute", "THORN", "szlig", "agrave", "aacute", "acirc", "atilde",
    "auml", "aring", "aelig", "ccedil", "egrave", "eacute", "ecirc", "euml", "igrave", "iacute",
    "icirc", "iuml", "eth", "ntilde", "ograve", "oacute", "ocirc", "otilde", "ouml", "divide",
    "oslash", "ugrave", "uacute", "ucirc", "uuml", "yacute", "thorn", "yuml", "quot", "amp", "lt",
    "gt", "apos", "OElig", "oelig", "Scaron", "scaron", "Yuml", "circ", "tilde", "ensp", "emsp",
    "thinsp", "zwnj", "zwj", "lrm", "rlm", "ndash", "mdash", "lsquo", "rsquo", "sbquo", "ldquo",
    "rdquo", "bdquo", "dagger", "Dagger", "permil", "lsaquo", "rsaquo", "euro", "fnof", "Alpha",
    "Beta", "Gamma", "Delta", "Epsilon", "Zeta", "Eta", "Theta", "Iota", "Kappa", "Lambda", "Mu",
    "Nu", "Xi", "Omicron", "Pi", "Rho", "Sigma", "Tau", "Upsilon", "Phi", "Chi", "Psi", "Omega",
    "alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta", "iota", "kappa",
    "lambda", "mu", "nu", "xi", "omicron", "pi", "rho", "sigmaf", "sigma", "tau", "upsilon", "phi",
    "chi", "psi", "omega", "thetasym", "upsih", "piv", "bull", "hellip", "prime", "Prime", "oline",
    "frasl", "weierp", "image", "real", "trade", "alefsym", "larr", "uarr", "rarr", "darr", "harr",
    "crarr", "lArr", "uArr", "rArr", "dArr", "hArr", "forall", "part", "exist", "empty", "nabla",
    "isin", "notin", "ni", "prod", "sum", "minus", "lowast", "radic", "prop", "infin", "ang",
    "and", "or", "cap", "cup", "int", "sim", "cong", "asymp", "ne", "equiv", "le", "ge", "sub",
    "sup", "nsub", "sube", "supe", "oplus", "otimes", "perp", "sdot", "lceil", "rceil", "lfloor",
    "rfloor", "lang", "rang", "loz", "spades", "clubs", "hearts", "diams", "sup1", "sup2", "sup3",
    "frac14", "frac12", "frac34", "there4",
];

/// `valid_unicode()`.
fn valid_unicode(code: u64) -> bool {
    matches!(code, 0x9 | 0xa | 0xd | 0x20..=0xd7ff | 0xe000..=0xfffd | 0x10000..=0x10ffff)
}

/// The digits of a reference at the start of `text`, accepted by
/// `is_digit`, and the length they and the `;` take. A reference of more
/// than seven digits is never a character, so it prints the same escaped
/// whether read or not.
fn reference(text: &str, is_digit: fn(u8) -> bool) -> Option<(&str, usize)> {
    let bytes = text.as_bytes();
    let len = bytes.iter().take_while(|&&b| is_digit(b)).count();
    (bytes.get(len) == Some(&b';')).then(|| (text.get(..len).unwrap_or_default(), len + 1))
}

fn decimal(text: &str) -> Option<(String, usize)> {
    let (digits, used) = reference(text, |b| b.is_ascii_digit())?;
    let code: u64 = digits.parse().unwrap_or(0);
    let shown = if valid_unicode(code) {
        let trimmed = digits.trim_start_matches('0');
        let mut padded = String::new();
        for _ in trimmed.len()..3 {
            padded.push('0');
        }
        padded.push_str(trimmed);
        alloc::format!("&#{padded};")
    } else {
        alloc::format!("&amp;#{digits};")
    };
    Some((shown, used))
}

fn hexadecimal(text: &str) -> Option<(String, usize)> {
    let (digits, used) = reference(text, |b| b.is_ascii_hexdigit())?;
    let code = u64::from_str_radix(digits, 16).unwrap_or(0);
    let shown = if valid_unicode(code) {
        alloc::format!("&#x{};", digits.trim_start_matches('0'))
    } else {
        alloc::format!("&amp;#x{digits};")
    };
    Some((shown, used))
}

/// `[A-Za-z]{2,8}[0-9]{0,2};` at the start of `text`.
fn named(text: &str) -> Option<(String, usize)> {
    let bytes = text.as_bytes();
    let letters = bytes
        .iter()
        .take_while(|b| b.is_ascii_alphabetic())
        .count()
        .min(8);
    // The greedy letters may leave room for fewer than two digits only.
    (2..=letters).rev().find_map(|l| {
        let digits = bytes
            .get(l..)
            .unwrap_or_default()
            .iter()
            .take(2)
            .take_while(|b| b.is_ascii_digit())
            .count();
        (0..=digits).rev().find_map(|d| {
            (bytes.get(l + d) == Some(&b';')).then(|| {
                let name = text.get(..l + d).unwrap_or_default();
                let shown = if NAMES.contains(&name) {
                    alloc::format!("&{name};")
                } else {
                    alloc::format!("&amp;{name};")
                };
                (shown, l + d + 1)
            })
        })
    })
}

/// `wp_kses_normalize_entities( $content )`.
pub(crate) fn normalize(content: &str) -> String {
    // The three passes run one after another over the whole text.
    let disarmed = content.replace('&', "&amp;");
    let numeric = pass(&disarmed, "&amp;#", decimal);
    let hex_pass = pass_hex(&numeric);
    pass(&hex_pass, "&amp;", named)
}

/// Replaces each `marker` followed by what `read` accepts.
fn pass(text: &str, marker: &str, read: fn(&str) -> Option<(String, usize)>) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find(marker) {
        out.push_str(rest.get(..at).unwrap_or_default());
        let after = rest.get(at + marker.len()..).unwrap_or_default();
        match read(after) {
            Some((shown, used)) => {
                out.push_str(&shown);
                rest = after.get(used..).unwrap_or_default();
            }
            None => {
                out.push_str(marker);
                rest = after;
            }
        }
    }
    out.push_str(rest);
    out
}

/// The `&amp;#x` pass, whose marker is matched in either case.
fn pass_hex(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find("&amp;#") {
        out.push_str(rest.get(..at).unwrap_or_default());
        let after = rest.get(at + 6..).unwrap_or_default();
        let marked = after.starts_with('x') || after.starts_with('X');
        match after.get(1..).filter(|_| marked).and_then(hexadecimal) {
            Some((shown, used)) => {
                out.push_str(&shown);
                rest = after.get(1 + used..).unwrap_or_default();
            }
            None => {
                out.push_str("&amp;#");
                rest = after;
            }
        }
    }
    out.push_str(rest);
    out
}

#[cfg(test)]
mod tests;

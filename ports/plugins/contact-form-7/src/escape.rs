// SPDX-License-Identifier: AGPL-3.0-or-later

//! `esc_attr()`, `esc_html()` and `esc_textarea()`. The first two are the
//! SDK's `page::esc_html()`, which a plugin component cannot reach yet (it
//! is built for themes only), so its rules are repeated here and tested
//! against it.

use alloc::format;
use alloc::string::String;

/// `esc_attr( $text )`, which for UTF-8 text is `esc_html( $text )`:
/// `<`, `>`, `"` and `'` as entities, and `&` as `&amp;` unless it starts
/// an entity WordPress allows, which is kept, a numeric one normalized.
pub(crate) fn esc_attr(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find(['&', '<', '>', '"', '\'']) {
        let (before, from) = rest.split_at(at);
        out.push_str(before);
        // What was found is one ASCII byte.
        let (found, after) = from.split_at(1);
        rest = match found {
            "&" => {
                let (entity, after) = entity(after);
                out.push_str(&entity);
                after
            }
            other => {
                out.push_str(special(other));
                after
            }
        };
    }
    out.push_str(rest);
    out
}

/// `esc_html( $text )`.
pub(crate) fn esc_html(text: &str) -> String {
    esc_attr(text)
}

/// `esc_textarea( $text )`: `htmlspecialchars()` with `ENT_QUOTES`, every
/// `&` encoded again.
pub(crate) fn esc_textarea(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '&' => out.push_str("&amp;"),
            '<' | '>' | '"' | '\'' => out.push_str(special(c.encode_utf8(&mut [0; 4]))),
            c => out.push(c),
        }
    }
    out
}

/// The entity of `<`, `>`, `"` or `'`.
fn special(c: &str) -> &'static str {
    match c {
        "<" => "&lt;",
        ">" => "&gt;",
        "\"" => "&quot;",
        _ => "&#039;",
    }
}

/// The entity an `&` followed by `after` starts, written as it is
/// printed, and what follows it; `&amp;` and `after` when it starts none.
fn entity(after: &str) -> (String, &str) {
    let ampersand = || (String::from("&amp;"), after);
    let Some((body, rest)) = after.split_once(';') else {
        return ampersand();
    };
    if let Some(number) = body.strip_prefix('#') {
        let (hex, digits) = match number.strip_prefix(['x', 'X']) {
            Some(digits) => (true, digits),
            None => (false, number),
        };
        // Leading zeros, then digits: past seven decimal or six hex ones a
        // code is out of Unicode's range, or out of a `u32`'s, alike.
        let kept = digits.trim_start_matches('0');
        let radix = if hex { 16 } else { 10 };
        let shape = kept.chars().all(|c| c.is_digit(radix));
        let Some(code) = u32::from_str_radix(kept, radix).ok().filter(|_| shape) else {
            return ampersand();
        };
        return match (valid_unicode(code), hex) {
            (true, true) => (format!("&#x{kept};"), rest),
            (true, false) => (format!("&#{kept:0>3};"), rest),
            (false, true) => (format!("&amp;#x{digits};"), rest),
            (false, false) => (format!("&amp;#{digits};"), rest),
        };
    }
    // `&apos;` is allowed but is not HTML 4.01's, so it is encoded again.
    if body != "apos" && ENTITY_NAMES.contains(&body) {
        (format!("&{body};"), rest)
    } else {
        ampersand()
    }
}

/// A character XML allows: no surrogate, U+FFFE or U+FFFF.
fn valid_unicode(code: u32) -> bool {
    matches!(code, 0x9 | 0xA | 0xD | 0x20..=0xD7FF | 0xE000..=0xFFFD | 0x10000..=0x10FFFF)
}

/// The named entities of HTML 4.01.
const ENTITY_NAMES: [&str; 252] = [
    "nbsp", "iexcl", "cent", "pound", "curren", "yen", "brvbar", "sect", "uml", "copy", "ordf",
    "laquo", "not", "shy", "reg", "macr", "deg", "plusmn", "acute", "micro", "para", "middot",
    "cedil", "ordm", "raquo", "iquest", "Agrave", "Aacute", "Acirc", "Atilde", "Auml", "Aring",
    "AElig", "Ccedil", "Egrave", "Eacute", "Ecirc", "Euml", "Igrave", "Iacute", "Icirc", "Iuml",
    "ETH", "Ntilde", "Ograve", "Oacute", "Ocirc", "Otilde", "Ouml", "times", "Oslash", "Ugrave",
    "Uacute", "Ucirc", "Uuml", "Yacute", "THORN", "szlig", "agrave", "aacute", "acirc", "atilde",
    "auml", "aring", "aelig", "ccedil", "egrave", "eacute", "ecirc", "euml", "igrave", "iacute",
    "icirc", "iuml", "eth", "ntilde", "ograve", "oacute", "ocirc", "otilde", "ouml", "divide",
    "oslash", "ugrave", "uacute", "ucirc", "uuml", "yacute", "thorn", "yuml", "quot", "amp", "lt",
    "gt", "OElig", "oelig", "Scaron", "scaron", "Yuml", "circ", "tilde", "ensp", "emsp", "thinsp",
    "zwnj", "zwj", "lrm", "rlm", "ndash", "mdash", "lsquo", "rsquo", "sbquo", "ldquo", "rdquo",
    "bdquo", "dagger", "Dagger", "permil", "lsaquo", "rsaquo", "euro", "fnof", "Alpha", "Beta",
    "Gamma", "Delta", "Epsilon", "Zeta", "Eta", "Theta", "Iota", "Kappa", "Lambda", "Mu", "Nu",
    "Xi", "Omicron", "Pi", "Rho", "Sigma", "Tau", "Upsilon", "Phi", "Chi", "Psi", "Omega", "alpha",
    "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta", "iota", "kappa", "lambda", "mu",
    "nu", "xi", "omicron", "pi", "rho", "sigmaf", "sigma", "tau", "upsilon", "phi", "chi", "psi",
    "omega", "thetasym", "upsih", "piv", "bull", "hellip", "prime", "Prime", "oline", "frasl",
    "weierp", "image", "real", "trade", "alefsym", "larr", "uarr", "rarr", "darr", "harr", "crarr",
    "lArr", "uArr", "rArr", "dArr", "hArr", "forall", "part", "exist", "empty", "nabla", "isin",
    "notin", "ni", "prod", "sum", "minus", "lowast", "radic", "prop", "infin", "ang", "and", "or",
    "cap", "cup", "int", "sim", "cong", "asymp", "ne", "equiv", "le", "ge", "sub", "sup", "nsub",
    "sube", "supe", "oplus", "otimes", "perp", "sdot", "lceil", "rceil", "lfloor", "rfloor",
    "lang", "rang", "loz", "spades", "clubs", "hearts", "diams", "sup1", "sup2", "sup3", "frac14",
    "frac12", "frac34", "there4",
];

#[cfg(test)]
mod tests;

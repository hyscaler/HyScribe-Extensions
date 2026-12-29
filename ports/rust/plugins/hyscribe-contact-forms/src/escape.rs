// SPDX-License-Identifier: AGPL-3.0-or-later

//! `esc_textarea()`, which the SDK does not carry, and `esc_url()` of the
//! URLs the port builds, which needs no host call; `esc_html()` and
//! `esc_attr()` are the SDK's (`hyscribe_sdk::format`).

use alloc::string::String;

/// `esc_url( $url )` of a URL already clean, as the port builds them or
/// `sanitize_url()` left a request URI: `&` as `&#038;` and `'` as `&#039;`.
pub(crate) fn esc_url(url: &str) -> String {
    hyscribe_sdk::format::esc_attr(url).replace("&amp;", "&#038;")
}

/// `esc_textarea( $text )`: `htmlspecialchars()` with `ENT_QUOTES`, every
/// `&` encoded again.
pub(crate) fn esc_textarea(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '"' => out.push_str("&quot;"),
            '\'' => out.push_str("&#039;"),
            c => out.push(c),
        }
    }
    out
}

#[cfg(test)]
mod tests;

// SPDX-License-Identifier: AGPL-3.0-or-later

//! `esc_textarea()`, which the SDK does not carry; `esc_html()` and
//! `esc_attr()` are the SDK's (`hyscribe_sdk::format`).

use alloc::string::String;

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

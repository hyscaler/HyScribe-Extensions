// SPDX-License-Identifier: AGPL-3.0-or-later

//! `safe_svg::svg_dimensions()` for a file with no stored metadata: the root
//! element's `viewBox` size, else its `width` and `height`, as
//! `simplexml_load_file()` reads them.

use crate::xml::{Blanks, Element, parse};

/// An SVG's size in user units.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Dimensions {
    /// The width, from the `viewBox` or the `width` attribute.
    pub width: f64,
    /// The height, from the `viewBox` or the `height` attribute.
    pub height: f64,
}

impl Dimensions {
    /// The attachment metadata's `width` and `height`: PHP's `intval()`.
    pub fn metadata(&self) -> (i64, i64) {
        (php_int(self.width), php_int(self.height))
    }

    /// `landscape` when wider than high, else `portrait`.
    pub fn orientation(&self) -> &'static str {
        if self.width > self.height {
            "landscape"
        } else {
            "portrait"
        }
    }
}

/// The dimensions of a sanitized SVG file, or `None` where PHP returns false.
pub fn dimensions(file: &[u8]) -> Option<Dimensions> {
    let doc = parse(file, Blanks::Keep).ok()?;
    doc.root()
        .and_then(|root| doc.element(root))
        .and_then(root_size)
}

/// The size `svg_dimensions()` reads from the root's attributes.
fn root_size(root: &Element) -> Option<Dimensions> {
    let attribute = |name: &str| root.plain(name).map(|attribute| attribute.value.as_str());
    let view_box = attribute("viewBox").and_then(|view_box| {
        let sizes: Vec<&str> = view_box.split(' ').collect();
        Some((php_float(sizes.get(2)?), php_float(sizes.get(3)?)))
    });
    let size = match (attribute("width"), attribute("height")) {
        (Some(width), Some(height)) if !width.ends_with('%') && !height.ends_with('%') => {
            Some((php_float(width), php_float(height)))
        }
        _ => None,
    };
    let (width, height) = view_box.or(size)?;
    (width != 0.0 || height != 0.0).then_some(Dimensions { width, height })
}

/// PHP's `floatval()` of a string: its leading number, else 0.
fn php_float(text: &str) -> f64 {
    let bytes = text.as_bytes();
    let digits = |from: usize| {
        bytes
            .get(from..)
            .unwrap_or_default()
            .iter()
            .take_while(|byte| byte.is_ascii_digit())
            .count()
    };
    let start = bytes
        .iter()
        .take_while(|byte| matches!(byte, b' ' | b'\t' | b'\n' | b'\r' | 0x0B | 0x0C))
        .count();
    let mut end = start + usize::from(matches!(bytes.get(start), Some(b'+' | b'-')));
    let whole = digits(end);
    end += whole;
    let mut fraction = 0;
    if bytes.get(end) == Some(&b'.') {
        fraction = digits(end + 1);
        end += 1 + fraction;
    }
    if whole + fraction == 0 {
        return 0.0;
    }
    if matches!(bytes.get(end), Some(b'e' | b'E')) {
        let sign = usize::from(matches!(bytes.get(end + 1), Some(b'+' | b'-')));
        let exponent = digits(end + 1 + sign);
        if exponent > 0 {
            end += 1 + sign + exponent;
        }
    }
    text.get(start..end)
        .and_then(|number| number.parse().ok())
        .unwrap_or(0.0)
}

/// PHP's `(int)` of a float on 64-bit platforms: 0 for infinities, modular
/// past the integer range.
fn php_int(value: f64) -> i64 {
    if !value.is_finite() {
        return 0;
    }
    if (-9.223_372_036_854_776e18..9.223_372_036_854_776e18).contains(&value) {
        return value as i64;
    }
    let wrapped = value.trunc() % 18_446_744_073_709_551_616.0;
    let wrapped = if wrapped < 0.0 {
        wrapped + 18_446_744_073_709_551_616.0
    } else {
        wrapped
    };
    (wrapped as u64) as i64
}

#[cfg(test)]
mod tests;

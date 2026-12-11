// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Twenty_Twenty_One_Custom_Colors`: the relative luminance of a hex
//! colour, which decides the dark and light classes and the dark mode
//! switch, and the colour variables a custom background colour sets.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

/// The background colour the theme's styles are written for.
pub const DEFAULT_BACKGROUND: &str = "D1E4DD";

/// `hexdec( $digits )`: the hex digits' value, other characters skipped.
fn hexdec(digits: &[u8]) -> u32 {
    let value = |digit: &u8| char::from(*digit).to_digit(16);
    digits.iter().filter_map(value).fold(0, |n, d| n * 16 + d)
}

/// `substr( $hex, $from, 2 )` of a string of at least `from` bytes, or less.
fn two(hex: &[u8], from: usize) -> &[u8] {
    hex.get(from..)
        .map_or(&[], |rest| rest.get(..2).unwrap_or(rest))
}

/// `get_relative_luminance_from_hex( $hex )`.
pub fn luminance(hex: &str) -> i64 {
    let mut hex: Vec<u8> = hex.trim_start_matches('#').bytes().collect();
    if let [r, g, b] = hex[..] {
        hex = Vec::from([r, r, g, g, b, b]);
    }
    let [red, green, blue] = [0, 2, 4].map(|from| f64::from(hexdec(two(&hex, from))));
    let lum = (0.2126 * red) + (0.7152 * green) + (0.0722 * blue);
    // `(int) round( $lum )` of a luminance from 0 to 255, as PHP 8.4
    // rounds: the whole part, and one more from a half up.
    let whole = lum as i64;
    whole + i64::from(lum - whole as f64 >= 0.5)
}

/// `custom_get_readable_color( $background_color )`.
fn readable(background: &str) -> &'static str {
    if 127 < luminance(background) {
        "#000"
    } else {
        "#fff"
    }
}

/// Whether `background` is the default, as `'d1e4dd' !== strtolower( $c )`
/// tests it.
pub fn is_default(background: &str) -> bool {
    background.eq_ignore_ascii_case("d1e4dd")
}

/// `generate_custom_color_variables()`, its rules opened by `open`:
/// `:root{`, or `:root .editor-styles-wrapper{` for the editor.
pub fn variables(open: &str, background: &str) -> String {
    let mut css = String::from(open);
    if !is_default(background) {
        let readable = readable(background);
        css.push_str(&format!(
            "--global--color-background: #{background};--global--color-primary: {readable};--global--color-secondary: {readable};--button--color-background: {readable};--button--color-text-hover: {readable};"
        ));
        if readable == "#fff" {
            css.push_str("--table--stripes-border-color: rgba(240, 240, 240, 0.15);--table--stripes-background-color: rgba(240, 240, 240, 0.15);");
        }
    }
    css.push('}');
    css
}

/// The classes `body_class()` gets for a background of `luminance`.
pub fn body_classes(luminance: i64) -> Vec<&'static str> {
    let mut classes = Vec::from([if 127 > luminance {
        "is-dark-theme"
    } else {
        "is-light-theme"
    }]);
    if 225 <= luminance {
        classes.push("has-background-white");
    }
    classes
}

#[cfg(test)]
mod tests;

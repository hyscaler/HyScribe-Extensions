// SPDX-License-Identifier: AGPL-3.0-or-later

//! Safe SVG 2.5.2's sanitizer as pure code: `Svg_Sanitizer::sanitize_markup()`
//! with the plugin's default settings (svg-sanitize 1.1.0 minifying, remote
//! references kept, the default allow lists), and the dimensions it reads
//! back from a sanitized file for the attachment metadata.
//!
//! The XML is read and written as libxml2 2.9.14 does for PHP's `DOMDocument`,
//! so the output matches PHP's byte for byte. What this port does not model
//! it refuses rather than guesses: [`Refusal::Unsupported`].

mod allowed;
mod clean;
mod dimensions;
mod prepass;
mod refs;
mod xml;

pub use dimensions::{Dimensions, dimensions};

/// Inputs past this many bytes are refused: no text node or attribute value
/// of a larger one could reach libxml2's own limit of 10,000,000 bytes.
const MAX_INPUT: usize = 10_000_000;

/// Why a document was not sanitized.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Refusal {
    /// PHP Safe SVG refuses it too.
    Rejected,
    /// PHP Safe SVG would keep a cleaned copy; this port refuses it instead.
    Unsupported(&'static str),
}

/// The sanitized markup of an uploaded SVG, as Safe SVG writes it back to
/// the file: minified, with an XML declaration.
pub fn sanitize(dirty: &[u8]) -> Result<String, Refusal> {
    if dirty.is_empty() {
        return Err(Refusal::Rejected);
    }
    if dirty.starts_with(b"\x1f\x8b\x08") {
        return Err(Refusal::Unsupported("gzip-compressed SVG (svgz)"));
    }
    if dirty.len() > MAX_INPUT {
        return Err(Refusal::Unsupported("SVG larger than 10,000,000 bytes"));
    }
    let stripped = prepass::strip_php_tags(dirty);
    let stripped = prepass::remove_doctype(&stripped).ok_or(Refusal::Rejected)?;
    if prepass::is_blank(&stripped) {
        return Err(Refusal::Rejected);
    }
    prepass::check(&stripped)?;
    let mut doc = xml::parse(&stripped, xml::Blanks::Drop)?;
    clean::clean(&mut doc)?;
    refs::check(&mut doc);
    clean::check_css(&doc)?;
    Ok(clean::collapse(&xml::save(&doc)))
}

#[cfg(test)]
mod tests;

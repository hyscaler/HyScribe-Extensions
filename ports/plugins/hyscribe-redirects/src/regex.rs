// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Red_Regex`: a redirect's source as a regex over the request's URL,
//! and its target with the groups put in.

use alloc::vec::Vec;

use crate::Unsupported;
use crate::pcre::{Error, Regex};
use crate::php;
use crate::url::replace_all;

/// `new Red_Regex( $pattern, $case_insensitive )`: none inside for a
/// pattern PCRE2 refuses.
pub struct RedRegex(Option<Regex>);

impl RedRegex {
    /// The pattern URL decoded, then compiled as `get_regex()` writes it.
    pub fn new(pattern: &[u8], caseless: bool) -> Result<RedRegex, Unsupported> {
        match Regex::redirection(&php::rawurldecode(pattern), caseless) {
            Ok(regex) => Ok(RedRegex(Some(regex))),
            Err(Error::Invalid) => Ok(RedRegex(None)),
            Err(Error::Unsupported) => Err(Unsupported),
        }
    }

    /// `is_match()`: false for a pattern PCRE2 refuses.
    pub fn is_match(&self, target: &[u8]) -> bool {
        self.0.as_ref().is_some_and(|regex| regex.is_match(target))
    }

    /// `replace()`: the target unchanged for a pattern PCRE2 refuses, else the
    /// replacement with spaces as `%20` in the path and `+` in a query.
    pub fn replace(&self, replacement: &[u8], target: &[u8]) -> Vec<u8> {
        let Some(regex) = &self.0 else {
            return target.to_vec();
        };
        let result = regex.replace(replacement, target);
        let parts: Vec<&[u8]> = result.split(|&b| b == b'?').collect();
        match parts.as_slice() {
            [path, query] => {
                let mut out = replace_all(path, b" ", b"%20");
                out.push(b'?');
                out.extend(replace_all(query, b" ", b"+"));
                out
            }
            _ => replace_all(&result, b" ", b"%20"),
        }
    }
}

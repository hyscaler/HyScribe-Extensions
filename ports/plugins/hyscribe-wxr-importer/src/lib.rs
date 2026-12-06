// SPDX-License-Identifier: AGPL-3.0-or-later

//! WordPress Importer 0.9.7 ported to HyScribe (ADR 0022), its pure core:
//! [`wxr::parse`] reads a WXR export as PHP's importer reads it, and
//! [`import::import`] runs the importer's steps over a [`import::Site`],
//! the WordPress calls a host carries out. The Import screen, the upload
//! and the host's side of each call are not ported yet.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

pub mod import;
pub mod php;
pub mod value;
pub mod wxr;

#[cfg(test)]
mod tests;

// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Permissions_Helper`'s decisions over a post's facts, and the status
//! Rewrite and Republish gives the original.

use alloc::string::String;
use alloc::vec::Vec;

/// What the helper reads of a post and the site.
#[derive(Clone, Debug)]
pub struct Facts<'a> {
    /// `current_user_can( 'copy_posts' )`.
    pub can_copy: bool,
    /// `get_option( 'duplicate_post_types_enabled' )`, as a list.
    pub enabled_types: &'a [String],
    /// WooCommerce is active, which takes `product` out of the list.
    pub woocommerce_active: bool,
    /// The post's type.
    pub post_type: &'a str,
    /// The post's status.
    pub status: &'a str,
    /// `_dp_is_rewrite_republish_copy` is 1.
    pub is_rewrite_copy: bool,
    /// `_dp_has_rewrite_republish_copy` is not empty.
    pub has_rewrite_copy: bool,
}

/// `get_enabled_post_types()`.
pub fn enabled_types(facts: &Facts) -> Vec<String> {
    facts
        .enabled_types
        .iter()
        .filter(|t| !(facts.woocommerce_active && *t == "product"))
        .cloned()
        .collect()
}

/// `should_links_be_displayed()`.
pub fn links_displayed(facts: &Facts) -> bool {
    let enabled = enabled_types(facts).iter().any(|t| t == facts.post_type);
    !facts.is_rewrite_copy && facts.can_copy && enabled
}

/// `should_rewrite_and_republish_be_allowed()`.
pub fn rewrite_allowed(facts: &Facts) -> bool {
    facts.status == "publish" && !facts.is_rewrite_copy && !facts.has_rewrite_copy
}

/// `is_copy_allowed_to_be_republished()`.
pub fn republish_allowed(status: &str) -> bool {
    matches!(status, "dp-rewrite-republish" | "private")
}

/// `Post_Republisher::determine_post_status()`: the original's new status.
pub fn republished_status(copy_status: &str, original_status: &str) -> &'static str {
    if original_status == "trash" {
        "trash"
    } else if copy_status == "private" {
        "private"
    } else {
        "publish"
    }
}

#[cfg(test)]
mod tests;

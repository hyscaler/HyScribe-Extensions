// SPDX-License-Identifier: AGPL-3.0-or-later

//! Where Duplicate Page puts its link: a row action, the classic editor's
//! publish box, the block editor's script data and the admin bar, each
//! built as the plugin builds it.

use alloc::format;
use alloc::string::String;

use crate::copy::Wp;
use crate::entities::ENTITIES;
use crate::php::empty;
use crate::settings::{Editor, Settings};

/// `admin.php?action=dt_duplicate_post_as_draft` and the arguments after it.
const ACTION: &str = "admin.php?action=dt_duplicate_post_as_draft";

/// The link both editors' buttons and the row action print.
fn link(wp: &mut impl Wp, id: u64, status: &str) -> String {
    let nonce = wp.create_nonce(&format!("dt-duplicate-page-{id}"));
    let title = wp.translate("Duplicate this as ");
    let text = wp.translate("Duplicate This");
    format!(
        "<a href=\"{ACTION}&amp;post={id}&amp;nonce={nonce}\" title=\"{title}{status}\" rel=\"permalink\">{text}</a>"
    )
}

/// `dt_duplicate_post_link()`: the value of `$actions['duplicate']` in a
/// post's row, none where the plugin adds nothing.
pub fn row_action(
    wp: &mut impl Wp,
    settings: &Settings,
    id: u64,
    post_type: &str,
) -> Option<String> {
    if post_type == "acf-field-group"
        || !i64::try_from(id).is_ok_and(|id| wp.can("edit_post", Some(id)))
    {
        return None;
    }
    Some(link(wp, id, &settings.status()))
}

/// `duplicate_page_custom_button_classic()`: what it prints, after
/// `wpautop()` has made of its two `div`s what it makes.
pub fn classic_button(wp: &mut impl Wp, settings: &Settings, post: Option<u64>) -> String {
    let inner = match post {
        Some(id) => link(wp, id, &settings.status()),
        None => String::new(),
    };
    format!(
        "<div id=\"major-publishing-actions\">\n<div id=\"export-action\">{inner}</div>\n</div>\n"
    )
}

/// Whether the classic editor's button is hooked, as the constructor decides.
pub fn shows_classic(settings: &Settings) -> bool {
    settings.editor() != Editor::Gutenberg
}

/// `duplicate_page_custom_button_guten()`: the script data `wp_localize_script()`
/// prints for the block editor, none where the setting is the classic editor.
pub fn editor_script_data(wp: &mut impl Wp, settings: &Settings, id: u64) -> Option<String> {
    if settings.editor() == Editor::Classic {
        return None;
    }
    let nonce = wp.create_nonce(&format!("dt-duplicate-page-{id}"));
    let text = wp.translate("Duplicate This");
    let title = format!(
        "{}{}",
        wp.translate("Duplicate this as "),
        settings.status()
    );
    let entries = [
        ("dp_post_id", format!("{id}")),
        ("dtnonce", nonce),
        ("dp_post_text", text),
        ("dp_post_title", title),
        ("dp_duplicate_link", String::from(ACTION)),
    ];
    let mut out = String::from("var dt_params = {");
    for (n, (key, value)) in entries.iter().enumerate() {
        if n > 0 {
            out.push(',');
        }
        out.push_str(&format!("\"{key}\":{}", json_string(&entity_decode(value))));
    }
    out.push_str("};");
    Some(out)
}

/// The admin bar's menu item, as `WP_Admin_Bar::add_menu()` gets it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Node {
    /// `parent`.
    pub parent: &'static str,
    /// `id`.
    pub id: &'static str,
    /// `title`.
    pub title: String,
    /// `href`: empty without a global post.
    pub href: String,
}

/// `duplicate_page_admin_bar_link()`: the item on a page whose queried
/// object is a post of a type with a screen, or an attachment. `queried` is
/// that object's `post_type`, none for no object or one without; `post` is
/// the global post.
pub fn admin_bar_node(
    wp: &mut impl Wp,
    settings: &Settings,
    queried: Option<&str>,
    post: Option<u64>,
) -> Option<Node> {
    let post_type = queried.filter(|t| !empty(t))?;
    let kind = wp.post_type(post_type)?;
    if !(kind.show_ui || post_type == "attachment") {
        return None;
    }
    let href = match post {
        Some(id) => {
            let nonce = wp.create_nonce(&format!("dt-duplicate-page-{id}"));
            let root = wp.admin_url("");
            wp.esc_url_raw(&format!("{root}{ACTION}&amp;post={id}&amp;nonce={nonce}"))
        }
        None => String::new(),
    };
    let title = format!(
        "{}{}",
        wp.translate("Duplicate This as "),
        settings.status()
    );
    Some(Node {
        parent: "edit",
        id: "duplicate_this",
        title,
        href,
    })
}

/// `html_entity_decode( $text, ENT_QUOTES )`: HTML 4.01's named entities and
/// numeric ones that are characters.
pub(crate) fn entity_decode(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find('&') {
        out.push_str(rest.get(..at).unwrap_or_default());
        rest = rest.get(at..).unwrap_or_default();
        let decoded = rest
            .find(';')
            .and_then(|end| Some((end, entity(rest.get(1..end).unwrap_or_default())?)));
        if let Some((end, c)) = decoded {
            out.push(c);
            rest = rest.get(end + 1..).unwrap_or_default();
        } else {
            out.push('&');
            rest = rest.get(1..).unwrap_or_default();
        }
    }
    out.push_str(rest);
    out
}

fn entity(name: &str) -> Option<char> {
    let named = ENTITIES.iter().find(|(_, entity)| {
        entity.strip_prefix('&').and_then(|e| e.strip_suffix(';')) == Some(name)
    });
    if let Some((c, _)) = named {
        return Some(*c);
    }
    let number = name.strip_prefix('#')?;
    let code = match number.strip_prefix(['x', 'X']) {
        Some(hex) => u32::from_str_radix(hex, 16).ok()?,
        None => number.parse().ok()?,
    };
    char::from_u32(code).filter(|c| *c >= ' ' || matches!(c, '\t' | '\n' | '\r'))
}

/// `wp_json_encode()` of a string: slashes and non-ASCII escaped.
pub(crate) fn json_string(text: &str) -> String {
    let mut out = String::from("\"");
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '/' => out.push_str("\\/"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            c if c.is_ascii() && c >= ' ' => out.push(c),
            c => {
                let mut units = [0u16; 2];
                for unit in c.encode_utf16(&mut units) {
                    out.push_str(&format!("\\u{unit:04x}"));
                }
            }
        }
    }
    out.push('"');
    out
}

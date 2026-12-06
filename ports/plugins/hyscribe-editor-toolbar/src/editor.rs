// SPDX-License-Identifier: AGPL-3.0-or-later

//! The classic editor's filters of `Advanced_Editor_Tools`, over the settings
//! and the PHP arrays (as JSON) each filter is given. Every method answers the
//! new JSON, or none where the value stays as it was.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use crate::settings::{Fields, Settings, list};

/// `$required_menubar_plugins`.
const MENUBAR_PLUGINS: [&str; 9] = [
    "anchor",
    "code",
    "insertdatetime",
    "nonbreaking",
    "print",
    "searchreplace",
    "table",
    "visualblocks",
    "visualchars",
];

/// `get_all_plugins()`.
const ALL_PLUGINS: [&str; 15] = [
    "advlist",
    "anchor",
    "code",
    "contextmenu",
    "emoticons",
    "importcss",
    "insertdatetime",
    "link",
    "nonbreaking",
    "print",
    "searchreplace",
    "table",
    "visualblocks",
    "visualchars",
    "wptadv",
];

/// `get_all_buttons()`: each button's name and label, before `tadv_allowed_buttons`.
const BUTTONS: [(&str, &str); 53] = [
    ("bold", "Bold"),
    ("italic", "Italic"),
    ("underline", "Underline"),
    ("strikethrough", "Strikethrough"),
    ("alignleft", "Align left"),
    ("aligncenter", "Align center"),
    ("alignright", "Align right"),
    ("alignjustify", "Justify"),
    ("styleselect", "Formats"),
    ("formatselect", "Paragraph"),
    ("fontselect", "Font Family"),
    ("fontsizeselect", "Font Sizes"),
    ("cut", "Cut"),
    ("copy", "Copy"),
    ("paste", "Paste"),
    ("bullist", "Bulleted list"),
    ("numlist", "Numbered list"),
    ("outdent", "Decrease indent"),
    ("indent", "Increase indent"),
    ("blockquote", "Blockquote"),
    ("undo", "Undo"),
    ("redo", "Redo"),
    ("removeformat", "Clear formatting"),
    ("subscript", "Subscript"),
    ("superscript", "Superscript"),
    ("hr", "Horizontal line"),
    ("link", "Insert/edit link"),
    ("unlink", "Remove link"),
    ("image", "Insert/edit image"),
    ("charmap", "Special character"),
    ("pastetext", "Paste as text"),
    ("print", "Print"),
    ("anchor", "Anchor"),
    ("searchreplace", "Find and replace"),
    ("visualblocks", "Show blocks"),
    ("visualchars", "Show invisible characters"),
    ("code", "Source code"),
    ("wp_code", "Code"),
    ("fullscreen", "Fullscreen"),
    ("insertdatetime", "Insert date/time"),
    ("media", "Insert/edit video"),
    ("nonbreaking", "Nonbreaking space"),
    ("table", "Table"),
    ("ltr", "Left to right"),
    ("rtl", "Right to left"),
    ("emoticons", "Emoticons"),
    ("forecolor", "Text color"),
    ("backcolor", "Background color"),
    ("wp_adv", "Toolbar Toggle"),
    ("wp_help", "Keyboard Shortcuts"),
    ("wp_more", "Read more..."),
    ("wp_page", "Page break"),
    ("tadv_mark", "Mark"),
];

/// `get_all_buttons()` as the JSON object `tadv_allowed_buttons` filters.
pub fn all_buttons() -> String {
    Fields::of(&BUTTONS).to_json()
}

const FONT_SIZES: &str = "8px 10px 12px 14px 16px 20px 24px 28px 32px 36px 48px 60px 72px 96px";

/// The strings of a PHP array of strings, in order.
fn strings_of(json: &str) -> Option<Vec<String>> {
    Fields::parse(json)?
        .values()
        .map(|raw| serde_json::from_str(raw).ok())
        .collect()
}

fn json_list(items: &[String]) -> String {
    serde_json::to_string(items).unwrap_or_default()
}

/// PHP's `empty()` of a string.
fn blank(text: &str) -> bool {
    text.is_empty() || text == "0"
}

/// `excerpt_add_allowed_blocks()`.
pub fn excerpt_blocks(given: &str) -> Option<String> {
    let mut blocks = strings_of(given)?;
    blocks.push("tadv/classic-paragraph".into());
    Some(json_list(&blocks))
}

/// The plugin's settings, ready to answer the editor's filters.
pub struct Editor {
    settings: Settings,
    options: Vec<String>,
    admin_options: Vec<String>,
    plugins: Vec<String>,
}

impl Editor {
    /// The editor over the stored `tadv_settings` and `tadv_admin_settings`.
    pub fn new(user: Option<Fields>, admin: Option<Fields>) -> Editor {
        let settings = Settings::load(user, admin);
        Editor {
            options: list(&settings.user, "options"),
            admin_options: list(&settings.admin, "options"),
            plugins: list(&settings.user, "plugins"),
            settings,
        }
    }

    fn user_option(&self, name: &str) -> bool {
        self.options.iter().any(|o| o == name)
    }

    fn admin_option(&self, name: &str) -> bool {
        self.admin_options.iter().any(|o| o == name)
    }

    fn toolbar(&self, key: &str) -> Vec<String> {
        list(&self.settings.user, key)
    }

    /// Every button of a toolbar, which decides which plugins the buttons need.
    fn used_buttons(&self) -> Vec<String> {
        [
            "toolbar_1",
            "toolbar_2",
            "toolbar_3",
            "toolbar_4",
            "toolbar_classic_block",
        ]
        .iter()
        .flat_map(|key| self.toolbar(key))
        .collect()
    }

    fn uses(&self, button: &str) -> bool {
        self.used_buttons().iter().any(|b| b == button)
    }

    /// `disable_for_editor()`: the editors are in the admin, and `content` is
    /// the edit post screen's.
    pub fn disabled(&self, editor_id: &str) -> bool {
        let editors = list(&self.settings.admin, "disabled_editors");
        let place = if editor_id == "content" {
            "edit_post_screen"
        } else {
            "rest_of_wpadmin"
        };
        editors.iter().any(|e| e == place)
    }

    /// `use_block_editor_for_post_type`'s `__return_false` at 1000.
    pub fn replaces_block_editor(&self) -> bool {
        self.admin_option("replace_block_editor")
    }

    /// `mce_buttons_1()` to `mce_buttons_4()`: the toolbar's buttons, then
    /// the others' that the plugin does not know.
    pub fn buttons(
        &self,
        row: u8,
        original: &str,
        editor_id: &str,
        known: &[String],
    ) -> Option<String> {
        if self.disabled(editor_id) {
            return None;
        }
        let original = strings_of(original)?;
        let block = editor_id == "classic-block";
        let mut buttons = match (row, block) {
            (1, true) => self.toolbar("toolbar_classic_block"),
            (_, true) => Vec::new(),
            (row, false) => self.toolbar(&format!("toolbar_{row}")),
        };
        buttons.extend(original.into_iter().filter(|b| !known.contains(b)));
        Some(json_list(&buttons))
    }

    /// The plugins `mce_external_plugins()` names, in its order.
    fn external(&self) -> Vec<String> {
        let mut plugins = self.plugins.clone();
        plugins.push("wptadv".into());
        if self.user_option("menubar") || self.user_option("menubar_block") {
            plugins.extend(MENUBAR_PLUGINS.map(String::from));
        }
        plugins.retain(|p| ALL_PLUGINS.contains(&p.as_str()));
        plugins
    }

    /// `mce_external_plugins()`; `base` is the plugin's `mce/` folder URL.
    pub fn external_plugins(&self, given: &str, editor_id: &str, base: &str) -> Option<String> {
        if self.disabled(editor_id) {
            return None;
        }
        let mut found = Fields::parse(given)?;
        for plugin in self.external() {
            found.set_text(&plugin, &format!("{base}{plugin}/plugin.min.js"));
        }
        Some(found.to_json())
    }

    /// `tiny_mce_plugins()`.
    pub fn tiny_mce_plugins(&self, given: &str, editor_id: &str) -> Option<String> {
        if self.disabled(editor_id) {
            return None;
        }
        let mut plugins = strings_of(given)?;
        if self.uses("image") && !plugins.iter().any(|p| p == "image") {
            plugins.push("image".into());
        }
        if (self.uses("rtl") || self.uses("ltr")) && !plugins.iter().any(|p| p == "directionality")
        {
            plugins.push("directionality".into());
        }
        Some(json_list(&plugins))
    }

    /// `mce_options()`.
    pub fn init(&self, given: &str, editor_id: &str) -> Option<String> {
        if self.disabled(editor_id) {
            return None;
        }
        let mut init = Fields::parse(given)?;
        init.set_bool("image_advtab", true);
        init.set_text(
            "rel_list",
            r#"[{text: "None", value: ""}, {text: "Nofollow", value: "nofollow noreferrer"}]"#,
        );
        init.set_text("removed_menuitems", "newdocument");
        if self.admin_option("no_autop") {
            init.set_bool("wpautop", false);
            init.set_bool("indent", true);
            init.set_bool("tadv_noautop", true);
        }
        if editor_id == "classic-block" {
            if self.user_option("menubar_block") {
                init.set_bool("menubar", true);
            }
            if self.user_option("merge_toolbars") {
                merge_toolbars(&mut init);
            }
        } else if self.user_option("menubar") {
            init.set_bool("menubar", true);
        }
        if !self.toolbar("toolbar_1").iter().any(|b| b == "wp_adv") {
            init.set_bool("wordpress_adv_hidden", false);
        }
        if self.admin_option("importcss") {
            init.set_text("importcss_file_filter", "editor-style.css");
        }
        if self.user_option("fontsize_formats") || self.admin_option("fontsize_formats") {
            init.set_text("fontsize_formats", FONT_SIZES);
        }
        if self.external().iter().any(|p| p == "table") {
            self.table(&mut init);
        }
        Some(init.to_json())
    }

    fn table(&self, init: &mut Fields) {
        init.set_bool("table_toolbar", false);
        init.set_bool("table_responsive_width", true);
        if !self.admin_option("table_resize_bars") {
            init.set_bool("table_resize_bars", false);
            init.set_text("object_resizing", "img");
        }
        if !self.admin_option("table_default_attributes") {
            init.set_text("table_default_attributes", "{}");
        }
        if !self.admin_option("table_grid") {
            init.set_bool("table_grid", false);
        }
        if !self.admin_option("table_tab_navigation") {
            init.set_bool("table_tab_navigation", false);
        }
        if !self.admin_option("table_advtab") {
            for key in [
                "table_advtab",
                "table_cell_advtab",
                "table_row_advtab",
                "table_appearance_options",
            ] {
                init.set_bool(key, false);
            }
        }
    }
}

/// The merge of the classic block's toolbars 2 to 4 into the first, which
/// needs a first toolbar that is a non-empty string.
fn merge_toolbars(init: &mut Fields) {
    let text = |init: &Fields, key: &str| init.text(key).filter(|s| !blank(s));
    let Some(mut first) = text(init, "toolbar1") else {
        return;
    };
    for key in ["toolbar2", "toolbar3", "toolbar4"] {
        if let Some(more) = text(init, key) {
            first = format!("{first},{more}");
            init.set_text(key, "");
        }
    }
    init.set_text("toolbar1", &first);
}

#[cfg(test)]
mod tests;

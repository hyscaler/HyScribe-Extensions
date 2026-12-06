// SPDX-License-Identifier: AGPL-3.0-or-later

//! Stored settings and the arrays the editor's filters are given, as JSON of
//! any shape: no panic in the settings' reading, the migration or a filter.

#![no_main]

use hyscribe_plugin_editor_toolbar::editor::{self, Editor};
use hyscribe_plugin_editor_toolbar::fields::Fields;
use hyscribe_plugin_editor_toolbar::settings;
use libfuzzer_sys::fuzz_target;

fn fields(bytes: &[u8]) -> Option<Fields> {
    Fields::parse(core::str::from_utf8(bytes).ok()?)
}

fuzz_target!(|data: &[u8]| {
    let third = data.len() / 3;
    let (user, rest) = data.split_at(third);
    let (admin, given) = rest.split_at(third);
    let given = String::from_utf8_lossy(given);
    let version = i64::from(user.first().copied().unwrap_or(0)) * 400;
    let _ = settings::migrate(version, fields(admin), fields(user));
    let editor = Editor::new(fields(user), fields(admin));
    let known: Vec<String> = Fields::parse(&editor::all_buttons())
        .map(|map| map.keys().map(String::from).collect())
        .unwrap_or_default();
    for id in ["content", "classic-block"] {
        for row in 1..=4 {
            let _ = editor.buttons(row, &given, id, &known);
        }
        let _ = editor.init(&given, id);
        let _ = editor.external_plugins(&given, id, "u/");
        let _ = editor.tiny_mce_plugins(&given, id);
    }
    let _ = editor::excerpt_blocks(&given);
});

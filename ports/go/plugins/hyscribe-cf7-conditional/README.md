# HyScribe CF7 Conditional Fields: Conditional Fields for Contact Form 7

Drop-in port for Conditional Fields for Contact Form 7 2.8.11 by Jules Colle, GPLv2 or later.

HyScribe CF7 Conditional Fields is a HyScribe plugin, written in Go, that ports the WordPress plugin Conditional Fields for Contact Form 7 to the forms of HyScribe Contact Forms, the port of Contact Form 7. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Conditional Fields for Contact Form 7 2.8.11, https://wordpress.org/plugins/cf7-conditional-fields/
- Pinned archive: https://downloads.wordpress.org/plugin/cf7-conditional-fields.2.8.11.zip (SHA-256 7993a13876b82a5bab50f343c0c4a0ec76dea6e66233e1df3cd8f822deac1123)
- Original author: Jules Colle (plugin header and readme).
- Original licence: GPLv2 or later. The plugin header says "License: GPL v2 or later", the readme.txt "License: GPLv2 or later", and the notice in conditional-fields.php grants "either version 2 of the License, or (at your option) any later version".
- This port is AGPL-3.0-or-later, as the original's "any later version" allows through version 3 of the GPL and its section 13. A package carries the plugin's front end script, its style, its admin style, its notice script and its conditions editor's script, its own work under the same licence, and the notice in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES). The archive's `js/polyfill.js`, its source maps, jsdoc output, tests and leftover copies are not shipped.

## Independence

HyScribe CF7 Conditional Fields is an independent port. It is not made, endorsed, sponsored or supported by Jules Colle or by the authors of Contact Form 7, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the `[group]` form-tag, the `wpcf7cf_options` option and post meta, the `_wpcf7cf_*` hidden fields, the hooks, the script and style handles `wpcf7cf-scripts`, `cf7cf-style`, `wpcf7cf_admin_css`, `cf7cf-scripts-admin-all-pages` and `cf7cf-scripts-admin`, the `wpcf7cf_global_settings` and `wpcf7cf_options_0` objects, the editor's field names `wpcf7cf-settings-text` and `wpcf7cf-text-only-checkbox`, the Ajax action `wpcf7cf_dismiss_notice` and the settings page slug `wpcf7cf`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

A Go plugin component built with TinyGo (SDK 0.9, HyScribe 0.2.16), matched against PHP Conditional Fields for Contact Form 7 2.8.11 with Contact Form 7 6.2.6 on WordPress 7.2 over 85 recorded rows (14 form markups, 7 form-tag scans, 19 posted submissions, 4 validations, 11 mails, 26 hidden field sets and 4 settings pages), the rows of the conditions editor (21 saves, 9 conditions printed as text, 10 panels, 10 escaped texts, 2 panel lists and 6 copies) and 36 of the admin notices (6 settings states for the administrator, an editor and a visitor, with Contact Form 7 active and without it):

- The `[group]` form-tag turned into its `div` or `span` on `wpcf7_contact_form_properties`, with `inline`, `clear_on_hide` and `class:` options, outside the admin as the original does.
- The hidden fields `_wpcf7cf_hidden_group_fields`, `_wpcf7cf_hidden_groups`, `_wpcf7cf_visible_groups`, `_wpcf7cf_repeaters`, `_wpcf7cf_steps` and `_wpcf7cf_options` on `wpcf7_form_hidden_fields`, the conditions read from the form's `wpcf7cf_options` meta (the legacy one rule format converted as the original converts it) and the settings without the licence key.
- Validation on `wpcf7_validate` at priority 2: the errors of fields in groups the client reports hidden are dropped, with 2.8.9's check that a reported field really sits in a hidden group of the stored template (repeater suffixes included), then the `wpcf7cf_validate` filter; the dropped fields' mail-tags are blanked on `wpcf7_mail_tag_replaced`.
- The mail, `mail_2` and messages of a submission with hidden groups taken out: the whitespace rule between group tags, `[group]` and inverted `[!group]` tags, repeaters with `{name}_count`, `[name:index]` and suffixed tags, and the `wpcf7cf_max_repeater_count` filter.
- The settings with their defaults, the `wpcf7cf_default_options` filter and the `wpcf7cf_options` option.
- The front end script and style from the verified archive on `wp_enqueue_scripts` at 20, through the `wpcf7cf_load_js` and `wpcf7cf_load_css` filters, with the `wpcf7cf_global_settings` object; the admin style and the notice script on every admin page.
- The admin notices on `admin_notices`, for a user with `update_plugins`: without Contact Form 7 (the Contact Forms port not active in the plugin file it replaces) the notice to install it, and with it the notice that the original is tested with Contact Form 7 6.2.7 (`WPCF7CF_CF7_MAX_VERSION` since 2.8.11), as the Contact Forms port ports 6.2.6, until its dismissal stores `notice_dismissed_update-cf7-6.2.7`.
- The settings page (`publish_pages`) with its notice, animation and interface settings saved through `options.php`, and the notice's Ajax dismissal with its nonce check.
- The conditions editor as the Conditional fields tab of the Contact Forms port's form editor (`wpcf7_editor_panels`, for a user with `wpcf7_edit_contact_forms`): the original's panel, its callback's markup printed through Contact Form 7's formatter, with its text mode and, through the original's `js/scripts_admin.js` (with `wpcf7cf_options_0`), the rules view it builds from the text and back. Saving the form saves its conditions: on `wpcf7_after_save` at priority 8 the posted `wpcf7cf-settings-text` is parsed as `CF7CF::parse_conditions()` parses it and stored in the form's `wpcf7cf_options` meta through `update_post_meta()`. A copy of a form takes the original's conditions as the original does it: `wpcf7_copy` names the original in the copy's messages (`wpcf7cf_copied`, which stays in the copy's stored messages as in PHP) and `wpcf7_after_save` at priority 10 copies its conditions.
- The Conditional group tag generator on the Form tab of the Contact Forms port's form editor, which the original adds with `WPCF7_TagGenerator::add()` on `wpcf7_admin_init` at priority 600: through the port's `hyscribe_wpcf7_tag_generators` filter, at the same priority, the group is added after Contact Form 7's generators with its title "Conditional group", version 2 and, as `content`, the markup `wpcf7cf_tag_generator_group()` prints into its dialog (the hidden field type, the group's name, the `clear_on_hide` and `inline` options, the class attribute, the hidden `…` content and the insert box with its mail-tag tip). Contact Form 7's admin script opens the dialog and inserts `[group <name> <options>]…[/group]`, and the original's `js/scripts_admin.js` shows the opening and closing mail-tags, `[<name>]` and `[/<name>]`.
- Fuzz targets (`go test -fuzz`): `FuzzJSON`, `FuzzFormHTML`, `FuzzFieldNames`, `FuzzMailParser`, `FuzzReadPosted` and `FuzzConditions` (the conditions parser against Go's `regexp` with the original's pattern).

## What it leaves out

- The editor's tab needs HyScribe Contact Forms 6.2.6-3 or later, which fires the editor's hooks to other extensions; with an older one the plugin adds no editor. Its rules view needs 6.2.6-8 or later, which loads Contact Form 7's admin script and its `wpcf7` settings, where `scripts_admin.js` runs; with an older one the tab keeps its text mode.
- The Conditional group tag generator needs HyScribe Contact Forms 6.2.6-11 or later, which fires `hyscribe_wpcf7_tag_generators`. With an older one the filter is never fired, so the Form tab shows Contact Form 7's 14 generators without the Conditional group, and a group is typed into the template by hand; the rest of the plugin works as it does with 6.2.6-11.
- The rollback notice, which the original prints for a Contact Form 7 newer than 6.2.7, as the Contact Forms port ports 6.2.6.
- The settings page's Restore defaults form, which posts to the page itself.
- The configuration validator's checks, the file field's validation, the `form_tag_data_option` filter and the Contact Form 7 Multi-Step and Multi-Step Forms compatibility.
- The Pro features (repeaters' and steps' fields in the form, regular expression and function conditions, multifile, calculated fields) and the Pro upgrade notices; the Pro links on the settings page are printed as the original prints them.
- Removing the attachments of hidden file fields: the Contact Forms port sends no attachments.

## Waits on the host

- A page under another extension's menu is refused: the settings page sits under Settings, where PHP adds it under Contact Form 7's Contact menu, and hs-admin prints its own options notice beside it.
- `wp_script_is()` is not served on an hs-admin screen, so the original's call of `wpcf7_enqueue_scripts()` when Contact Form 7's script is missing is left out.

## Differences

- No user sees the admin notices on HyScribe, which maps `update_plugins` to `do_not_allow` as it maps every capability that changes code or files; PHP prints them for administrators where `DISALLOW_FILE_MODS` is not set.

- Where PHP stops with a type error (a posted list that is no list, an option that is no array), the port reads it as empty.
- A save whose conditions text is not a string (a posted array) stores nothing, where PHP stops with a type error.
- The panel reaches Contact Form 7's editor as JSON, `{"wpcf7cf-conditional-panel": {"title", "callback", "content"}}` with the markup its callback prints as `content`, since a PHP callable cannot pass between extensions; the Contact Forms port prints that markup where PHP calls the callback.
- The tag generator reaches Contact Form 7's editor as JSON, `{"group": {"title": "Conditional group", "version": "2", "content": "<markup>"}}` added to the generators `hyscribe_wpcf7_tag_generators` hands on, with the markup its callback prints as `content`, since a PHP callable cannot pass between extensions; the Contact Forms port prints it in the dialog where PHP calls the callback. An answer that is no JSON object is handed on as it is.
- Both `wpcf7_after_save` callbacks also check that the form is a contact form the user may edit (`wpcf7_edit_contact_form`), as another extension may fire the hook; PHP relies on Contact Form 7's own check before the save.

## Testing

- `go test -cover ./cf/` runs every golden row against the port's code natively (99.6% of statements); `go vet ./...` and `gofmt -l .` are clean.
- `reference/golden.sh` records `tests/golden/cases.jsonl`, `tests/golden/editor.jsonl` and `tests/golden/notices.jsonl` in HyScribe's PHP oracle (see its header), with both plugins active through `reference/oracle.php`, the cases of `reference/cases.php`, the admin notices of `reference/notices.php` (run again with Contact Form 7 left out) and the editor's of `reference/editor.php` (each save through `WPCF7_ContactForm::save()` with the text posted, the meta it stores and its row, `serializeConditions()`, what the panel's callback prints and the textarea's escaping, the panels `wpcf7_editor_panels` answers, copies made through `WPCF7_ContactForm::copy()` with the messages and conditions they store, and the form-tag generators `wpcf7_admin_init` leaves with what the group's callback prints, all in a transaction rolled back).

## Checked against PHP

`reference/browser.sh <HyScribe checkout> <release archive> <contact forms .hyx> <package> [report folder]` serves the same form, given a group, a condition and a mail with group tags, once by PHP WordPress with the pinned Contact Form 7 and Conditional Fields and once by a HyScribe release with the Contact Forms package and this one, each over a fresh fixture database, and compares them (see its header). Its `http` checks need no browser: the form's markup and tags, five submissions to the feedback route (the group hidden with its required field empty, shown and empty, shown and filled, a tampered list of hidden fields, a group the client claims hidden), each side's mail, the settings page, its save and the notice's dismissal. Its `browser` checks use the headless Chromium of HyScribe's pinned screenshot image through the Contact Forms port's `reference/browser.py`: the group shown and hidden as the box is ticked, and the form sent three ways. Its `editor` check opens Contact Form 7's Conditional fields tab on both sides, the Contact Forms port's editor in HyScribe: the panel, the plugin's admin notices on the screen, a save of new text by a plain POST and one with a bad nonce, the hidden options the form then prints, then in the browser the rules the original's script builds from the text, one changed and saved, the meta each side stored, the Form tab's tag generator buttons and, where the Conditional group's is offered, its dialog's markup, legends and controls, then the dialog named and given `clear_on_hide`, the mail-tags and tip it shows and its tag inserted. Its `copy` check copies the form through the list's Duplicate link on both sides and compares the redirect, the copy's tab, and the copy's title, conditions and stored messages.

With HyScribe 0.2.16 (the linux release archive, checked against its `SHA256SUMS.txt`), HyScribe Contact Forms 6.2.6-11 and 2.8.11-2, the `http`, `browser` and `copy` checks, the mail and the stored conditions match, the original's script builds the rules and saves them on both sides, and neither side's console shows an error. On the Form tab both sides offer the same 15 tag generator buttons, the Conditional group's last, after Submit; its dialog's markup, legends and controls are the same, named `call-group` and given `clear_on_hide` it shows `[call-group]` and `[/call-group]` as its mail-tags and the same tip, and Insert Tag puts `[group call-group clear_on_hide] … [/group]` at the end of the template. The comparison is strict and exits 1 for the one expected difference, in the `editor` check: PHP prints the update notice for Contact Form 7 6.2.7 on the editor, which HyScribe prints to no one (see Differences).

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

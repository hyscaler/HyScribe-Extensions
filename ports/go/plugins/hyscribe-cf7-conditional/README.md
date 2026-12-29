# HyScribe CF7 Conditional Fields: Conditional Fields for Contact Form 7

Drop-in port for Conditional Fields for Contact Form 7 2.8.10 by Jules Colle, GPLv2 or later.

HyScribe CF7 Conditional Fields is a HyScribe plugin, written in Go, that ports the WordPress plugin Conditional Fields for Contact Form 7 to the forms of HyScribe Contact Forms, the port of Contact Form 7. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Conditional Fields for Contact Form 7 2.8.10, https://wordpress.org/plugins/cf7-conditional-fields/
- Pinned archive: https://downloads.wordpress.org/plugin/cf7-conditional-fields.2.8.10.zip (SHA-256 fae2b93cfdc77acaa611ad5f8b92817ecffd3b94502e9eb7ca6455f6f19f70c9)
- Original author: Jules Colle (plugin header and readme).
- Original licence: GPLv2 or later. The plugin header says "License: GPL v2 or later", the readme.txt "License: GPLv2 or later", and the notice in conditional-fields.php grants "either version 2 of the License, or (at your option) any later version".
- This port is AGPL-3.0-or-later, as the original's "any later version" allows through version 3 of the GPL and its section 13. A package carries the plugin's front end script, its style, its admin style, its notice script and its conditions editor's script, its own work under the same licence, and the notice in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES). The archive's `js/polyfill.js`, its source maps, jsdoc output, tests and leftover copies are not shipped.

## Independence

HyScribe CF7 Conditional Fields is an independent port. It is not made, endorsed, sponsored or supported by Jules Colle or by the authors of Contact Form 7, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the `[group]` form-tag, the `wpcf7cf_options` option and post meta, the `_wpcf7cf_*` hidden fields, the hooks, the script and style handles `wpcf7cf-scripts`, `cf7cf-style`, `wpcf7cf_admin_css`, `cf7cf-scripts-admin-all-pages` and `cf7cf-scripts-admin`, the `wpcf7cf_global_settings` and `wpcf7cf_options_0` objects, the editor's field names `wpcf7cf-settings-text` and `wpcf7cf-text-only-checkbox`, the Ajax action `wpcf7cf_dismiss_notice` and the settings page slug `wpcf7cf`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

A Go plugin component built with TinyGo (SDK 0.9, HyScribe 0.2.12), matched against PHP Conditional Fields for Contact Form 7 2.8.10 with Contact Form 7 6.2.6 on WordPress 7.2 over 85 recorded rows (14 form markups, 7 form-tag scans, 19 posted submissions, 4 validations, 11 mails, 26 hidden field sets and 4 settings pages) and 50 rows of the conditions editor (21 saves, 9 conditions printed as text, 10 panels and 10 escaped texts):

- The `[group]` form-tag turned into its `div` or `span` on `wpcf7_contact_form_properties`, with `inline`, `clear_on_hide` and `class:` options, outside the admin as the original does.
- The hidden fields `_wpcf7cf_hidden_group_fields`, `_wpcf7cf_hidden_groups`, `_wpcf7cf_visible_groups`, `_wpcf7cf_repeaters`, `_wpcf7cf_steps` and `_wpcf7cf_options` on `wpcf7_form_hidden_fields`, the conditions read from the form's `wpcf7cf_options` meta (the legacy one rule format converted as the original converts it) and the settings without the licence key.
- Validation on `wpcf7_validate` at priority 2: the errors of fields in groups the client reports hidden are dropped, with 2.8.9's check that a reported field really sits in a hidden group of the stored template (repeater suffixes included), then the `wpcf7cf_validate` filter; the dropped fields' mail-tags are blanked on `wpcf7_mail_tag_replaced`.
- The mail, `mail_2` and messages of a submission with hidden groups taken out: the whitespace rule between group tags, `[group]` and inverted `[!group]` tags, repeaters with `{name}_count`, `[name:index]` and suffixed tags, and the `wpcf7cf_max_repeater_count` filter.
- The settings with their defaults, the `wpcf7cf_default_options` filter and the `wpcf7cf_options` option.
- The front end script and style from the verified archive on `wp_enqueue_scripts` at 20, through the `wpcf7cf_load_js` and `wpcf7cf_load_css` filters, with the `wpcf7cf_global_settings` object; the admin style and the notice script on every admin page.
- The settings page (`publish_pages`) with its notice, animation and interface settings saved through `options.php`, and the notice's Ajax dismissal with its nonce check.
- The conditions editor, a page of its own under Settings (Settings, Form Conditions, `options-general.php?page=wpcf7cf-conditions`) that lists the contact forms with their number of conditions and edits one form's at `&form=<id>`: the original's Conditional fields panel, byte for byte as Contact Form 7's editor prints it, with its text mode and, through the original's `js/scripts_admin.js` (with `wpcf7cf_options_0`), the rules view it builds from the text and back, the form's fields and groups read from its template. A save checks the page's nonce and `wpcf7_edit_contact_form` for the form (mapped by the Contact Forms port as Contact Form 7 maps it), parses the text as `CF7CF::parse_conditions()` does and stores it in the form's `wpcf7cf_options` meta through `update_post_meta()`, as the original's `wpcf7_after_save` callback stores it, then sends back to the page with a notice.
- Fuzz targets (`go test -fuzz`): `FuzzJSON`, `FuzzFormHTML`, `FuzzFieldNames`, `FuzzMailParser`, `FuzzReadPosted` and `FuzzConditions` (the conditions parser against Go's `regexp` with the original's pattern).

## What it leaves out

- The editor is not a tab of the form's own editor: the Contact Forms port fires no `wpcf7_editor_panels`, `wpcf7_after_save` or `wpcf7_admin_footer` to extensions, so the panel sits on the port's own page with the form's template beside it, read only, and is saved by its own Save button. Saving the form in Contact Form 7's editor leaves its conditions as they are.
- A copied form does not copy its conditions: the Contact Forms port fires no `wpcf7_copy`.
- The tag generator additions of `scripts_admin.js` (the group tag's button) have nothing to act on, as the page holds no tag generator.
- The settings page's Restore defaults form, which posts to the page itself.
- The configuration validator's checks, the file field's validation, the `form_tag_data_option` filter and the Contact Form 7 Multi-Step and Multi-Step Forms compatibility.
- The Pro features (repeaters' and steps' fields in the form, regular expression and function conditions, multifile, calculated fields) and the Pro upgrade notices; the Pro links on the settings page are printed as the original prints them.
- Removing the attachments of hidden file fields: the Contact Forms port sends no attachments.

## Waits on the host

- A page under another extension's menu is refused: the settings page and the editor sit under Settings, where PHP adds the settings under Contact Form 7's Contact menu and the editor as a tab of the form's editor, and hs-admin prints its own options notice beside the settings page's.
- `wp_script_is()` is not served on an hs-admin screen, so the original's call of `wpcf7_enqueue_scripts()` when Contact Form 7's script is missing is left out, and the editor's script is given an empty `wpcf7` object, which Contact Form 7's admin script defines in PHP, so that it runs.

## Differences

- Where PHP stops with a type error (a posted list that is no list, an option that is no array), the port reads it as empty.
- A save whose conditions text is not a string (a posted array) is refused with a 400 page and writes nothing, where PHP stops with a type error.
- The editor's page, its list of forms and its notice are the port's own markup in hs-admin's look; the panel inside it is PHP's.

## Testing

- `go test -cover ./cf/` runs every golden row against the port's code natively (99.2% of statements); `go vet ./...` and `gofmt -l .` are clean.
- `reference/golden.sh` records `tests/golden/cases.jsonl` and `tests/golden/editor.jsonl` in HyScribe's PHP oracle (see its header), with both plugins active through `reference/oracle.php`, the cases of `reference/cases.php` and the editor's of `reference/editor.php` (each save through `WPCF7_ContactForm::save()` with the text posted, the meta it stores and its row, `serializeConditions()`, the panel as `WPCF7_Editor` prints it and the textarea's escaping, all in a transaction rolled back).

## Checked against PHP

`reference/browser.sh <HyScribe checkout> <release archive> <contact forms .hyx> <package> [report folder]` serves the same form, given a group, a condition and a mail with group tags, once by PHP WordPress with the pinned Contact Form 7 and Conditional Fields and once by a HyScribe release with the Contact Forms package and this one, each over a fresh fixture database, and compares them (see its header). Its `http` checks need no browser: the form's markup and tags, five submissions to the feedback route (the group hidden with its required field empty, shown and empty, shown and filled, a tampered list of hidden fields, a group the client claims hidden), each side's mail, the settings page, its save and the notice's dismissal. Its `browser` checks use the headless Chromium of HyScribe's pinned screenshot image through the Contact Forms port's `reference/browser.py`: the group shown and hidden as the box is ticked, and the form sent three ways. Its `editor` check opens Contact Form 7's Conditional fields tab in PHP and the port's editor page: the panel, a save of new text by a plain POST and one with a bad nonce, the hidden options the form then prints, then in the browser the rules the original's script builds from the text, one changed and saved, and the meta each side stored.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

# Changelog

Every release note of this port carries the credit line below.

## 2.8.11-2 (Unreleased)

Drop-in port for Conditional Fields for Contact Form 7 2.8.11 by Jules Colle, GPLv2 or later.

- The Conditional group tag generator on the form editor's Form tab, through HyScribe Contact Forms 6.2.6-11's `hyscribe_wpcf7_tag_generators` filter at the original's priority 600: the button after Contact Form 7's, and its dialog as `wpcf7cf_tag_generator_group()` prints it, which inserts `[group <name> <options>]…[/group]` and shows `[<name>]` and `[/<name>]` as its mail-tags. With an older Contact Forms the button is not shown. Matched against PHP (`reference/editor.php`'s `taggen` row) and checked side by side in a headless Chromium.
- The manifest adds the filter `hyscribe_wpcf7_tag_generators`; no new permissions.

## 2.8.11-1 (Unreleased)

Drop-in port for Conditional Fields for Contact Form 7 2.8.11 by Jules Colle, GPLv2 or later.

- Follows Conditional Fields for Contact Form 7 2.8.11, whose changes are its version and the Contact Form 7 version it is tested with, 6.2.7: the scripts and styles are versioned 2.8.11 and the pinned archive is 2.8.11's.
- The admin notices on `admin_notices`, for a user with `update_plugins`: the notice to install Contact Form 7 where the Contact Forms port is not active, and otherwise the notice that the original is tested with Contact Form 7 6.2.7, which 2.8.11 now shows beside Contact Form 7 6.2.6, until it is dismissed. HyScribe maps `update_plugins` to `do_not_allow`, so no user sees them there. Matched against PHP over 36 rows.
- The conditions editor's script runs on the `wpcf7` settings of Contact Form 7's admin script, which HyScribe Contact Forms loads since 6.2.6-8, where the port gave it an empty object of its own before.
- The browser check also compares the plugin's admin notices on the editor, the Form tab's tag generator buttons and the Conditional group's dialog. HyScribe Contact Forms 6.2.6-10 offers no hook to add a tag generator, so the group's button is not shown there.
- Built for HyScribe 0.2.16 (SDK 0.9), the WIT read at tag v0.2.16, the same as 0.2.12's.

## 2.8.10-2 (Unreleased)

Drop-in port for Conditional Fields for Contact Form 7 2.8.10 by Jules Colle, GPLv2 or later.

- The browser check compares the Conditional fields tab as each side prints it: with HyScribe Contact Forms 6.2.6-4 the host's `wp_kses()` sanitizes the editor as WordPress 7.2 does, so the tab's attributes and quotes no longer need reading alike first.

## 2.8.10-1 (Unreleased)

Drop-in port for Conditional Fields for Contact Form 7 2.8.10 by Jules Colle, GPLv2 or later.

- The conditions editor is the Conditional fields tab of the form's editor, as in the original, through the hooks HyScribe Contact Forms 6.2.6-3 fires: `wpcf7_editor_panels` adds the panel, `wpcf7_after_save` at priority 8 saves the posted text with the form, and `wpcf7_copy` with `wpcf7_after_save` at priority 10 gives a copied form the original's conditions. The Form Conditions page under Settings is removed, and the editor's script loads on Contact Form 7's editor (`page=wpcf7` with a form, or `page=wpcf7-new`) as the original loads it.

## 2.8.10 (Unreleased)

Drop-in port for Conditional Fields for Contact Form 7 2.8.10 by Jules Colle, GPLv2 or later.

- Ports Conditional Fields for Contact Form 7 2.8.10's groups, hidden group validation, mail group tags, front end script and style, settings page and conditions editor to HyScribe's extension runtime under the name HyScribe CF7 Conditional Fields (`hyscribe-cf7-conditional`), written in Go, with HyScaler as author, for the forms of HyScribe Contact Forms. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the `wpcf7cf_options` option and post meta, the hidden fields, hooks, script and style handles and the settings page slug.
- Ports the conditions editor as a page of its own under Settings (Form Conditions): the forms with their conditions, and one form's Conditional fields panel with its text mode and the original's rules view, saved into the form's `wpcf7cf_options` meta as the original's save stores it, after a nonce and `wpcf7_edit_contact_form` check.
- Built for HyScribe 0.2.12 (SDK 0.9).

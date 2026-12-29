# Changelog

Every release note of this port carries the credit line below.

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

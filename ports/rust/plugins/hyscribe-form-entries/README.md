# HyScribe Form Entries

Drop-in port for Contact Form CFDB7 1.4.5 by Arshid, GPL-2.0-or-later.

HyScribe Form Entries is a HyScribe plugin that ports the WordPress plugin Contact Form CFDB7 (Database Addon for Contact Form 7). HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Contact Form CFDB7 1.4.5, https://wordpress.org/plugins/contact-form-cfdb7/
- Pinned archive: https://downloads.wordpress.org/plugin/contact-form-cfdb7.1.4.5.zip (SHA-256 8813b83b2045b6e7570f89c83ed086097c89d016f275a82e17a4817900892060)
- Original author: Arshid (plugin header); readme contributor: arshidkv12.
- Original licence: GPL-2.0-or-later. The plugin header says "License: GPL v2 or later" and its readme.txt says "License: GPLv2 or later" (License URI http://www.gnu.org/licenses/gpl-2.0.html).
- This port is AGPL-3.0-or-later. A package carries the original's readme.txt with its licence notice.

## Independence

HyScribe Form Entries is an independent port. It is not made, endorsed, sponsored or supported by the author of Contact Form CFDB7, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the table `{prefix}db7_forms`, option names, the capability `cfdb7_access`, the admin page slugs and hooks) keep the original's names so that sites and other plugins keep working.

## What is ported

Contact Form CFDB7 1.4.5 as a plugin component (`hyscribe-plugin-form-entries`, SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), matched against PHP CFDB7 1.4.5 with Contact Form 7 6.2.6 on WordPress 7.2 (47 PHP cases, with the activation, settings field and sanitizer rows):

- Saving: on `wpcf7_before_send_mail` (fired by HyScribe Contact Forms with the form and submission as plain values), each submission is stored in `{prefix}db7_forms` as CFDB7 stores it: the serialized fields with `cfdb7_status` `unread` first, quotes, slashes and backslashes as entities, keys through `sanitize_text_field()`, `g-recaptcha-response` left out, with the filters `cfdb7_strict_keys`, `cfdb7_not_allowed_tags`, `cfdb7_allowed_tags` and `cfdb7_before_save_data` and the actions `cfdb7_before_save` and `cfdb7_after_save_data`. Text fields are saved in full.
- The actions `cfdb7_init` on `init` and `cfdb7_admin_init` in the admin, which CFDB7's add-ons start from (once the host fires `init` to extensions).
- Activation: the table made through `dbDelta()` with CFDB7's statement, the option `cfdb7_view_install_date` and `cfdb7_access` for administrators; deactivation takes `cfdb7_access` from the five core roles.
- The Contact Forms page, as pure functions over what a request and the site answer: the forms list, each form's entries (CFDB7's `WP_List_Table` as WordPress 7.2 prints it, with search, sorting by date, paging, its columns filter `cfdb7_admin_subpage_columns`, `cfdb7_remove_underscore_data` and the bulk actions read, unread and delete with their nonce and `cfdb7_bulk_actions-toplevel_page_cfdb7-list`), an entry's details (marked read, with `cfdb7_before_formdetails_title`, `cfdb7_after_formdetails_title`, `cfdb7_after_formdetails` and `cfdb7_admin_formdetails_data` filtered first) and the CSV export with its nonce, its thousand row batches, `cfdb7_csv_delimiter` and the action `cfdb7_after_export_button`.
- The CFDB7 Settings page: the delimiter setting (`cfdb7_csv_delimiter`, comma, semicolon, pipe or tab) with its sanitizer, and the Submissions link on the Plugins screen.
- CFDB7's quirks are kept: a column an entry lacks shows the entry before's value and link, a long value is cut at 150 bytes, and an export of a form with no entry ends in PHP's critical error page.
- Fuzz targets `unserialize`, `json` and `url`.

## Not yet ported

- HyScribe takes no `.php` in an admin page's slug (hyscaler/HyScribe#84), so the Contact Forms page is `admin?page=cfdb7-list` rather than PHP's `admin?page=cfdb7-list.php`, and a bookmark or link made for PHP's address does not open it. The port asks for `cfdb7-list.php` first, so a host that takes it has PHP's address. The page hook and screen ID, `toplevel_page_cfdb7-list`, are PHP's either way.
- The CSV export does not work yet: HyScribe takes no answer of its own (`respond`) on a page's `load-` action. SDK 0.9 sends a file the extension keeps from that action, which the export does not use yet.
- Uploaded files are not copied to `uploads/cfdb7_uploads/`, so a file field is stored under its `{name}cfdb7_file` key with an empty name, and deleting an entry removes no file. The activation does not make that folder or its `index.php`, and `cfdb7_before_file_copy` is not applied.
- The `cfdb7_database` filter, which hands out `$wpdb`, cannot cross to an extension.
- The menu needs `cfdb7_access`: CFDB7's fallback to `manage_options` for a user without it is not ported.
- A page number past the last page is shown as the last page, not redirected; the check that Contact Form 7 is active and network activation on multisite are left out.
- The export answers on the Contact Forms page, where its link points, not on any admin request as CFDB7's `init` check does, and without `Content-Transfer-Encoding: binary`, which the host's header rules drop.
- Not ported by choice: the review notice, the add-ons page, the premium features section and its `settings.css`. Texts are English only.

Tested natively against the SDK's test host.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

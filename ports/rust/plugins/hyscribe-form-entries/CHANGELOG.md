# Changelog

Every release note of this port carries the credit line below.

## 1.4.5-4 (unreleased)

Drop-in port for Contact Form CFDB7 1.4.5 by Arshid, GPL-2.0-or-later.

- On HyScribe 0.2.18 and later, which takes a `.php` page slug (hyscaler/HyScribe#84), the Contact Forms page is PHP's `admin?page=cfdb7-list.php`, and its menu shows to a user with `cfdb7_access` or `manage_options`, as CFDB7's fallback for a user without `cfdb7_access` does. An earlier host keeps `cfdb7-list` and `cfdb7_access` alone.

## 1.4.5-3 (unreleased)

Drop-in port for Contact Form CFDB7 1.4.5 by Arshid, GPL-2.0-or-later.

- The CSV export works: built over several requests in a private file of `uploads/cfdb7_exports/`, with a Preparing your export page between them, then sent with `files::serve`, byte for byte the file PHP sends. Every request checks the nonce and the capability again; an unfinished export is removed an hour later. Matched against PHP's exports of generated forms of up to 20,000 entries.
- The forms list counts the entries in one statement, and a list by ID reads only its page's entries, so large forms no longer run the page out of time.
- New permissions: the folder `cfdb7_exports` (uploads and sending), the transients `cfdb7_export_*`, and limits of 500 ms a call and 1 s a request for a search of a large form.

## 1.4.5-2 (unreleased)

Drop-in port for Contact Form CFDB7 1.4.5 by Arshid, GPL-2.0-or-later.

- The Contact Forms menu, its pages and the Submissions link appear on HyScribe 0.2.13. HyScribe takes no `.php` in a page's slug (hyscaler/HyScribe#84), so the pages are registered as `cfdb7-list.php` and, when the host refuses that slug, as `cfdb7-list`, with every link following the slug taken. The page hook is `toplevel_page_cfdb7-list` either way.

## 1.4.5-1 (unreleased)

Drop-in port for Contact Form CFDB7 1.4.5 by Arshid, GPL-2.0-or-later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- The package loads again: `register_setting()` of the delimiter no longer passes `default`, which HyScribe refuses (a setting's arguments are its type, label and description). The delimiter still reads `,` when the option is unset, as `get_option( 'cfdb7_csv_delimiter', ',' )` does.

## 1.4.5 (Unreleased)

Drop-in port for Contact Form CFDB7 1.4.5 by Arshid, GPL-2.0-or-later.

- Ports Contact Form CFDB7 1.4.5 to HyScribe's extension runtime under the name HyScribe Form Entries (`hyscribe-form-entries`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces` and the table `{prefix}db7_forms`.

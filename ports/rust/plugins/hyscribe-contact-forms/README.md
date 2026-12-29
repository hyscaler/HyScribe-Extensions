# HyScribe Contact Forms

Drop-in port for Contact Form 7 6.2.6 by Rock Lobster Inc., GPL-2.0-or-later.

HyScribe Contact Forms is a HyScribe plugin that ports the WordPress plugin Contact Form 7. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Contact Form 7 6.2.6, https://wordpress.org/plugins/contact-form-7/
- Pinned archive: https://downloads.wordpress.org/plugin/contact-form-7.6.2.6.zip (SHA-256 888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a)
- Original authors and copyright holders: Copyright (C) 2007-2025 Takayuki Miyoshi 2025-2026 Rock Lobster Inc., as the plugin states it. Plugin header author: Rock Lobster Inc.; readme contributors: rocklobsterinc, takayukister.
- Original licence: GPL-2.0-or-later. The plugin header says "License: GPL v2 or later" (License URI https://www.gnu.org/licenses/gpl-2.0.html) and its readme.txt says "License: GPLv2 or later". Its license.txt is the GPL version 2 text.
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe Contact Forms is an independent port. It is not made, endorsed, sponsored or supported by the authors of Contact Form 7, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, meta keys, shortcodes, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Contact Form 7 6.2.6 as a plugin component (`hyscribe-plugin-contact-forms`, SDK 0.9): its form-tag scanner, `wpcf7_autop()`, the form markup of its common form-tags, the `[contact-form-7]` shortcode printing a found form from the page's context (the shortcode itself in a feed), its front end scripts and styles as `wpcf7_enqueue_scripts()` and `wpcf7_enqueue_styles()` register and enqueue them (`swv`, then `contact-form-7` after `wp-i18n` and `swv` with its translations and the inline `var wpcf7` settings naming the REST root, the stylesheet and its RTL one, the `wpcf7_load_js` and `wpcf7_load_css` filters, the `wpcf7_enqueue_scripts` and `wpcf7_enqueue_styles` actions, and the HTML5 date fallback with its jQuery UI theme behind `wpcf7_support_html5_fallback`, 5 PHP cases), the schema and refill routes the script reads (`/contact-forms/<id>/feedback/schema` with the SWV rules of the ported form-tags, `/contact-forms/<id>/refill` through `wpcf7_refill_response`, 12 PHP requests), submissions without JavaScript, handled on `parse_request` as `wpcf7_control_init()` handles them, with the page's form showing its status, response, screen reader list, tips through `wpcf7_validation_error`, `aria-invalid` and `aria-describedby`, and the values posted until the mail is sent (15 PHP cases), the feedback route's submissions (posted data, the schema's validation rules, acceptance, the spam checks with the client's details and `disallowed_keys`, the posted data hash signed with `wp_hash()` under `wpcf7_submission`, mail and `mail_2` with their mail-tags through `mail::send`, after `wpcf7_before_send_mail` fires with the form, `$abort` and the submission as plain values: the form as JSON with its `id`, `title`, `locale` and `form_tags` (`type`, `basetype`, `name`), `false` for `$abort`, which is not read back, and the submission as JSON with its `posted_data`, `uploaded_files` and `posted_data_hash`), the hooks other extensions change a submission through, with the same form as JSON: the `wpcf7_validate` filter of the invalid fields (`{name: {reason, idref}}`) with the form-tags, its answer read as `invalidate()` reads it, `wpcf7_skip_mail` of whether the mail is skipped with the form, honoured, the `wpcf7_submit` action with the form and the result, the `wpcf7_feedback_response` filter of the response with the result, whose answer is what the front end receives, the `wpcf7_mail_tag_replaced` filter of each mail-tag's replacement with the submitted value, `false` for `$html` and the mail-tag (`tag_name`, `field_name`), and the `wpcf7_mail_components` filter of each mail's components with the form and the mail (`name`), with the `wpcf7_contact_form_properties` filter of a form's properties wherever a form is read and the `wpcf7_form_hidden_fields` filter where one is printed, and the first form its activation saves in the locale `determine_locale()` answers, matched against 1,134 PHP cases; fuzz targets `scan`, `form` and `admin`. Its manifest grants the `_hash` meta key, `admin_email`, `disallowed_keys`, mail, the hash scheme `wpcf7_submission`, the `wp_enqueue_scripts` and `parse_request` actions, the `load-` actions of its two contact form screens, writing its own forms on hs-admin screens (`post_writes = ["admin"]`), its own `wpcf7_*` capabilities, which it maps to WordPress's, the authors' display names (`[users] profiles`) and `[request] client`. What the host does not serve yet is refused, not guessed: HTML mail, attachments, file, quiz and date fields, the `_url`, `_date`, `_time`, post and logged in user mail-tags are not ported; a form with one of them posted without JavaScript answers 501 before anything is sent, as the feedback route does. Its admin screens, as pure functions over what a request and the site answer, matched against PHP Contact Form 7 6.2.6 on WordPress 7.1.5 for the administrator, an editor, an author and a contributor: the Contact Forms list (`WPCF7_List_Table` with search, sorting, paging, row actions and notices, 21 pages), Add Contact Form and Edit Contact Form with the Form, Mail, Messages and Additional Settings tabs and the 14 form-tag generator dialogs (15 pages), the configuration validation page, the Integration page without services, and the saves, copies and deletes with their nonces and capability checks (27 PHP saves, two of them by users without `unfiltered_html`, whose template and mail bodies go through `wpcf7_kses()`); the output goes through the `wp_kses()` of its formatter as WordPress 7.1.5 rewrites attributes. Its menu, its capabilities, mapped as `wpcf7_map_meta_cap()` maps them, and these screens are served in hs-admin: each page's `load-` action checks the nonce and the capability, inserts, updates or deletes the forms and redirects as PHP does, and a request it cannot finish ends with an error page instead of a screen that looks saved. The screens load without the script and stylesheet Contact Form 7 adds to them, so the editor shows the tab the URL's `active-tab` names (a save keeps the others as they are), the form-tag dialogs do not open and the template is edited as text. Not ported: its dashboard (the menu's first item says so), the list's search, the configuration validator's checks (`_config_validation` is read, not written, and posting the validation page answers 501), the help tabs and the service modules' integration cards

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- its own PHP, CSS (includes/css), front end scripts (includes/js/index.js, html5-fallback.js, includes/swv/js/index.js) and block editor script: GPL-2.0-or-later; ported in part, its CSS and front end scripts packaged
- vendor/rocklobsterinc/swv, form-data-tree and functions: MIT (their composer.json); the rules ported, no file packaged
- vendor/symfony/polyfill-mbstring: MIT; not ported (Rust's strings are UTF-8)
- vendor/composer (the autoloader): MIT; not ported
- includes/js/jquery-ui/themes/smoothness: jQuery UI 1.12.1's theme, MIT; packaged, enqueued only by the HTML5 date fallback, which is off by default
- assets/icon.png and icon.svg, the plugin's icon: GPL-2.0-or-later with the plugin; not packaged (admin only)

Tested natively against the SDK's test host.

## Checked in a browser

`reference/browser.sh <HyScribe checkout> <release archive> <package> [report folder]` opens a page with the first form in the headless Chromium of HyScribe's pinned screenshot image, served once by PHP WordPress with Contact Form 7 6.2.6 and once by a HyScribe release with this package, each over a fresh fixture database. It records the script and stylesheet tags, a valid and an invalid submission with JavaScript (the schema, feedback and refill requests with their answers, the status, the message and tips shown, the console's errors) and the same two with JavaScript off, then compares both sides and exits 1 when they differ. It takes `CF7_ZIP` for the pinned archive, HyScribe's `db.sh` variables, `CF7_BROWSER_NAME` for its containers' names and `HYSCRIBE_SHOTS_IMAGE` for the browser's image.

- With HyScribe 0.2.8 and the change that serves an active plugin's public files (on HyScribe's development branch, in no release yet), both sides match: the script sends the feedback request, the page shows "Thank you for your message. It has been sent." or "One or more fields have an error. Please check and try again." with the email field's tip, and without JavaScript the page posted back shows the same.
- HyScribe 0.2.8 answers the plugin's scripts and stylesheet 404 as `text/html`, so the form stays `no-js` and submits without JavaScript, which works.

## Release notes

Version 6.2.6-1, 2026-12-27.

- **Repaired:** The contact form screens open, save, copy and delete forms in hs-admin; a form is printed in a post's REST content; forms with number and range fields are submitted; a form posted without JavaScript is submitted.
- **New permissions:** Writing its own contact forms from its screens, to save a form; the capabilities `wpcf7_*`, so its users see the menu; public user profiles, for the list's Author column. It no longer asks for the sensitive hook `map_meta_cap`, and asks for `admin_email` and `disallowed_keys` again as read only.

See [CHANGELOG.md](CHANGELOG.md).

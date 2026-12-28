# HyScribe Form Builder

Drop-in port for WPForms Lite 2.0.6 by WPForms, GPL-2.0-or-later.

HyScribe Form Builder is a HyScribe plugin that ports the front end of the WordPress plugin WPForms Lite. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: WPForms Lite 2.0.6, https://wordpress.org/plugins/wpforms-lite/
- Pinned archive: https://downloads.wordpress.org/plugin/wpforms-lite.2.0.6.zip (SHA-256 09b7c7f69cbd46fbcd53614284e7db61e82027120f76ec308af4bfa18b6eed76)
- Original authors and copyright holders: plugin header author WPForms; readme contributors: wpforms, smub. The archive names no other copyright holder in the plugin file.
- Original licence: GPL-2.0-or-later. The plugin header says "License: GPL v2 or later" (License URI https://www.gnu.org/licenses/gpl-2.0.html) and its notice says "either version 2 of the License, or any later version"; its readme.txt says "License: GNU General Public License v2.0 or later". The archive carries no license.txt.
- This port is AGPL-3.0-or-later. The original's licence notices stay with what the package carries.

## Independence

HyScribe Form Builder is an independent port. It is not made, endorsed, sponsored or supported by the authors of WPForms, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, the `wpforms` post type and shortcode, CSS classes and handles) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

WPForms Lite 2.0.6 as a plugin component (`hyscribe-plugin-form-builder`, SDK 0.9): the `wpforms` post type as it stands in the database, the `[wpforms id="..."]` shortcode printing a saved form from the form's JSON, with the markup of both render engines (classic and modern, chosen by the `modern-markup` setting) for the text, textarea, email (with confirmation), name, number, number slider, select, radio and checkbox fields, the form's title, description, submit button and spinner, the form class and the submit class, the embed class, the day token and the signed time token on the form's current time, the anti-spam honeypot with PHP's generator replayed (Mersenne Twister, `array_rand()` and `shuffle()`), the legacy honeypot, the hidden page fields, the logged in user's nonce, the empty CSS variables block of the modern engine and the form's stylesheet (classic or modern, full, base or none). Matched against PHP WPForms Lite 2.0.6 on WordPress 7.2 over 30 forms in both render engines; a fuzz target `form`.

Left out, and refused rather than guessed: the drag and drop builder (a JavaScript admin application), every other field type, smart tags, form descriptions and field labels that `wp_kses_post()` would rewrite, the Other choice, image and icon choices, dynamic choices, conditional logic, multi-page forms, themes and custom CSS of a form, the block, the front end scripts and `wpforms_settings` (so a form posts as a plain HTML form and is not validated in the browser), submissions with their validation and notification mail, entries, the admin screens, settings, the add-ons and the services.

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- its own PHP, CSS (assets/css/frontend) and front end scripts: GPL-2.0-or-later; ported in part, the stylesheets of each render engine and the spinner image packaged
- assets/lib/jquery.validate.min.js: jQuery Validation 1.22.1 by Jörn Zaefferer, MIT (its header); not packaged
- the other libraries of assets/lib (choices.js, flatpickr, inputmask, lity, tooltipster and the rest): each under its own licence; not ported, not packaged
- vendor and vendor_prefixed (the dependencies of its PHP): each under its own licence; not ported

Tested natively against the SDK's test host.

## Release notes

Version 2.0.6, 2026-12-27.

- **Repaired:** A form is printed in a post's REST content and on a block theme's page, and the honeypot's script follows WPForms Lite 2.0.6.
- **New permissions:** None. It asks for less, so the update asks to approve its options `wpforms_settings` and `wpforms_crypto_secret_key` again, as read only.

See [CHANGELOG.md](CHANGELOG.md).

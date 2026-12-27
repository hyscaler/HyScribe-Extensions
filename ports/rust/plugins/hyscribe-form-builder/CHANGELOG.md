# Changelog

Every release note of this port carries the credit line below.

## 2.0.6 (2026-12-27)

Drop-in port for WPForms Lite 2.0.6 by WPForms, GPL-2.0-or-later.

- Asks for less: `wpforms_settings` and `wpforms_crypto_secret_key` are read only, and `blogname`, which every plugin may read, is no longer asked for.
- The shortcode prints its form in a post's rendered content over the REST API, where it left the form out for want of a page.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- No new permission, but the update asks an administrator to approve the two options again as read only.
- Follows WPForms Lite 2.0.6: the anti-spam honeypot's inline script removes itself only when it sits inside the form, so a form added to the page after it loaded no longer shows the hidden field. The packaged stylesheets are 2.0.6's.
- The package is the same bytes from one build to the next: its files are dated `SOURCE_DATE_EPOCH`, or 1980 without it, instead of the time of the build.
- The shortcode prints its form on a block theme's page: where the host has no global post to give (a block template has none), the queried page stands in for it, in place of failing.

## 2.0.5 (2026-12-06)

Drop-in port for WPForms Lite 2.0.5.3 by WPForms, GPL-2.0-or-later.

- Ports the front end of WPForms Lite 2.0.5.3 to HyScribe's extension runtime under the name HyScribe Form Builder (`hyscribe-form-builder`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.

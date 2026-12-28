# Changelog

Every release note of this port carries the credit line below.

## 4.15.1 (Unreleased)

Drop-in port for MC4WP: Mailchimp for WordPress 4.15.1 by ibericode, GPL-3.0-or-later.

- Ports MC4WP 4.15.1's sign-up forms, their submission to Mailchimp, the comment form checkbox, the campaign archive, the daily lists refresh and the API key settings page to HyScribe's extension runtime under the name HyScribe MC4WP: Mailchimp for WordPress (`hyscribe-mc4wp`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, its options, its form post type and meta, its shortcodes, blocks, REST route and hooks.
- Sends requests to Mailchimp's API only, under `HTTP_OUTBOUND=on`; leaves out usage tracking, the tracking pixel and the integrations with other plugins.

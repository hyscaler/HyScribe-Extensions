# Changelog

Every release note of this port carries the credit line below.

## 4.15.1-1 (unreleased)

Drop-in port for MC4WP: Mailchimp for WordPress 4.15.1 by ibericode, GPL-3.0-or-later.

- Asks for less: `date_format`, which every plugin may read, is no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- The blocks render through their render callbacks alone, which HyScribe calls from v0.2.9 on, so the manifest no longer asks for the `render_block_mailchimp-for-wp/form` and `render_block_mailchimp-for-wp/campaigns` filters.
- The forms' scripts, the email typo checker and the URL fields' script print on a block theme's pages too, as HyScribe fires `wp_footer` for extensions there from v0.2.9 on.

## 4.15.1 (Unreleased)

Drop-in port for MC4WP: Mailchimp for WordPress 4.15.1 by ibericode, GPL-3.0-or-later.

- Ports MC4WP 4.15.1's sign-up forms, their submission to Mailchimp, the comment form checkbox, the campaign archive, the daily lists refresh and the API key settings page to HyScribe's extension runtime under the name HyScribe MC4WP: Mailchimp for WordPress (`hyscribe-mc4wp`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, its options, its form post type and meta, its shortcodes, blocks, REST route and hooks.
- Sends requests to Mailchimp's API only, under `HTTP_OUTBOUND=on`; leaves out usage tracking, the tracking pixel and the integrations with other plugins.

# Changelog

Every release note of this port carries the credit line below.

## Unreleased

- The shortcode prints its form on a block theme's page: where the host has no global post to give (a block template has none), the queried page stands in for it, in place of failing.

## 2.0.5 (2026-12-06)

Drop-in port for WPForms Lite 2.0.5.3 by WPForms, GPL-2.0-or-later.

- Ports the front end of WPForms Lite 2.0.5.3 to HyScribe's extension runtime under the name HyScribe Form Builder (`hyscribe-form-builder`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.

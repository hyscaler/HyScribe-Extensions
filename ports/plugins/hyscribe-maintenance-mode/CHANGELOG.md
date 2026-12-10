# Changelog

Every release note of this port carries the credit line below.

## Unreleased

- A host call that fails while the page is made is returned for the host's log, in place of being dropped.

## 4.33.0 (2026-12-06)

Drop-in port for Maintenance 4.33 by WebFactory Ltd, GPL-2.0-or-later.

- Ports Maintenance 4.33 to HyScribe's extension runtime under the name HyScribe Maintenance Mode (`hyscribe-maintenance-mode`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.

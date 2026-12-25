# Changelog

Every release note of this port carries the credit line below.

## 4.1.26-1 (unreleased)

Drop-in port for XML Sitemap Generator for Google 4.1.26 by Auctollo, GPL-2.0-or-later.

- Asks for less: its options are read only, and the core settings every plugin may read are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- A sitemap or settings the port cannot serve still answers 501, and the reason is returned for the host's log; robots.txt returns a settings error in place of hiding it.

## 4.1.26 (2026-12-06)

Drop-in port for XML Sitemap Generator for Google 4.1.26 by Auctollo, GPL-2.0-or-later.

- Ports XML Sitemap Generator for Google 4.1.26 to HyScribe's extension runtime under the name HyScribe XML Sitemaps (`hyscribe-xml-sitemaps`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.

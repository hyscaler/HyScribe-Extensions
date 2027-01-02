# Changelog

Every release note of this port carries the credit line below.

## 5.0.2-1 (unreleased)

Drop-in port for GTranslate 5.0.2 by Translate AI Multilingual Solutions (GTranslate Inc.), GPLv2 or later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later, where the block renders, the package's `public/` files are served, the settings form saves and a block theme's pages print the floating selector on `wp_footer`.

## 5.0.2 (Unreleased)

Drop-in port for GTranslate 5.0.2 by Translate AI Multilingual Solutions (GTranslate Inc.), GPLv2 or later.

- Ports GTranslate 5.0.2 to HyScribe's extension runtime under the name HyScribe GTranslate (`hyscribe-gtranslate`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the option `GTranslate`, its shortcodes and its block name.
- The SVG flags, which the package may not carry, are read from GTranslate's CDN (`https://cdn.gtranslate.net/flags/`), as its own "Enable CDN" option reads them; the PNG flags of the 3d style stay in the package.

# HyScribe Block Library

Drop-in port for Spectra Legacy 2.20.7 by Brainstorm Force, GPLv2 or later.

HyScribe Block Library is a HyScribe plugin that ports the WordPress plugin Spectra Legacy. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Spectra Legacy 2.20.7, https://wordpress.org/plugins/ultimate-addons-for-gutenberg/
- Pinned archive: https://downloads.wordpress.org/plugin/ultimate-addons-for-gutenberg.2.20.7.zip (SHA-256 9b4d17e74c45d654171c9c485c0fadf0c8d3488819ac4ac951f9959dce098820)
- Original authors and copyright holders: plugin header author: Brainstorm Force; readme contributor: brainstormforce. The plugin states no copyright line of its own.
- Original licence: the only statement is in readme.txt, "License: GPLv2 or later", with the URI https://www.gnu.org/licenses/gpl-2.0.html. The plugin header and the code carry no licence notice and the archive has no licence file.
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices as public/THIRD-PARTY-NOTICES, beside the readme.txt.

## Independence

HyScribe Block Library is an independent port. It is not made, endorsed, sponsored or supported by the authors of Spectra, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, post meta keys, block names, handles and CSS classes) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Spectra Legacy 2.20.7's per post styles (`hyscribe-plugin-block-library`), for the Advanced Heading block (`uagb/advanced-heading`), the Buttons block and its button (`uagb/buttons`, `uagb/buttons-child`), the Icon List block and its item (`uagb/icon-list`, `uagb/icon-list-child`), the Image block (`uagb/image`) and the Info Box block (`uagb/info-box`): on a single post or page whose content has blocks, the conditional style, the `<style id="uagb-style-frontend-ID">` of its blocks' rules for the desktop, tablet and mobile widths, and the `uagb-block-css` stylesheet (`dist/style-blocks.css`, packaged unchanged) when a block of Spectra's is there, matched against 302 PHP pages with the file generation setting off, its default, and with the site's right to left setting and its buttons' inherit from theme setting on and off. The block parser is WordPress's, ported with its quirks. The shadow, gradient and older border helpers of Spectra's block helper are ported with them. The Info Box also prints the right to left rules that Spectra adds under `[dir=rtl]`, whatever the site's direction.

On a page that mixes ported and unported blocks, the ported blocks' styles are printed and the others get none.

Refused, not guessed: Google Fonts (also those of the Info Box's title, prefix, description and call to action), an image mask (its image is a file of the plugin), units the port cannot prove safe, numbers PHP would print in exponent form, values where PHP 8 raises an error (a non-numeric size or gap in the Icon List's arithmetic), the Icon List block's older format (items saved as attributes of the block, where Spectra's own merge writes selectors that are not valid), masonry galleries, reusable blocks, template parts, patterns, and a page with page level CSS of its own. The page then gets none of the styles. The defaults of a block are those Spectra's `attributes.php` gives on a site with its settings at their defaults, except `uag_btn_inherit_from_theme`, which is read, and the Info Box's image width default is that of a site new to Spectra 2 (empty). Fuzz target `page`.

Not ported yet: every other block's rules (container and the rest), the blocks' scripts and their dependencies, archives, the 404 page, block theme templates and widget areas, file generation mode, Google Fonts, the animation, visibility and display condition extensions, the dynamic blocks with PHP render callbacks (post grid, forms, table of contents and others), and everything in the admin. Not wired to a site yet.

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- Spectra's own PHP (classes/, includes/blocks/, blocks-config/), "GPLv2 or later" with the plugin: the rules of Advanced Heading, Buttons, Icon List, Image, Info Box and their children are ported; its attribute defaults are recorded from PHP by reference/golden.sh
- dist/style-blocks.css, its compiled front end styles, "GPLv2 or later" with the plugin: packaged unchanged (public.sha256, checked by build.sh)
- lib/ (astra-notices, batch-processing, bsf-analytics, nps-survey, one-onboarding, utm-analytics, zip-ai, zipwp-images, uagb-webfont): Brainstorm Force libraries of the admin, onboarding, analytics and templates, no licence statement of their own: not taken
- assets/js and assets/css (aos, slick, swiper, isotope, countUp, imagesloaded, js-cookie, lottie): not taken, as the block ported needs none
- The parts readme.txt credits, Rating Star Component (ISC), Slick, Lottie and Striptags (MIT), FontAwesome v6 (CC BY 4.0) and dnd kit (MIT): editor or icon parts, not taken

No part taken is GPL-2.0-only, unlicensed or non-free.

## Release notes

Version 2.20.7-1, 2026-12-27.

- **Repaired:** The plugin's styles are in every page's head again.
- **New permissions:** The post meta `_uag_custom_page_level_css`, a page's own CSS, and the option `uag_btn_inherit_from_theme`, whether buttons follow the theme. Both are read only.

See [CHANGELOG.md](CHANGELOG.md).

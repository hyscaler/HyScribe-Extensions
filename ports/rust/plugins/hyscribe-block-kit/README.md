# HyScribe Block Kit

Drop-in port for Getwid 3.0.4 by MotoPress, GPLv2 or later.

HyScribe Block Kit is a HyScribe plugin that ports the WordPress plugin Getwid. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Getwid 3.0.4, https://wordpress.org/plugins/getwid/
- Pinned archive: https://downloads.wordpress.org/plugin/getwid.3.0.4.zip (SHA-256 7198fa4653d50503fdc49cd4c5a923be7a6d7ba7f3ffd9c7bd5d052283b72864)
- Original authors and copyright holders: plugin header author and readme contributor MotoPress; readme.txt: "Getwid, Copyright (C) 2019, MotoPress https://motopress.com/".
- Original licence: the plugin header and readme.txt state "License: GPLv2 or later" with the URI http://www.gnu.org/licenses/gpl-2.0.html; readme.txt adds "Getwid plugin is distributed under the terms of the GNU GPL." The archive has no licence file.
- This port is AGPL-3.0-or-later. A package carries the original's notices and the bundled libraries' licences as public/THIRD-PARTY-NOTICES.

## Independence

HyScribe Block Kit is an independent port. It is not made, endorsed, sponsored or supported by MotoPress, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, block names, handles and CSS classes) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Getwid 3.0.4's front end for three blocks (`hyscribe-plugin-block-kit`, SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later): Media & Text Slider (`getwid/media-text-slider`, with its slides `getwid/media-text-slider-slide` and `getwid/media-text-slider-slide-content`), Testimonial (`getwid/testimonial`) and Banner (`getwid/banner`). Their saved markup is printed by the host as it is; the port loads what Getwid loads for them, on the pages that show them and on no other:

- on every front page, the common stylesheet `getwid-blocks-common` (`assets/common-styles/style.css`), with its inline rules for the section width (`getwid_section_content_width`, read as PHP's `is_numeric()` and float printing read it) and the smooth animation (`getwid_smooth_animation`), and `rtl` data as Getwid gives it
- when a block renders (`render_block_{name}`, so also in a listing, a synced pattern or a block inside another), its stylesheet (`getwid-media-text-slider-style-4`, `getwid-testimonial-style`, `getwid-banner-style`, version 7.2 as block.json gives none)
- for the slider, jQuery, Slick 1.9.0 in the footer with Getwid's `window.Getwid` `isRTL` script before it, the slider's view script deferred in the head, and the Slick, Slick theme and Animate.css stylesheets, in the order PHP prints them whether the block renders before the head (a block theme) or after it
- a block disabled in Getwid's settings (`getwid/<block>::disabled`, read as `rest_sanitize_boolean()` reads it, then the filter `getwid/blocks/is_disabled`) prints Getwid's comment instead, and for a user who can `manage_options` its notice linking to the settings tab

Matched against 27 PHP pages of WordPress 7.2 with Twenty Twenty-Five (25 contents, the blog home and a search; 147 lines: the tags Getwid adds to the head and footer, and the notices), in states for right to left, the two settings, disabled blocks and the administrator as viewer, and against 54 values of the settings read through Getwid's own functions. Fuzz target `settings`.

Differences from PHP the host causes: the files are served from `/wp-content/plugins/hyscribe-block-kit/` (a renamed port's folder); block stylesheets print as links, where PHP inlines small ones (the goldens are recorded with `styles_inline_size_limit` at 0); a right to left site gets the left to right files; the section width does not fall back to a classic theme's `$content_width`; a disabled block's inner blocks still queue their own stylesheets. Getwid's option writes on page views (`getwid_maybe_add_option`, the `getwid_db_version` upgrade) are not made, as HyScribe writes nothing PHP need not write.

Not ported yet: the block editor side (block registration, editor scripts and styles, localized data), Getwid's other blocks (Section, Icon, Image Slider, Post Carousel, Google Maps, Instagram, Contact Form, templates and the rest) and their assets (Font Awesome, Wow.js, CountUp.js, Waypoints, the countdown and others), the settings screens (Settings > Writing > Getwid), the REST endpoints and AJAX actions, the template library, the Instagram and Google Maps integrations, and the custom post types for templates.

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- Getwid's PHP (includes/), "GPLv2 or later" with the plugin: the front end loading of the three blocks and the common stylesheet is ported
- assets/ (the compiled block styles and scripts), "GPLv2 or later" with the plugin: the common stylesheet, the three blocks' stylesheets and their right to left copies, and the slider's view script are packaged unchanged (public.sha256, checked by build.sh)
- vendors/slick (Slick 1.9.0, Ken Wheeler, MIT): its minified script, stylesheets, font and loader image are packaged unchanged
- vendors/animate.css (Animate.css 3.7.0, Daniel Eden, MIT): animate.min.css is packaged unchanged
- vendors/fontawesome-free (Font Awesome Free 5.5.0: icons CC BY 4.0, fonts SIL OFL 1.1, code MIT), vendors/fonticonpicker (MIT), wow.js (MIT), countup.js (MIT), waypoints (MIT), jquery.countdown, mp-fancybox, tippy.js and lodash.unescape: used by other blocks or the editor, not taken

No part taken is GPL-2.0-only, unlicensed or non-free.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

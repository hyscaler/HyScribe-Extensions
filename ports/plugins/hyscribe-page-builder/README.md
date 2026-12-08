# HyScribe Page Builder

Drop-in port for Elementor 4.4.2 by Elementor.com, GPL-3.0-or-later.

HyScribe Page Builder is a HyScribe plugin that ports the WordPress plugin Elementor. NetTantra Technologies is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Elementor 4.4.2, https://wordpress.org/plugins/elementor/
- Pinned archive: https://downloads.wordpress.org/plugin/elementor.4.4.2.zip (SHA-256 e767e637b89254293a219d4a3e3f2db0140e392de18b027df1585cf90c4a3ed5)
- Original authors and copyright holders: Plugin header author: Elementor.com; readme contributor: elemntor. The plugin states no copyright line of its own in elementor.php.
- Original licence: GPL-3.0-or-later. elementor.php says "Elementor is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or any later version." Its readme.txt says "License: GPLv3".
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices as public/THIRD-PARTY-NOTICES, beside the readme.txt.

## Independence

HyScribe Page Builder is an independent port. It is not made, endorsed, sponsored or supported by the authors of Elementor, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, meta keys, shortcodes, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Elementor 4.4.2's front end (`hyscribe-plugin-page-builder`): a page's `_elementor_data` rendered to its content and post CSS file (repeater items' rules included) for containers, sections, columns and 30 widgets (heading, text editor, image, button, spacer, divider, icon, icon list, icon box, image box, testimonial, HTML, shortcode, menu anchor, alert, counter, progress bar, star rating, rating, social icons, tabs, accordion, toggle with their FAQ schema, video from YouTube, Vimeo, Dailymotion or a file with its image overlay and lightbox, Google Maps without an API key, text path, read more, basic gallery, image carousel, sidebar), with the settings a new site has, matched against 18 PHP pages. The galleries, carousels, library images under a video and the sidebar go through host calls by their WordPress names (`wp_get_attachment_url`, `wp_get_attachment_image_src`, `get_post_field`, `get_post_meta`, `dynamic_sidebar`, and `[gallery]` with a `wp_get_attachment_link` filter), which its tests answer with PHP's recorded values. What it does not print (dynamic tags, library images in the image, image box and testimonial widgets, custom image sizes, a sidebar not chosen, a more tag off a page shown alone, page settings, edited kits) is refused, not guessed; fuzz target `render`. Its front end scripts are registered as Elementor registers them, matching the script tags PHP prints on those pages, but not enqueued: that waits for the page render and inline scripts. Not wired to a site yet

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- Elementor's own PHP (includes/, core/, modules/, app/), GPL-3.0-or-later: the front end rendering of the elements of src/elements.rs and their post CSS is ported (includes/base, includes/elements, includes/widgets, modules/shapes, includes/embed.php, includes/controls, core/files/css, includes/stylesheet.php); its controls are recorded from PHP into src/registry by reference/controls.php
- Its own front end CSS (assets/css/frontend*.css, widget-*.css, conditionals/, modules/), GPL-3.0-or-later, no third party notices: the lightbox's conditionals/lightbox and dialog files are packaged unchanged, the rest not yet
- assets/js, its compiled bundles (rolldown output): the front end the rendered elements need is packaged unchanged (public.sha256, checked by build.sh): webpack.runtime, frontend-modules, frontend and the chunks background-slideshow, background-video, section-stretched-section, text-editor, lightbox-lightbox, accordion, alert, counter, progress, tabs, text-path, toggle, video and image-carousel, and the text path's assets/svg-paths. They compile in @babel/runtime 7.28.4, @oxc-project/runtime 0.140.0, core-js 3.46.0 and rolldown 1.1.5's runtime (MIT) and DOMPurify 3.3.0 (Apache-2.0 OR MPL-2.0), whose notices public/THIRD-PARTY-NOTICES carries. The editor's chunks and other widgets' handlers are not taken
- assets/lib/font-awesome (Font Awesome Free 5.15.3: icons CC BY 4.0, fonts SIL OFL 1.1, code MIT, notice in its CSS files): the SVG paths of its icons (json/*.json) are taken into src/icons/icons.tsv, with their attribution in src/icons.rs; its fonts and CSS are not
- assets/lib/eicons (Elementor's own icon font, no notice of its own, so under elementor.php's GPL-3.0-or-later): the paths of the four icons its widgets use by default (star, play, chevron-left, chevron-right) are taken; the font is not
- assets/lib/jquery-numerator (jQuery Numerator 0.2.1 by Gareth Nolan, MIT, notice in jquery-numerator.js): packaged unchanged for the counter
- assets/lib/swiper/v8 (Swiper 8.4.5, MIT, its notice in its files), assets/lib/dialog (Dialogs Manager 4.9.4 by Kobi Zaltzberg, MIT) and assets/lib/share-link (Elementor's own): packaged unchanged, for the slideshow background and the lightbox
- assets/lib/font-awesome-7 (Font Awesome Free, LICENSE.txt in the archive), animate.css, e-gallery, jquery-hover-intent and the other assets/lib parts: not taken, as the elements ported need none (animate.css, e-gallery and jquery-hover-intent carry no notice in the archive)
- vendor/elementor/elementor-mcp-composer ("proprietary"): not taken
- vendor_prefixed (Twig, BSD-3-Clause; Mixpanel, Apache-2.0) and vendor/composer (MIT): not taken, the front end needs none

No part taken is GPL-2.0-only, unlicensed or non-free.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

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

Getwid 3.0.4's front end for three blocks and its settings screen (`hyscribe-plugin-block-kit`, SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later): Media & Text Slider (`getwid/media-text-slider`, with its slides `getwid/media-text-slider-slide` and `getwid/media-text-slider-slide-content`), Testimonial (`getwid/testimonial`) and Banner (`getwid/banner`). Their saved markup is printed by the host as it is; the port loads what Getwid loads for them, on the pages that show them and on no other:

- on every front page, the common stylesheet `getwid-blocks-common` (`assets/common-styles/style.css`), with its inline rules for the section width (`getwid_section_content_width`, read as PHP's `is_numeric()` and float printing read it) and the smooth animation (`getwid_smooth_animation`), and `rtl` data as Getwid gives it
- when a block renders (`render_block_{name}`, so also in a listing, a synced pattern or a block inside another), its stylesheet (`getwid-media-text-slider-style-4`, `getwid-testimonial-style`, `getwid-banner-style`, version 7.2 as block.json gives none)
- for the slider, jQuery, Slick 1.9.0 in the footer with Getwid's `window.Getwid` `isRTL` script before it, the slider's view script deferred in the head, and the Slick, Slick theme and Animate.css stylesheets, in the order PHP prints them whether the block renders before the head (a block theme) or after it
- a block disabled in Getwid's settings (`getwid/<block>::disabled`, read as `rest_sanitize_boolean()` reads it, then the filter `getwid/blocks/is_disabled`) prints Getwid's comment instead, and for a user who can `manage_options` its notice linking to the settings tab

Getwid's settings screen, Settings > Getwid (`options-general.php?page=getwid`), as PHP prints it for a user who can `manage_options`; anyone else is refused as PHP refuses them:

- the four tabs (General, Appearance, Blocks, Post Templates; an unknown `active_tab` shows General), their sections and fields in Getwid's order and markup: the Instagram access token with its Connect and Refresh links, the cache timeout (30 when not stored), the Google Maps, Mailchimp and reCAPTCHA keys, the contact form's recipient (with the site's admin email as placeholder), the section width, the smooth animation, and the Blocks tab's count of disabled blocks over all 58 Getwid registers and its 40 checkboxes, read as the front end reads them (`rest_sanitize_boolean()`, then `getwid/blocks/is_disabled`)
- every setting but the Instagram token registered with Getwid's group, type and sanitizer (`rest_sanitize_boolean()` for the smooth animation and each `getwid/<block>::disabled`), so options.php saves them as PHP does
- Getwid's admin notices: the token refresh error on its page, and the Instagram connect success and error notices
- the keys are shown in their fields as Getwid shows them, the token as it is stored, and none is logged

Matched against Getwid 3.0.4 on WordPress 7.2 (`tests/golden/admin.tsv`, from `reference/admin-golden.sh`): each tab and the plain page in four stored states (defaults, changed values, markup and odd values, zeros), 24 pages, with the host's `settings_fields()` and `do_settings_sections()` of each group, 20 notice cases and 16 values of the boolean sanitizer. End to end, `reference/browser.sh` runs PHP and a HyScribe release side by side in headless Chromium over the same database: every tab, the four saves (with a width that is no number, a checkbox sending `false`, one sending `off`, and a template part's setting the tab does not list sent beside the rest), Getwid's Select All and Deselect All, the screens after them, the page with a Testimonial block turned off as a visitor sees it, and the screen as an editor (403); the screens, notices and console errors match, and the stored options match apart from the known differences below. A token typed and saved there leaves HyScribe's stored row as it was, where PHP stores it encrypted.

Matched against 27 PHP pages of WordPress 7.2 with Twenty Twenty-Five (25 contents, the blog home and a search; 147 lines: the tags Getwid adds to the head and footer, and the notices), in states for right to left, the two settings, disabled blocks and the administrator as viewer, and against 54 values of the settings read through Getwid's own functions. Fuzz target `settings`.

Differences from PHP the host causes: the files are served from `/wp-content/plugins/hyscribe-block-kit/` (a renamed port's folder); block stylesheets print as links, where PHP inlines small ones (the goldens are recorded with `styles_inline_size_limit` at 0); a right to left site gets the left to right files; the section width does not fall back to a classic theme's `$content_width`; a disabled block's inner blocks still queue their own stylesheets. Getwid's option writes on page views (`getwid_maybe_add_option`, the `getwid_db_version` upgrade) are not made, as HyScribe writes nothing PHP need not write.

Known differences on the settings screen:

- the Instagram token can only be changed on a WordPress site for now, and the screen says so under its field. Getwid stores it encrypted with AES-256-CTR under the site's salt (`wp_salt()`) through the filter `pre_update_option_getwid_instagram_token`; an extension can neither read the salt nor encrypt with it, and HyScribe does not fire `pre_update_option_{name}`, so rather than store a secret in clear where PHP never would, the port does not register the token and options.php leaves its row as it is (the stored refresh error with it). The field shows the stored value as is: a token PHP stored shows encrypted, where PHP shows it decrypted
- a row whose stored value is the default Getwid registers for it (the empty Google Maps key, token or section width that Getwid's page views write as autoloaded) keeps `autoload` `on` when saved, where PHP's `update_option()` adds it again as `auto`: HyScribe's `register_setting()` takes no `default` (hyscaler/HyScribe#153, which also covers `show_in_rest`)
- after Save, a page under options-general may answer 501 although the values are stored (hyscaler/HyScribe#139, accepted for this release); the run of `reference/browser.sh` on HyScribe 0.2.15 did not meet it
- external script URLs are a host limit (hyscaler/HyScribe#151); the screen loads none
- the Post Templates tab links to `edit.php?post_type=getwid_template_part`, whose post type is not ported

Left out of the settings screen: calls to outside services (the Instagram account lookup and token check, the token refresh job and its schedule, the connect callback that stores a token from `instagram-token`, MailChimp), the upsells, the Plugins screen's Settings link and row meta, and the block editor side.

Not ported yet: the block editor side (block registration, editor scripts and styles, localized data), Getwid's other blocks (Section, Icon, Image Slider, Post Carousel, Google Maps, Instagram, Contact Form, templates and the rest) and their assets (Font Awesome, Wow.js, CountUp.js, Waypoints, the countdown and others), the REST endpoints and AJAX actions, the template library, the Instagram and Google Maps integrations, and the custom post types for templates.

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- Getwid's PHP (includes/), "GPLv2 or later" with the plugin: the front end loading of the three blocks and the common stylesheet, and the settings page (includes/settings-page.php), are ported
- assets/ (the compiled block styles and scripts), "GPLv2 or later" with the plugin: the common stylesheet, the three blocks' stylesheets and their right to left copies, and the slider's view script are packaged unchanged (public.sha256, checked by build.sh)
- vendors/slick (Slick 1.9.0, Ken Wheeler, MIT): its minified script, stylesheets, font and loader image are packaged unchanged
- vendors/animate.css (Animate.css 3.7.0, Daniel Eden, MIT): animate.min.css is packaged unchanged
- vendors/fontawesome-free (Font Awesome Free 5.5.0: icons CC BY 4.0, fonts SIL OFL 1.1, code MIT), vendors/fonticonpicker (MIT), wow.js (MIT), countup.js (MIT), waypoints (MIT), jquery.countdown, mp-fancybox, tippy.js and lodash.unescape: used by other blocks or the editor, not taken

No part taken is GPL-2.0-only, unlicensed or non-free.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

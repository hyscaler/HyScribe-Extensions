# HyScribe Kadence Blocks

Drop-in port for Kadence Blocks 3.9.5 by Kadence WP, GPL-2.0-or-later.

HyScribe Kadence Blocks is a HyScribe plugin, written in Go and built with TinyGo, that ports the front end of the WordPress plugin Kadence Blocks: what its blocks print on a site's pages. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Kadence Blocks 3.9.5, https://wordpress.org/plugins/kadence-blocks/
- Pinned archive: https://downloads.wordpress.org/plugin/kadence-blocks.3.9.5.zip (SHA-256 3fcefd5452e1bafcefa25b24c7b9b64ae58ab0f411057b36e3c18f4af457cab4)
- Original author: Kadence WP (plugin header), contributors britner, oakesjosh, woodardmc and ghernkadence (readme).
- Original licence: GPL-2.0-or-later. readme.txt says "License: GPLv2 or later" and the plugin header "License: GPL2+".
- This port is AGPL-3.0-or-later. A package carries the original's block stylesheets and front end scripts unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

HyScribe Kadence Blocks is an independent port. It is not made, endorsed, sponsored or supported by Kadence WP, StellarWP or Liquid Web, and the name Kadence belongs to its owner. Compatibility identifiers (the plugin file in `replaces`, the option `kadence_blocks_colors`, the block names `kadence/*`, the style and script handles, the CSS classes and the `kadence_blocks_*` hook names) keep the original's names so that saved content, themes and other plugins keep working.

## What is ported

- The CSS and markup of ten blocks, as their render callbacks print them: Row Layout (`kadence/rowlayout`) and Section (`kadence/column`), Text (Adv) (`kadence/advancedheading`), Buttons and Button (`kadence/advancedbtn`, `kadence/singlebtn`), Icon (Adv) (`kadence/single-icon`), the legacy Icons (`kadence/icon`), Icon List and its items (`kadence/iconlist`, `kadence/listitem`) and Spacer / Divider (`kadence/spacer`), with their legacy attributes, presets and design tokens, responsive CSS, background sliders, videos and overlays, separators, the rows' logged in and logged out visibility, tooltips and video popups.
- The head walk of `wp_enqueue_scripts` (`frontend_inline_css()`): the CSS of every ported block of the post, synced patterns, forms, headers and navigations included, its Google fonts, the stylesheets and scripts every Kadence block loads (also those whose CSS is not ported), their localized objects, and the inline styles `kadence_blocks_css` and `kadence_blocks_custom_css` at 180.
- The global CSS variables (`kadence-blocks-global-variables`) and the design token library's presets and tokens for a block theme, a classic theme and the Kadence theme, recorded from PHP under Twenty Twenty-Five, a minimal classic theme and Kadence 1.6.0.2.
- The palette CSS of `wp_head` at 8 from the stored `kadence_blocks_colors`, the Google Fonts links of `wp_head` and `wp_footer` at 90, and the FAQ schema of accordions at 91.
- Icons printed by name (`kadence-dynamic-icon`), the plugin's icon sets and icons uploaded as `kadence_custom_svg` posts.
- The `kadence_blocks_*` filters the front end applies, applied over other extensions' callbacks.

## Not ported

- The CSS and markup of the other blocks (accordion, tabs, forms, gallery, image, info box, posts, countdown, count up, progress bar, table of contents, testimonials, Lottie, Google Maps, navigation, header, off canvas, identity, search, show more, table, vector and video popup): they print their saved markup with their stylesheets and scripts, without their per block CSS. The table of contents' headings object is not localized.
- The block editor, the design library and starter templates, Kadence AI, licensing, telemetry, the settings screens, the Pro add-on, the local copies of Google fonts, the REST routes and the form submissions.
- Icons added by the `kadence_svg_icons` filter, which a PHP plugin adds: they print nothing.
- Restrict Content Pro's row settings: without that plugin they do nothing in PHP either.
- Another block theme's button variations: the block theme presets are Twenty Twenty-Five's.
- Translations: the localized strings are English, as on an English site.

## Outbound calls

The port makes no request of its own. Pages it renders point the visitor's browser at one remote host:

- Google Fonts (`https://fonts.googleapis.com/css?family=...`), for blocks whose typography names a Google font, as the original prints it on `wp_head` and `wp_footer`. `kadence_blocks_print_google_fonts`, `kadence_blocks_print_footer_google_fonts` and `kadence_display_swap_google_fonts` apply as in PHP.

The original's other remote calls are in the parts left out: the design library and starter templates (`api.startertemplatecloud.com`, `patterns.startertemplatecloud.com`, `content.startertemplatecloud.com`, `images.pexels.com`), Kadence AI, licensing (`licensing.stellarwp.com`, Nexcess and Liquid Web through Harbor and StellarWP Uplink), telemetry (`telemetry.stellarwp.com`), the fonts it downloads to serve locally (`fonts.gstatic.com`), the mail services and webhooks of form submissions (webhooks, MailerLite, GetResponse and ActiveCampaign; FluentCRM is local), reCAPTCHA (`www.google.com`, `www.recaptcha.net`), Turnstile (`challenges.cloudflare.com`) and hCaptcha (`js.hcaptcha.com`, `api.hcaptcha.com`) of forms, the Google Maps block (`maps.googleapis.com`, `www.google.com/maps`), Lottie files (`lottiefiles.com` and any URL an editor gives) and the YouTube and Vimeo players of video backgrounds and popups.

## Licences of what is packaged

See [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES). In short: the plugin's own stylesheets and scripts are GPL-2.0-or-later; Typed.js, Tippy.js, CountUp.js, Popper, GLightbox, jarallax, Splide, simpleLightbox and Plyr are MIT. Kadence's minified copies of CountUp.js, Popper, GLightbox, simpleLightbox and Plyr carry no notice of their own; their upstream projects are MIT. Not packaged: the PHP and its `vendor/` folder, the editor's scripts and styles, the admin files, the fonts (Font Awesome's are SIL OFL 1.1), and the scripts of blocks the head walk does not load (galleries, Lottie, maps, forms, countdowns, progress bars and the Pro blocks), among them dotLottie player (modified, no notice), slick, Tiny Slider, Magnific Popup, ScrollMagic and gumshoe.

Icons: the SVG of each icon name is in the component, from the plugin's icon sets: Font Awesome Free (`fa_`, `fas_`: CC BY 4.0), Feather (`fe_`: MIT), Material Design icons (`ic_`: Apache-2.0) and Kadence's own (`kb_`: GPL-2.0-or-later). An icon name the sets do not hold prints nothing, as in PHP. An icon of the `kadence_svg_icons` filter, which a PHP plugin adds, prints nothing.

## Rule problems

- Asset URLs: the original's files are served under `/wp-content/plugins/hyscribe-kadence-blocks/`, not `/wp-content/plugins/kadence-blocks/`, by the host's rule for renamed ports (owner, 2026-12-06). Pages print the port's URLs; the URLs PHP printed, cached in pages or stored in content, are not served.
- Data PHP writes: on its first page view PHP Kadence Blocks stores the option `kadence_blocks_colors` (its palette, synced from its design tokens) and some `stellar_schema_*` options; the port writes nothing. Until the option is stored (by the original plugin or its settings), the palette CSS of `wp_head` at 8 is not printed, where PHP prints it from its second page view on.

## Hosts

Built for SDK 0.9 (`hyscribe:sdk@0.9.0`), so it needs HyScribe 0.2.9 or later.

On HyScribe v0.2.8 (Linux amd64 release) over the default install fixture with Twenty Twenty-Five, `reference/e2e.sh` activates the package and compares 26 pages (13 documents, without and with a stored palette) with PHP's: the post content of every page is PHP's byte for byte, and the stylesheets, scripts, inline CSS, localized objects, fonts and FAQ schema match but for:

- A style registered without a file (the global variables, `kadence_blocks_css` and the heading's inline style) also prints a `<link>` to the package's folder, where PHP prints only the inline style.
- The accordion's and tabs' CSS, which is not ported, is missing from `kadence_blocks_css` on the four pages that hold them.

Worked around: v0.2.8 does not call an extension block's render callback, so the port renders on `render_block` (HyScribe calls it from v0.2.9 on, and the port still renders there); the host does not enqueue a style that needs another, so a style's dependencies are enqueued before it and it is registered without them; `current_theme_supports( 'block-templates' )` is refused in actions, so the theme's kind is the one the first `render_block` call answered, which a block theme makes before its head; `wp_get_theme()` is refused under a classic theme package, so the Kadence theme is told by the `template` option. Not worked around: a block theme's pages did not fire `wp_footer` on v0.2.8 (hyscaler/HyScribe#81), so the footer's Google Fonts link was missing there; HyScribe fires it for extensions from v0.2.9 on.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./kb/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`KADENCE_BLOCKS_ZIP=<file>` reads the pinned archive from a file). The goldens are recorded in HyScribe's PHP oracle (`reference/default-install/php.sh`, WordPress 7.2 with Twenty Twenty-Five) with the original in `wp-content/plugins/kadence-blocks`; each script's header gives its command:

- `reference/cases.php` records `tests/golden/blocks.tsv.gz` from `tests/cases.jsonl.gz` (the hand cases of `reference/cases.jsonl` and the random ones `reference/random-cases.py` writes from the blocks' attributes, which `cases.php --schema` prints).
- `reference/pages.php` records `tests/golden/pages.tsv` from `reference/pages.jsonl` (and `pages-classic.tsv` and `pages-kadence.tsv` under a minimal classic theme and Kadence 1.6.0.2), and `tests/golden/palettes.tsv` from `reference/palettes.jsonl`.
- `reference/helpers.php` records `tests/golden/helpers.tsv`: the PHP and WordPress functions the port reimplements (escaping, `strip_tags()`, `safecss_filter_attr()`, conversions, comparisons and JSON) over `reference/helpers.jsonl`.
- `reference/generate.php` writes the generated Go files `kb/*_gen.go`: the blocks' attributes, the defaults of Kadence's own default attribute filters, the icons, and for each kind of theme the design tokens, presets and global CSS variables.
- `reference/golden.sh` runs all of the above in the oracle (`HYSCRIBE_SRC`, `KADENCE_BLOCKS_ZIP` and `KADENCE_ZIP`, the pinned Kadence 1.6.0.2 archive).
- `reference/e2e.py record` records `tests/golden/e2e.tsv.gz` from PHP's pages and `reference/e2e.sh` compares a HyScribe release's.

Fuzz targets: `FuzzParseBlocks`, `FuzzDecodeJSON`, `FuzzBlockCSS` and `FuzzStripTagsAllowed` (`go test -run=^$ -fuzz=^FuzzParseBlocks$ -fuzztime=3m ./kb/`).

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

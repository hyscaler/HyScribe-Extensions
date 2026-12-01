# HyScribe Extensions

Plugins and themes for HyScribe's extension runtime: native ones written for HyScribe, and ports of WordPress plugins and themes. Each extension is a Rust crate built into a WebAssembly component and packaged as a `.hyx` file, built and shipped separately from HyScribe: HyScribe's release binary carries no third-party theme or plugin.

ADR numbers in comments (ADR 0022, ADR 0023 and so on) are HyScribe's architecture decisions, in its `docs/adr/` folder.

## Layout

One folder per extension, each a crate in this workspace built into its own `.hyx` package:

- `native/plugins/`, `native/themes/`: plugins and themes written for HyScribe on its extension SDK, with no WordPress original (none yet)
- `ports/plugins/`, `ports/themes/`: ports of WordPress plugins and themes, each naming the original and version it ports and keeping its PHP oracle's goldens beside it

## What it holds

- `ports/plugins/contact-form-7/`: Contact Form 7 6.2.6 as a plugin component (`hyscribe-plugin-contact-form-7`, SDK 0.6): its form-tag scanner, `wpcf7_autop()`, the form markup of its common form-tags, the `[contact-form-7]` shortcode printing a found form from the page's context (the shortcode itself in a feed), the feedback route's submissions (posted data, the schema's validation rules, acceptance, the spam checks with the client's details and `disallowed_keys`, the posted data hash signed with `wp_hash()` under `wpcf7_submission`, mail and `mail_2` with their mail-tags through `mail::send`) and the first form its activation saves in the locale `determine_locale()` answers, matched against 1,134 PHP cases; fuzz targets `scan` and `form`. Its manifest grants the `_hash` meta key, `admin_email`, `disallowed_keys`, mail, the hash scheme `wpcf7_submission` and `[request] client`. What the host does not serve yet is refused, not guessed: HTML mail, attachments, file, quiz, number and date fields, the `_url`, `_date`, `_time`, post and logged in user mail-tags, the front end script and non-Ajax submissions are not ported
- `ports/plugins/elementor/`: Elementor 4.4.2's front end (`hyscribe-plugin-elementor`): a page's `_elementor_data` rendered to its content and post CSS file for the basic elements (container, section, column, heading, text editor, image, button, spacer, divider, icon), with the settings a new site has, matched against 8 PHP pages; what it does not print (other widgets, dynamic tags, media library images, page settings, edited kits) is refused, not guessed; fuzz target `render`. Its front end scripts are registered as Elementor registers them, matching the script tags PHP prints on those pages, but not enqueued: that waits for the page render and inline scripts. Not wired to a site yet
- `ports/plugins/wordpress-seo/`: Yoast SEO 28.9's front end head with default settings and its XML sitemaps (`hyscribe-plugin-wordpress-seo`): the document title, the `wp_robots` answer and the block Yoast prints in the head (canonical, Open Graph, Twitter, the Slack labels and the schema graph), matching PHP on the 9 recorded pages; the sitemap index and the post type, taxonomy and author sitemaps as pure functions of rows the host queries (paging, noindex and canonical settings, the front page and posts page, images, the URL escaping and `main-sitemap.css`), matching PHP's answers to 45 requests in 4 states and its escaping of 142 URLs; settings, locales and variables outside the defaults are refused, not guessed. On a site (SDK 0.6), with Yoast's settings at the values its activation stores: the head through `wp_head`, `pre_get_document_title` and `wp_robots` on the home page of the latest posts and the 404 page, core's canonical link taken off there, the other pages left to core; the sitemaps' routes (core's sitemaps off and redirected to Yoast's, the page number redirects and the stylesheets) match PHP on 34 recorded requests in its tests but stay off, unlike PHP, with core's sitemaps on, until the port builds the sitemaps' XML, whose rows need `get_permalink()`, term and user reads and a password filter the SDK does not give. Activation (its options, roles, cron and six tables) is refused, as the SDK has no plugin owned tables; admin is not ported
- `ports/themes/twentytwentyone/`: Twenty Twenty-One 2.9 as a classic theme component (`hyscribe-theme-twentytwentyone`): `functions.php`'s setup and callbacks, the dark mode switch, the Customizer settings, its template tags and its templates as askama templates; its pages are checked against PHP's for the bytes the theme prints itself. Parts that need host calls HyScribe does not serve yet (most front end template tags, scripts, object and array filters, block patterns, starter content) are left out, so its manifest says `compatibility = "partial"`
- `ports/themes/hello-elementor/`: Hello Elementor 3.5.2 as a classic theme component (`hyscribe-theme-hello-elementor`): `functions.php`'s callbacks and its eleven templates as askama templates, its `version_compare()` port with 3,481 PHP cases, a fuzz target, the build script for its package and its write oracle

## Licence

AGPL-3.0-or-later (`LICENSE`), as every file's SPDX header states. HyScribe's extension SDK, which every extension builds on, is Apache-2.0 OR MIT, and the crates the workspace depends on are MIT, Apache-2.0, Zlib, Unlicense or Unicode-3.0 licensed.

A port is a derived work of its original, so its original's licence must allow AGPL-3.0-or-later:

- Allowed: GPL-3.0-or-later and GPL-2.0-or-later (taken as version 3 or later, which GPLv3 section 13 lets be combined with the AGPL), LGPL-2.1-or-later and LGPL-3.0-or-later, and permissive licences such as MIT, BSD, Apache-2.0 and ISC
- Not ported: GPL-2.0-only code (a GPL-2.0-only plugin or theme, or a GPL-2.0-only library it bundles), code with no licence, and non-free code; such a part is left out or written anew from its behaviour, not its source
- Before a port starts, its README or `Cargo.toml` names the original, its version and its licence, and lists what the original bundles with each part's licence and whether the port takes it
- A package ships only the original's files whose licence allows redistribution, with their notices; the original's own credits (its `readme.txt` and licence notices) go into the package beside them

Yoast SEO 28.9: its own code is GPL-3.0-or-later (its `License:` header says "GPL v3", and `wp-seo.php`'s notice grants version 3 or any later version). Not ported and not packaged: its compiled script bundles (they drop their libraries' notices), Idiorm (BSD-2-Clause), the files derived from Paris and Ruckusing (no notices in the archive) and `vendor_prefixed` (MIT, licence files missing).

Elementor 4.4.2: its own PHP is GPL-3.0-or-later (`elementor.php`); four Font Awesome Free 5.15.3 icon paths (CC BY 4.0, by Fonticons, credited in `src/icons.rs`) are taken. Packaged unchanged, each file checked against its SHA-256 in `public.sha256`: the front end scripts its rendered elements load (`webpack.runtime`, `frontend-modules`, `frontend` and five handler chunks), Swiper 8.4.5 (MIT), Dialogs Manager 4.9.4 (MIT), its `share-link` and the lightbox's styles, with its `readme.txt` and `license.txt`. The bundles compile in `@babel/runtime` 7.28.4, `@oxc-project/runtime` 0.140.0, core-js 3.46.0 and Rolldown 1.1.5's runtime (MIT) and DOMPurify 3.3.0 (Apache-2.0 OR MPL-2.0, taken under Apache-2.0); the package's `THIRD-PARTY-NOTICES` carries their copyright lines and licence texts. Not packaged: the editor's scripts and the other widgets' handlers, the rest of `assets/lib` (E-Gallery among them, which no ported element loads), `vendor/elementor/elementor-mcp-composer` (marked proprietary) and `vendor_prefixed` (Twig, Mixpanel).

Contact Form 7 6.2.6: GPL-2.0-or-later; its bundled swv, form-data-tree and functions packages and the mbstring polyfill are MIT; its CSS, front end scripts and jQuery UI theme (MIT, with its notice) are packaged. Its modules for outside services (reCAPTCHA, Turnstile, Stripe, Brevo, Constant Contact, Akismet) are not ported.

Twenty Twenty-One 2.9: GPL-2.0-or-later; it bundles normalize.css and two form style recipes (MIT) and public domain images (Berthe Morisot); its Sass and npm files are not packaged.

Hello Elementor 3.5.2: its own PHP, CSS, `theme.json` and front end scripts are GPL-3.0-or-later; its `screenshot.png` is a CC0 photograph with Font Awesome icons (SIL OFL 1.1), as its `readme.txt` lists. Its Composer autoloader (MIT), its notifications package and its admin app bundles (MIT parts with their notices stripped) are not ported and not packaged.

## Building

The ports depend on `hyscribe-sdk` by a path to a HyScribe checkout beside this repository (`../HyScribe/crates/hyscribe-sdk` from the repository root) until the SDK is published; then the path becomes a version.

- Check and test natively, against the SDK's test host: `cargo test --workspace`
- Build Hello's package: `ports/themes/hello-elementor/build.sh [out folder]` (needs `rustup target add wasm32-wasip2`, curl, unzip, zip and sha256sum; prints the path of `hello-elementor-3.5.2.hyx`, under `target/packages/` by default; `HELLO_ZIP=<file>` reads the pinned archive from a file instead of downloading it)
- Install it into a HyScribe site with HyScribe's command line once it installs themes; its package is unpacked into `hyscribe/themes/hello-elementor/`
- Build Contact Form 7's package: `ports/plugins/contact-form-7/build.sh [out folder]` (`CF7_ZIP=<file>` reads the pinned archive from a file)
- Build Elementor's package: `ports/plugins/elementor/build.sh [out folder]` (`ELEMENTOR_ZIP=<file>` reads the pinned archive from a file)
- Build Twenty Twenty-One's package: `ports/themes/twentytwentyone/build.sh [out folder]` (`TT1_ZIP=<file>` reads the pinned archive from a file)
- Fuzz `version_compare()`: `cd ports/themes/hello-elementor/fuzz && cargo +nightly fuzz run version_compare`

## PHP oracles

The goldens come from PHP WordPress 7.1.3 with HyScribe's reference tooling:

- `version_compare()`: from `ports/themes/hello-elementor/`, `php reference/version-golden.php > tests/golden/version-compare.tsv`
- The version write: copy `ports/themes/hello-elementor/reference/writes/actions-hello.php` beside HyScribe's `reference/writes/actions.php`, run `reference/themes/pin.sh hello-elementor` there, start its PHP oracle over a fresh fixture database and run `reference/writes/golden.sh hello-version-missing hello-version-older`; the rows it records go to `ports/themes/hello-elementor/reference/writes/golden/`. A host test that checks the component's write against them waits for a harness here that runs a package against HyScribe

- Yoast SEO: `ports/plugins/wordpress-seo/reference/golden.sh` (HyScribe's `php.sh` over a fresh `db.sh up`) records activation, the first page view, the heads and the page data PHP answered; `php reference/text-golden.php <unpacked wordpress-seo> > tests/golden/text.tsv` checks the text helpers against Yoast's own code; `reference/sitemaps.sh` (the same oracle, over a fresh `db.sh up`) records the sitemaps in four states, the rows they are built from and the renderer's URL escaping into `tests/golden/sitemaps.tsv`, `sitemap-rows.tsv` and `sitemap-urls.tsv`, and `php reference/url-golden.php < reference/sitemaps-urls.list > tests/golden/url.tsv` records PHP's `parse_url()` and `FILTER_VALIDATE_URL` for the same URLs; `reference/wiring.sh` (the same oracle) records the routes of `reference/wiring.list` into `tests/golden/wiring.tsv`; its fuzz targets are `text`, `sitemap` and `json` (`cargo +nightly fuzz run sitemap`)
- Elementor: `ports/plugins/elementor/reference/golden.sh` (HyScribe's PHP oracle over a fresh fixture database) records the pages, their script tags, the controls and the stylesheet orders; `php reference/php-golden.php > tests/golden/php.tsv` checks the PHP rules it reads values by
- Contact Form 7: with HyScribe's PHP oracle up over a fresh fixture database, `ports/plugins/contact-form-7/reference/golden.sh` writes `tests/golden/` (a must-use plugin captures `wp_mail()` instead of sending): among them the shortcode on a page and in a feed, the activation's rows and submissions sent over HTTP to the feedback route with the mail they send and the text `wp_hash()` signs under `wpcf7_submission` (`submit-golden.php`, which saves its forms for the run and deletes them after; the must-use plugin defines `wp_hash()` as core does to log that text)
- Twenty Twenty-One's pages: `ports/themes/twentytwentyone/reference/golden.sh` into `tests/golden/pages.tsv` (HyScribe's PHP oracle over a fresh fixture database); its luminance: `php reference/luminance-golden.php <theme>/classes/class-twenty-twenty-one-custom-colors.php > tests/golden/luminance.tsv`, fuzzed with `cargo +nightly fuzz run luminance`

The head, footer and template tag goldens recorded with Hello active (`classic-head-hello-elementor.tsv`, `theme-tags-hello-elementor.tsv`) stay in HyScribe, which tests its host against them with a stand-in playing Hello's callbacks.

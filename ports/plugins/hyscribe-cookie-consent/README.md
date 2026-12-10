# HyScribe Cookie Consent

Drop-in port for CookieYes 3.5.10 by CookieYes (WebToffee), GPLv3 or later.

HyScribe Cookie Consent is a HyScribe plugin that ports the WordPress plugin CookieYes | GDPR Cookie Consent (slug `cookie-law-info`). HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: CookieYes | GDPR Cookie Consent 3.5.10, https://wordpress.org/plugins/cookie-law-info/
- Pinned archive: https://downloads.wordpress.org/plugin/cookie-law-info.3.5.10.zip (SHA-256 54b677736a65fd813246f1c71a398b6799746ee034cbee337223556fd156c604)
- Original authors and copyright holders: plugin header author: CookieYes; readme contributors: webtoffee and cookieyesdev; the notice in cookie-law-info.php reads "Copyright 2018  WebToffee" and license.txt "Copyright 2018 by the contributors".
- Original licence statements, as the original gives them: readme.txt says "License: GPLv3" (http://www.gnu.org/licenses/gpl-3.0.html); the header of cookie-law-info.php says "License: GPLv3" while its notice names the GNU General Public License, version 2, with no "or later"; license.txt says "either version 3 of the License, or (at your option) any later version" and holds the GPL version 3 text. The plugin therefore declares GPLv3 or later in license.txt, which this port relies on.
- This port is AGPL-3.0-or-later. The original's notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe Cookie Consent is an independent port. It is not made, endorsed, sponsored or supported by CookieYes, WebToffee or the other authors of the original, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, hooks and the `cky` markup) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

The banner of a site that runs CookieYes on its own, without the CookieYes web app (`hyscribe-plugin-cookie-consent`, SDK 0.7): it reads what the original stored, its options `cky_settings` and `cky_banner_template` and its tables `cky_banners`, `cky_cookie_categories` and `cky_cookies`, and prints what the original prints on the front end: the banner script with `_ckyConfig` (the categories and their cookies, the banner's settings and styles, the tags, the shortcodes' answers, the providers to block and the language) and `_ckyStyles`, the rule that hides the banner's markup until the script builds it, and the banner's template, with the decision of whether to show it (no banner when the site is connected to the web app, when no banner is active or has a template in the language, and in the page builders' previews). The script blocking and the consent cookie are the banner script's own work, packaged unchanged as `lite/frontend/js/script.js`. Checked against PHP on the pages of 21 recorded states (the default install, a second law, other languages, categories and cookies with providers, odd category names, a classic banner, custom texts and settings, junk in the options and tables, and the preview requests), byte for byte, and on 788 recorded cases of the functions the port repeats (`sanitize_text_field()`, `sanitize_textarea_field()`, `sanitize_hex_color()`, `cky_sanitize_color()`, `cky_sanitize_text()`, `cky_sanitize_bool()`, `wp_kses()` for text, `absint()`, `html_entity_decode()`, `sanitize_title()`, `stripslashes()`, `cky_array_search()` and the language and settings helpers); fuzz targets `json`, `php` and `shortcodes`.

Not ported, and listed rather than faked:

- Everything that talks to the CookieYes web app or any outside service: the connection and its account, the cloud banner script, the cookie scanner, the consent log upload, the Google Consent Mode, the WP Consent API bridge, the `wca` script and the wp-google-maps integration. A connected site shows no banner here.
- The admin screens (`lite/admin/dist` is a built React bundle with no source), the REST API, the cache, the upgrades, the review and feedback prompts and the legacy code. Activation makes what the original's first run makes (`reference/install.sh` records it): `cky_settings`, the three tables through `dbDelta()` (the manifest's `[database] own`), the GDPR and CCPA banners, the five default cookie categories and the English banner template, each only where the site has none; the original's other first run options (its versions, its activation flags and the Google Consent Mode settings) are not written, and the default language is English whatever the site's locale.
- The generation of the banner's template (the original writes it when the banner is saved): the port prints the stored one.
- `wp_kses()` for the rich texts: the SDK has no call for it, so markup in a category name, description or text is dropped and its text kept, where the original keeps the tags of `cky_allowed_html()`. Only text without markup matches PHP.
- The `cky_language_map` filter, the translation plugins (WPML and Polylang) and the customizer and Divi preview checks that need constants the SDK does not give.
- The minified `script.min.js` and the other scripts of `lite/frontend/js`; the banner script is the readable `script.js`.

Host features the SDK lacks for the rest: a `wp_kses()` call, a writing database interface that keeps the transients the original keeps its reads in, cookies, and an admin page that takes scripts and nonces.

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- its own PHP (lite/, legacy/): GPLv3 or later by license.txt; ported in part
- the data files of lite/ (default banner settings, texts, category names and shortcode markup): the same; taken as copies under `src/data`
- lite/frontend/js/script.js and lite/frontend/images/*.svg: the same; packaged under `public/`
- lite/frontend/js/script.min.js, gcm.js, wca.js and wp-google-maps.js (and their `.min.js`): the same; not taken
- lite/admin/dist (the admin's React bundle, built without its source) and the admin's images and styles, and the legacy folder's media: not taken

Tested natively against the SDK's test host.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

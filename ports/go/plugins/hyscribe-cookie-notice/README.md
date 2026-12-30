# HyScribe Cookie Notice

Drop-in port for Cookie Notice & Compliance 3.1.22 by Hu-manity.co, MIT.

HyScribe Cookie Notice is a HyScribe plugin, written in Go, that ports the local cookie consent banner of the WordPress plugin Cookie Notice & Compliance ("Cookie Compliance for WordPress", formerly Cookie Notice). HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Cookie Notice & Compliance 3.1.22, https://wordpress.org/plugins/cookie-notice/
- Pinned archive: https://downloads.wordpress.org/plugin/cookie-notice.3.1.22.zip (SHA-256 ccc8a09915044105f409cf82545ac992532f4fb7f03346d636d7b0e04dc2a8c9)
- Original author: Hu-manity.co (plugin header and readme).
- Original licence: MIT. The plugin header and its readme.txt say "License: MIT License", and the header holds the notice: Copyright (C) 2026, Hu-manity.co.
- This port is AGPL-3.0-or-later. A package carries the MIT notice in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

HyScribe Cookie Notice is an independent port. It is not made, endorsed, sponsored or supported by Hu-manity.co, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the options `cookie_notice_options`, `cookie_notice_status`, `cookie_notice_privacy_consent` and `cookie_notice_version`, the cookie `cookie_notice_accepted`, the script and style handles, the settings page slug `cookie-notice`, the shortcodes and the `cn-` and `cookie-notice` classes) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

The banner as the plugin shows it when it is not connected to the vendor's Cookie Compliance service, as a Go plugin component built with TinyGo (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), matched against PHP Cookie Notice 3.1.22 on WordPress 7.2 over 29 option states, 744 recorded rows (591 function rows, 121 pages, 29 states, 3 settings screens), and its own copies of PHP and WordPress functions (`esc_url_raw()`, `json_decode()` and `json_encode()`, `intval()`, string conversion, `stripcslashes()`, `sanitize_html_class()`, `esc_attr()`, `esc_textarea()`, `shortcode_parse_atts()`) against 284 more:

- The banner on `wp_footer` and `login_footer` at priority 1000: its markup, text, buttons, privacy policy link, revoke button, position, colours and opacity, its classes and effects, through `wp_kses_post()` as PHP prints it.
- When it shows: the consent cookie `cookie_notice_accepted` and the `hu-consent` cookie, the bot detection (its crawler pattern), the preview and page builder parameters, the logged in and conditional display rules (pages, page types, post types and taxonomies).
- The front end script `js/front.min.js` and stylesheet `css/front.min.css` with the inline `cnArgs` settings, in the head or the footer as set; the scripts are also loaded on a page whose content has `[cookies_revoke]`.
- The script blocking code printed after consent: the head code on `wp_head` and the body code on `wp_print_footer_scripts`, through `wp_kses()` with the plugin's allowed tags.
- The body classes `cookies-set`, `cookies-not-set`, `cookies-accepted` and `cookies-refused`.
- The shortcodes `[cookies_accepted]`, `[cookies_revoke]` and `[cookies_policy_link]` with their attributes, `shortcode_parse_atts()` as WordPress runs it.
- The options with their defaults and the upgrade of a stored row, on activation as the plugin writes them (`cookie_notice_options`, `cookie_notice_status`, `cookie_notice_privacy_consent`, `cookie_notice_version`).
- The settings page (Compliance, `admin.php?page=cookie-notice`) for `manage_options` with the classic form's fields, and its save and reset through `options.php` with `validate_options()`'s rules, the sync to `wp_page_for_privacy_policy` included.
- Fuzz targets (`go test -fuzz`): `FuzzShortcodes`, `FuzzEntityDecode`, `FuzzCrawler`, `FuzzOptions`, `FuzzSave` and `FuzzEscURL`.

## Not ported

Everything tied to the vendor's Cookie Compliance service is left out, and the port makes no outbound call:

- The connection to the service: the app id and key, the welcome and connect screens, the React admin and its REST routes, the account, license and Domain Info features, the consent records and their logging, the dashboard widget and analytics.
- The service's script blocking engine and autoblocking, the Google Consent Mode and WP Consent API bridges, the AMP and caching plugin integrations, and the vendor's banner script. A site stored as connected (status `active`) shows nothing and prints no blocking code, where PHP would load the service's banner.
- The admin notices, review and update prompts, the deactivation survey and the plugin row links.
- The settings form shows the classic interface always; its show and hide toggles need the plugin's admin script, which is not served, so a field the stored values hide stays hidden until the form is saved. The Compliance Integration section, the script blocking engine, autoblocking, the conditional display editor and the Pro features rows are not shown; conditional rules already stored are kept and applied.
- Texts are English only; the translate write of the stored texts happens on activation only.

## Differences

- The shortcodes' content runs through the port's own `do_shortcode()` over the plugin's three shortcodes only: other shortcodes inside `[cookies_accepted]` are left as written, and a shortcode inside an HTML attribute is not run.
- A save posted without the Save or Reset button is taken as a save of the form.
- The menu position is 100: the host takes an integer, where PHP's is the string `99.300`.
- A site stored as connected to the Cookie Compliance service (status `active`) shows no banner and no blocking code, where PHP loads the service's banner script.
- The `hu-consent` cookie is read as sent, as the host does not add slashes to cookies.

## Waits on the host

- `wp_print_footer_scripts` is not fired to extensions, so the body blocking code is not printed.
- `login_enqueue_scripts` is not fired to extensions, so the banner's script and stylesheet are not loaded on the login screen. `login_footer` is fired from HyScribe 0.2.9 on as a sensitive hook, which the site's owner approves on the Permissions screen; while it is not approved the banner does not show there.

## Testing

- `go test -cover ./cn/` runs every golden row against the port's code natively, with the host's answers PHP recorded; `go vet ./cn/` and `gofmt -l .` are clean.
- `reference/helpers-golden.php` records `tests/golden/helpers.tsv` (see its header). `reference/golden.sh` records the other goldens in HyScribe's PHP oracle (see its header); `reference/e2e.sh` installs the package into a HyScribe release over a fresh fixture database and compares the pages of every state, the settings screen as the administrator and an editor, and three saves through `options.php` with the goldens.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

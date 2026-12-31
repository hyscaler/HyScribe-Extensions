# HyScribe CF7 Redirect: Redirection for Contact Form 7

Drop-in port for Redirection for Contact Form 7 3.2.20 by Themeisle, GPLv3 or later.

HyScribe CF7 Redirect is a HyScribe plugin, written in Go, that ports the redirect action of the WordPress plugin Redirection for Contact Form 7 to the forms of HyScribe Contact Forms, the port of Contact Form 7. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Redirection for Contact Form 7 3.2.20, https://wordpress.org/plugins/wpcf7-redirect/
- Pinned archive: https://downloads.wordpress.org/plugin/wpcf7-redirect.3.2.20.zip (SHA-256 1910e424624415c5472c43fa372b0a91b96c175a5b13dfed22a5ee815d159158)
- Original author: Themeisle (plugin header), with the contributors codeinwp, themeisle, yuvalsabar and regevlio (readme).
- Original licence: GPLv3 or later. The plugin header and its readme.txt say "License: GPLv3 or later" with the GPL version 3 as the licence URI.
- This port is AGPL-3.0-or-later, which section 13 of the GPL version 3 allows. A package carries the plugin's front end script and stylesheet, its own work under the same licence, and the notice in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES). None of the archive's bundled libraries is shipped.

## Independence

HyScribe CF7 Redirect is an independent port. It is not made, endorsed, sponsored or supported by Themeisle or by the authors of Contact Form 7, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the post type `wpcf7r_action` and its meta, the shortcodes, the hooks, the script and style handles `wpcf7-redirect-script` and `wpcf7-redirect-script-frontend`, the `wpcf7r` script object and the settings page slug `wpc7_redirect`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

A Go plugin component built with TinyGo (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), matched against PHP Redirection for Contact Form 7 3.2.20 with Contact Form 7 6.2.6 on WordPress 7.2 over 34 recorded cases (23 submissions and 11 shortcodes):

- The redirect action, on `wpcf7_before_send_mail` and `wpcf7_feedback_response` as PHP runs it: a form's active actions read from the `wpcf7r_action` posts and their meta in PHP's order, then a page's permalink or an external URL with the form's mail tags replaced, its scheme checked, the submitted fields added as a query (all or the chosen ones, raw or encoded) or posted as a hidden form, the delay, a script to run after and a new tab; the `redirect` entry the front end script reads in the feedback answer.
- The honeypot action's entry in the answer, as PHP gives it.
- The legacy action types (`send_mail`, `fire_script`, a type in other letter cases) read as PHP reads them, without writing the migrated type back.
- The shortcodes `[get_param]`, `[wpcf7r_posted_param]` and `[qs_date]`.
- The front end script and stylesheet from the verified archive, enqueued where Contact Form 7's script is, with the `wpcf7r` object.
- A settings page, Redirection in the admin menu (`manage_options`), listing each form's actions and their settings.
- Fuzz targets (`go test -fuzz`): `FuzzParseStr`, `FuzzReplaceTags`, `FuzzAllowedScheme`, `FuzzMultiply` and `FuzzJSON`.

## Not ported

- The actions other than the redirect: Send Mail (an HTML mail by default, which the host does not send), Fire Script (only offered with the legacy option), Save Lead and its leads list, the GDPR data erase request and Send to API.
- The honeypot's field and its check: they are added through `wpcf7_contact_form_properties` and a form tag of their own. Contact Forms fires the first and, since 6.2.6-7, takes form-tag types from other extensions, but this port does not use them yet. A honeypot for HyScribe's forms is HyScribe CF7 Honeypot (`hyscribe-cf7-honeypot`), the port of CF7 Apps' `[honeypot]`.
- Editing actions: the settings page lists the stored actions and does not change them; SDK 0.9 lets an extension write its posts from its admin pages (`post_writes`), which the port does not use yet. Actions are made on a PHP site, or written to those posts and meta.
- The paid add-ons and their licence checks, the Themeisle SDK, its survey and feedback screens, the AI features, the debug mode, the admin notices and the migration screens.
- The filters `wpcf7r_manipulate_cf7_response_object` (its argument is the PHP object) and `shortcode_atts_wpcf7-redirect`.
- The redirect of a form posted without Contact Form 7's script (`non_ajax_redirection()` on `wpcf7_submit`, which prints a script setting `window.location` or calling `window.open()` in the head of the page posted back, through the filter `wpcf7_redirect_url`): such a page shows the form's message and stays.

## Waits on the host

- A page style that needs another is not enqueued: the front end stylesheet is registered without PHP's dependency on Contact Form 7's, which is enqueued before it, so the page prints them in PHP's order.
- `do_shortcode()` is not available to extensions: a shortcode in an external URL is left as written.
- The settings page is a top level menu item, where PHP adds it under Contact Form 7's Contact menu: the host refuses a page under another extension's menu ("wpcf7 is not a menu").
- `current_time( 'T', true )` answers UTC where PHP's `gmdate()` prints GMT: `[qs_date]` writes GMT out itself.

## Differences

- A special mail tag (`[_site_url]`, `[_date]` and the others), a `_raw_` or `_format_` tag or a scheme written with entities in an external URL gives no redirect, where PHP replaces it.
- A form's posted price fields that are not numbers keep their value where PHP stops with a type error.

## Testing

- `go test -cover ./rd/` runs every golden row against the port's code natively, with the host's answers PHP recorded; `go vet ./...` and `gofmt -l .` are clean.
- `reference/golden.sh` records `tests/golden/cases.jsonl` in HyScribe's PHP oracle (see its header), with both plugins active through `reference/oracle.php` and the cases of `reference/cases.php`.
- `reference/e2e.sh` installs the Contact Forms package and this one into a HyScribe release over the same fixture database, mail going to `reference/smtp-sink.php`, and compares every submission's feedback answer, the shortcodes and the settings page with the goldens.

## Checked in a browser

`reference/browser.sh <HyScribe checkout> <release archive> <contact forms .hyx> <package> [report folder]` reuses the Contact Forms port's browser check (the `Browser` class of its `reference/browser.py` drives the headless Chromium of HyScribe's pinned screenshot image) for each scenario of `reference/browser.py`, served once by PHP WordPress with Contact Form 7 6.2.6 and Redirection for Contact Form 7 3.2.20 and once by a HyScribe release with the Contact Forms package and this one, each over a fresh fixture database. Each scenario stores the form's redirect action as Redirection stores it, types into the form, sends it, and keeps the page's script and style tags, the feedback answer, the main frame's navigations, the final URL and page, the windows opened, the delay before the redirect, the message and tips shown and the console's errors. An external test site on the same network shows what it was sent. The script exits 1 when the sides differ beyond the known differences. It takes `CF7_ZIP` and `RED_ZIP` for the pinned archives, HyScribe's `db.sh` variables, `CF7R_BROWSER_NAME` for its containers' names and `HYSCRIBE_SHOTS_IMAGE` for the browser's image.

With HyScribe 0.2.8 and the change that serves an active plugin's public files, released in v0.2.9, PHP and HyScribe match in every scenario with JavaScript, with no console errors on either side:

- To a page: the browser ends on `http://wp.test/?page_id=101`, the Thanks page.
- To a page with the fields as a query: `http://wp.test/?page_id=101&your-name=Ada%20Lovelace&your-email=ada@example.test&your-subject=Engines%20&%20more&your-message=A%20note%20on%20the%20analytical%20engine.`
- To an external URL with a mail tag and two chosen fields, encoded: `http://ext.test/thanks?name=Ada+Lovelace&your-email=ada%40example.test&your-subject=Engines%20%26%20more`.
- Posted to an external URL: the test site receives `POST /pay?sum=5&qty=2` with `sum=10&qty=2&your-name=Ada+Lovelace`.
- In a new tab: `window.open()` is called with `http://wp.test/?page_id=101` and a new page opens there, while the form's page stays with "Thank you for your message. It has been sent."
- With a delay of 2 seconds: the redirect starts 2 seconds after the feedback answer.
- An invalid submission: no redirect, "One or more fields have an error. Please check and try again." and the email field's tip "Please enter an email address."

Without JavaScript the sides differ, as the port leaves out the non-AJAX fallback:

- JavaScript off: both pages posted back show "Thank you for your message. It has been sent."; PHP's head also carries `window.location="http:\/\/wp.test\/?page_id=101&your-name=..."`, which a browser without JavaScript does not run, and HyScribe's page carries none.
- Contact Form 7's script refused, the page's other scripts running: PHP's page posted back sends the browser on to the Thanks page with the fields as a query; HyScribe's stays on the form with its message.

HyScribe 0.2.8 itself answered the plugins' scripts 404, so the form posted back without JavaScript, as in the second case. HyScribe serves an active plugin's public files from v0.2.9 on.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

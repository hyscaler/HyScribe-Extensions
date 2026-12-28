# HyScribe MC4WP: Mailchimp for WordPress

Drop-in port for MC4WP: Mailchimp for WordPress 4.15.1 by ibericode, GPL-3.0-or-later.

HyScribe MC4WP is a HyScribe plugin, written in Go, that ports the sign-up forms of the WordPress plugin MC4WP: Mailchimp for WordPress and their submission to Mailchimp. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: MC4WP: Mailchimp for WordPress 4.15.1, https://wordpress.org/plugins/mailchimp-for-wp/
- Pinned archive: https://downloads.wordpress.org/plugin/mailchimp-for-wp.4.15.1.zip (SHA-256 2187a4553dc593a40d7e15bff29a11241f6ee32149e9ec9dc6302585dea355f2)
- Original author: ibericode, Danny van Kooten (plugin header and readme).
- Original licence: GPL-3.0-or-later. The plugin header and its readme.txt say "License: GPL-3.0-or-later", and the header's notice grants "version 3 of the License, or (at your option) any later version".
- This port is AGPL-3.0-or-later, which section 13 of the GPL version 3 allows. A package carries the plugin's notice and the MIT notices of the scripts it bundles in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

HyScribe MC4WP is an independent port. It is not made, endorsed, sponsored or supported by ibericode or by Mailchimp (Intuit), and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the options `mc4wp`, `mc4wp_integrations` and `mc4wp_form_stylesheets`, the post type `mc4wp-form` and its meta, the shortcodes, the blocks `mailchimp-for-wp/form` and `mailchimp-for-wp/campaigns`, the REST route `mc4wp/v1/form`, the cron event, the hooks, the script and style handles, the settings page slug `mailchimp-for-wp` and the `mc4wp-` classes) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

A Go plugin component built with TinyGo (SDK 0.8), matched against PHP MC4WP 4.15.1 on WordPress 7.2 over 91 recorded cases (20 renders, 45 submissions, 9 comment form states, 5 REST submissions, 5 background subscriptions, 3 settings saves, 3 settings pages and the daily refresh), every request PHP sent to a fake Mailchimp API included, and its own copies of PHP and WordPress functions against 1301 more rows:

- The sign-up forms through `[mc4wp_form]`, the `mailchimp-for-wp/form` block and the `mc4wp_output_form` call: the form's markup, its settings and messages, the dynamic content tags (`{email}`, `{current_url}`, `{current_path}`, `{date}`, `{time}`, `{language}`, `{ip}`, `{user}`, `{post}`, `{data}`, `{cookie}`, `{subscriber_count}`, `{response}`), the honeypot and time fields, the hidden lists field, the response before or after the fields, the stylesheets and the form themes.
- Form submission, on any page and on `mc4wp/v1/form`: the honeypot and time checks (the plugin sends no nonce: its forms are for visitors), required fields and email validation, the lists chosen in the form, merge fields formatted by type (address, birthday, date, language, boolean), interest groups, marketing permissions, tags, double opt-in, update existing, replace interests and update only empty fields; the success, error and "already subscribed" messages, the redirect URL and the JSON answer.
- The comment form's checkbox (`comment_form_submit_field` and `comment_form`), with its label, default state, lists and CSS reset.
- The background subscription job `mc4wp_integration_subscribe` for the comment and registration forms, so jobs PHP queued run.
- The daily refresh `mc4wp_refresh_mailchimp_lists`, scheduled on activation as PHP schedules it, and the lists, merge fields and interests cache.
- The campaign archive: `[mc4wp_campaigns]` and the `mailchimp-for-wp/campaigns` block.
- The options with their defaults (`mc4wp`, `mc4wp_integrations`), and the settings page (`admin.php?page=mailchimp-for-wp`, `manage_options`) for the API key, its connection status and the lists overview, saved through `options.php` with `MC4WP_Admin::save_general_settings()`'s rules.
- The plugin's own `mc4wp_*` filters and actions, applied and fired by the port through the SDK where PHP does.
- The forms' scripts and stylesheets from the verified archive, with the email typo checker.
- Fuzz targets (`go test -fuzz`): `FuzzFormMarkup`, `FuzzSubmittedFields` and `FuzzAPIAnswer`.

## The API key

- It is set on the settings page, MC4WP in the admin menu, and stored in the `mc4wp` option as PHP stores it, so a site moved from PHP keeps its key. PHP's `MC4WP_API_KEY` constant has no HyScribe equivalent.
- The page shows it obfuscated as PHP does; a save that posts the obfuscated value back keeps the stored key.
- The port never logs it and never prints it in a page, an answer or an error message. Mailchimp's errors are shown on the settings page with the request's method, URL and body and Mailchimp's answer, as PHP shows them; the `Authorization` header that carries the key is never part of them.

## Mailchimp's hosts

- Requests go to `https://<dc>.api.mailchimp.com/3.0/`, where `<dc>` is the data centre the key ends with. The manifest's `[http] hosts` grants `api.mailchimp.com` and `us1` to `us25.api.mailchimp.com`, as HyScribe matches hosts exactly, with no wildcard. A key of another data centre is refused by the host until the list is extended.
- Outbound requests need `HTTP_OUTBOUND=on` in the site's `.env`; without it every call to Mailchimp fails and the forms answer with their error message.

## Not ported

- Integrations with other plugins: Contact Form 7, WooCommerce, WPForms, Gravity Forms, Ninja Forms, BuddyPress, MemberPress, Events Manager, Easy Digital Downloads, Give, Ultimate Member, HTML Forms, AffiliateWP and the custom integration.
- The admin form editor and the integrations' settings screens. Forms are `mc4wp-form` posts whose content is the fields' HTML, with their settings in the `_mc4wp_settings` meta and their messages in `text_*` meta; the port reads them as PHP stores them, so forms made on a PHP site work as they are. New forms or edits are made on a PHP site, or written to those posts and meta.
- The sign-up form widget: SDK 0.8 has no widgets.
- Premium and e-commerce features, the tracking pixel, usage tracking, the debug log and its email on error, the admin notices and the form previewer.
- Remote calls left out: the opt-in usage tracking to mc4wp.com, the "Renew lists" button's refresh (the daily job still refreshes), the integrations' calls, and every call of the premium add-ons.
- The registration form's checkbox: `register_form` is not fired to extensions.

## Waits on the host

- `init` is not fired to extensions (hyscaler/HyScribe#85): submissions are handled on `parse_request`, before any page, which answers as PHP does for a form posted to a page.
- A block theme's pages do not fire `wp_footer` (hyscaler/HyScribe#81): the forms' scripts, the email typo checker and the URL fields' script print only with a classic theme.
- `comment_post` and `user_register` are not fired to extensions (hyscaler/HyScribe#76), so a ticked checkbox does not subscribe the commenter or the new user.
- `do_shortcode()` (hyscaler/HyScribe#87): a shortcode inside a form's content is left as written.
- `$_SERVER['HTTP_ACCEPT']` and `HTTP_ACCEPT_LANGUAGE` are not served: a submission asking for JSON is answered as a browser's, with the redirect, and `{language}` uses the site's locale.
- A logged in user's address is never served to extensions, by design, so the email field is not filled for a logged in user.
- `wp_redirect()` to another site is not available: a form's redirect URL must be on the site.
- `get_queried_object()` inside a shortcode on a block theme's page: `{post property="..."}` prints its default.
- Block render callbacks are not called by v0.2.8; the blocks render through `render_block_<name>`.

## Differences

- The page around a form on a block theme is texturized as PHP texturizes it, so a quote in a form's text turns curly in both; the goldens record the shortcode's own output.

## Testing

- `go test -cover ./mc/` runs every golden row against the port's code natively, with the host's answers and Mailchimp's PHP recorded; `go vet ./...` and `gofmt -l .` are clean.
- `reference/golden.sh` records `tests/golden/cases.jsonl` and `helpers.jsonl` in HyScribe's PHP oracle (see its header), with the fake Mailchimp server of `reference/fakemc` answering every API host on the oracle's network; nothing reaches Mailchimp and the test key is made for the run and masked.
- `reference/e2e.sh` installs the package into a HyScribe release over a fresh fixture database, beside the same fake server, and compares the pages, the posted forms, the REST route, the comment form, the settings page and every request the fake server logged with the goldens.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

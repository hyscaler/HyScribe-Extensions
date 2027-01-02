# HyScribe CF7 Webhook: CF7 to Webhook

Drop-in port for CF7 to Webhook 5.3.1 by Mário Valney, GPLv2 or later.

HyScribe CF7 Webhook is a HyScribe plugin, written in Go, that ports the WordPress plugin CF7 to Webhook to the forms of HyScribe Contact Forms, the port of Contact Form 7. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: CF7 to Webhook 5.3.1, https://wordpress.org/plugins/cf7-to-zapier/
- Pinned archive: https://downloads.wordpress.org/plugin/cf7-to-zapier.5.3.1.zip (SHA-256 2148e19012646372378a677f0d99a157971e6dcdb8655cefeb3e47782344928d)
- Original author: Mário Valney (plugin header and readme).
- Original licence: GPLv2 or later. The plugin header and readme.txt say "License: GPLv2 or later", and the archive carries the GPL version 2 as LICENSE.txt.
- This port is AGPL-3.0-or-later, as the original's "any later version" allows through version 3 of the GPL and its section 13 (HyScribe's ADR 0004). A package carries the plugin's Webhook tab style and script and Select2 4.0.9 (MIT, from its npm archive, the same bytes as the CDN copy the plugin loads), its own work under the same licence, and the notice in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES), which keeps the original's licence notice. The archive's `LICENSE.txt` is not shipped.

## Independence

HyScribe CF7 Webhook is an independent port. It is not made, endorsed, sponsored or supported by Mário Valney, by the authors of Contact Form 7 or by Zapier, and their names and marks belong to them. Compatibility identifiers (the plugin file `cf7-to-zapier/cf7-to-zapier.php` in `replaces`, the `_ctz_zapier` meta and its keys, the `ctz-webhook-*` field names of the Webhook tab, the hooks, the script and style handles `ctz-admin-script`, `ctz-admin-style`, `ctz-select2-script` and `ctz-select2-style`, the `CTZ_ADMIN` script object, the Ajax action `ctz_delete_uploads` and the cron hook `ctz_delete_expired_uploads`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

A Go plugin component built with TinyGo (SDK 0.9, `hyscribe:sdk@0.9.0`, checked with HyScribe 0.2.13), for the forms of HyScribe Contact Forms 6.2.6-5 or later, which hands a submission to `wpcf7_mail_sent` and `wpcf7_submission_result`. Matched against PHP CF7 to Webhook 5.3.1 with Contact Form 7 6.2.6 on WordPress 7.2 over 367 recorded rows (51 email checks, 61 status texts, 117 URL checks, 6 queries, 42 GET URLs, 8 JSON decodes, 18 textarea and 18 URL sanitizations, 39 requests with their answers, the error mail and 6 Webhook tabs) and the 11 forms of the browser check, whose PHP requests are replayed in `go test`:

- The Webhook tab of the form editor (`wpcf7_editor_panels`), the original's markup with its fields, accordions and the form's mail-tags for the tag list, its style and script, and Select2 for the error mail field.
- The save on `wpcf7_after_save`: the posted `ctz-webhook-*` fields sanitized as the original sanitizes them (URLs with their placeholders through `esc_url_raw()`, the error mail addresses through `filter_var()`'s email check, the accepted statuses as integers) and stored in the form's `_ctz_zapier` meta as PHP stores it, slashes included; a copied form takes its settings through `wpcf7_copy`. The settings read with their defaults, and the older `ctz_zapier` key.
- Sending on `wpcf7_mail_sent`: the special mail-tags of the settings and each form field's posted value through its pipes and free text, under the key its `webhook:` option names, each hook URL with its placeholders, the method (POST, PUT, PATCH, DELETE or GET with the data as a query), the custom headers and body template with mail-tags replaced, the JSON or form body, and the accepted statuses.
- The `wpcf7_skip_mail` setting: the form's own mail is skipped unless "Send mail as usual" is on.
- A failed webhook: the submission marked failed through `wpcf7_submission_result` with the form's `mail_sent_ng` message, the error mail through the host's mail to the settings' addresses, and the original's `ctz_*` filters and actions (`ctz_hook_url`, `ctz_post_request_args`, `ctz_trigger_webhook`, `ctz_post_request_result`, `ctz_trigger_webhook_errors` and the others), with the request and result as JSON.
- The plugin's own refusal of internal addresses (`wp_http_validate_url()`), kept before the host's own checks.
- The admin notice asking to activate Contact Form 7, and deactivation unscheduling `ctz_delete_expired_uploads`.
- Fuzz targets (`go test -fuzz`): `FuzzJSON`, `FuzzScan`, `FuzzBody`, `FuzzAddresses` and `FuzzSpecialTags`.

## Not ported

- Files: Contact Forms takes no file fields, so a submission has no uploads to send. The settings that send them (file content, the media library, deleting after a time) are saved and kept but unused, the "Delete all files" button is disabled and its Ajax action refuses with 501 after the nonce and capability checks, the tab says the port keeps no files in place of the uploads summary, and no cron event is scheduled. Files the PHP plugin kept stay where they are.
- The community templates the plugin loads from its author's website: `templates.json` is an empty list, so the template list shows none.
- The `[_url]`, `[_date]` and `[_time]` special mail-tags and the post and logged in user ones where Contact Forms does not answer them: a webhook that names one fails visibly, where PHP sends their values.
- The Contact Form 7 Multi-Step Forms integration and the debug helpers.

## Waits on the host

- Each webhook host must be approved by the site's owner: the manifest asks for `[http] dynamic`, and a host is approved with `hyscribe plugin grants hyscribe-cf7-webhook --approve http.hosts:<host>` (or the Permissions screen) with `HTTP_OUTBOUND=on`. A host not yet approved fails the submission, and the error mail names it as pending.
- Select2's stylesheet is registered without its dependency, and the inline script with the form's tags is added on `admin_enqueue_scripts`: the host serves neither style dependencies on hs-admin nor inline scripts added inside the `wpcf7_editor_panels` filter.
- `sanitize_textarea_field()`, `esc_url_raw()`, `wp_specialchars_decode()` and `get_status_header_desc()` are not served to extensions, so the port has its own, checked against PHP's.

## Differences

- Redirects: the host follows at most 5, for GET and HEAD only; PHP follows 10 and turns a redirected POST into a GET.
- The host's client sends `Accept-Encoding: identity` and no `Accept`, where PHP's cURL sends `Accept: */*` and its encodings. A header the host keeps for itself or whose name is not a token fails the request.
- The host resolves the hook's name itself and refuses private addresses with no exemption for the site's own home, where PHP's check lets a URL on the home's host through.
- A posted field that holds a list inside a list fails the webhook, where PHP stops with a fatal error; a field that cannot be encoded fails it for each URL.
- The tags offered on a new form are those of Contact Form 7's default template.
- The exception passed to the original's error hooks is the failure as JSON.
- An empty header value is dropped, as cURL drops it in PHP.
- The Ajax delete with a valid nonce answers 501, where PHP answers 200 with nothing to delete.

## Testing

- `go test -cover ./wh/` runs every golden row against the port's code natively (97.5% of statements), with the host's answers PHP recorded; `go vet ./...` and `gofmt -l .` are clean.
- `reference/golden.sh` records `tests/golden/cases.jsonl` in HyScribe's PHP oracle (see its header), with both plugins active through `reference/oracle.php` and the cases of `reference/cases.php`, which rolls back what it saves.

## Checked in a browser

`reference/browser.sh <HyScribe checkout> <release archive> <contact forms .hyx> <package> [report folder]` saves the 11 forms of `reference/browser.py` with their webhook settings, served once by PHP WordPress with Contact Form 7 6.2.6 and CF7 to Webhook 5.3.1 and once by a HyScribe release with the Contact Forms package and this one, each over a fresh fixture database, and sends each to the feedback route. A local receiver on an internal test network keeps every webhook request; nothing reaches outside. It compares the answers, the requests' methods, paths, headers and bodies, the error mails and the stored `_ctz_zapier` meta, then the Webhook tab, its save, a second save, a copy and the delete action's checks, and the tab in a headless Chromium (Select2, the accordions, the tag list, the console). PHP's side is written to `tests/golden/requests.jsonl`.

With HyScribe 0.2.13 both sides match: the same requests for the default body, a custom body sent with PUT, GET with the data as a query, a text body sent with PATCH, a 500 answer, a GET with a text body, two hooks of which the first answers 404, a private address, a 404 the form accepts, an inactive webhook and one without a URL; the same mails and meta. Only the transport headers named above differ.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

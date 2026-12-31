# HyScribe CF7 Honeypot

Drop-in port for the honeypot of CF7 Apps 3.10.0 by CF7 Apps, GPL-2.0-or-later.

HyScribe CF7 Honeypot is a HyScribe plugin that ports the honeypot app of the WordPress plugin CF7 Apps (formerly Honeypot for Contact Form 7) to HyScribe, on HyScribe Contact Forms. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: CF7 Apps 3.10.0, https://wordpress.org/plugins/contact-form-7-honeypot/
- Pinned archive: https://downloads.wordpress.org/plugin/contact-form-7-honeypot.3.10.0.zip (SHA-256 dac64aa60b170a634e4ccba910c4657108453a2af378140ffd4eef6d4b1dbf52)
- Original author: CF7 Apps (plugin header); readme contributor: wpexpertsio. It grew out of Honeypot for Contact Form 7 by Ryan McLaughlin (its license.txt).
- Original licence: GPL-2.0-or-later. The plugin header and readme.txt say "License: GPLv2 or later" (License URI https://www.gnu.org/licenses/gpl-2.0.html), and license.txt gives version 2 "or (at your option) any later version".
- This port is AGPL-3.0-or-later. A package carries the original's readme.txt and front end stylesheet under the original's licence; see [NOTICE](NOTICE).

## Independence

HyScribe CF7 Honeypot is an independent port. It is not made, endorsed, sponsored or supported by CF7 Apps, by Ryan McLaughlin or by the authors of Contact Form 7, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the `[honeypot]` form-tag and its options, the option names, the markup's classes, the style handle `cf7apps-honeypot-frontend` and the hooks) keep the original's names so that sites, forms and other plugins keep working.

## What is ported

The honeypot as CF7 Apps runs it with the dynamic honeypot off, its default (`legacy-honeypot/includes/`), as a plugin component (`hyscribe-plugin-cf7-honeypot`, SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later) on HyScribe Contact Forms 6.2.6-7 or later, matched against PHP CF7 Apps 3.10.0 with Contact Form 7 6.2.6 on WordPress 7.2 over 87 recorded cases (65 form-tags in nine settings states, 22 submissions):

- The `[honeypot]` form-tag, registered through Contact Forms' `hyscribe_wpcf7_form_tag_types` with `name-attr` and `not-for-mail`, and `do-not-store` unless the settings store its value, and printed through `hyscribe_wpcf7_form_tag_html`: the hidden field in its wrapper, its accessibility label, the placeholder (its first value or the settings'), the options `id`, `class`, `wrapper-id`, `validautocomplete`, `move-inline-css` (the container's style in an inline stylesheet of its own rather than a `style` attribute), `nomessage`, `timecheck_enabled` and `timecheck_value`, matched as `WPCF7_FormTag::get_option()` matches them, the field's validation error, and the filters `wpcf7_honeypot_accessibility_message`, `wpcf7_honeypot_container_css` and `wpcf7_honeypot_html_output` with PHP's arguments.
- The time check: the hidden `-time-start` and `-time-check` fields where it is on for the form-tag or in the settings, and the check of the seconds a submission took against them.
- The spam check on `wpcf7_spam` at 10: a submission that filled in a honeypot or came sooner than its time check is spam, each such submission counted in the app's `honeypot_count` (or the older settings' count) and in `cf7apps_honeypot_weekly_counts` by the week's Monday in the site's time zone, at most 52 weeks; the app's `is_enabled` turns it off.
- The silent answer on `wpcf7_feedback_response` at 20: where the settings ask for it and the honeypot caught the spam, the answer says the mail was sent, with the form's `mail_sent_ok` message through `wpcf7_display_message`.
- The settings read from CF7 Apps' `cf7apps_settings` as `honeypot4cf7_get_config()` reads them, or from the older `honeypot4cf7_config` with its defaults, written back as PHP writes it; `cf7apps_pre_save_app_settings` applied to each save.
- Activation: the older settings moved into `cf7apps_settings` and deleted, or the defaults saved where neither is set. Uninstalling deletes `honeypot4cf7_config`, as PHP's uninstall hook does.
- The front end stylesheet `cf7apps-honeypot-frontend` (empty, from the verified archive) on `wpcf7_enqueue_scripts`, outside the admin.
- Fuzz targets `json` and `fields`.

## Differences from PHP

- The placeholder is escaped. PHP prints it as it is, so a form editor's placeholder could add markup to the page; the port prints it through `esc_attr()`. A placeholder without `&`, `<`, `>` or quotes prints as PHP's.
- The silent answer's message is the form's `mail_sent_ok` through `wpcf7_display_message` with its tags taken out, without the mail-tags `wpcf7_mail_replace_tags()` replaces in it.
- The spam check's log entry ("Something is stuck in the honey.", "Honeypot detected form submitted too fast") is not added to Contact Forms' spam log: an extension's `wpcf7_spam` callback answers only whether it is spam. The silent answer reads whether the honeypot caught the request's submission from the port itself instead.
- With the dynamic honeypot on (`enable_dynamic_honeypot`), the port still prints and checks the static field. Its per-visitor sessions and signed time tokens are not ported: the token is `hash_hmac( 'sha256', ..., wp_salt( 'cf7apps_honeypot' ) )`, which SDK 0.9 does not compute (its `wp_hash_scheme()` is MD5 and its SHA-256 HMAC is under the `auth` salt only), so the port could not read PHP's tokens nor PHP the port's.

## Not ported

- The settings screens: Contact, Honeypot (`honeypot4cf7`, with its General and Forms tabs) and CF7 Apps' own React settings page. SDK 0.9 adds an extension's admin page under a core menu or its own only, not under Contact Form 7's `wpcf7` menu, which another extension adds. The settings are set on a PHP site or written to `cf7apps_settings`.
- The dynamic honeypot (above), its refill script and its `wpcf7_posted_data`, `wpcf7_refill_response` and `wpcf7_feedback_response` callbacks at 10 and 20, which do nothing with it off.
- The form-tag generator in Contact Form 7's editor, the configuration validator's honeypot check, the admin notices and the welcome screen.
- The other apps of CF7 Apps (hCaptcha, entries, redirection, webhooks, conditional fields, multi-step forms, payments, the AI form generator, the weekly summary mail), Freemius, the payment teasers and everything that calls out to the vendor.

Tested natively against the SDK's test host.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

# Changelog

Every release note of this port carries the credit line below.

## 3.2.21-1 (unreleased)

Drop-in port for Redirection for Contact Form 7 3.2.21 by Themeisle, GPLv3 or later.

- Follows Redirection for Contact Form 7 3.2.21, pinned by its archive's SHA-256, with the goldens recorded again from it. Its changes (class guards, the non-AJAX redirect reading the stored response, a licence fix in its Fire Script action, the password form-tag generator, the survey script and the admin script and styles) change nothing the port answers; the admin script and styles it ships are those of 3.2.21.
- The form editor's Actions panel: the redirect and honeypot actions drawn as PHP draws them, and added, copied, deleted, reordered and saved with the form through its Ajax actions and `wpcf7_after_save`, with PHP's nonces, capability checks and private `wpcf7r_action` posts and meta. HyScribe 0.2.15 refuses an extension's private post, so adding and copying an action answer 501 there and a save keeps an action's title; see the README.
- The honeypot action's fields on the form (`wpcf7_contact_form_properties`, with the form-tag types of HyScribe Contact Forms 6.2.6-7 and later) and its check on `wpcf7_validate`, with PHP's markup, styles and message.
- Built for SDK 0.9 against HyScribe 0.2.15's interface, and checked with HyScribe Contact Forms 6.2.6-9.

## 3.2.20-1 (unreleased)

Drop-in port for Redirection for Contact Form 7 3.2.20 by Themeisle, GPLv3 or later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later, which serves the front end script and stylesheet from the package's `public/` files, so the browser is sent on.

## 3.2.20 (Unreleased)

Drop-in port for Redirection for Contact Form 7 3.2.20 by Themeisle, GPLv3 or later.

- Ports Redirection for Contact Form 7 3.2.20's redirect action, its query argument and date shortcodes and its front end script to HyScribe's extension runtime under the name HyScribe CF7 Redirect (`hyscribe-cf7-redirect`), written in Go, with HyScaler as author, for the forms of HyScribe Contact Forms. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, its action post type and meta, its shortcodes, hooks and script handles.
- Lists each form's stored actions on a settings page of its own; leaves out the other actions, the leads, the paid add-ons and the Themeisle SDK.

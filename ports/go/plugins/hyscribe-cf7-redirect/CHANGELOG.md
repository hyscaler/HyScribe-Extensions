# Changelog

Every release note of this port carries the credit line below.

## 3.2.20-1 (unreleased)

Drop-in port for Redirection for Contact Form 7 3.2.20 by Themeisle, GPLv3 or later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later, which serves the front end script and stylesheet from the package's `public/` files, so the browser is sent on.

## 3.2.20 (Unreleased)

Drop-in port for Redirection for Contact Form 7 3.2.20 by Themeisle, GPLv3 or later.

- Ports Redirection for Contact Form 7 3.2.20's redirect action, its query argument and date shortcodes and its front end script to HyScribe's extension runtime under the name HyScribe CF7 Redirect (`hyscribe-cf7-redirect`), written in Go, with HyScaler as author, for the forms of HyScribe Contact Forms. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, its action post type and meta, its shortcodes, hooks and script handles.
- Lists each form's stored actions on a settings page of its own; leaves out the other actions, the leads, the paid add-ons and the Themeisle SDK.

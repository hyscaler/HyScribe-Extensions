# Changelog

Every release note of this port carries the credit line below.

## Unreleased

- Activation makes the plugin's three tables through `dbDelta()` (`[database] own` in the manifest, in place of `read`, which failed the activation while the tables did not exist) and, where the site has none, the default rows CookieYes 3.5.10 makes on its first run: `cky_settings`, the GDPR and CCPA banners, the five cookie categories and the English banner template, so the banner shows once the plugin is active. Recorded from PHP by `reference/install.sh`.

## 3.5.10 (2026-12-06)

Drop-in port for CookieYes 3.5.10 by CookieYes (WebToffee), GPLv3 or later.

- Ports the banner of CookieYes 3.5.10 to HyScribe's extension runtime under the name HyScribe Cookie Consent (`hyscribe-cookie-consent`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the options `cky_settings` and `cky_banner_template`, and the tables `cky_banners`, `cky_cookie_categories` and `cky_cookies`.

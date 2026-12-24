# Changelog

Every release note of this port carries the credit line below.

## 1.3.2 (Unreleased)

Drop-in port for Simple Website Redirect 1.3.2 by Micah Wood, GPLv2 or later.

- Ports Simple Website Redirect 1.3.2 to HyScribe's extension runtime under the name HyScribe Website Redirect (`hyscribe-website-redirect`), written in Go. See the README for what is ported and what differs.
- Keeps the original's compatibility identifiers: the plugin file in `replaces`, its six `simple_website_redirect_*` options and its settings page slug.
- A destination on another host is answered with a page that redirects at once, since SDK 0.8 refuses a 3xx from a plugin and keeps `wp_safe_redirect` on the site's host.
- Checks every behaviour against goldens recorded from the PHP plugin: 722 requests and 486 sanitized settings. `sanitize_text_field()`, `absint()` and the original's query parameter list now follow PHP exactly, and the README lists the deliberate differences.

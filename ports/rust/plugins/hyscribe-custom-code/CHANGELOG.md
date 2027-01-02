# Changelog

Every release note of this port carries the credit line below.

## 3.56-1 (unreleased)

Drop-in port for Simple Custom CSS and JS 3.56 by SilkyPress, GPL-3.0-only.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- Names `login_head` and `login_footer` as sensitive hooks, as HyScribe 0.2.9 made them so and refuses an SDK 0.9 manifest that names them as plain: the login screen's snippets print once the site's owner approves them.

## 3.56 (2026-12-18)

Drop-in port for Simple Custom CSS and JS 3.56 by SilkyPress, GPL-3.0-only.

- First release, porting Simple Custom CSS and JS 3.56
- Prints the saved CSS, JavaScript and HTML snippets on the front end, in the admin and on the login screen, as PHP prints them
- Keeps the snippets' tree in step when a snippet is trashed or restored, and rebuilds it once after an upgrade
- Activation adds the `css_js_designer` role and the `custom_css` capabilities

# Changelog

Every release note of this port carries the credit line below.

## 3.1.22-1 (unreleased)

Drop-in port for Cookie Notice & Compliance 3.1.22 by Hu-manity.co, MIT.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- Names `login_footer` as a sensitive hook, as HyScribe 0.2.9 made it one and refuses an SDK 0.9 manifest that names it as plain: once the site's owner approves it the banner shows on the login screen, without its script and stylesheet, as `login_enqueue_scripts` is not fired to extensions.
- The banner prints on a block theme's pages too, as HyScribe fires `wp_footer` for extensions there from v0.2.9 on.

## 3.1.22 (Unreleased)

Drop-in port for Cookie Notice & Compliance 3.1.22 by Hu-manity.co, MIT.

- Ports Cookie Notice & Compliance 3.1.22's local banner to HyScribe's extension runtime under the name HyScribe Cookie Notice (`hyscribe-cookie-notice`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, its options, its consent cookie, its shortcodes and its settings page slug.
- Leaves out everything tied to the vendor's Cookie Compliance service: the port makes no outbound call.

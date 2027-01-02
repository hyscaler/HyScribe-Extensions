# Changelog

Every release note of this port carries the credit line below.

## 5.3.1-1 (Unreleased)

Drop-in port for CF7 to Webhook 5.3.1 by Mário Valney, GPLv2 or later.

- Ports CF7 to Webhook 5.3.1 to HyScribe's extension runtime under the name HyScribe CF7 Webhook (`hyscribe-cf7-webhook`), written in Go, with HyScaler as author, for the forms of HyScribe Contact Forms 6.2.6-5 or later: the Webhook tab and its save into `_ctz_zapier`, sending each form's webhooks on `wpcf7_mail_sent` with their method, headers and body, the `wpcf7_skip_mail` setting, a failed webhook marking the submission failed and mailing its addresses, and the plugin's hooks. Each webhook host waits on the site owner's approval (`[http] dynamic`).
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, its meta, field names, hooks and script handles.
- Bundles Select2 4.0.9, which the plugin loads from a CDN; leaves out files, the community templates and the special mail-tags Contact Forms does not answer. See the README.

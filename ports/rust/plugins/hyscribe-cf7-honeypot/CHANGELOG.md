# Changelog

Every release note of this port carries the credit line below.

## 3.10.0-1 (unreleased)

Drop-in port for the honeypot of CF7 Apps 3.10.0 by CF7 Apps, GPL-2.0-or-later.

- Ports the honeypot of CF7 Apps 3.10.0 to HyScribe's extension runtime under the name HyScribe CF7 Honeypot (`hyscribe-cf7-honeypot`), with HyScaler as author, on HyScribe Contact Forms 6.2.6-7 or later. Built for SDK 0.9, so it needs HyScribe 0.2.9 or later. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers: the plugin file in `replaces`, the `[honeypot]` form-tag and its options, the options `cf7apps_settings`, `honeypot4cf7_config` and `cf7apps_honeypot_weekly_counts`, the markup's classes and the hooks.

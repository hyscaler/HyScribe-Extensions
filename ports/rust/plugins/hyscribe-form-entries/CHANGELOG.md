# Changelog

Every release note of this port carries the credit line below.

## 1.4.5-1 (unreleased)

Drop-in port for Contact Form CFDB7 1.4.5 by Arshid, GPL-2.0-or-later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- The package loads again: `register_setting()` of the delimiter no longer passes `default`, which HyScribe refuses (a setting's arguments are its type, label and description). The delimiter still reads `,` when the option is unset, as `get_option( 'cfdb7_csv_delimiter', ',' )` does.

## 1.4.5 (Unreleased)

Drop-in port for Contact Form CFDB7 1.4.5 by Arshid, GPL-2.0-or-later.

- Ports Contact Form CFDB7 1.4.5 to HyScribe's extension runtime under the name HyScribe Form Entries (`hyscribe-form-entries`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces` and the table `{prefix}db7_forms`.

<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Custom CSS changelog

## 4.0.7 (initial port)

Port of Simple Custom CSS 4.0.7 for HyScribe SDK 0.8. All CSS injection logic
implemented as pure Go in the `cc` package, tested natively. The admin page
under Appearance > Custom CSS is wired with save and nonce verification. The
`wp_head` action outputs the CSS at priority 101. The Customizer integration
and CodeMirror editor are not ported.

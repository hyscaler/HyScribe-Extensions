<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Advanced Excerpt changelog

## 4.5 (initial port)

Port of Advanced Excerpt 4.5 for HyScribe SDK 0.8. All excerpt generation
logic implemented as pure Go in the `ae` package, tested natively. The settings
page under Settings > Excerpt is wired with save and nonce verification. The
`get_the_excerpt` and `the_content` filters generate excerpts with HTML tag
preservation, trimming and read-more links. The Customizer integration and
legacy option migration are not ported.

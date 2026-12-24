# SPDX-License-Identifier: AGPL-3.0-or-later

# HyScribe Post Cloner changelog

## 3.0.20 (initial port)

Port of Post Duplicator 3.0.20 for HyScribe SDK 0.8. All duplication logic
implemented as pure Go in the `pc` package, tested natively. Activation stores
the default settings and grants capabilities. The REST routes, row actions,
settings page and Gutenberg button are not wired: they wait for SDK features
the README lists.

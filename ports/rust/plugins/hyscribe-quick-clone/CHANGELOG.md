# Changelog

Every release note of this port carries the credit line below.

## 4.5.9 (2026-12-06)

Drop-in port for Duplicate Page 4.5.9 by mndpsingh287, GPL-2.0-or-later.

- The copy of a post, page or custom post with its fields, terms and meta, the links that start it (row action, classic and block editor buttons, admin bar) and the settings page, matched against PHP WordPress 7.1.5
- Activation stores the plugin's default settings
- Refuses what the original allowed too widely: a copy needs the right to read the source and to create posts of its type, and a status the user may publish is `pending` otherwise
- Not wired yet: the action and its links wait for host calls listed in the README

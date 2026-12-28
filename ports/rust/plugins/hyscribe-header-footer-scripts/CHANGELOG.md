# Changelog

Every release note of this port carries the credit line below.

## 2.4.2 (2026-12-28)

Drop-in port for Header and Footer Scripts 2.4.2 by Anand Kumar, GPL-2.0-or-later (as its header and readme declare "GPLv2 or later").

- First release, porting Header and Footer Scripts 2.4.2
- The head, body and footer boxes printed on `wp_head`, `wp_body_open` and `wp_footer` at their saved priorities, with a post's own head script on its page
- The settings page under Settings with the original's sanitizers, the migration of the legacy `shfs_*` options and the uninstall cleanup
- Matches PHP WordPress with the original active on what each action prints, the priorities, the settings page, the sanitizers, the migration and the uninstall

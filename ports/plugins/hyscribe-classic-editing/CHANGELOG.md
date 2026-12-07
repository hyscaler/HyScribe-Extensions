# Changelog

Every release note of this port carries the credit line below.

## 1.7.0 (2026-12-06)

Drop-in port for Classic Editor 1.7.0 by the WordPress Contributors, GPL-2.0-or-later (as its header and readme declare "GPLv2 or later").

- First release, porting Classic Editor 1.7.0
- Activation stores the options `classic-editor-replace` (`classic`) and `classic-editor-allow-users` (`disallow`) and keeps values already there, and uninstall deletes both, as the original does
- While the default editor is the classic one and users may not choose their own, `use_block_editor_for_post_type` answers false at priority 100
- Matches PHP WordPress 7.1.5 with the original active on 150 recorded filter rows over 15 option states, and on the activation and uninstall
- Not ported: the Writing, profile and network settings, the editor choice per user and per post, the settings filters other plugins use, and the Plugins screen link (see the README)

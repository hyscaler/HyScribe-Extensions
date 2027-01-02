# Changelog

Every release note of this port carries the credit line below.

## 3.6.1-5 (unreleased)

Drop-in port for GeneratePress 3.6.1 by EDGE22 Studios LTD (Tom Usborne), GPL-2.0-or-later.

- Each option and post meta value the theme reads is asked of the host once in a front end request and reused after, as PHP answers a repeated `get_option()` from its options cache. HyScribe runs each extension read as a database action of its own, and the theme's callbacks read the same settings many times a page. Admin, Ajax and cron requests still read through, and the port's own writes of its dynamic CSS cache are seen by later reads. The pages are unchanged.

## 3.6.1-4 (unreleased)

Drop-in port for GeneratePress 3.6.1 by EDGE22 Studios LTD (Tom Usborne), GPL-2.0-or-later.

- `post_class` outside a rendered page, as in a REST answer or on an hs-admin screen, no longer fails: `get_post_type()` answers false there, as PHP's does with no global post, so the classes pass through as GeneratePress leaves them.

## 3.6.1-3 (unreleased)

Drop-in port for GeneratePress 3.6.1 by EDGE22 Studios LTD (Tom Usborne), GPL-2.0-or-later.

- With a child theme active, the child's `style.css` is enqueued as `generate-child` after `generate-style`, as GeneratePress does, unless `generate_load_child_theme_stylesheet` answers false. A child theme is one whose `stylesheet` and `template` options differ, as `is_child_theme()` has it. PHP versions the stylesheet by the file's time, which a component cannot read: the port takes the child's `Version` where the host serves `wp_get_theme()`, which HyScribe 0.2.13 does for its embedded themes only, and otherwise leaves the version to the host. A child's port no longer enqueues its own stylesheet; `examples/child` does not.

## 3.6.1-2 (2026-12-30)

Drop-in port for GeneratePress 3.6.1 by EDGE22 Studios LTD (Tom Usborne), GPL-2.0-or-later.

- The port is a library a child theme's port builds on (HyScribe's ADR 0023, "Child classic themes"): its exports, allocator and panic handler are behind the default `component` feature, which a child turns off to export itself, and `CHILD_CALLBACKS`, `GeneratePress::child_callback`, `GeneratePress::invoke_with` and `FILES` number and route the child's callbacks beside the parent's. `examples/child` is a child that enqueues its stylesheet and adds a theme support.
- `build.sh` builds the component with `cargo rustc --crate-type cdylib`, as the crate is a plain library now.
- What a site sees is unchanged.

## 3.6.1-1 (2026-12-27)

Drop-in port for GeneratePress 3.6.1 by EDGE22 Studios LTD (Tom Usborne), GPL-2.0-or-later.

- Excerpts and posts cut by a more tag end in GeneratePress's own read more links on HyScribe 0.2.10 too, which does not run the filters `excerpt_more` and `the_content_more_link`.
- An author's archive shows their avatar and name as GeneratePress does. The port asks for reads of public user profiles for it (`[users] profiles`), which an administrator approves on update.
- A listed post with a password no longer shows its comments link.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 3.6.1

Port of GeneratePress 3.6.1 by EDGE22 Studios LTD (Tom Usborne), GPL-2.0-or-later (as its `style.css` and `readme.txt` declare "GPLv2 or later").

- First release, porting GeneratePress 3.6.1 as a classic theme component
- Setup, widget areas, scripts and styles, the `generate_settings` defaults and their dynamic CSS, the flexbox structure, the templates and the `generate_*` hooks and filters, as listed in the README
- The floats structure's markup and grid classes
- Workarounds where the host lacks a theme feature (theme mods, archive titles, post classes), as listed in the README
- Checked against PHP WordPress 7.2 with GeneratePress 3.6.1: whole pages over the default install and content variants, the dynamic CSS of drawn settings, the menu and pagination filters, and the PHP functions the port computes itself

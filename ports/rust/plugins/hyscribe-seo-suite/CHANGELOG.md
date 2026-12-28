# Changelog

Every release note of this port carries the credit line below.

## 1.0.283-2 (2026-12-27)

Drop-in port for Rank Math SEO 1.0.283 by Rank Math SEO, GPL-3.0-or-later.

- An update adds the options Rank Math stores for a default install where the site has none, as activation does, and changes none it holds. A site updated from 1.0.283 printed no head until the plugin was activated again.
- Activates on HyScribe 0.2.9 and 0.2.10 too: the site's address for those options is read from the `home` option.
- No new permission since 1.0.283-1. An update from 1.0.283 asks for the ones 1.0.283-1 added: the post meta `_thumbnail_id` (a post's image in the head) and the author's user meta `rank_math_*` and `additional_profile_urls` (the author's titles and profiles), all read only, and for `rank_math_registration_skip` and `rank_math_connect_data` again as read only.

## 1.0.283-1 (2026-12-26)

Drop-in port for Rank Math SEO 1.0.283 by Rank Math SEO, GPL-3.0-or-later.

- The schema graph writes `<` as `\u003C`, so no text in it can close the script it is printed in.
- Asks for less: `rank_math_registration_skip` and `rank_math_connect_data` are read only.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- Activation stores the options Rank Math stores for a default install (`rank-math-options-general`, `-titles` and `-sitemap`), where the site has none, as recorded from PHP in `tests/golden/options.tsv`. The site is still not registered until Rank Math's registration is skipped or connected, which the setup wizard does and this port does not have.
- Grants the manifest what the head reads: `_thumbnail_id` (read only) and the author's user meta (`[users] meta`), which the head reads through `get_the_author_meta()` as Rank Math does, in place of the post meta call the host denied.
- The head, the title and the robots tag report the reason a page is left to core (an error the host logs with the hook's name), where they dropped it.

## 1.0.283 (2026-12-06)

Drop-in port for Rank Math SEO 1.0.283 by Rank Math SEO, GPL-3.0-or-later.

- Ports Rank Math SEO 1.0.283 to HyScribe's extension runtime under the name HyScribe SEO Suite (`hyscribe-seo-suite`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.

# HyScribe Redirects

Drop-in port for Redirection 5.10.1 by John Godley, GPL-3.0.

HyScribe Redirects is a HyScribe plugin that ports the WordPress plugin Redirection. NetTantra Technologies is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Redirection 5.10.1, https://wordpress.org/plugins/redirection/
- Pinned archive: https://downloads.wordpress.org/plugin/redirection.5.10.1.zip (SHA-256 f68a4be447ecba00c64e8a39d7517807ed49cc18e77b7a364c20cb31848235b7)
- Original authors and copyright holders: Plugin header author: John Godley; readme contributor: johnny5. The plugin states no copyright line of its own in redirection.php.
- Original licence: GPL-3.0. The readme.txt says "License: GPLv3" and the plugin header points to license.txt, the GPL version 3 text; no file grants a later version. GPLv3 section 13 lets it be combined with AGPLv3 code.
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe Redirects is an independent port. It is not made, endorsed, sponsored or supported by the authors of Redirection, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, meta keys, shortcodes, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Redirection 5.10.1's redirect matching (`hyscribe-plugin-redirects`, SDK 0.7): its regex sources run by an engine of its own (PCRE2's syntax without `u`, as PHP compiles Redirection's patterns, matched by a Pike VM in time linear in the URL's length, with PHP's `preg_replace()` loop and replacement references), its URL models (the path and query comparisons under the case, trailing slash and query flags, the `match_url` a redirect is found by, the request's decoded and original URLs, the pass through query), the PHP functions they rest on (`parse_str()`, `http_build_query()`, `mb_strtolower()`, the URL encodings) and the front end's decision: the first enabled redirect by position whose URL source matches, with its action, code and target. Checked against PHP on 17,085 regex cases, 13,645 URL, match and target cases, 3,063 queries, every code point `mb_strtolower()` changes and 3,856 decisions over 39 redirects in 4 option states. What its engine does not run (lookaround, backreferences, atomic groups, possessive quantifiers, verbs, `\R`, `\K`, `\p`, `x` mode, loops over a group that can match nothing, programs past 4,096 instructions), the match types other than the URL alone and the target forms it cannot place answer as unsupported, not guessed. Its activation saves the options PHP's activation and database install save, creates its four tables through `dbDelta()` with PHP's statements and its two default groups; uninstall drops them. Its CSV import reads a file as a dry run does (PHP's `fgetcsv()`, the formula prefix its export adds taken off, the codes `get_status_header_desc()` knows, the first of `,`, `;` and `|` that reads a redirect), checked against PHP on 1,238 files. The front end, logs, admin, REST API, the other importers and the exporters are not wired yet; fuzz targets `regex`, `url` and `csv`

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- its own PHP (redirection*.php, models/, matches/, actions/, modules/, includes/): GPL-3.0; ported in part
- build/redirection.js, redirection.css and redirection-rtl.css, the compiled admin app: GPL-3.0 with the libraries listed in build/redirection.js.LICENSE.txt; not ported, not packaged
- images/GitHub-Mark-64px.png and donate.gif: admin only; not packaged

Tested natively against the SDK's test host.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).

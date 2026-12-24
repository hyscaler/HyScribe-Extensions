# HyScribe Taxonomy Switcher

Drop-in port of [Taxonomy Switcher](https://wordpress.org/plugins/taxonomy-switcher/) 1.1.1 by [WebDevStudios](https://webdevstudios.com), written in Go.

Ported by [Dushmanta](https://dush.in/).

## What it does

**Tools → Taxonomy Switcher** moves terms from one taxonomy to another:

- Every term of the "from" taxonomy, or only the term IDs listed, or only the descendants of a parent term (by ID or slug). With a parent, its direct children become top level terms, since the parent stays behind
- Menu items that link to a moved term are updated to its new taxonomy
- The lists offer WordPress's public taxonomies and every other taxonomy that has terms, but not WordPress's internal ones (`nav_menu`, `link_category`, `wp_theme` and the like). The SDK cannot list registered taxonomies, so a custom taxonomy with no terms yet is not offered
- The page sends the form to the plugin's REST route (`POST /wp-json/taxonomy-switcher/v1/switch`) with the user's REST nonce; the route checks `manage_options`, runs the switch and answers the notice the page shows

## Differences from the PHP plugin

Every case in `tests/golden/oracle.jsonl`, recorded from the PHP plugin, leaves the same rows and notices as PHP does, except for these deliberate differences, which `switcher/golden_test.go` names and checks:

- A parent given as a slug is looked up, as the form's help asks. PHP reads it with `absint()` as 0 and switches every term of the taxonomy.
- A "from" taxonomy that no code registers, but that holds terms in the database, is switched. PHP's `get_terms()` finds no terms in it. The port reads the database, as HyScribe has no registry of such taxonomies.
- A "to" taxonomy that is neither public nor in the database, or the same taxonomy on both sides, is refused with a notice. PHP moves the terms to any name, and reports a switch onto the same taxonomy without changing anything.
- A taxonomy the lists do not offer (`Genre` with a capital, a made-up name) gets "Choose taxonomies from the lists." instead of PHP's "No terms to be switched". Neither changes a row.
- The parent is a text field, without the original's search as you type.
- The form is sent by a script to the REST route instead of back to the page with GET. HyScribe serves an extension's admin page only when asked with `page` alone, so the page cannot read its fields from the address. The page needs JavaScript.
- A request without the user's REST nonce is refused. The original prints a nonce but never checks it.
- The WP-CLI command is not ported.

As in PHP, a term ID list read as 0 (`abc`) matches no term. A parent of `0` means no parent. A parent that is not in the "from" taxonomy, or has no children, switches nothing. With both a parent and term IDs, a listed term counts only when every term between it and the parent is listed too.

## Switching from WordPress

The port keeps the original's Tools page and form fields, and stores nothing of its own. Two differences are worth knowing:

- The WP-CLI command `wp taxonomy-switcher` is not ported. Scripts that call it need the Tools page instead.
- A parent given as a slug limits the switch to that term's descendants. In WordPress the same input switched every term of the taxonomy.

## Goldens

`reference/golden.sh` records `tests/golden/oracle.jsonl` from Taxonomy Switcher 1.1.1 (the wordpress.org archive, pinned by SHA-256) with `reference/golden.php`. It runs in HyScribe's PHP oracle by default (`reference/default-install/php.sh up` over a fresh `db.sh up` in HyScribe). `HYSCRIBE_PHP_CONTAINER` and `WP_ROOT` point it at another WordPress container. WordPress loads with no plugin and no theme active for that run. Each of the 26 cases runs in one database transaction that is rolled back:

1. A fixture of terms in two registered taxonomies, one unregistered taxonomy and `category`, plus five menu items, is inserted with plain statements, so no hooks fire.
2. The plugin's `Taxonomy_Switcher` switches as its screen does.
3. The fixture's rows and the notices are recorded, with real IDs written as fixed ones so any WordPress records the same file.

The script stops if any fixture row is left. The file also holds `wp_parse_id_list()`'s answers for 15 inputs.

## Layout

- `main.go`: the page, its REST route and the callbacks
- `reference/`: the scripts that record the PHP plugin's goldens
- `tests/golden/`: those goldens
- `switcher/`: reading the REST request's params (a small JSON reader, checked against `encoding/json` by its fuzz target), choosing the terms, the statements and the page's markup. What it reads and writes goes through a `Site` interface, which `hs.Site` answers from the host and the tests from a fake, so `go test` covers the switch itself, against the goldens too
- `hs/`: a thin layer over the SDK's generated bindings and the `cabi_realloc` export
- `wit/` and `internal/`: made by `build.sh` from HyScribe's `sdk.wit` at the pinned tag, ignored by git

## Build and test

Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, zip and sha256sum, and `HYSCRIBE_SRC` set to a HyScribe checkout with the tag `v0.2.8` (SDK 0.8). Inside this folder:

```
go test -cover ./switcher
go test -run='^$' -fuzz='^FuzzParseQuery$' -fuzztime=3m ./switcher
HYSCRIBE_SRC=../../../../../HyScribe ./build.sh
```

`build.sh` prints the path of `hyscribe-taxonomy-switcher-1.1.1.hyx`, in `target/packages` at the repository root by default; two builds give the same bytes. `go vet ./...` runs after one build, once the bindings exist.

## Install

```
hyscribe plugin install --unsigned target/packages/hyscribe-taxonomy-switcher-1.1.1.hyx
```

Then activate **HyScribe Taxonomy Switcher** on the Plugins screen.

## Licence

Taxonomy Switcher is AGPLv3; this port ships none of its files (see `THIRD-PARTY-NOTICES`). The port is AGPL-3.0-or-later.

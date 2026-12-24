# HyScribe Website Redirect

Drop-in port of [Simple Website Redirect](https://wordpress.org/plugins/simple-website-redirect/) 1.3.2 by [Micah Wood](https://wpscholar.com), written in Go.

Ported by [Dushmanta](https://dush.in/).

## What it does

- Sends every front end request to the URL set in **Settings → Website Redirect**, keeping its path and query unless "Preserve URL Paths" is "No"
- Leaves alone the admin, login, REST and cron paths (`/wp-admin`, `/hs-admin`, `/wp-login.php`, `/hs-login`, `/wp-json`, `/wp-cron.php`), the paths and query parameters listed in the settings, previews, the Customizer and Elementor's editor
- A destination on the site's own host gets a real 301 or 302. HyScribe's SDK 0.8 sends any other host to the admin instead and refuses a 3xx from a plugin, so another host gets a page that redirects at once (`<meta refresh>` with no delay, `location.replace`, a canonical `Link` header and `X-Redirect-By`)
- The settings screen has the PHP plugin's fields and options, saved and sanitized as PHP does, so WordPress reads what HyScribe saved

## Differences from the PHP plugin

Every row of `tests/golden/oracle.jsonl`, recorded from the PHP plugin, is answered as PHP answers it, except for these deliberate differences, which `redirect/golden_test.go` names and checks:

- An off-site redirect is the instant redirect page described above, not a `Location` header.
- A destination port is kept. PHP drops it, so `http://host:8090/new` would send visitors to port 80.
- Only `http` and `https` destinations are stored and followed. PHP stores any scheme, or none, and then sends visitors to a broken `/://host/...` address or, through `wp_safe_redirect()`, to the admin.
- Excluded paths and query parameters are trimmed. PHP splits them on commas without trimming, so `/a, /b` never excludes `/b`, and its settings screen keeps those spaces in paths (it removes them from query parameters).
- An excluded parameter written with brackets, such as `mode[]`, matches the name as written. PHP's `parse_str()` reads `mode[]=app` as an array, so that rule never matches there.

## Switching from WordPress

The port reads the original's options, so a site keeps its settings. Two differences are worth knowing:

- A redirect to another site is a page that redirects at once, not a 301 or 302. Visitors still arrive, but search engines may pass on less of the old address's ranking than a permanent redirect would. Keep the original on WordPress for a domain move that depends on search ranking, until HyScribe lets plugins redirect to other hosts.
- Excluded paths written with spaces after the commas (`/contact, /about`) now exclude every path listed. In WordPress only the first one was excluded, so a page that redirected there can stay on the site here.

## Goldens

`reference/golden.sh` records `tests/golden/oracle.jsonl` from Simple Website Redirect 1.3.2 (the wordpress.org archive, pinned by SHA-256) with `reference/golden.php`. It runs in HyScribe's PHP oracle by default (`reference/default-install/php.sh up` over a fresh `db.sh up` in HyScribe). `HYSCRIBE_PHP_CONTAINER` and `WP_ROOT` point it at another WordPress container. The site address is pinned to `http://example.test:8090`, so any WordPress records the same file. It writes nothing there: each case's options come from `pre_option_*` filters, and the redirect is caught after `wp_safe_redirect()` has checked and sanitized it, before any header. The file holds:

- **Redirects.** 722 requests across 19 option states, covering the status and type options, keeping the path, excluded paths and parameters, and the built-in exclusions.
- **Saving.** 486 outputs of the settings sanitizers: listed inputs, plus 450 generated with a fixed seed.

## Layout

- `main.go`: the plugin's hooks, settings screen and callbacks
- `redirect/`: everything that does not call the host (decisions, URL handling, markup, sanitizing), with its tests, golden tests and fuzz targets
- `reference/`: the scripts that record the PHP plugin's goldens
- `tests/golden/`: those goldens
- `hs/`: a thin layer over the SDK's generated bindings and the `cabi_realloc` export
- `wit/` and `internal/`: made by `build.sh` from HyScribe's `sdk.wit` at the pinned tag, ignored by git

## Build and test

Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, zip and sha256sum, and `HYSCRIBE_SRC` set to a HyScribe checkout with the tag `v0.2.8` (SDK 0.8). Inside this folder:

```
go test -cover ./redirect
go test -run='^$' -fuzz='^FuzzDecide$' -fuzztime=3m ./redirect
go test -run='^$' -fuzz='^FuzzSanitize$' -fuzztime=3m ./redirect
HYSCRIBE_SRC=../../../../../HyScribe ./build.sh
```

`build.sh` prints the path of `hyscribe-website-redirect-1.3.2.hyx`, in `target/packages` at the repository root by default; two builds give the same bytes. `go vet ./...` runs after one build, once the bindings exist.

## Install

```
hyscribe plugin install --unsigned target/packages/hyscribe-website-redirect-1.3.2.hyx
```

Then activate **HyScribe Website Redirect** on the Plugins screen.

## Licence

Simple Website Redirect is GPLv2 or later; this port ships none of its files (see `THIRD-PARTY-NOTICES`). The port is AGPL-3.0-or-later.

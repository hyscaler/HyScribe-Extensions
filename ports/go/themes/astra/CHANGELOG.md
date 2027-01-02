# Changelog

Every release note of this port carries the credit line below.

## 4.12.6 (Unreleased)

Drop-in port for Astra 4.12.6 by Brainstorm Force, GNU General Public License v2 or later.

- Ports Astra 4.12.6's front end to HyScribe's extension runtime as a classic theme package (`astra`), written in Go, with HyScaler as author: its templates and template parts, the header with its masthead and toggle buttons, the sidebar layout, the blog and single post loops, the 404 and search pages, the footer with its widget areas, the theme's settings read from `astra-settings` with their defaults, the dynamic CSS, and the stylesheets and scripts. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the astra-settings option, the `astra_*` hooks, the menu locations, the sidebars, the style and script handles and the CSS classes.
- Upgrades to SDK 0.9 (`hyscribe:sdk@0.9.0`, v0.2.12).
- Adds the full dynamic CSS for header colours, primary menu and submenu colours, button styling, sidebar width, footer colours, blog grid layouts, responsive font sizes for body and headings h1-h6, and custom blog and single post widths.
- Adds breadcrumbs with home link, category hierarchy, page parent chain, archive titles, search results and 404, controlled by the breadcrumb-position and breadcrumb-separator settings.
- Adds blog layout variants 4, 5 and 6 (2, 3 and 4 column grids) with grid body and post classes.
- Adds the archive header with title and description, and configurable pagination on archive and search pages.

# Changelog

Every release note of this port carries the credit line below.

## 1.0.32-1 (unreleased)

Drop-in port for BlogHash 1.0.32 by Peregrine Themes, GNU General Public License v2 or later.

- Asks for less: `show_on_front`, `page_on_front`, `page_for_posts`, `date_format` and `permalink_structure`, which every theme may read, are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 1.0.32 (Unreleased)

Drop-in port for BlogHash 1.0.32 by Peregrine Themes, GNU General Public License v2 or later.

- Ports BlogHash 1.0.32's front end to HyScribe's extension runtime as a classic theme package (`bloghash`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the option `theme_mods_bloghash` and its settings, the `bloghash_*` hooks, the menu location, the sidebars, the style and script handles and the CSS classes.
- Links the fonts of the typography settings from Google Fonts as the original does, and ships Font Awesome's stylesheet unchanged, whose fonts the visitor's browser loads from `pro.fontawesome.com`, as with the original. The port makes no other outbound call.
- Leaves out the ticker's marquee script (vanilla-marquee), which carries no licence, so the ticker's items stand still.
- Asks for the authors' public profiles (`[users] profiles`), whose names, links and biographies the entry meta, the about author box and the breadcrumbs print.
- On a host that does not serve a template tag or some of its arguments, prints WordPress's form without them, or nothing; a tag the host serves as a read of the site is asked there.

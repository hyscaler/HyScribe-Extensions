# Changelog

Every release note of this port carries the credit line below.

## 3.0.4-2 (unreleased)

Drop-in port for Getwid 3.0.4 by MotoPress, GPLv2 or later.

- Ports Getwid's settings screen, Settings > Getwid, with its General, Appearance, Blocks and Post Templates tabs, every field and section as WordPress prints them for an administrator, and its notices; anyone without `manage_options` is refused.
- Registers every Getwid setting with its group, type and sanitizer, so options.php saves them as WordPress does, a block turned off on the Blocks tab included.
- Shows the Instagram token field but never saves it, with a note that it can only be changed on a WordPress site for now: Getwid stores it encrypted with the site's salt, which the port cannot do (see the README's known differences).

## 3.0.4-1 (unreleased)

Drop-in port for Getwid 3.0.4 by MotoPress, GPLv2 or later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 3.0.4 (2026-12-19)

Drop-in port for Getwid 3.0.4 by MotoPress, GPLv2 or later.

- Ports Getwid 3.0.4 to HyScribe's extension runtime under the name HyScribe Block Kit (`hyscribe-block-kit`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.
- Loads the common stylesheet on every front page, with the section width and smooth animation rules of Getwid's settings.
- Loads the stylesheets and scripts of the Media & Text Slider, Testimonial and Banner blocks on the pages that render them, Slick and Animate.css with the slider, in the order WordPress prints them.
- Prints Getwid's notice for a block disabled in its settings.

# Changelog

Every release note of this port carries the credit line below.

## 2.3.27-1 (unreleased)

Drop-in port for Firelight Lightbox 2.3.27 (formerly Easy FancyBox) by FirelightWP, GPLv3.

- Ports the FancyBox Legacy, Classic Reloaded and V2 lightboxes, their settings screen and the block editor's lightbox panel to HyScribe's extension runtime under the name HyScribe Lightbox (`hyscribe-lightbox`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the `fancybox_*` options, the settings group and page slug, the hook `easy_fancybox_inline_script` and the style and script handles.
- Leaves out the email opt-in and review notices, the Pro pages, the upgrade routines and multisite.

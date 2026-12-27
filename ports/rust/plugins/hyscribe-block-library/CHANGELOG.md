# Changelog

Every release note of this port carries the credit line below.

## 2.20.7-1 (2026-12-27)

Drop-in port for Spectra Legacy 2.20.7 by Brainstorm Force, GPLv2 or later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- Every page's head has the plugin's styles again. They were left out because the package did not ask for two values the head reads.
- New permissions, which an administrator approves on update, both read only: the post meta `_uag_custom_page_level_css` (a page's own CSS) and the option `uag_btn_inherit_from_theme` (whether buttons follow the theme).

## 2.20.7 (2026-12-06)

Drop-in port for Spectra Legacy 2.20.7 by Brainstorm Force, GPLv2 or later.

- Ports Spectra Legacy 2.20.7 to HyScribe's extension runtime under the name HyScribe Block Library (`hyscribe-block-library`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.
- Prints the per post styles of the Buttons block (`uagb/buttons`) and its button (`uagb/buttons-child`), and of the Icon List block (`uagb/icon-list`) and its item (`uagb/icon-list-child`), as Spectra 2.20.7 does, for the desktop, tablet and mobile widths. The Buttons block's older format (its buttons saved as attributes of the block) is ported; the Icon List block's older format is refused.
- Prints the per post styles of the Image block (`uagb/image`), for its default and overlay layouts. An image mask, whose image is a file of the plugin, is refused.
- Prints the per post styles of the Info Box block (`uagb/info-box`): its icon or image in any position, separator, prefix, title and description spacing, call to action as text or button, borders, padding and margin, with the right to left rules Spectra adds under `[dir=rtl]`. Google Fonts are refused.
- Reads whether the site is right to left (`is_rtl()`) and the `uag_btn_inherit_from_theme` setting, which the buttons' rules and defaults depend on.
- On a page that mixes ported and unported blocks, prints the ported blocks' styles.
- Adds the shadow, gradient and older border helpers of Spectra's block helper.

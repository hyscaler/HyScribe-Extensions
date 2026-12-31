#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
#
# Records tests/golden/editor.tsv.gz: editor-golden.php's row for each case
# below, Stackable's options (and the active theme) as the administrator,
# an editor or on the page editor, values of the wrong type among them.
# Needs php.sh up over a fresh db.sh up with Stackable 3.20.5 active in the
# oracle's plugins folder (as golden.sh puts it there) and the pinned
# themes of generate.sh; it writes nothing. The site's address is written as default-install.test:
#   reference/editor-golden.sh
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
DOCKER="${DOCKER:-docker}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
row() { "$DOCKER" exec -i -w /var/www/html "$PHP" php /dev/stdin "$@" < "$here/editor-golden.php"; }
icon='<svg data-prefix="fas" viewBox="0 0 512 512" onload="x()"><path d="M0 0h512v512H0z"/></svg><script>x()</script>'
settings=$(cat <<EOF
{"stackable_google_maps_api_key":"test-key","stackable_block_states":{"stackable/text":2,"stackable/map":1},
"stackable_enable_design_library":"","stackable_optimize_inline_css":"","stackable_auto_collapse_panels":"",
"stackable_enable_global_settings":"","stackable_enable_block_linking":"1","stackable_enable_text_highlight":"",
"stackable_enable_dynamic_content":"","stackable_enable_copy_paste_styles":"","stackable_enable_reset_layout":"",
"stackable_enable_save_as_default_block":"","stackable_enable_text_default_block":"1",
"stackable_enable_heading_default_theme_margins_posts":"1","stackable_enable_heading_default_theme_margins_non_posts":"1",
"stackable_icon_list_block_default_icon":$(printf '%s' "$icon" | python3 -I -c 'import json,sys; print(json.dumps(sys.stdin.read()))'),
"stackable_use_size_presets_by_default":"","stackable_icons_fa_free_version":"6.5.1",
"stackable_guided_tour_states":["blocks","design-library"],"stackable_hide_cimo_notice":"1","stackable_show_pro_notices":"",
"stackable_help_tooltip_disabled":"1","stackable_disable_block_style_inheritance":"1"}
EOF
)
presets='{"stackable_global_custom_preset_controls":{"fontSizes":[{"name":"Huge","slug":"huge","size":"4rem"},{"name":"Small","slug":"small","size":"12px"}],"borderRadius":[{"name":"Round","slug":"round","size":"24px"}]}}'
global='{"stackable_global_colors":[[{"name":"Brand","slug":"stk-global-color-brand","color":"#0055aa","rgb":"0, 85, 170"}]],"stackable_global_typography":[{"h1":{"fontFamily":"Roboto","fontSize":48}}],"stackable_global_spacing_and_borders":{"block-margin-bottom":{"desktop":30}},"stackable_global_block_styles":{"stackable/heading":[{"slug":"fancy","name":"Fancy","saveCss":".x{color:red}"}]},"stackable_dynamic_breakpoints":{"tablet":"1000","mobile":"600"}}'
bad='{"stackable_block_states":{"stackable/text":"x"},"stackable_dynamic_breakpoints":{"tablet":1000},"stackable_global_colors":"a,b","stackable_guided_tour_states":"blocks, tour","stackable_v2_frontend_detector_counter":"12","stackable_enable_global_settings":"","stackable_enable_block_linking":"false","stackable_hide_cimo_notice":"yes","stackable_google_maps_api_key":5,"stackable_global_block_styles":{"stackable/text":[{"name":"A","slug":"a","attributes":{"x":1},"extra":2}]},"stackable_icon_library":[{"name":"I","key":"i","icon":"<svg/>"}],"stackable_global_spacing_and_borders":{"block-margin-bottom":{"desktop":"30"},"unknown":{"x":"1"}},"stackable_custom_font_pairs":true,"stackable_show_pro_notices":"0"}'
theme() { printf '{"template":"%s","stylesheet":"%s"}' "$1" "$1"; }
{
  row admin 1 post '{}'
  row editor editor post '{}'
  row page 1 page '{}'
  row settings 1 post "$(printf '%s' "$settings" | tr -d '\n')"
  row widths 1 post '{"stackable_block_default_width":"640","stackable_block_wide_width":"1100px"}'
  row presets 1 post "$presets"
  row global 1 post "$global"
  row bad 1 post "$bad"
  row blank 1 post '{"stackable_enable_design_library":"1","stackable_block_states":"","stackable_guided_tour_states":"","stackable_show_pro_notices":"1"}'
  row tt1 1 post "$(theme twentytwentyone)"
  row tt4 1 post "$(theme twentytwentyfour)"
  row tt2 1 post "$(theme twentytwentytwo)"
  row hello 1 post "$(theme hello-elementor)"
} | sed -E 's#http:((\\*/){2})127\.0\.0\.1:[0-9]+#http:\1default-install.test#g' | gzip -n9 > "$here/../tests/golden/editor.tsv.gz"

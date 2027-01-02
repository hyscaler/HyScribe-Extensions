<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records golden outputs from the PHP Astra 4.12.6 theme.
// Usage: php golden.php <wp-path> <mode>
// Modes:
//   activate  - activation defaults (theme mods)
//   output    - rendered page sections

$wp_path = $argv[1] ?? (getenv('WP_PATH') ?: die("Usage: php golden.php <wp-path> <mode>\n"));
$mode    = $argv[2] ?? 'activate';

$_SERVER['HTTP_HOST']   = 'wordpress.test';
$_SERVER['REQUEST_URI'] = '/';
$_SERVER['SERVER_PORT'] = '443';
$_SERVER['HTTPS']       = 'on';

define('WP_USE_THEMES', false);
require $wp_path . '/wp-load.php';

function row($case, $kind, $data) {
    echo $case . "\t" . $kind . "\t" . json_encode($data, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE) . "\n";
}

switch ($mode) {
case 'activate':
    $theme = wp_get_theme('astra');
    row('name', 'theme', $theme->get('Name'));
    row('version', 'theme', $theme->get('Version'));
    $mods = get_theme_mods();
    row('mods', 'json', $mods);
    break;

case 'output':
    row('note', 'info', 'Theme output recording requires WP_USE_THEMES=true');
    break;
}

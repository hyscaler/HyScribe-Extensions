<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Contact Form 7's admin scripts and styles, as `admin_enqueue_scripts`
// leaves them on its screens for the administrator, an editor and an
// author, and what the REST route the editor's script sends its dry run
// to answers, into tests/golden/admin-scripts.tsv: admin-golden.php's
// `form` rows, then its `case`, `registered`, `enqueued`, `translations`,
// `inline`, `printed` and `rest` rows (see admin-golden.php).

define( 'CF7_GOLDEN_SCRIPTS', true );
require __DIR__ . '/admin-golden.php';

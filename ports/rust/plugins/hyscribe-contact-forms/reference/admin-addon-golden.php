<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Contact Form 7's admin screens and saves with the test add-on of
// oracle.php on the hooks Contact Form 7 fires there for other plugins
// (wpcf7_editor_panels, wpcf7_admin_footer, wpcf7_copy and the after save
// actions), into tests/golden/admin-addon.tsv: admin-golden.php's rows,
// each ending in the entries the add-on logged on those hooks.

define( 'CF7_GOLDEN_ADDON', true );
require __DIR__ . '/admin-golden.php';

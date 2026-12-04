<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Must-use plugin of the recording: no cron, no outgoing requests.
define( 'DISABLE_WP_CRON', true );
add_filter( 'pre_http_request', '__return_true' );

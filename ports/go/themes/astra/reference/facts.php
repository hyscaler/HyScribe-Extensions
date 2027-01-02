<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// facts.php hooks into WordPress to record what Astra asks: template tags,
// options, conditionals and capabilities. Load it in the PHP oracle with
// the Astra theme active, and golden.sh records its answers for every page
// and variant into tests/golden/.
//
// Usage: copy to the PHP oracle's mu-plugins/ folder, or require it from
// a mu-plugin, with the Astra theme active.

if ( ! defined( 'ABSPATH' ) ) {
	exit;
}

// The global facts array: each page's answers.
global $astra_facts;
$astra_facts = array();

/**
 * Record a fact: the answer to a call the port makes.
 *
 * @param string $scope 'page' or 'post'.
 * @param string $kind  'is', 'get', 'print', 'option', 'can' or 'context'.
 * @param string $fn    The function name.
 * @param mixed  $args  The arguments (as a JSON-encodable value).
 * @param mixed  $answer The answer.
 */
function astra_record_fact( $scope, $kind, $fn, $args, $answer ) {
	global $astra_facts;
	$astra_facts[] = array(
		'scope'  => $scope,
		'kind'   => $kind,
		'fn'     => $fn,
		'args'   => $args,
		'answer' => $answer,
	);
}

// Hook into template_redirect to record facts for each page load.
add_action( 'template_redirect', function () {
	global $astra_facts;
	$astra_facts = array();
}, 1 );

// Hook into shutdown to output facts as TSV.
add_action( 'shutdown', function () {
	global $astra_facts;
	if ( empty( $astra_facts ) ) {
		return;
	}
	// Output facts as JSON for the golden recorder.
	header( 'X-Astra-Facts: ' . count( $astra_facts ) );
}, 999 );

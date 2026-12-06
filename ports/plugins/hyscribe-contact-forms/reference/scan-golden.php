<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// WPCF7_FormTagsManager::scan() over hand written cases and generated ones
// (a fixed seed): each input in hex, then the form-tags it finds as JSON,
// into tests/golden/scan.tsv.

require '/var/www/html/wp-load.php';

$cases = array(
	'',
	'plain text',
	'[text your-name]',
	'[text* your-name autocomplete:name]',
	'[email* your-email autocomplete:email]',
	'[textarea your-message]',
	'[textarea your-message]Default text[/textarea]',
	"[textarea your-message]Line one<br />\nLine two<br/>\n[/textarea]",
	'[submit "Submit"]',
	'[submit]',
	'[[text escaped]]',
	'[[text half]',
	'[text tail]]',
	'[text unclosed',
	'[text]',
	'[text ]',
	'[text /]',
	'[text name /]',
	'[text name  /]',
	"[text\tname\tsize:10]",
	"[text\nname\nclass:a]",
	"[text\u{a0}name]",
	"[text name\u{a0}class:x]",
	"[text name\u{200b}class:x]",
	"[text\u{3000}name]",
	"[text \u{feff}name]",
	'[Text name]',
	'[text 1name]',
	'[text na.me]',
	'[text na$me]',
	'[text 0]',
	'[select menu "a" "b" "c"]',
	"[select menu 'a' 'b']",
	'[select menu "a" \'b\' "c d"]',
	'[select menu "Label|value" "x | y"]',
	'[select menu "a"b"]',
	'[select menu "a" b]',
	'[select menu "unclosed]',
	'[checkbox* boxes use_label_element "one" "two"]',
	'[radio r default:1 "x" "y"]',
	'[acceptance ok]I agree[/acceptance]',
	'[acceptance ok optional] I agree [/acceptance]',
	'[number n min:1 max:10 step:2]',
	'[range* r min:-5 max:5.5]',
	'[date d min:2024-01-01 max:2025-12-31]',
	'[quiz q "1+1=?|2"]',
	'[response]',
	'[hidden h "v"]',
	'[unknown x]',
	'[text a][email b]',
	'[text a] and [email b] and [[url c]]',
	'[text a [email b]',
	'[textarea t]has [ bracket[/textarea]',
	'[textarea t]no close',
	'[textarea t][/textarea]',
	'[textarea t] spaced [/textarea]',
	'[text x placeholder "Your name"]',
	'[text x "a<b>c" "&amp;"]',
	'[text x id:my-id class:c1 class:c2]',
	'[text x !?#$&@_/|% -+*=:.]',
	"[text x 'it\"s' \"it's\"]",
	'[text x ""]',
	"[text x '' \"\"]",
	"[text x\t\"a\"\t\"b\"]",
	'[text x "a""b"]',
	'[text x"a"]',
	'[submit "Send" class:big]',
	'[text* name-1 size:40/100 3x4]',
);

mt_srand( 7 );
$pieces = array( '[', ']', '[[', ']]', 'text', 'text*', 'select', 'textarea', '[/textarea]', ' ', "\t", "\n", "\u{a0}", 'name', 'a', '0', '"q"', "'s'", '"', "'", '/', ':', 'x:1', '|', '<br />', 'é', '[submit]', '[text n]', 'opt', '-' );
for ( $i = 0; $i < 400; $i++ ) {
	$input = '';
	$length = mt_rand( 1, 12 );
	for ( $j = 0; $j < $length; $j++ ) {
		$input .= $pieces[ mt_rand( 0, count( $pieces ) - 1 ) ];
	}
	$cases[] = $input;
}

$manager = WPCF7_FormTagsManager::get_instance();

foreach ( $cases as $input ) {
	$tags = array_map(
		static function ( $tag ) {
			return array(
				'type' => $tag->type,
				'basetype' => $tag->basetype,
				'raw_name' => $tag->raw_name,
				'name' => $tag->name,
				'options' => $tag->options,
				'raw_values' => $tag->raw_values,
				'values' => $tag->values,
				'pipes' => $tag->pipes ? $tag->pipes->to_array() : null,
				'labels' => $tag->labels,
				'attr' => $tag->attr,
				'content' => $tag->content,
			);
		},
		$manager->scan( $input )
	);
	echo bin2hex( $input ), "\t", wp_json_encode( $tags, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "\n";
}

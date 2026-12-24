<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A mail relay for e2e.sh that takes every message on 127.0.0.1:2525 and
// keeps none, as the golden's pre_wp_mail filter answers every mail sent.

$server = stream_socket_server( 'tcp://127.0.0.1:2525', $errno, $error );
if ( ! $server ) {
	fwrite( STDERR, "$error\n" );
	exit( 1 );
}
while ( $client = stream_socket_accept( $server, -1 ) ) {
	fwrite( $client, "220 sink\r\n" );
	$data = false;
	while ( false !== ( $line = fgets( $client ) ) ) {
		if ( $data ) {
			if ( ".\r\n" === $line ) {
				$data = false;
				fwrite( $client, "250 kept\r\n" );
			}
			continue;
		}
		$verb = strtoupper( substr( $line, 0, 4 ) );
		if ( 'EHLO' === $verb ) {
			fwrite( $client, "250-sink\r\n250 8BITMIME\r\n" );
		} elseif ( 'DATA' === $verb ) {
			$data = true;
			fwrite( $client, "354 go on\r\n" );
		} elseif ( 'QUIT' === $verb ) {
			fwrite( $client, "221 bye\r\n" );
			break;
		} else {
			fwrite( $client, "250 ok\r\n" );
		}
	}
	fclose( $client );
}

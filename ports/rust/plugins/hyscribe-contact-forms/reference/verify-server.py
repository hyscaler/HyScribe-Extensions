# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The test server integration-browser.sh puts in place of reCAPTCHA's and
# Turnstile's siteverify endpoints, on an internal network where it answers
# as www.google.com and challenges.cloudflare.com over HTTPS with a
# certificate of the run's own test CA. It answers by the posted token as
# reference/oracle.php's test server does (pass, low, anything else a
# failure) and appends each request as a JSON line to the log:
#   python3 -I verify-server.py <cert.pem> <key.pem> <log>

import http.server
import json
import ssl
import sys
import urllib.parse

ANSWERS = {
    '/recaptcha/api/siteverify': {
        'pass': {'success': True, 'score': 0.9, 'action': 'contactform'},
        'low': {'success': True, 'score': 0.1, 'action': 'contactform'},
    },
    '/turnstile/v0/siteverify': {
        'pass': {'success': True},
    },
}


class Verify(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get('Content-Length', 0))).decode()
        fields = urllib.parse.parse_qs(body)
        token = fields.get('response', [''])[0]
        answers = ANSWERS.get(self.path)
        answer = (answers or {}).get(token, {'success': False})
        with open(self.server.log, 'a') as stream:
            entry = {'host': self.headers.get('Host'), 'path': self.path,
                     'type': self.headers.get('Content-Type'), 'body': body}
            stream.write(json.dumps(entry) + '\n')
        data = json.dumps(answer).encode()
        self.send_response(200 if answers is not None else 404)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


if __name__ == '__main__':
    cert, key, log = sys.argv[1:]
    server = http.server.ThreadingHTTPServer(('0.0.0.0', 443), Verify)
    server.log = log
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.load_cert_chain(cert, key)
    server.socket = context.wrap_socket(server.socket, server_side=True)
    server.serve_forever()

#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the honeypot's PHP goldens into tests/golden/: Contact Form 7
# 6.2.6 and CF7 Apps 3.10.0 active in HyScribe's PHP oracle through the
# must-use plugin oracle.php, which keeps their mail and stops outbound
# requests. markup.tsv: markup-golden.php in each state of states.php,
# each written by a process of its own before; submit.tsv:
# submit-golden.php, whose forms and options it deletes after. Needs
# HyScribe's reference/default-install/php.sh up over a fresh db.sh up,
# unzip and sha256sum. CF7_ZIP and HP_ZIP name the pinned archives
# (target/original/ by default).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
cf7_sha=888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a
hp_sha=dac64aa60b170a634e4ccba910c4657108453a2af378140ffd4eef6d4b1dbf52
cf7_zip="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
hp_zip="${HP_ZIP:-$root/target/original/contact-form-7-honeypot.3.10.0.zip}"
echo "$cf7_sha  $cf7_zip" | sha256sum --check --status \
  || { echo "$cf7_zip: SHA-256 differs from the pinned one" >&2; exit 1; }
echo "$hp_sha  $hp_zip" | sha256sum --check --status \
  || { echo "$hp_zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
DIR=/tmp/hp-golden
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf "$DIR" "$WP/wp-content/plugins/contact-form-7" \
    "$WP/wp-content/plugins/contact-form-7-honeypot" "$WP/wp-content/mu-plugins/hp-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$cf7_zip"
unzip -q -d "$work" "$hp_zip"
"$DOCKER" cp "$work/contact-form-7" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/contact-form-7-honeypot" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$DIR" "$WP/wp-content/mu-plugins"
"$DOCKER" exec "$NAME" chmod 777 "$DIR"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/hp-golden-oracle.php" < "$here/oracle.php"
for script in states.php markup-golden.php submit-golden.php; do
  "$DOCKER" exec -i "$NAME" sh -c "cat > $DIR/$script" < "$here/$script"
done
mkdir -p "$here/../tests/golden"
run() { "$DOCKER" exec -w "$WP" "$NAME" php "$DIR/$1" "${@:2}"; }
out="$here/../tests/golden/markup.tsv"
: > "$out"
for state in $(run states.php list); do
  run states.php "$state"
  run markup-golden.php "$state" >> "$out"
done
run states.php defaults
echo "markup.tsv: $(wc -l < "$out") lines"
out="$here/../tests/golden/submit.tsv"
run submit-golden.php > "$out"
echo "submit.tsv: $(wc -l < "$out") lines"

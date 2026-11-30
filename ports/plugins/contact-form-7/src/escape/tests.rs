// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn textareas_encode_every_ampersand() {
    assert_eq!(
        esc_textarea("a&amp;<b>\"'é"),
        "a&amp;amp;&lt;b&gt;&quot;&#039;é"
    );
}

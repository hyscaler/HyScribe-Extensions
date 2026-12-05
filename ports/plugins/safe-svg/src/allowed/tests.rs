// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn lists_are_sorted_lower_case_and_searchable() {
    for list in [TAGS, ATTRIBUTES] {
        assert!(list.windows(2).all(|pair| pair[0] < pair[1]));
        assert!(list.iter().all(|name| name.to_ascii_lowercase() == *name));
    }
    assert!(contains(TAGS, "use") && !contains(TAGS, "script") && !contains(TAGS, "foreignobject"));
    assert!(contains(ATTRIBUTES, "xlink:href") && !contains(ATTRIBUTES, "onload"));
}

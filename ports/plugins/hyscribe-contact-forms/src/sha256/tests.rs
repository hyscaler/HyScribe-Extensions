// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

fn hex(data: &[u8]) -> String {
    digest(data)
        .iter()
        .map(|b| alloc::format!("{b:02x}"))
        .collect()
}

#[test]
fn digests_match_the_standard_s_examples() {
    let cases = [
        (
            "",
            "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
        ),
        (
            "abc",
            "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
        ),
        (
            "abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq",
            "248d6a61d20638b8e5c026930c3e6039a33ce45964ff2167f6ecedd419db06c1",
        ),
    ];
    for (data, expected) in cases {
        assert_eq!(hex(data.as_bytes()), expected, "{data:?}");
    }
    let million = alloc::vec![b'a'; 1_000_000];
    assert_eq!(
        hex(&million),
        "cdc76e5c9914fb9281a1c7e284d73e67f1809a48a497200e046d39ccc7112cd0"
    );
}

// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn md5_matches_the_standard_s_examples() {
    let cases = [
        ("", "d41d8cd98f00b204e9800998ecf8427e"),
        ("a", "0cc175b9c0f1b6a831c399e269772661"),
        ("abc", "900150983cd24fb0d6963f7d28e17f72"),
        (
            "12345678901234567890123456789012345678901234567890123456789012345678901234567890",
            "57edf4a22be3c955ac49da2e2107b67a",
        ),
    ];
    for (data, expected) in cases {
        assert_eq!(hex(&md5(data.as_bytes())), expected, "{data:?}");
    }
}

#[test]
fn hmac_matches_rfc_4231() {
    let key = [0x0bu8; 20];
    assert_eq!(
        hex(&hmac_sha256(&key, b"Hi There")),
        "b0344c61d8db38535ca8afceaf0bf12b881dc200c9833da726e9376c2e32cff7"
    );
    let long = [0xaau8; 131];
    assert_eq!(
        hex(&hmac_sha256(
            &long,
            b"Test Using Larger Than Block-Size Key - Hash Key First"
        )),
        "60e431591ee0b67f0d8a26aacbf5b77f8e0bc6213728c5140546040f0ee37f54"
    );
}

#[test]
fn base64_decodes_and_refuses_bad_text() {
    for (data, text) in [
        (&b""[..], ""),
        (b"f", "Zg=="),
        (b"fo", "Zm8="),
        (b"foo", "Zm9v"),
        (b"foobar", "Zm9vYmFy"),
    ] {
        assert_eq!(base64_decode(text).as_deref(), Some(data));
    }
    assert_eq!(base64_decode("Zm9v+/8").unwrap().len(), 5);
    assert_eq!(base64_decode("Zm9v!"), None);
}

#[test]
fn keys_longer_than_a_block_are_hashed() {
    for (len, expected) in [
        (
            63,
            "ac606b54f050fbdd53bb5848b99dd0bb6f1222bd375ea2aaf66f1af02fcf73e7",
        ),
        (
            64,
            "93244b031118b8060c6619e5900fcf916faefb2d8d020fecb22ae0f62275db08",
        ),
        (
            65,
            "a79b53d0bf1cb4bb00c301979e6e60ef792a435cafabd76ab9e8989bbdef2dff",
        ),
    ] {
        let key = vec![b'k'; len];
        assert_eq!(hex(&hmac_sha256(&key, b"data")), expected, "{len}");
    }
}

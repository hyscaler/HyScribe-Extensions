// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn ids_read_as_hexadecimal_give_their_first_three_digits() {
    assert_eq!(id_int("1e00001"), Ok(String::from("314")));
    assert_eq!(id_int("a1b2c3d"), Ok(String::from("169")));
    assert_eq!(id_int("zz9"), Ok(String::from("9")));
    assert_eq!(id_int(""), Ok(String::from("0")));
    assert_eq!(id_int("7fffffffffffffff"), Ok(String::from("922")));
    assert_eq!(
        id_int("8000000000000000").unwrap_err().0,
        "an element id past PHP's integers"
    );
    assert!(id_int("fffffffffffffffff").is_err());
}

#[test]
fn tab_numbers_follow_integer_indexes() {
    assert_eq!(count(&Key::Int(0)), Ok(1));
    assert!(count(&Key::Int(i64::MAX)).is_err());
    assert!(count(&Key::Str(String::from("a"))).is_err());
}

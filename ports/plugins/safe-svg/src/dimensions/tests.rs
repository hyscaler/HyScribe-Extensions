// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn numbers_are_read_as_php_casts_strings() {
    let cases = [
        ("12", 12.0),
        (" \t12.5px", 12.5),
        ("+.5", 0.5),
        ("5.", 5.0),
        ("-", 0.0),
        (".", 0.0),
        ("1e3", 1000.0),
        ("1e", 1.0),
        ("2E-1x", 0.2),
        ("0x1A", 0.0),
        ("abc", 0.0),
        ("1e400", f64::INFINITY),
    ];
    for (text, value) in cases {
        assert_eq!(php_float(text), value, "{text}");
    }
    assert_eq!(php_int(f64::INFINITY), 0);
    assert_eq!(php_int(18_446_744_073_709_551_616.0), 0);
    assert_eq!(php_int(-2.9), -2);
    assert_eq!(php_int(1e20), 7_766_279_631_452_241_920);
    assert_eq!(php_int(-1e20), -7_766_279_631_452_241_920);
}

#[test]
fn view_box_comes_before_width_and_height() {
    let size = |svg: &str| {
        dimensions(svg.as_bytes()).map(|found| {
            (
                found.width,
                found.height,
                found.orientation(),
                found.metadata(),
            )
        })
    };
    assert_eq!(
        size("<svg viewBox='0 0 30 20' width='5' height='6'/>"),
        Some((30.0, 20.0, "landscape", (30, 20)))
    );
    assert_eq!(
        size("<svg viewBox='0,0,30,20' width='5' height='6'/>"),
        Some((5.0, 6.0, "portrait", (5, 6)))
    );
    assert_eq!(size("<svg width='50%' height='6'/>"), None);
    assert_eq!(size("<svg width='0' height='0'/>"), None);
    assert_eq!(size("<svg/"), None);
}

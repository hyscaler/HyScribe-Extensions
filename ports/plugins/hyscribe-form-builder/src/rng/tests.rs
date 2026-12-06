// SPDX-License-Identifier: AGPL-3.0-or-later

//! Against PHP 8's `mt_srand()`, `mt_rand()`, `shuffle()` and `array_rand()`.

use super::*;

#[test]
fn draws_are_php_s() {
    let mut mt = Mt::new(1);
    assert_eq!(
        (mt.next_u32() >> 1, mt.next_u32() >> 1),
        (895_547_922, 2_141_438_069)
    );
    assert_eq!((mt.range(9), mt.range(1_000_000)), (4, 299_363));
    let mut mt = Mt::new(3);
    let sum = (0..700).fold(0u64, |sum, _| {
        (sum + u64::from(mt.next_u32() >> 1)) % 1_000_003
    });
    assert_eq!(sum, 857_862);
    let mut mt = Mt::new(2);
    assert_eq!((mt.range(u32::MAX), mt.range(7)), (1_872_583_848, 7));
    let mut mt = Mt::new(4);
    let draws = [
        mt.range(2_147_483_646),
        mt.range(2_147_483_646),
        mt.range(2_147_483_646),
    ];
    assert_eq!(draws, [2_005_877_883, 1_720_656_047, 202_860_984]);
}

#[test]
fn ranges_are_php_s() {
    let powers = [
        (1, [1, 11, 0, 72, 7]),
        (2, [0, 15, 1, 72, 6]),
        (3, [2, 8, 1, 131, 0]),
        (4, [2, 14, 1, 197, 1]),
        (5, [3, 14, 1, 189, 6]),
    ];
    for (seed, expected) in powers {
        let mut mt = Mt::new(seed);
        let drawn = [3, 15, 1, 255, 7].map(|max| mt.range(max));
        assert_eq!(drawn, expected, "seed {seed}");
    }
    let mut mt = Mt::new(5);
    let big: Vec<u32> = (0..24).map(|_| mt.range(3_000_000_000)).collect();
    let expected = [
        953_453_411,
        236_996_814,
        887_852_006,
        1_562_238_070,
        2_097_710_088,
        385_778_404,
        2_627_419_879,
        1_703_970_750,
        1_521_011_312,
        2_226_588_318,
        2_090_094_288,
        1_274_748_423,
        806_256_527,
        346_781_109,
        2_789_404_647,
        1_895_408_684,
        1_041_703_117,
        679_935_691,
        476_315_166,
        1_177_192_404,
        876_837_974,
        1_779_125_885,
        511_510_674,
        1_271_653_630,
    ];
    assert_eq!(big, expected);
}

#[test]
fn draws_around_the_limit_are_php_s() {
    assert_eq!(Mt::new(3).range(2_365_658_986), 2_365_658_986);
    assert_eq!(Mt::new(3).range(2_365_658_985), 303_761_048);
    let mut mt = Mt::new(4);
    assert_eq!(
        (mt.range(1_073_741_823), mt.range(1_073_741_823)),
        (932_136_058, 646_914_222)
    );
}

#[test]
fn a_shuffle_draws_nothing_for_the_last_place() {
    let mut mt = Mt::new(5);
    mt.shuffle(&mut [1, 2, 3, 4, 5]);
    assert_eq!(mt.next_u32() >> 1, 443_926_003);
    let mut mt = Mt::new(8);
    let mut items = [1, 2, 3];
    mt.shuffle(&mut items);
    assert_eq!((items, mt.next_u32() >> 1), ([2, 3, 1], 2_079_925_240));
}

#[test]
fn shuffles_and_picks_are_php_s() {
    let mut items = [1, 2, 3, 4, 5];
    Mt::new(5).shuffle(&mut items);
    assert_eq!(items, [1, 4, 5, 3, 2]);
    assert_eq!(Mt::new(5).array_rand_many(7, 3), [1, 2, 5]);
    assert_eq!(Mt::new(5).array_rand_many(7, 5), [0, 2, 3, 4, 6]);
    assert_eq!(Mt::new(9).array_rand(4), 2);
    let mut one = [7];
    Mt::new(1).shuffle(&mut one);
    assert_eq!(one, [7]);
}

/// `array_rand( json_decode( $json, true ) )` for the seeds 1 to 10, over
/// `reference/array-rand-golden.php`'s lists of keys.
const ARRAY_RAND: &str = include_str!("../../tests/golden/array-rand.tsv");

#[test]
fn keys_decide_the_slots_array_rand_draws_over() {
    let mut cases = 0;
    for line in ARRAY_RAND.lines() {
        let (keys, picks) = line.split_once('\t').unwrap();
        let keys: Vec<String> = keys.split(',').map(String::from).collect();
        for (seed, want) in (1..).zip(picks.split(',')) {
            let at = Mt::new(seed).array_rand_key(&keys);
            assert_eq!(keys[at], want, "{keys:?} seed {seed}");
        }
        cases += 1;
    }
    assert_eq!(cases, 94);
}

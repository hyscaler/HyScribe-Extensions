// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP's Mersenne Twister and the `array_rand()` and `shuffle()` that
//! draw from it, so the honeypot's random choices follow `mt_srand()`.

use alloc::string::String;
use alloc::vec::Vec;

/// Draws after which a loop that PHP repeats until it succeeds gives up;
/// the odds of reaching it are nil.
const REDRAWS: usize = 1000;

const N: usize = 624;
const M: usize = 397;

/// A key PHP stores as an integer: canonical decimal digits.
fn int_key(key: &str) -> Option<u64> {
    let canonical = key == "0" || (!key.starts_with('0') && !key.is_empty());
    let digits = key.bytes().all(|b| b.is_ascii_digit());
    key.parse().ok().filter(|_| canonical && digits)
}

/// The slots of the array `json_decode( $json, true )` builds from an
/// object with these keys: small ascending integer keys make a packed
/// array whose slot is the key, any other key a hash of dense slots.
fn slots(keys: &[String]) -> Vec<Option<usize>> {
    let mut slots: Vec<Option<usize>> = Vec::new();
    let mut table = 8u64;
    let mut packed = true;
    for (at, key) in keys.iter().enumerate() {
        let size = u64::try_from(slots.len()).unwrap_or(u64::MAX);
        let used = u64::try_from(slots.iter().flatten().count()).unwrap_or(u64::MAX);
        let fits = match int_key(key) {
            Some(k)
                if packed
                    && k >= size
                    && (k < table || ((k >> 1) < table && (table >> 1) < used)) =>
            {
                if k >= table {
                    table *= 2;
                }
                Some(k)
            }
            _ => None,
        };
        match fits {
            Some(k) => {
                slots.resize(usize::try_from(k).unwrap_or(0), None);
                slots.push(Some(at));
            }
            None => {
                packed = false;
                slots.retain(Option::is_some);
                slots.push(Some(at));
            }
        }
    }
    slots
}

/// `mt_srand( $seed )`'s generator.
pub(crate) struct Mt {
    state: [u32; N],
    next: usize,
}

impl Mt {
    /// `mt_srand( $seed )`.
    pub(crate) fn new(seed: u32) -> Mt {
        let mut state = [0u32; N];
        let mut previous = seed;
        for (i, slot) in state.iter_mut().enumerate() {
            if i > 0 {
                previous = 1_812_433_253u32
                    .wrapping_mul(previous ^ (previous >> 30))
                    .wrapping_add(i as u32);
            }
            *slot = previous;
        }
        let mut mt = Mt { state, next: N };
        mt.reload();
        mt
    }

    fn at(&self, index: usize) -> u32 {
        self.state.get(index % N).copied().unwrap_or_default()
    }

    fn reload(&mut self) {
        for k in 0..N {
            let upper = self.at(k) & 0x8000_0000;
            let lower = self.at(k + 1) & 0x7fff_ffff;
            let y = upper + lower;
            let mut word = self.at(k + M) ^ (y >> 1);
            if y & 1 == 1 {
                word ^= 0x9908_b0df;
            }
            self.state
                .get_mut(k)
                .into_iter()
                .for_each(|slot| *slot = word);
        }
        self.next = 0;
    }

    /// The next 32 bits, `php_mt_rand()`.
    pub(crate) fn next_u32(&mut self) -> u32 {
        if self.next >= N {
            self.reload();
        }
        let mut y = self.at(self.next);
        self.next += 1;
        y ^= y >> 11;
        y ^= (y << 7) & 0x9d2c_5680;
        y ^= (y << 15) & 0xefc6_0000;
        y ^ (y >> 18)
    }

    /// `mt_rand( 0, $max )`.
    pub(crate) fn range(&mut self, max: u32) -> u32 {
        let mut result = self.next_u32();
        if max == u32::MAX {
            return result;
        }
        let umax = max + 1;
        if umax & (umax - 1) == 0 {
            return result & (umax - 1);
        }
        let limit = u32::MAX - (u32::MAX % umax) - 1;
        for _ in 0..REDRAWS {
            if result <= limit {
                break;
            }
            result = self.next_u32();
        }
        result % umax
    }

    fn below(&mut self, count: usize) -> usize {
        let max = u32::try_from(count.saturating_sub(1)).unwrap_or(u32::MAX);
        usize::try_from(self.range(max)).unwrap_or(0)
    }

    /// `array_rand( $array )` of an array of `count` entries: the index
    /// of the entry.
    pub(crate) fn array_rand(&mut self, count: usize) -> usize {
        self.below(count)
    }

    /// `array_rand( $array )` of an array with these keys, in order: the
    /// position of the chosen entry. PHP draws over the array's slots, a
    /// packed array's holes included, so the keys decide the draw.
    pub(crate) fn array_rand_key(&mut self, keys: &[String]) -> usize {
        let slots = slots(keys);
        let used = slots.len();
        if keys.len() < used - used / 2 {
            return self.below(keys.len());
        }
        (0..REDRAWS)
            .find_map(|_| slots.get(self.below(used)).copied().flatten())
            .unwrap_or(0)
    }

    /// `array_rand( $array, $wanted )` for `1 < $wanted < count`: the
    /// indexes in order.
    pub(crate) fn array_rand_many(&mut self, count: usize, wanted: usize) -> Vec<usize> {
        let negative = wanted > count / 2;
        let mut left = if negative { count - wanted } else { wanted };
        let mut chosen = alloc::vec![false; count];
        for _ in 0..REDRAWS {
            if left == 0 {
                break;
            }
            let at = self.below(count);
            if let Some(slot) = chosen.get_mut(at)
                && !*slot
            {
                *slot = true;
                left -= 1;
            }
        }
        (0..count)
            .filter(|at| chosen.get(*at).copied().unwrap_or(false) != negative)
            .collect()
    }

    /// `shuffle( $array )`.
    pub(crate) fn shuffle<T>(&mut self, items: &mut [T]) {
        let mut left = items.len();
        while left > 1 {
            left -= 1;
            let pick = usize::try_from(self.range(u32::try_from(left).unwrap_or(0))).unwrap_or(0);
            if pick != left {
                items.swap(pick, left);
            }
        }
    }
}

#[cfg(test)]
mod tests;

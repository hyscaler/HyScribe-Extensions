// SPDX-License-Identifier: AGPL-3.0-or-later

//! The URLs against what the goldens show for each permalink structure.

use super::*;

const HOME: &str = "http://127.0.0.1:18082";

#[test]
fn plain_permalinks_keep_the_one_query_pair() {
    let url = |uri: &str| request(HOME, uri, "");
    assert_eq!(url("/").unwrap(), HOME);
    assert_eq!(url("/index.php").unwrap(), HOME);
    assert_eq!(
        url("/index.php?p=1").unwrap(),
        "http://127.0.0.1:18082/?p=1"
    );
    assert_eq!(url("/?p=999").unwrap(), "http://127.0.0.1:18082/?p=999");
    assert_eq!(url("/?s=hello").unwrap(), "http://127.0.0.1:18082/?s=hello");
    for bad in [
        "/?p=1&x=2",
        "/?x=1",
        "/?p=",
        "/?p=a%20b",
        "/a/",
        "/?paged=2",
        "/?p",
    ] {
        assert!(url(bad).is_err(), "{bad:?}");
    }
}

#[test]
fn pretty_permalinks_use_the_request_path() {
    let url = |uri: &str, structure: &str| request(HOME, uri, structure);
    assert_eq!(url("/", "/%postname%/").unwrap(), "http://127.0.0.1:18082/");
    assert_eq!(
        url("/?s=hello", "/%postname%/").unwrap(),
        "http://127.0.0.1:18082/"
    );
    assert_eq!(
        url("/author/admin/", "/%postname%/").unwrap(),
        "http://127.0.0.1:18082/author/admin/"
    );
    assert_eq!(
        url("/author/admin", "/%postname%").unwrap(),
        "http://127.0.0.1:18082/author/admin"
    );
    assert_eq!(url("/", "/%postname%").unwrap(), HOME);
    assert!(url("/a b/", "/%postname%/").is_err());
    assert!(url("/index.php/x/", "/%postname%/").is_err());
    assert!(request("http://x.test/blog", "/", "").is_err());
}

#[test]
fn canonical_urls_lose_slashes_as_the_plugin_does() {
    assert_eq!(canonical("http://x/?cat=1", "", false), "http://x/?cat=1");
    assert_eq!(canonical("http://x/?cat=1/", "", false), "http://x/?cat=1");
    assert_eq!(
        canonical("http://x/a/", "/%postname%/", false),
        "http://x/a/"
    );
    assert_eq!(canonical("http://x/a/", "/%postname%", false), "http://x/a");
    assert_eq!(canonical("http://x/", "/%postname%", true), "http://x/");
}

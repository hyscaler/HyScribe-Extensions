// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::json::parse;

fn load(json: &str) -> Result<Settings, String> {
    Settings::load(parse(json).as_ref())
}

#[test]
fn defaults_stand_without_stored_options() {
    for stored in [None, parse("[1,2]"), parse("5")] {
        let s = Settings::load(stored.as_ref()).unwrap();
        assert_eq!(s.provider, Provider::Count);
        assert!(
            s.robots
                && s.fence
                && s.html
                && s.ping
                && s.in_home
                && s.in_posts
                && s.in_pages
                && s.lastmod
        );
        assert!(!s.in_cats && !s.in_arch && !s.in_auth && !s.in_tags);
        assert_eq!(
            (s.name.as_str(), s.style.as_str(), s.links_page),
            ("sitemap", "", 1000)
        );
        assert!(s.style_default && s.exclude.is_empty() && s.exclude_cats.is_empty());
        assert_eq!(s.posts_min, 0.2);
        assert_eq!(s.frequency("posts"), "monthly");
        assert_eq!(s.frequency("arch_old"), "yearly");
        assert_eq!(s.priority("home"), 1.0);
        assert_eq!(s.priority("pages"), 0.6);
        assert_eq!(s.priority("nothing"), 0.0);
        assert_eq!(s.frequency("nothing"), "");
        assert_eq!(s.post_types(), ["post", "page"]);
        assert!(s.taxonomies().is_empty());
    }
}

#[test]
fn stored_keys_replace_defaults() {
    let s = load(
        r#"{"sm_b_robots":false,"sm_b_html":0,"sm_b_sitemap_name":"map","sm_b_style_default":"yes","sm_b_style":"x.xsl","sm_b_ping":false,
        "sm_in_home":false,"sm_in_posts":false,"sm_in_pages":false,"sm_in_cats":true,"sm_in_arch":1,"sm_in_auth":true,"sm_in_tags":true,
        "sm_in_lastmod":false,"sm_pr_posts_min":"0.5","sm_cf_posts":"daily","sm_pr_pages":0.9,"sm_unknown":1,"sm_b_exclude":[3,"4",3,0,-1,true,null,"x",2.9],
        "sm_b_exclude_cats":{"a":7},"sm_in_customtypes":["book","",5],"sm_in_tax":["genre"],"sm_cf_genre":"hourly","sm_pr_genre":"0.7"}"#,
    )
    .unwrap();
    assert!(
        !s.robots
            && !s.html
            && !s.ping
            && !s.style_default
            && !s.in_home
            && !s.in_posts
            && !s.in_pages
    );
    assert!(s.in_cats && s.in_arch && s.in_auth && s.in_tags && !s.lastmod);
    assert_eq!(
        (s.name.as_str(), s.style.as_str(), s.posts_min),
        ("map", "x.xsl", 0.5)
    );
    assert_eq!((s.frequency("posts"), s.priority("pages")), ("daily", 0.9));
    assert_eq!(s.exclude, [3, 4, 1, 2]);
    assert_eq!(s.exclude_cats, [7]);
    assert_eq!(s.custom_types, ["book", ""]);
    assert_eq!(s.post_types(), ["book"]);
    assert_eq!(s.taxonomies(), ["genre", "post_tag", "category"]);
    assert_eq!((s.frequency("genre"), s.priority("genre")), ("hourly", 0.7));
}

#[test]
fn a_stored_value_of_another_type_is_read_as_php_reads_it() {
    let s = load(r#"{"sm_b_robots":"yes","sm_b_sitemap_name":5,"sm_pr_posts_min":[1],"sm_in_lastmod":0,"sm_cf_posts":3}"#).unwrap();
    assert!(!s.robots);
    assert_eq!(s.name, "sitemap");
    assert_eq!(s.posts_min, 0.2);
    assert!(s.lastmod);
    assert_eq!(s.frequency("posts"), "monthly");
    let s = load(r#"{"sm_pr_posts_min":true,"sm_in_tax":"genre"}"#).unwrap();
    assert_eq!(s.posts_min, 1.0);
    assert_eq!(s.in_tax, ["genre"]);
}

#[test]
fn providers() {
    let provider = |json: &str| load(json).map(|s| s.provider);
    assert_eq!(
        provider(r#"{"sm_b_prio_provider":"GoogleSitemapGeneratorPrioByAverageProvider"}"#),
        Ok(Provider::Average)
    );
    assert_eq!(
        provider(r#"{"sm_b_prio_provider":"GoogleSitemapGeneratorPrioByCountProvider"}"#),
        Ok(Provider::Count)
    );
    assert_eq!(
        provider(r#"{"sm_b_prio_provider":""}"#),
        Ok(Provider::Fixed)
    );
    assert!(
        provider(r#"{"sm_b_prio_provider":"Other"}"#)
            .unwrap_err()
            .contains("Other")
    );
    assert!(provider(r#"{"sm_b_prio_provider":3}"#).is_err());
}

#[test]
fn a_base_url_is_refused() {
    assert!(load(r#"{"sm_b_baseurl":"https://x.example"}"#).is_err());
    assert!(load(r#"{"sm_b_baseurl":""}"#).is_ok());
}

#[test]
fn links_to_a_page_are_clamped() {
    for (stored, expected) in [
        ("1000", 1000),
        ("\"abc\"", 1000),
        ("0", 1000),
        ("-5", 1000),
        ("1", 100),
        ("99", 100),
        ("100", 100),
        ("2500.9", 2500),
        ("\"300\"", 300),
        ("50000", 50000),
        ("50001", 50000),
        ("1e30", 50000),
        ("1e999", 1000),
        ("true", 100),
        ("[1]", 1000),
    ] {
        let s = load(&format!("{{\"sm_links_page\":{stored}}}")).unwrap();
        assert_eq!(s.links_page, expected, "{stored}");
    }
}

#[test]
fn the_fence_needs_the_stored_robots_flag() {
    assert!(load(r#"{"sm_b_robots":true}"#).unwrap().fence);
    assert!(!load(r#"{"sm_b_robots":false}"#).unwrap().fence);
    let partial = load(r#"{"sm_b_sitemap_name":"map"}"#).unwrap();
    assert!(partial.robots && !partial.fence);
}

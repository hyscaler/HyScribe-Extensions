// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/oceanwp-strings.php.

// aAnchorContext is the translators' context of the anchor link strings.
const aAnchorContext = "Used for creation of SEO friendly anchor links. Do not use spaces or pound keys."

// aStrings are oceanwp_theme_strings()'s strings: key, filter, text and
// the _x() context ("" for __()).
var aStrings = [...][4]string{
	{"owp-string-open-menu", "ocean_wai_open_menu", "View website Menu", ""},
	{"owp-string-vertical-header-toggle", "ocean_wai_vertical_header_toggle", "Toggle the button to expand or collapse the Menu", ""},
	{"owp-string-vertical-header-anchor", "ocean_vertical_header_anchor", "vertical-header-toggle", aAnchorContext},
	{"owp-string-fullscreen-header-anchor", "ocean_full_screen_anchor", "header-menu-toggle", aAnchorContext},
	{"owp-string-mobile-icon-anchor", "ocean_mobile_icon_anchor", "mobile-menu-toggle", aAnchorContext},
	{"owp-string-close-mobile-menu", "ocean_wai_close_mobile_menu", "Close mobile menu", ""},
	{"owp-string-mh-search-close-anchor", "ocean_mh_search_close_anchor", "mobile-header-search-close", aAnchorContext},
	{"owp-string-sidr-close-anchor", "ocean_sidr_close_anchor", "sidr-menu-close", aAnchorContext},
	{"owp-string-mobile-fullscreen-anchor", "ocean_mobile_fullscreen_anchor", "mobile-fullscreen-menu", aAnchorContext},
	{"owp-string-search-form-label", "ocean_wai_search_form_label", "Search this website", ""},
	{"owp-string-close-search-form", "ocean_wai_close_search_form", "Close this search form", ""},
	{"owp-string-search-field", "ocean_wai_search_field", "Insert search query", ""},
	{"owp-string-search-text", "ocean_search_text", "Search", ""},
	{"owp-string-esc-close-notice", "ocean_close_search_panel", "Press Escape to close the search panel.", ""},
	{"owp-string-mobile-search-text", "ocean_mobile_search_text", "Search", ""},
	{"owp-string-mobile-submit-search", "ocean_wai_mobile_search_submit", "Submit search", ""},
	{"owp-string-mobile-search-anchor", "ocean_mobile_search_anchor", "mobile-header-search", aAnchorContext},
	{"owp-string-header-replace-search-text", "ocean_header_replace_search_text", "Type then hit enter to search...", ""},
	{"owp-string-hs-overlay-close-anchor", "ocean_hs_overlay_close_anchor", "hsoverlay-close", aAnchorContext},
	{"owp-string-header-skip-link", "ocean_header_skip_link", "Skip to content", ""},
	{"owp-string-scroll-top", "ocean_wai_scroll_top", "Scroll to the top of the page", ""},
	{"owp-string-mobile-fs-search-text", "ocean_mobile_fs_search_text", "Type your search", ""},
	{"owp-string-search-overlay-search-text", "ocean_search_overlay_search_text", "Type then hit enter to search", ""},
	{"owp-string-vertical-header-search-text", "ocean_vertical_header_search_text", "Search...", ""},
	{"owp-string-medium-header-search-text", "ocean_medium_header_search_text", "Search...", ""},
	{"owp-string-comment-logout-text", "ocean_comment_logout_text", "Log out of this account", ""},
	{"owp-string-comment-placeholder", "ocean_comment_placeholder", "Your comment here...", ""},
	{"owp-string-comment-profile-edit", "ocean_comment_profile_edit", "Click to edit your profile", ""},
	{"owp-string-comment-post-button", "ocean_comment_post_button", "Post Comment", ""},
	{"owp-string-comment-name-req", "ocean_comment_name_req", "Name (required)", ""},
	{"owp-string-comment-email-req", "ocean_comment_email_req", "Email (required)", ""},
	{"owp-string-comment-name", "ocean_comment_name", "Name", ""},
	{"owp-string-comment-email", "ocean_comment_email", "Email", ""},
	{"owp-string-comment-website", "ocean_comment_website", "Website", ""},
	{"owp-string-search-continue-reading", "ocean_search_continue_reading", "Continue Reading", ""},
	{"owp-string-post-continue-reading", "ocean_post_continue_reading", "Continue Reading", ""},
	{"owp-string-single-related-posts", "ocean_single_related_posts", "You Might Also Like", ""},
	{"owp-string-single-next-post", "ocean_single_next_post", "Next Post", ""},
	{"owp-string-single-prev-post", "ocean_single_prev_post", "Previous Post", ""},
	{"owp-string-single-screen-reader-rm", "ocean_single_screen_reader_rm", "Read more articles", ""},
	{"owp-string-author-page", "ocean_author_page", "Visit author page", ""},
	{"owp-string-woo-quick-view-text", "ocean_woo_quick_view_text", "Quick View", ""},
	{"owp-string-woo-quick-view-close", "ocean_woo_quick_view_close", "Close quick preview", ""},
	{"owp-string-woo-floating-bar-select-btn", "ocean_woo_floating_bar_select_btn", "Select Options", ""},
	{"owp-string-woo-floating-bar-selected", "ocean_woo_floating_bar_selected", "Selected:", ""},
	{"owp-string-woo-floating-bar-out-stock", "ocean_woo_floating_bar_out_stock", "Out of stock", ""},
	{"owp-string-woo-nav-next-product", "ocean_woo_nav_next_text", "Next Product", ""},
	{"owp-string-woo-nav-prev-product", "ocean_woo_nav_prev_text", "Previous Product", ""},
	{"owp-string-website-search-icon", "ocean_wai_website_search_icon", "Toggle website search", ""},
	{"owp-string-website-search-form", "ocean_wai_website_search_form", "Website search form", ""},
	{"owp-string-mobile-search", "ocean_wai_mobile_search", "Search for:", ""},
	{"owp-string-fullscreen-submit-search", "ocean_wai_fullscreen_search_submit", "After typing hit enter to submit search query", ""},
	{"owp-string-link-post-format", "ocean_wai_link_post_format", "Visit this link", ""},
	{"owp-string-new-tab-alert", "ocean_wai_new_tab_alert", "Opens in a new tab", ""},
	{"owp-string-read-more", "ocean_wai_read_more", "Read more about", ""},
	{"owp-string-read-more-article", "ocean_wai_read_more_article", "Read more about the article", ""},
	{"owp-string-current-read", "ocean_wai_current_read", "You are currently viewing", ""},
	{"owp-string-author-img", "ocean_wai_author_img", "Post author avatar", ""},
	{"owp-string-wai-next-product", "ocean_wai_next_product", "View next product", ""},
	{"owp-string-wai-prev-product", "ocean_wai_prev_product", "View previous product", ""},
	{"owp-string-posted-by", "ocean_posted_by", "By", "Prefix for post author name"},
	{"owp-string-written-by", "ocean_written_by", "Written by", "Prefix for post author name"},
	{"owp-string-all-posts-by", "ocean_wai_all_posts_by", "All posts by", "Aria label prefix for post author link"},
	{"owp-string-posted-on", "ocean_posted_on", "Published", "Prefix for post published date"},
	{"owp-string-updated-on", "ocean_updated_on", "Updated", "Prefix for post modified date"},
	{"owp-string-reading-one", "ocean_reading_one", "min read", "Suffix for post reading time equal to 1"},
	{"owp-string-reading-more", "ocean_reading_more", "mins read", "Suffix for post reading time more than 1"},
	{"owp-string-posted-in", "ocean_posted_in", "Posted in", "Prefix for categories list"},
	{"owp-string-tagged-as", "ocean_tagged_as", "Tagged as", "Prefix for tags list"},
	{"owp-string-wai-updated-on", "ocean_wai_updated_on", "Updated on", "Aria label: post modified date"},
	{"owp-string-wai-published-on", "ocean_wai_published_on", "Published on", "Aria label: post published date"},
	{"owp-string-wai-reading-time", "ocean_wai_reading_time", "Reading time", "Aria label: post reading time"},
	{"owp-string-wai-comments", "ocean_wai_comments", "Comments", "Aria label: post comments"},
}

// oceanwpThemeStrings is oceanwp_theme_strings( $value, false ). The
// strings and their filters are built once per request: PHP builds them
// at each call, with the same answers within a request.
func oceanwpThemeStrings(value string) string {
	strs := once("a_theme_strings", func() V {
		a := NewArray()
		for _, s := range aStrings {
			text := __(s[2])
			if s[3] != "" {
				text = x(s[2], s[3])
			}
			a.Set(s[0], applyFilters(s[1], S(text)))
		}
		return applyFilters("oceanwp_theme_strings", a)
	})
	return strs.Get(value).String()
}

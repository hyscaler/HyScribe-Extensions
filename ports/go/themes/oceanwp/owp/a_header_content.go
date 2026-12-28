// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/header-content.php. Its hooks are added when the file loads, some
// under conditions on the theme mods: here they are added always and
// check their condition when they run. WooCommerce's are left out.

// aRegisterContent adds header-content.php's hooks in its order;
// registerHeader calls it.
func aRegisterContent() {
	// header-content.php: oceanwp_mobile_icon at 1 when the elements' position is three.
	action("ocean_header_inner_left_content", 1, 1, func([]V) {
		if modIs("ocean_mobile_elements_positioning", "one", "three") {
			oceanwpMobileIcon()
		}
	})
	action("ocean_header_inner_middle_content", 10, 1, func([]V) { oceanwpHeaderLogo() })
	action("ocean_header_inner_middle_content", 11, 1, func([]V) {
		if aTrue(mod("ocean_menu_social", false)) {
			oceanwpHeaderSocial()
		}
	})
	action("ocean_header_inner_middle_content", 12, 1, func([]V) { oceanwpHeaderNavigation() })
	action("ocean_header_inner_right_content", 99, 1, func([]V) {
		if !modIs("ocean_mobile_elements_positioning", "one", "three") {
			oceanwpMobileIcon()
		}
	})
	// oceanwp_accessible_header_video_boot() on wp at 20 adds the media at
	// 5 on one of these two hooks, when the accessible header video is on.
	action("ocean_before_top_bar", 5, 1, func([]V) {
		if aHeaderMediaHook() == "ocean_before_top_bar" {
			oceanwpAccessibleHeaderMediaRender()
		}
	})
	action("ocean_before_header", 5, 1, func([]V) {
		if aHeaderMediaHook() == "ocean_before_header" {
			oceanwpAccessibleHeaderMediaRender()
		}
	})
}

// oceanwpHeaderLogo is oceanwp_header_logo().
func oceanwpHeaderLogo() { templatePart("partials/header/logo", "") }

// oceanwpHeaderSocial is oceanwp_header_social().
func oceanwpHeaderSocial() { templatePart("partials/header/social", "") }

// oceanwpHeaderNavigation is oceanwp_header_navigation().
func oceanwpHeaderNavigation() { templatePart("partials/header/nav", "") }

// oceanwpMobileIcon is oceanwp_mobile_icon().
func oceanwpMobileIcon() { templatePart("partials/mobile/mobile-icon", "") }

// oceanwpAccessibleHeaderMediaRender is oceanwp_accessible_header_media_render().
func oceanwpAccessibleHeaderMediaRender() {
	video := is("has_header_video")
	image := is("has_header_image")
	fallback := oceanwpIsAccessibilityFeatureEnabled("ocean_accessible_header_video_fallback_mobile", B(oceanAccessibilityGetHeaderMediaDefaultValue()))
	classes := NewArray()
	if fallback {
		classes.Push(S("has-mobile-fallback"))
	}
	if video {
		if fallback && image {
			w(`<div class="custom-header-media ocean-accessible-header-media ocean-accessible-image">`)
			echo("the_custom_header_markup")
			w("</div>")
			return
		}
		w(`<div class="custom-header-media ocean-accessible-header-media ocean-accessible-video ` + EscHTML(aImplode(" ", classes)) + `">`)
		echo("the_custom_header_markup")
		w("</div>")
		return
	}
	if image {
		w(`<div class="custom-header-media ocean-accessible-header-media ocean-accessible-image">`)
		echo("the_custom_header_markup")
		w("</div>")
	}
}

// aHeaderMediaHook is where oceanwp_accessible_header_video_boot() adds the
// accessible header media, "" for nowhere; decided once per request.
func aHeaderMediaHook() string {
	return once("a_header_media", func() V {
		// header-content.php adds the boot only when this is on at load.
		if !oceanwpIsAccessibleHeaderVideoEnabled() {
			return S("")
		}
		if !is("has_header_video") && !is("has_header_image") {
			return S("")
		}
		if !oceanwpIsHeaderStyleSupported(List("minimal", "top", "center", "medium")) {
			return S("")
		}
		position := mod("ocean_accessible_header_video_position", "above_top_bar")
		visibility := mod("ocean_accessible_header_video_visibility", "homepage")
		home := is("is_front_page") || is("is_home")
		if visibility.Is("homepage") && !home {
			return S("")
		}
		if !Truthy(mod("ocean_top_bar", true)) {
			position = S("above_header")
		}
		switch {
		case position.Is("above_top_bar"):
			return S("ocean_before_top_bar")
		case position.Is("above_header"):
			return S("ocean_before_header")
		}
		return S("")
	}).String()
}

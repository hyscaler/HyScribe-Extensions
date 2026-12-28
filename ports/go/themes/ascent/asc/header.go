// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

// The header's template parts.

func contactInfo() {
	w("\n<div class=\"mail-info\">\n    \n    ")
	phone, email := opt("asc_phone_number", B(false)), opt("asc_email_id", B(false))
	w("    ")
	if Truthy(phone) {
		p := EscHTML(phone.String())
		w("        <span class=\"phone-info\"><i class=\"fas fa-phone-square-alt\"></i> <a href=\"tel:", p, "\">", p, "</a></span>\n    ")
	}
	w("\n    ")
	if Truthy(email) {
		e := EscHTML(email.String())
		w("        <span><i class=\"fas fa-envelope\"></i> <a href=\"mailto:", e, "\">", e, "</a></span>\n    ")
	}
	w("\n</div>")
}

// socialIcons is ascent_socialmedia_navs(): each option and its icon's classes, in order.
var socialIcons = [][2]string{
	{"asc_twitter_url", "fab fa-twitter"}, {"asc_facebook_url", "fab fa-facebook"}, {"asc_google_plus_url", "fab fa-google-plus"},
	{"asc_linkedin_url", "fab fa-linkedin"}, {"asc_instagram_url", "fab fa-instagram"}, {"asc_youtube_url", "fab fa-youtube"},
	{"asc_skype_url", "fab fa-skype"}, {"asc_dribbble_url", "fab fa-dribbble"}, {"asc_digg_url", "fab fa-digg"},
	{"asc_github_url", "fab fa-github"}, {"asc_delicious_url", "fab fa-delicious"}, {"asc_reddit_url", "fab fa-reddit"},
	{"asc_pinterest_url", "fab fa-pinterest"}, {"asc_flickr_url", "fab fa-flickr"}, {"asc_rss_url", "fas fa-rss-square"},
	{"asc_whatsapp_number", "fab fa-whatsapp-square"},
}

func socialMedia() {
	message := __("Hey, Please visit our website to get more info.")
	text := rawurlencode(message + " " + get("home_url").String())
	w("\n<div class=\"header-social-icon-wrap\">\n\n    <ul class=\"social-icons\">\n       ")
	for _, icon := range socialIcons {
		u := opt(icon[0], B(false))
		if !Truthy(u) {
			continue
		}
		if icon[0] == "asc_whatsapp_number" {
			w("<li class=\"social-icon\">\n              <a target=\"_blank\" href=\"", escURL("https://api.whatsapp.com/send?phone="+u.String()+"&text="+text),
				"\"><i class=\"", escAttr(icon[1]), "\"></i></a>\n              </li>")
			continue
		}
		w("<li class=\"social-icon\"><a target=\"_blank\" href=\"", escURL(u.String()), "\"><i class=\"", escAttr(icon[1]), "\"></i></a></li>")
	}
	w("    </ul>\n    \n</div>\n")
}

func logo() {
	w("\n<div id=\"logo\">\n    <div class=\"site-header-inner col-md-12\">\n        <div class=\"site-branding\">\n            <h1 class=\"site-title\">\n                ")
	image := opt("asc_logo", B(false))
	custom := Truthy(get("get_custom_logo"))
	name := escAttr(get("get_bloginfo", S("name"), S("display")).String())
	switch {
	case custom:
		echo("the_custom_logo")
	case Truthy(image):
		w("                    <a href=\"", homeURL(), "\" title=\"", name, "\" rel=\"home\"><img src=\"", escURL(image.String()), "\" alt=\"")
		echo("bloginfo", S("name"))
		w("\"></a>\n                    ")
	default:
		w("                    <a href=\"", homeURL(), "\" title=\"", name, "\" rel=\"home\">")
		echo("bloginfo", S("name"))
		w("</a>\n                    ")
	}
	w("            </h1>\n            ")
	if is("display_header_text") {
		w("              <h4 class=\"site-description\">")
		echo("bloginfo", S("description"))
		w("</h4>\n            ")
	}
	w("        </div>\n    </div>\n</div>")
}

// navMenuDefaults are wp_nav_menu()'s defaults, which it hands its
// fallback wp_page_menu() with the given arguments.
var navMenuDefaults = Map("menu", "", "container", "div", "container_class", "", "container_id", "", "container_aria_label", "",
	"menu_class", "menu", "menu_id", "", "echo", true, "fallback_cb", "wp_page_menu", "before", "", "after", "", "link_before", "",
	"link_after", "", "items_wrap", `<ul id="%1$s" class="%2$s">%3$s</ul>`, "item_spacing", "preserve", "depth", 0, "walker", "", "theme_location", "")

func menu() {
	w("\n<nav class=\"main-menu\" aria-label=\"", escAttr(__("Main Menu")), "\">\n    ")
	args := Map("theme_location", "main-menu", "container", false, "menu_class", "header-nav clearfix", "echo", false)
	if is("has_nav_menu", S("main-menu")) {
		w(get("wp_nav_menu", args).String())
	} else {
		// The host's wp_nav_menu() has no fallback: wp_page_menu() is called as it calls it.
		w(get("wp_page_menu", Merge(navMenuDefaults, args)).String())
	}
	w("</nav>\n<div id=\"responsive-menu-container\"></div>")
}

func headerSearchForm() {
	w("<div id=\"header-search-form-wrap\" class=\"header-search-form-wrap\">\n   <div class=\"container\">\n      <form role=\"search\" method=\"get\" class=\"header-search-form search-form\" action=\"", homeURL(),
		"\">\n         <div class=\"control-group\">\n            <i class=\"fas fa-search\"></i>  \n            <input type=\"search\" class=\"search-field\" placeholder=\"", escAttr(x("Search &hellip;", "placeholder")),
		"\" value=\"", escAttr(get("get_search_query").String()), "\" name=\"s\" aria-label=\"", escAttr(x("Search for:", "label")),
		"\">\n            <button class=\"search\" type=\"submit\" aria-label=\"", escAttr(__("Search")),
		"\"><i class=\"fas fa-search\" aria-hidden=\"true\"></i></button>\n         </div>\n      </form>\n   </div>\n</div>\n")
}

func banner() {
	height := ""
	if h := opt("asc_home_slider_video_height", B(false)); !Empty(h) {
		height = "height: " + h.String() + "px"
	}
	if Loose(opt("asc_home_page_slider", B(false)), I(1)) && is("is_front_page") {
		w("    <div id=\"home-slider\" class=\"\">\n        <div class=\"main-owl-carousel owl-carousel owl-theme\">\n        ")
		overlay := " default-bg"
		if Truthy(opt("asc_enable_slider_overlay_bg", S(""))) {
			overlay = "bg-overlay"
		}
		w("        ")
		// ascent_home_slider(): five items, each an image, a video and a description.
		for n := int64(1); n <= 5; n++ {
			w("        ")
			image, video := opt("asc_slider_image_"+itoa(n), B(false)), opt("asc_slider_video_"+itoa(n), B(false))
			kind := "image_type"
			if Truthy(video) {
				kind = "video_type"
			}
			description := opt("asc_slider_description_"+itoa(n), B(false))
			w("            ")
			if Truthy(image) || Truthy(video) {
				sliderItem(kind, image, video.String(), description, height, overlay)
			}
			w("        ")
		}
		w("        </div><!--.main-owl-carousel-->\n    </div><!--.home-carousel-->\n")
		return
	}
	w("    ")
	if !on("asc_static_header_banner_image") {
		return
	}
	w("        <div id=\"banner\">\n          ")
	if u := get("get_header_image"); Truthy(u) {
		header := get("get_custom_header")
		w("            <a href=\"", homeURL(), "\" rel=\"home\">\n                <img class=\"site-banner\" src=\"", escURL(u.String()), "\" width=\"", itoa(absint(header.Get("width"))),
			"\" height=\"", itoa(absint(header.Get("height"))), "\" alt=\"", escAttr(get("get_bloginfo", S("name"), S("display")).String()), "\">\n            </a>\n          ")
	} else {
		w("               <img src=\"", escURL(themeURI()+"assets/images/banner.jpg"), "\" alt=\"\">\n            ")
	}
	w("        </div>\n    ")
}

func sliderItem(kind string, image V, video string, description V, height, overlay string) {
	w("                <div class=\"item ", escAttr(kind), "\">\n                    ")
	if kind == "video_type" {
		w("                        ")
		embed := ""
		switch videoType(video) {
		case "youtube":
			embed = youtubeEmbed(video)
		case "vimeo":
			embed = vimeoEmbed(video)
		}
		w("                        ")
		if embed != "" {
			w("                            <iframe class=\"video-frame\" src=\"", escURL(embed), "\" style=\"", escAttr(height), "\"></iframe>\n                        ")
		} else {
			w("                            <h2 class=\"text-center video-frame\"><br><br><br> ", escHTML__("Please provide valid video URL."), "</h2>\n                        ")
		}
		w("\n                    ")
	} else {
		w("                        <div class=\"", escAttr(overlay), "\"></div>\n                        <img src=\"", escURL(image.String()), "\" class=\"gallery-post-single\" alt=\"\"/>\n                    ")
	}
	w("\n                    <div class=\"content-wrapper clearfix\">\n                        <div class=\"container\">\n                            <div class=\"slide-content text-center clearfix\">\n                                ",
		ksesPost(description.String()), "                            </div>\n                        </div>\n                    </div>\n                </div><!--.item 1-->\n            ")
}

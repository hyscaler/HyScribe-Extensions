// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"regexp"
	"strings"
)

// Asset is a script or stylesheet the plugin enqueues, as the component
// registers it from public/.
type Asset struct {
	Style        bool
	Handle, Src  string
	Deps         []string
	Strategy     string
	InlineBefore bool
}

// Assets is HT_CTC_Scripts::register_scripts() on wp_enqueue_scripts: the
// files enqueued, in order, and the inline styles of the main stylesheet.
type Assets struct {
	Files  []Asset
	Inline []string
}

// Scripts is register_scripts() with the animation styles the plugin's own
// ht_ctc_ah_scripts_after callback adds.
func (p *Plugin) Scripts() Assets {
	os := castArray(p.Option("ht_ctc_othersettings"))
	cb := castArray(p.Option("ht_ctc_code_blocks"))
	strategy := attr(os, "js_load", "defer")
	var a Assets
	p.H.Action("ht_ctc_ah_scripts_before")
	a.Files = append(a.Files, Asset{Style: true, Handle: "ht_ctc_main_css", Src: "new/inc/assets/css/main.css"},
		Asset{Handle: "ht_ctc_app_js", Src: "new/inc/assets/js/app.js", Deps: []string{"jquery"}, Strategy: strategy})
	if css := CustomCSS(get(cb, "custom_css")); css != "" && css != "0" {
		a.Inline = append(a.Inline, css)
	}
	if os.Isset("enable_group") {
		a.Files = append(a.Files, Asset{Handle: "ht_ctc_group_js", Src: "new/inc/assets/js/group.js", Deps: []string{"ht_ctc_app_js"}, Strategy: strategy})
	}
	if os.Isset("enable_share") {
		a.Files = append(a.Files, Asset{Handle: "ht_ctc_share_js", Src: "new/inc/assets/js/share.js", Deps: []string{"ht_ctc_app_js"}, Strategy: strategy})
	}
	if css := p.animationStyles(); css != "" {
		a.Inline = append(a.Inline, css)
	}
	p.H.Action("ht_ctc_ah_scripts_after")
	return a
}

const space = `[ \t\n\v\f\r]`

var (
	cssComment  = regexp.MustCompile(`/\*[^*]*\*+([^/][^*]*\*+)*/`)
	cssURL      = regexp.MustCompile(`(?i)url` + space + `*\((?:["']?)(?:[^"')]+)(?:["']?)\)`)
	cssExpr     = regexp.MustCompile(`(?i)expression` + space + `*\(`)
	cssJS       = regexp.MustCompile(`(?i)javascript` + space + `*:`)
	cssDialogs  = regexp.MustCompile(`(?i)\b(alert|confirm|prompt)` + space + `*\([^)]*\)`)
	cssOther    = regexp.MustCompile(`[^a-zA-Z0-9 \t\n\v\f\r#.:;,\-%{}()/@!\[\]="'_*>+~&\\]`)
	spaces      = regexp.MustCompile(space + `+`)
	minComments = regexp.MustCompile(`(?s)/\*.*?\*/`)
	minPunct    = regexp.MustCompile(space + `*([{};:,])` + space + `*`)
)

// CustomCSS is the custom CSS setting as register_scripts() cleans it
// before it adds it inline.
func CustomCSS(css string) string {
	if css == "" {
		return ""
	}
	css = Decode(css, true)
	css = cssComment.ReplaceAllString(css, "")
	css = StripAllTags(css)
	for _, re := range []*regexp.Regexp{cssURL, cssExpr, cssJS, cssDialogs, cssOther} {
		css = re.ReplaceAllString(css, "")
	}
	return spaces.ReplaceAllString(Trim(css), " ")
}

// minify is HT_CTC_Animations::minify_css().
func minify(css string) string {
	css = minComments.ReplaceAllString(css, "")
	css = minPunct.ReplaceAllString(css, "$1")
	css = strings.ReplaceAll(css, ";}", "}")
	return Trim(spaces.ReplaceAllString(css, " "))
}

var camel = regexp.MustCompile(`([a-z0-9])([A-Z])`)
var nonWord = regexp.MustCompile(`[^a-zA-Z0-9_]`)
var underscores = regexp.MustCompile(`_{2,}`)

// keyframes are the animations' keyframes by method name, the selector
// in place of %s.
var keyframes = map[string]string{
	"bounce":          "@keyframes bounce{from,20%,53%,to{animation-timing-function:cubic-bezier(0.215,0.61,0.355,1);transform:translate3d(0,0,0)}40%,43%{animation-timing-function:cubic-bezier(0.755,0.05,0.855,0.06);transform:translate3d(0,-30px,0) scaleY(1.1)}70%{animation-timing-function:cubic-bezier(0.755,0.05,0.855,0.06);transform:translate3d(0,-15px,0) scaleY(1.05)}80%{transition-timing-function:cubic-bezier(0.215,0.61,0.355,1);transform:translate3d(0,0,0) scaleY(0.95)}90%{transform:translate3d(0,-4px,0) scaleY(1.02)}}.%s{animation-name:bounce;transform-origin:center bottom}",
	"flash":           "@keyframes flash{from,50%,to{opacity:1}25%,75%{opacity:0}}.%s{animation-name:flash}",
	"pulse":           "@keyframes pulse{from{transform:scale3d(1,1,1)}50%{transform:scale3d(1.05,1.05,1.05)}to{transform:scale3d(1,1,1)}}.%s{animation-name:pulse;animation-timing-function:ease-in-out}",
	"heart_beat":      "@keyframes heartBeat{0%{transform:scale(1)}14%{transform:scale(1.3)}28%{transform:scale(1)}42%{transform:scale(1.3)}70%{transform:scale(1)}}.%s{animation-name:heartBeat;animation-duration:calc(1s * 1.3);animation-duration:calc(var(1) * 1.3);animation-timing-function:ease-in-out}",
	"flip":            "@keyframes flip{from{transform:perspective(400px) scale3d(1,1,1) translate3d(0,0,0) rotate3d(0,1,0,-360deg);animation-timing-function:ease-out}40%{transform:perspective(400px) scale3d(1,1,1) translate3d(0,0,150px) rotate3d(0,1,0,-190deg);animation-timing-function:ease-out}50%{transform:perspective(400px) scale3d(1,1,1) translate3d(0,0,150px) rotate3d(0,1,0,-170deg);animation-timing-function:ease-in}80%{transform:perspective(400px) scale3d(.95,.95,.95) translate3d(0,0,0) rotate3d(0,1,0,0deg);animation-timing-function:ease-in}to{transform:perspective(400px) scale3d(1,1,1) translate3d(0,0,0) rotate3d(0,1,0,0deg);animation-timing-function:ease-in}}.%s{backface-visibility:visible;animation-name:flip}",
	"tada":            "@keyframes tada{from{transform:scale3d(1,1,1)}10%,20%{transform:scale3d(.9,.9,.9) rotate3d(0,0,1,-3deg)}30%,50%,70%,90%{transform:scale3d(1.1,1.1,1.1) rotate3d(0,0,1,3deg)}40%,60%,80%{transform:scale3d(1.1,1.1,1.1) rotate3d(0,0,1,-3deg)}to{transform:scale3d(1,1,1)}}.%s{animation-name:tada}",
	"bounce_in_left":  "@keyframes bounceInLeft{from,60%,75%,90%,to{animation-timing-function:cubic-bezier(0.215,0.61,0.355,1)}0%{opacity:0;transform:translate3d(-3000px,0,0) scaleX(3)}60%{opacity:1;transform:translate3d(25px,0,0) scaleX(1)}75%{transform:translate3d(-10px,0,0) scaleX(0.98)}90%{transform:translate3d(5px,0,0) scaleX(0.995)}to{transform:translate3d(0,0,0)}}.%s{animation-name:bounceInLeft}",
	"bounce_in_right": "@keyframes bounceInRight{from,60%,75%,90%,to{animation-timing-function:cubic-bezier(0.215,0.61,0.355,1)}from{opacity:0;transform:translate3d(3000px,0,0) scaleX(3)}60%{opacity:1;transform:translate3d(-25px,0,0) scaleX(1)}75%{transform:translate3d(10px,0,0) scaleX(0.98)}90%{transform:translate3d(-5px,0,0) scaleX(0.995)}to{transform:translate3d(0,0,0)}}.%s{animation-name:bounceInRight}",
	"bounce_in":       "@keyframes bounceIn{from,20%,40%,60%,80%,to{animation-timing-function:cubic-bezier(0.215,0.61,0.355,1)}0%{opacity:0;transform:scale3d(0.3,0.3,0.3)}20%{transform:scale3d(1.1,1.1,1.1)}40%{transform:scale3d(0.9,0.9,0.9)}60%{opacity:1;transform:scale3d(1.03,1.03,1.03)}80%{transform:scale3d(0.97,0.97,0.97)}to{opacity:1;transform:scale3d(1,1,1)}}.%s{animation-duration:calc(1s * 0.75);animation-duration:calc(var(1) * 0.75);animation-name:bounceIn}",
	"bounce_in_down":  "@keyframes bounceInDown{from,60%,75%,90%,to{animation-timing-function:cubic-bezier(0.215,0.61,0.355,1)}0%{opacity:0;transform:translate3d(0,-3000px,0) scaleY(3)}60%{opacity:1;transform:translate3d(0,25px,0) scaleY(0.9)}75%{transform:translate3d(0,-10px,0) scaleY(0.95)}90%{transform:translate3d(0,5px,0) scaleY(0.985)}to{transform:translate3d(0,0,0)}}.%s{animation-name:bounceInDown}",
	"bounce_in_up":    "@keyframes bounceInUp{from,60%,75%,90%,to{animation-timing-function:cubic-bezier(0.215,0.61,0.355,1)}from{opacity:0;transform:translate3d(0,3000px,0) scaleY(5)}60%{opacity:1;transform:translate3d(0,-20px,0) scaleY(0.9)}75%{transform:translate3d(0,10px,0) scaleY(0.95)}90%{transform:translate3d(0,-5px,0) scaleY(0.985)}to{transform:translate3d(0,0,0)}}.%s{animation-name:bounceInUp}",
	"center":          "@keyframes center{from{transform:scale(0);}to{transform:scale(1);}}.%s{animation: center .25s;}",
	"corner":          "@keyframes ht_ctc_anim_corner {0% {opacity: 0;transform: scale(0);}100% {opacity: 1;transform: scale(1);}}.%s {animation-name: ht_ctc_anim_corner;animation-timing-function: cubic-bezier(0.25, 1, 0.5, 1);transform-origin: bottom var(--side, right);}",
	"zoom_in":         "@keyframes zoomIn { from { opacity: 0; transform: scale3d(0.3, 0.3, 0.3); } 50% { opacity: 1; } } .%s { animation: zoomIn .25s; }",
	"bottom_right":    "@keyframes bounceInBR { 0% { transform: translateY(1000px) translateX(1000px); opacity: 0; } 100% { transform: translateY(0) translateX(0); opacity: 1; } } .%s { animation: bounceInBR 0.5s linear both; }",
}

// AnimationCSS is HT_CTC_Animations::build_css(), minified.
func AnimationCSS(base, selector, animation, duration, delay, iterations string) string {
	css := "." + base + "{animation-duration:" + EscAttr(duration) + ";animation-fill-mode:both;animation-delay:" +
		EscAttr(delay) + ";animation-iteration-count:" + EscAttr(iterations) + ";}"
	name := camel.ReplaceAllString(animation, "${1}_${2}")
	name = underscores.ReplaceAllString(asciiLower(nonWord.ReplaceAllString(name, "_")), "_")
	if k, ok := keyframes[strings.Trim(name, "_")]; ok {
		css += strings.ReplaceAll(k, "%s", EscAttr(selector))
	}
	return minify(css)
}

// animationStyles is HT_CTC_Hooks::animation_styles(): the entry effect's
// and the animation's CSS.
func (p *Plugin) animationStyles() string {
	os := p.stored("ht_ctc_othersettings")
	if g := p.stored("ht_ctc_greetings_settings"); get(g, "g_position") == "modal" {
		return ""
	}
	css := ""
	if entry := attr(os, "show_effect", ""); entry != "" && entry != "no-show-effects" {
		duration := "1s"
		if entry == "corner" {
			duration = "0.4s"
		}
		css += AnimationCSS("ht_ctc_entry_animation", "ht_ctc_an_entry_"+entry, entry, duration, "0s", "1")
	}
	if an := attr(os, "an_type", ""); an != "" && an != "no-animation" {
		css += AnimationCSS("ht_ctc_animation", "ht_ctc_an_"+an, an, "1s", attr(os, "an_delay", "0")+"s", attr(os, "an_itr", "1"))
	}
	return css
}

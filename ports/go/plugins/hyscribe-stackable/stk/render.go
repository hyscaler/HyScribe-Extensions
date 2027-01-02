// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"regexp"
	"strconv"
	"strings"
)

// blockScripts are the scripts each block's
// stackable/<block>/enqueue_scripts action enqueues, in the footer.
var blockScripts = map[string]string{
	"accordion":           "stk-frontend-accordion",
	"carousel":            "stk-frontend-carousel",
	"count-up":            "stk-frontend-count-up",
	"countdown":           "stk-frontend-countdown",
	"expand":              "stk-frontend-expand",
	"notification":        "stk-frontend-notification",
	"video-popup":         "stk-frontend-video-popup",
	"map":                 "stk-frontend-map",
	"progress-bar":        "stk-frontend-progress-bar",
	"progress-circle":     "stk-frontend-progress-circle",
	"horizontal-scroller": "stk-frontend-horizontal-scroller",
	"tabs":                "stk-frontend-tabs",
}

// Scripts are the front end's scripts by handle: their file in public/ and
// whether they print in the footer.
var Scripts = []struct {
	Handle, Src string
	Footer      bool
}{
	{"stk-frontend-accordion", "dist/frontend_block_accordion.js", true},
	{"stk-frontend-accordion-polyfill", "dist/frontend_block_accordion_polyfill.js", false},
	{"stk-frontend-carousel", "dist/frontend_block_carousel.js", true},
	{"stk-frontend-count-up", "dist/frontend_block_count_up.js", true},
	{"stk-frontend-countdown", "dist/frontend_block_countdown.js", true},
	{"stk-frontend-expand", "dist/frontend_block_expand.js", true},
	{"stk-frontend-notification", "dist/frontend_block_notification.js", true},
	{"stk-frontend-video-popup", "dist/frontend_block_video_popup.js", true},
	{"stk-frontend-map", "dist/frontend_block_map.js", true},
	{"stk-frontend-progress-bar", "dist/frontend_block_progress_bar.js", true},
	{"stk-frontend-progress-circle", "dist/frontend_block_progress_circle.js", true},
	{"stk-frontend-horizontal-scroller", "dist/frontend_block_horizontal_scroller.js", true},
	{"stk-frontend-tabs", "dist/frontend_block_tabs.js", true},
	{"stk-frontend-image-lightbox", "dist/frontend_image_lightbox.js", true},
}

// MapLabel is the map script's message for a missing API key.
const MapLabel = "This map block uses settings that require a Google Maps API key, but it is missing. Please enter your Google Maps API key in the Stackable settings, or edit this map block."

// RenderBlock is Stackable's render_block callbacks at one priority.
func (p *Page) RenderBlock(priority int, content string, b Block) string {
	switch priority {
	case 1:
		if !p.animChecked && b.IsStackable() && HasHoverOrAnimation(content) {
			p.anim, p.animChecked = true, true
		}
	case 9:
		return p.uniqueID(content, b)
	case 10:
		content = p.loadConditionally(content, b)
		p.gatherFonts(content, b)
		if HasGlobalTypography(p.Opts) && (ApplyTypographyTo(p.Opts) == "blocks-stackable-native" || ApplyTypographyTo(p.Opts) == "blocks-all") {
			content = p.Typography().DetectNativeBlock(content, b.Name())
		}
		content = p.strip(content, b)
		content = p.alignmentPolyfills(content, b)
		if stripos(content, "has-stk-global-color-") {
			p.nativeColors = true
		}
	case 11:
		if p.customBreakpoints() && b.IsStackable() {
			content = p.FrontendCSS(content)
		}
	}
	return content
}

// NativeColorsSeen is whether a block used the deprecated global colors,
// which Stackable records in an option.
func (p *Page) NativeColorsSeen() bool { return p.nativeColors }

func (p *Page) loadConditionally(content string, b Block) string {
	if !p.mainLoaded && (strings.Contains(content, "<!-- wp:stackable/") || strings.Contains(content, "stk-highlight")) {
		p.EnqueueMain()
	}
	if !b.IsStackable() {
		return content
	}
	if !p.mainLoaded {
		p.EnqueueMain()
	}
	name := b.Name()
	if p.scriptsLoaded == nil {
		p.scriptsLoaded = map[string]bool{}
	}
	if !p.scriptsLoaded[name] && content != "" {
		short := ""
		if len(name) > 10 {
			short = name[10:]
		}
		p.blockScripts(short)
		p.action("stackable/" + short + "/enqueue_scripts")
		p.scriptsLoaded[name] = true
	}
	if !p.lightboxDone && strings.Contains(content, "stk--has-lightbox") {
		p.effect("script", "stk-frontend-image-lightbox")
		p.effect("style", "stk-frontend-image-lightbox")
		p.lightboxDone = true
	}
	p.action("stackable/enqueue_scripts", Str(content))
	return content
}

func (p *Page) blockScripts(block string) {
	handle, ok := blockScripts[block]
	if !ok {
		return
	}
	p.effect("script", handle)
	switch block {
	case "accordion":
		if AccordionPolyfill(p.userAgent()) {
			p.effect("script", "stk-frontend-accordion-polyfill")
		}
	case "map":
		l10n := NewArray()
		l10n.Set("googleApiKey", Str(p.Opts.Get("stackable_google_maps_api_key").String()))
		l10n.Set("labelMissingMapApiKey", Str(MapLabel))
		data, _ := EncodeJSON(ArrV(l10n))
		p.Effects = append(p.Effects, Effect{Op: "localize", Handle: handle, Name: "stackableMapVars", Data: data})
	}
}

// AccordionPolyfill is the user agent test of
// stackable_load_accordion_frontend_polyfill_script().
func AccordionPolyfill(ua string) bool {
	if ua == "" {
		return false
	}
	l := strings.ToLower(ua)
	if strings.Contains(l, "version/13.") && strings.Contains(l, "safari/") ||
		strings.Contains(l, "android 7.") && strings.Contains(l, "chrome/") ||
		strings.Contains(l, "trident/7.0; rv:11.0") {
		return true
	}
	if strings.Contains(l, " edge/") || strings.Contains(l, " edg/") {
		if m := edgeVersion.FindStringSubmatch(ua); m != nil {
			v, _ := strconv.Atoi(m[2])
			return v < 79
		}
	}
	return false
}

var edgeVersion = regexp.MustCompile(`(Edge?)\/(\d+)`)

// AlignmentPolyfill is the user agent test of the alignment component:
// Safari 15.3 or older, or Firefox.
func AlignmentPolyfill(ua string) bool {
	l := strings.ToLower(ua)
	if i := strings.Index(l, "version/"); i >= 0 && strings.Contains(l, "safari/") {
		start := i + 8
		version := ua[start:]
		if end := strings.IndexByte(version, ' '); end >= 0 {
			version = version[:end]
		} else {
			version = ""
		}
		parts := strings.Split(version, ".")
		major := stringToInt(parts[0])
		if major < 15 {
			return true
		}
		return major == 15 && (len(parts) < 2 || stringToInt(parts[1]) <= 3)
	}
	return strings.Contains(l, "firefox/")
}

// FirefoxPolyfill is the columns block's user agent test.
func FirefoxPolyfill(ua string) bool {
	return strings.Contains(strings.ToLower(ua), "firefox/")
}

// TimelinePolyfill is stackable_is_timeline_ios_polyfill_user_agent().
func TimelinePolyfill(ua string) bool {
	if ua == "" {
		return false
	}
	l := strings.ToLower(ua)
	if strings.Contains(l, "iphone") || strings.Contains(l, "ipad") {
		return true
	}
	return strings.Contains(l, "safari/") && strings.Contains(l, "version/") && !strings.Contains(l, "chrome/")
}

const idAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz0123456789abcdefghijklmnopqrstuvwxyz"

// uniqueID is stackable_prevent_duplicate_unique_ids().
func (p *Page) uniqueID(content string, b Block) string {
	if !b.IsStackable() {
		return content
	}
	v, ok := b.Attr("uniqueId")
	if !ok || v.K == Null || !v.Truthy() {
		return content
	}
	// Kept past the callback, whose arguments the next one's take the
	// place of (hs/realloc.go).
	id := strings.Clone(arrayKey(v))
	if p.uniqueIDs == nil {
		p.uniqueIDs = map[string]bool{}
	}
	if !p.uniqueIDs[id] {
		p.uniqueIDs[id] = true
		return content
	}
	letters := []byte(idAlphabet)
	for i := len(letters) - 1; i > 0; i-- {
		j := p.random(i + 1)
		letters[i], letters[j] = letters[j], letters[i]
	}
	next := string(letters[:7])
	p.uniqueIDs[next] = true
	return strings.ReplaceAll(content, v.String(), next)
}

func (p *Page) random(n int) int {
	if p.Random == nil {
		return 0
	}
	return p.Random(n)
}

func (p *Page) strip(content string, b Block) string {
	if !p.OptimizeOn() || p.CSSRaw.Len() == 0 || p.OptimizedCSS == "" || !b.IsStackable() {
		return content
	}
	if !p.Singular || p.Preview || !strings.Contains(content, "<style") {
		return content
	}
	id, ok := b.Attr("uniqueId")
	if !ok || id.K == Null {
		return content
	}
	return StripStyles(content, p.CSSRaw, arrayKey(id))
}

var flexPolyfill = regexp.MustCompile(`(?i)stk-container\s(.*?<.*?stk--column-flex)`)

func (p *Page) alignmentPolyfills(content string, b Block) string {
	if !b.IsStackable() {
		return content
	}
	// The markup is checked before the user agent, which is read only for a
	// block either polyfill could change: PHP's preg_replace() of the flex
	// polyfill changes nothing where its pattern does not match.
	flex := strings.Contains(content, "stk--column-flex") && strings.Index(content, "stk-container") > 0 &&
		!strings.Contains(content, "stk-container--has-child-column-flex-polyfill") &&
		flexPolyfill.MatchString(content)
	margin := strings.Index(content, "stk--block-margin-top-auto") > 0 || strings.Index(content, "stk--block-margin-bottom-auto") > 0
	if !flex && !margin {
		return content
	}
	if ua := p.userAgent(); ua == "" || !AlignmentPolyfill(ua) {
		return content
	}
	if flex {
		content = flexPolyfill.ReplaceAllString(content, "stk-container stk-container--has-child-column-flex-polyfill ${1}")
	}
	if strings.Index(content, "stk--block-margin-top-auto") <= 0 && strings.Index(content, "stk--block-margin-bottom-auto") <= 0 {
		return content
	}
	return marginPolyfill(content)
}

// marginPolyfill is stackable_render_block_alignment_frontend_polyfill()
// past its checks, over WP_HTML_Tag_Processor's walk of the tags.
func marginPolyfill(content string) string {
	tags := scanTags(content)
	if len(tags) == 0 {
		return content
	}
	added := map[int]bool{}
	from := 1
	for _, class := range []string{"stk-block-content", "stk-inner-blocks"} {
		at := findTag(tags, from, class)
		if at < 0 {
			continue
		}
		if !strings.Contains(tags[at].class, "stk--column-flex") {
			if findTag(tags, at+1, "stk--block-margin-top-auto") >= 0 || findTag(tags, at+1, "stk--block-margin-bottom-auto") >= 0 {
				added[at] = true
			}
		}
	}
	if len(added) == 0 {
		return content
	}
	var out strings.Builder
	last := 0
	for i, t := range tags {
		if !added[i] || hasClass(t.class, "stk--height-100-polyfill") {
			continue
		}
		if t.classStart >= 0 {
			var names []string
			seen := map[string]bool{}
			for _, c := range append(strings.Fields(t.class), "stk--height-100-polyfill") {
				if !seen[c] {
					seen[c] = true
					names = append(names, c)
				}
			}
			out.WriteString(content[last:t.classStart])
			out.WriteString(`class="` + strings.Join(names, " ") + `"`)
			last = t.classEnd
		} else {
			out.WriteString(content[last:t.nameEnd])
			out.WriteString(` class="stk--height-100-polyfill"`)
			last = t.nameEnd
		}
	}
	out.WriteString(content[last:])
	return out.String()
}

// tagInfo is a start tag: its class value, the span of its class
// attribute from the name to the end of the value, and the end of its name.
type tagInfo struct {
	class                string
	classStart, classEnd int
	nameEnd              int
}

func findTag(tags []tagInfo, from int, class string) int {
	for i := from; i < len(tags); i++ {
		if hasClass(tags[i].class, class) {
			return i
		}
	}
	return -1
}

func hasClass(classes, name string) bool {
	for _, c := range strings.Fields(classes) {
		if c == name {
			return true
		}
	}
	return false
}

// scanTags reads the start tags of HTML in order: each one's class value
// and where it sits, so a class can be added.
func scanTags(s string) []tagInfo {
	var tags []tagInfo
	for i := 0; i < len(s); i++ {
		if s[i] != '<' || i+1 >= len(s) {
			continue
		}
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				break
			}
			i += 4 + end + 2
			continue
		}
		c := s[i+1]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			continue
		}
		j := i + 1
		for j < len(s) && !isSpace(s[j]) && s[j] != '>' && s[j] != '/' {
			j++
		}
		t := tagInfo{classStart: -1, nameEnd: j}
		for j < len(s) && s[j] != '>' {
			for j < len(s) && (isSpace(s[j]) || s[j] == '/') {
				j++
			}
			start := j
			for j < len(s) && !isSpace(s[j]) && s[j] != '=' && s[j] != '>' && s[j] != '/' {
				j++
			}
			name := strings.ToLower(s[start:j])
			for j < len(s) && isSpace(s[j]) {
				j++
			}
			if j < len(s) && s[j] == '=' {
				j++
				for j < len(s) && isSpace(s[j]) {
					j++
				}
				vs, ve := j, j
				if j < len(s) && (s[j] == '"' || s[j] == '\'') {
					q := s[j]
					end := strings.IndexByte(s[j+1:], q)
					if end < 0 {
						return tags
					}
					vs, ve = j+1, j+1+end
					j = ve + 1
				} else {
					for j < len(s) && !isSpace(s[j]) && s[j] != '>' {
						j++
					}
					ve = j
				}
				if name == "class" && t.classStart < 0 {
					t.class, t.classStart, t.classEnd = s[vs:ve], start, j
				}
			} else if start == j && j < len(s) && s[j] != '>' {
				j++
			}
		}
		tags = append(tags, t)
		i = j
	}
	return tags
}

// RenderNamed is Stackable's render_block_{$name} callbacks at one priority.
func (p *Page) RenderNamed(priority int, content string, b Block) string {
	name := b.Name()
	if priority == 99 {
		if (name == "stackable/progress-bar" || name == "stackable/progress-circle") && content != "" && content != "0" && strings.Contains(content, ",") {
			return progressValue.ReplaceAllStringFunc(content, func(m string) string { return strings.ReplaceAll(m, ",", "") })
		}
		return content
	}
	switch name {
	case "stackable/accordion":
		p.faqSchema(b)
	case "stackable/columns":
		if len(b.Inner()) == 1 && FirefoxPolyfill(p.userAgent()) {
			return strings.Replace(content, "stk-block-columns", "stk-block-columns stk-block-columns--has-single-block-polyfill", 1)
		}
	case "stackable/timeline":
		if TimelinePolyfill(p.userAgent()) {
			return strings.Replace(content, "stk-block-timeline", "stk-block-timeline stk-block-timeline__ios-polyfill", 1)
		}
	case "stackable/icon-label":
		return iconLabel(content, b)
	}
	return content
}

var progressValue = regexp.MustCompile(`--progress-value:[^%;\}]+`)

var iconLabelClass = regexp.MustCompile(`(?i)stk-block-icon-label`)

// iconLabel is stackable_render_block_icon_label().
func iconLabel(content string, b Block) string {
	inner := b.Inner()
	if len(inner) == 0 || inner[0].Name() != "stackable/icon" {
		return content
	}
	set := func(a *Array, names ...string) bool {
		for _, n := range names {
			if a.Isset(n) {
				return true
			}
		}
		return false
	}
	attrs := b.Attrs()
	gap := set(attrs, "iconGap", "iconGapTablet", "iconGapMobile")
	gap2 := set(attrs, "iconGap2", "iconGap2Tablet", "iconGap2Mobile")
	size := set(inner[0].Attrs(), "iconSize", "iconSizeTablet", "iconSizeMobile")
	if (gap || size) && !gap2 {
		return iconLabelClass.ReplaceAllString(content, "stk-block-icon-label stk-block-icon-label--use-flex-basis")
	}
	return content
}

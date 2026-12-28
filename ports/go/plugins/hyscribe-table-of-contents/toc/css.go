// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "strings"

// chamomile is the rule the Chamomile theme gets, its line breaks and
// indentation as the plugin's source has them.
const chamomile = "@media screen and (max-width: 1000px) {\r\n\t\t\t\t          #ez-toc-container nav, .ez-toc-split-section nav{\r\n\t\t\t\t            display: block;        \r\n\t\t\t\t          }    \r\n\t\t\t\t        }"

// InlineCSS is ezTOC::inline_css().
func (pl *Plugin) InlineCSS() string {
	o := pl.Opts
	css := ""
	if pl.Host.ThemeName() == "Chamomile" {
		css += chamomile
	}
	if o.Has("exclude_css") {
		return css
	}
	attr := func(key string, def any) string { return EscAttr(o.Str(key, def)) }
	css += "div#ez-toc-container .ez-toc-title, .ez-toc-split-section .ez-toc-title {font-size: " + attr("title_font_size", num(120)) + attr("title_font_size_units", "%") + ";}"
	css += "div#ez-toc-container .ez-toc-title, .ez-toc-split-section .ez-toc-title {font-weight: " + attr("title_font_weight", num(500)) + ";}"
	css += "div#ez-toc-container ul li , div#ez-toc-container ul li a, .ez-toc-split-section ul li , .ez-toc-split-section ul li a {font-size: " + attr("font_size", num(95)) + attr("font_size_units", "%") + ";}"
	css += "div#ez-toc-container ul li , div#ez-toc-container ul li a, .ez-toc-split-section ul li , .ez-toc-split-section ul li a {font-weight: " + attr("font_weight", num(500)) + ";}"
	css += "div#ez-toc-container nav ul ul li, .ez-toc-split-section nav ul ul li {font-size: " + EscAttr(o.Str("child_font_size", num(90))+attr("child_font_size_units", "%")) + ";}"
	custom := o.Str("theme", false) == "custom"
	if custom || !o.Is("width", false, "auto") {
		css += "div#ez-toc-container, .ez-toc-split-section {"
		if custom {
			css += "background: " + attr("custom_background_colour", "#f9f9f9") + ";border: " + attr("custom_border_size", num(1)) + "px solid " + attr("custom_border_colour", "#aaa") + ";"
		}
		if !sameValue(o.Get("width", false), "auto") {
			css += "width: " + pl.width() + ";"
		}
		if sameValue(o.Get("width", false), "custom") && !sameValue(o.Get("width_custom_units", false), "%") {
			css += "max-width: 100%;"
		}
		css += "}"
	}
	if custom {
		css += "div#ez-toc-container p.ez-toc-title , #ez-toc-container .ez_toc_custom_title_icon , #ez-toc-container .ez_toc_custom_toc_icon, .ez-toc-split-section p.ez-toc-title , .ez-toc-split-section .ez_toc_custom_title_icon , .ez-toc-split-section .ez_toc_custom_toc_icon {color: " + attr("custom_title_colour", false) + ";}"
		css += "div#ez-toc-container ul.ez-toc-list a, .ez-toc-split-section ul.ez-toc-list a {color: " + attr("custom_link_colour", false) + ";}"
		css += "div#ez-toc-container ul.ez-toc-list a:hover, .ez-toc-split-section ul.ez-toc-list a:hover {color: " + attr("custom_link_hover_colour", false) + ";}"
		css += "div#ez-toc-container ul.ez-toc-list a:visited, .ez-toc-split-section ul.ez-toc-list a:visited {color: " + attr("custom_link_visited_colour", false) + ";}"
		css += ".ez-toc-counter nav ul li a::before {color: " + attr("custom_list_prefix_colour", false) + ";}"
	}
	if Truthy(o.Get("list_prefix_colour", "")) {
		css += ".ez-toc-counter nav ul li a::before {color: " + attr("list_prefix_colour", "") + ";}"
	}
	css += ".ez-toc-box-title {font-weight: bold; margin-bottom: 10px; text-align: center; text-transform: uppercase; letter-spacing: 1px; color: #666; padding-bottom: 5px;position:absolute;top:-4%;left:5%;background-color: inherit;transition: top 0.3s ease;}"
	css += ".ez-toc-box-title.toc-closed {top:-25%;}"
	if o.Has("headings-padding") {
		css += pl.paddingCSS()
	}
	return css
}

// width is the container's width setting as CSS: a named width, the
// custom one with its unit, or auto.
func (pl *Plugin) width() string {
	o := pl.Opts
	if !sameValue(o.Get("width", false), "custom") {
		return o.Str("width", false)
	}
	if sameValue(o.Get("width_custom", false), "") {
		return "auto"
	}
	return o.Str("width_custom", false) + o.Str("width_custom_units", false)
}

func (pl *Plugin) paddingCSS() string {
	side := func(name string) string {
		v := pl.Opts.Get("headings-padding-"+name, false)
		if !Truthy(v) || sameValue(v, "0") {
			return "0"
		}
		return Str(v) + pl.Opts.Str("headings-padding-"+name+"_units", false)
	}
	return "ul.ez-toc-list a.ez-toc-link { padding: " + EscAttr(side("top")) + " " + EscAttr(side("right")) + " " +
		EscAttr(side("bottom")) + " " + EscAttr(side("left")) + "; }"
}

// CountingCSS is inline_main_counting_css(): the counters of the list and
// of the widget.
func (pl *Plugin) CountingCSS() string {
	dir := pl.Opts.Str("heading-text-direction", "ltr")
	return pl.Counting(dir, "ez-toc-container-direction", "ez-toc-counter", "counter") +
		pl.Counting(dir, "ez-toc-widget-direction", "ez-toc-widget-container", "counter")
}

// countingTypes are getCounterListDecimal() and getCounterList_i18n().
var countingTypes = strs("decimal", "decimal-leading-zero", "cjk-decimal", "upper-roman", "lower-roman", "lower-greek",
	"upper-alpha", "lower-alpha", "armenian", "lower-armenian", "arabic-indic", "bengali", "cambodian",
	"cjk-heavenly-stem", "cjk-ideographic", "devanagari", "ethiopic-numeric", "georgian", "gujarati", "gurmukhi",
	"hebrew", "hiragana", "hiragana-iroha", "japanese-formal", "japanese-informal", "kannada", "katakana",
	"katakana-iroha", "korean-hangul-formal", "korean-hanja-formal", "korean-hanja-informal", "lao", "malayalam",
	"mongolian", "myanmar", "oriya", "persian", "simp-chinese-formal", "simp-chinese-informal", "tamil", "telugu",
	"thai", "tibetan", "trad-chinese-formal", "trad-chinese-informal", "hangul", "hangul-consonant", "urdu")

// Counting is inline_counting_css( $direction, $directionClass, $class,
// $counter ).
func (pl *Plugin) Counting(direction, directionClass, class, counter string) string {
	o := pl.Opts
	listType := o.Get(counter, "decimal")
	if LooseEqual(listType, "none") {
		return ""
	}
	lt := Str(listType)
	css := "." + directionClass + " {direction: " + direction + ";}"
	margin, float := "margin-right: .2em;", "float: left;"
	if direction == "rtl" {
		class += "-rtl"
		margin, float = "margin-left: .2em;", "float: right;"
	}
	important := ""
	if pl.Host.ThemeName() == "Edition Child" {
		important = " !important"
	}
	outside := o.Is("counter-position", false, "outside")
	if InArray(listType, countingTypes, false) {
		if direction == "rtl" {
			css += rtlCounters(class, lt, outside)
		}
		if direction == "ltr" {
			position := ""
			if outside {
				position = "min-width: 22px;width: auto;"
			}
			css += "." + class + " ul{counter-reset: item " + important + ";}"
			css += "." + class + " nav ul li a::before {content: counters(item, '.', " + lt + ") '. ';display: inline-block;counter-increment: item;flex-grow: 0;flex-shrink: 0;" + margin + " " + float + " " + position + "}"
		}
		return css
	}
	content := "  "
	if LooseEqual(listType, "numeric") || LooseEqual(listType, "cjk-earthly-branch") {
		content = ". "
	}
	position := ""
	if outside {
		position = "min-width: 15px;width: auto;"
		if LooseEqual(listType, "square") {
			position = "min-width: 20px;width: auto;"
		}
		if LooseEqual(listType, "cjk-earthly-branch") {
			position = "min-width: 25px;width: auto;"
		}
	}
	counterContent := "counter(item, " + lt + ") '" + content + "'"
	if LooseEqual(listType, "- ") {
		counterContent = `counter(item, none) "- "`
	}
	css += "." + class + " ul {direction: " + direction + ";counter-reset: item " + important + ";}"
	css += "." + class + " nav ul li a::before {content: " + counterContent + ";" + margin + " counter-increment: item;flex-grow: 0;flex-shrink: 0;" + float + " " + position + "}"
	return css
}

// rtlCounters are rtl_counter_reset_css(), rtl_counter_increment_css() and
// rtl_counter_content_css() for six levels.
func rtlCounters(class, listType string, outside bool) string {
	const levels = 6
	uls := func(n int) string { return strings.TrimSuffix(strings.Repeat("ul ", n), " ") }
	var reset, increment, content strings.Builder
	position := ""
	if outside {
		position = "min-width: 22px;width: auto;"
	}
	for i := 1; i <= levels; i++ {
		var items []string
		for j := i; j <= levels; j++ {
			items = append(items, "item-level"+itoa(j))
		}
		reset.WriteString("." + class + " " + uls(i) + " {direction: rtl;counter-reset: " + strings.Join(items, ", ") + ";}")
		increment.WriteString("." + class + " " + uls(i) + " li {counter-increment: item-level" + itoa(i) + ";}")
		var counters []string
		for j := i; j >= 1; j-- {
			counters = append(counters, "counter(item-level"+itoa(j)+", "+listType+")")
		}
		content.WriteString("." + class + " nav " + uls(i) + " li a::before {content: " + strings.Join(counters, ` "." `) + " '. ';float: right;margin-left: 0.2rem;flex-grow: 0;flex-shrink: 0; " + position + " }")
	}
	return reset.String() + increment.String() + content.String()
}

// StickyCSS is inline_sticky_toggle_css().
func (pl *Plugin) StickyCSS() string {
	o := pl.Opts
	width := "width: auto;"
	if o.Is("sticky-toggle-width", false, "custom") && Truthy(o.Get("sticky-toggle-width-custom", false)) {
		width = "width: " + o.Str("sticky-toggle-width-custom", false) + o.Str("sticky-toggle-width-custom_units", false) + ";" + nl
	}
	height := "height: 100vh;"
	if o.Is("sticky-toggle-height", false, "custom") && Truthy(o.Get("sticky-toggle-height-custom", false)) {
		height = "height: " + o.Str("sticky-toggle-height-custom", false) + o.Str("sticky-toggle-height-custom_units", false) + ";" + nl
	}
	top := "65px"
	if o.Has("show_heading_text") {
		switch n := len(o.Str("heading_text", false)); {
		case n > 60:
			top = "90px"
		case n > 40:
			top = "80px"
		case n > 20:
			top = "70px"
		}
	}
	align := "8%"
	if a := o.Get("sticky-toggle-alignment", false); Truthy(a) {
		if LooseEqual(a, "middle") {
			align = "45%"
		}
		if LooseEqual(a, "bottom") {
			align = "75%"
		}
	}
	tmpl := stickyLeft
	if o.Is("sticky-toggle-position", "left", "right") {
		tmpl = stickyRight
	}
	return strings.NewReplacer(
		"{$custom_width}", width, "{$custom_height}", height, "{$topMarginStickyContainer}", top,
		"{$stickyToggleAlignTop}", align, "{$stickyBgColor}", "#fff", "{$stickyHeadTxtColor}", "#111",
		"{$stickyHeadBgColor}", "#fff", "{$stickyHeadTxtWeight}", "600", "{$stickyHeadTxtSize}", "18",
		"{$stickyAddlCss}", "",
	).Replace(tmpl)
}

// StickyCountingCSS is inline_main_counting_sticky_css().
func (pl *Plugin) StickyCountingCSS() string {
	return pl.Counting(pl.Opts.Str("heading-text-direction", "ltr"), "ez-toc-sticky-toggle-direction", "ez-toc-sticky-toggle-counter", "counter")
}

const stickyLeft = `.ez-toc-sticky-fixed{position: fixed;top: 0;left: 0;z-index: 999999;width: auto;max-width: 100%;} .ez-toc-sticky-fixed .ez-toc-sidebar {position: relative;top: auto;{$custom_width};box-shadow: 1px 1px 10px 3px rgb(0 0 0 / 20%);box-sizing: border-box;padding: 20px 30px;background: {$stickyBgColor};margin-left: 0 !important; {$custom_height} overflow-y: auto;overflow-x: hidden;} .ez-toc-sticky-fixed .ez-toc-sidebar #ez-toc-sticky-container { padding: 0px;border: none;margin-bottom: 0;margin-top: {$topMarginStickyContainer};} #ez-toc-sticky-container a { color: #000;} .ez-toc-sticky-fixed .ez-toc-sidebar .ez-toc-sticky-title-container {border-bottom-color: #EEEEEE;background-color: {$stickyHeadBgColor};padding:15px;border-bottom: 1px solid #e5e5e5;width: 100%;position: absolute;height: auto;top: 0;left: 0;z-index: 99999999;} .ez-toc-sticky-fixed .ez-toc-sidebar .ez-toc-sticky-title-container .ez-toc-sticky-title {font-weight: {$stickyHeadTxtWeight};font-size: {$stickyHeadTxtSize}px;color: {$stickyHeadTxtColor};} .ez-toc-sticky-fixed .ez-toc-close-icon {-webkit-appearance: none;padding: 0;cursor: pointer;background: 0 0;border: 0;float: right;font-size: 30px;font-weight: 600;line-height: 1;position: relative;color: {$stickyHeadTxtColor};top: -2px;text-decoration: none;} .ez-toc-open-icon {position: fixed;left: 0px;top:{$stickyToggleAlignTop};text-decoration: none;font-weight: bold;padding: 5px 10px 15px 10px;box-shadow: 1px -5px 10px 5px rgb(0 0 0 / 10%);background-color: {$stickyHeadBgColor};color:{$stickyHeadTxtColor};display: inline-grid;line-height: 1.4;border-radius: 0px 10px 10px 0px;z-index: 999999;} .ez-toc-sticky-fixed.hide {-webkit-transition: opacity 0.3s linear, left 0.3s cubic-bezier(0.4, 0, 1, 1);-ms-transition: opacity 0.3s linear, left 0.3s cubic-bezier(0.4, 0, 1, 1);-o-transition: opacity 0.3s linear, left 0.3s cubic-bezier(0.4, 0, 1, 1);transition: opacity 0.3s linear, left 0.3s cubic-bezier(0.4, 0, 1, 1);left: -100%;} .ez-toc-sticky-fixed.show {-webkit-transition: left 0.3s linear, left 0.3s easy-out;-moz-transition: left 0.3s linear;-o-transition: left 0.3s linear;transition: left 0.3s linear;left: 0;} .ez-toc-open-icon span.arrow { font-size: 18px; } .ez-toc-open-icon span.text {font-size: 13px;writing-mode: vertical-rl;text-orientation: mixed;} @media screen  and (max-device-width: 640px) {.ez-toc-sticky-fixed .ez-toc-sidebar {min-width: auto;} .ez-toc-sticky-fixed .ez-toc-sidebar.show { padding-top: 35px; } .ez-toc-sticky-fixed .ez-toc-sidebar #ez-toc-sticky-container { min-width: 100%; } }{$stickyAddlCss}`

const stickyRight = `.ez-toc-sticky-fixed { position: fixed;top: 0;right: 0;z-index: 999999;width: auto;max-width: 100%;} .ez-toc-sticky-fixed .ez-toc-sidebar { position: relative;top: auto;width: auto !important;height: 100%;box-shadow: 1px 1px 10px 3px rgb(0 0 0 / 20%);box-sizing: border-box;padding: 20px 30px;background: {$stickyBgColor};margin-left: 0 !important;height: auto;overflow-y: auto;overflow-x: hidden; {$custom_height} } .ez-toc-sticky-fixed .ez-toc-sidebar #ez-toc-sticky-container { {$custom_width};padding: 0px;border: none;margin-bottom: 0;margin-top: {$topMarginStickyContainer};} #ez-toc-sticky-container a { color: #000; } .ez-toc-sticky-fixed .ez-toc-sidebar .ez-toc-sticky-title-container {border-bottom-color: #EEEEEE;background-color: {$stickyHeadBgColor};padding:15px;border-bottom: 1px solid #e5e5e5;width: 100%;position: absolute;height: auto;top: 0;left: 0;z-index: 99999999;} .ez-toc-sticky-fixed .ez-toc-sidebar .ez-toc-sticky-title-container .ez-toc-sticky-title { font-weight: {$stickyHeadTxtWeight}; font-size: {$stickyHeadTxtSize}px; color: {$stickyHeadTxtColor}; } .ez-toc-sticky-fixed .ez-toc-close-icon{-webkit-appearance:none;padding:0;cursor:pointer;background:0 0;border:0;float:right;font-size:30px;font-weight:600;line-height:1;position:relative;color:{$stickyHeadTxtColor};top:-2px;text-decoration:none}.ez-toc-open-icon{position:fixed;right:0;top:{$stickyToggleAlignTop};text-decoration:none;font-weight:700;padding:5px 10px 15px;box-shadow:1px -5px 10px 5px rgb(0 0 0 / 10%);background-color:{$stickyHeadBgColor};color:{$stickyHeadTxtColor};display:inline-grid;line-height:1.4;border-radius:10px 0 0 10px;z-index:999999}.ez-toc-sticky-fixed.hide{-webkit-transition:opacity .3s linear,right .3s cubic-bezier(.4, 0, 1, 1);-ms-transition:opacity .3s linear,right .3s cubic-bezier(.4, 0, 1, 1);-o-transition:opacity .3s linear,right .3s cubic-bezier(.4, 0, 1, 1);transition:opacity .3s linear,right .3s cubic-bezier(.4, 0, 1, 1);right:-100%}.ez-toc-sticky-fixed.show{-moz-transition:right .3s linear;-o-transition:right .3s linear;transition:right .3s linear;right:0}.ez-toc-open-icon span.arrow{font-size:18px}.ez-toc-open-icon span.text{font-size:13px;writing-mode:vertical-lr;text-orientation:mixed;-webkit-transform:rotate(180deg);-moz-transform:rotate(180deg);-ms-transform:rotate(180deg);-o-transform:rotate(180deg);transform:rotate(180deg)}@media screen and (max-device-width:640px){.ez-toc-sticky-fixed .ez-toc-sidebar{min-width:auto}.ez-toc-sticky-fixed .ez-toc-sidebar.show{padding-top:35px}.ez-toc-sticky-fixed .ez-toc-sidebar #ez-toc-sticky-container{min-width:100%}}{$stickyAddlCss}`

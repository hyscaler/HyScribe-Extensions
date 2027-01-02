// SPDX-License-Identifier: GPL-3.0-only

package lbx

import "strings"

// FancyBox Legacy (1.3.28) and Classic Reloaded (1.5.4):
// inc/fancybox-legacy.php and inc/fancybox-classic.php, which differ only
// where noted.

// vars are the options the global routine keeps as PHP variables rather
// than in fb_opts: hidden ones and empty ones.
type vars map[string]Value

func (v vars) get(name string) (Value, bool) {
	x, ok := v[name]
	return x, ok
}

func (v vars) empty(name string) bool {
	x, ok := v[name]
	return !ok || Empty(x)
}

// quoted is a value as the routines write it into an object literal:
// bare when numeric or noquotes, else in single quotes.
func quoted(option Value, parm Value) string {
	if IsNumeric(parm) || Path(option, "noquotes").Truthy() {
		return parm.String()
	}
	return "'" + parm.String() + "'"
}

// isChecked is '1' == $parm.
func isChecked(parm Value) bool { return LooseEq(parm, "1") }

func (f *front) prepareInline1(legacy bool) {
	o := f.site.Opts
	root := ArrV(f.options)
	var b strings.Builder
	b.WriteString("var fb_timeout, fb_opts={")
	v := vars{}
	more := 0
	for _, globals := range Path(root, "Global", "options").A.Values() {
		opts := Path(globals, "options").A
		for i := 0; i < opts.Len(); i++ {
			k, option := opts.At(i)
			var parm Value
			switch {
			case Isset(option, "id") && Isset(option, "default"):
				parm = f.opt(option)
			case Isset(option, "id"):
				parm = o.GetNoDefault(Path(option, "id").String())
			case Isset(option, "default"):
				parm = Path(option, "default")
			default:
				parm = Str("")
			}
			if Path(option, "input").String() == "checkbox" {
				parm = Str(map[bool]string{true: "true", false: "false"}[isChecked(parm)])
			}
			if !Isset(option, "hide") && !LooseEq(parm, "") {
				if more > 0 {
					b.WriteByte(',')
				}
				b.WriteString("'" + k.String() + "':" + quoted(option, parm))
				more++
			} else {
				v[k.String()] = parm
			}
		}
	}
	b.WriteString(" };\nif(typeof easy_fancybox_handler==='undefined'){\nvar easy_fancybox_handler=function(){")
	if ex := f.exclude(); ex != "" {
		b.WriteString("\n" + ex)
	}
	b.WriteString("\njQuery('a.fancybox-close').on('click',function(e){e.preventDefault();jQuery.fancybox.close()});")

	autoClick, _ := v.get("autoClick")
	trigger := ""
	extend := "jQuery.extend(true,{},fb_opts,{"
	if legacy {
		extend = "jQuery.extend({},fb_opts,{"
	}
	for i := 0; i < f.options.Len(); i++ {
		key, value := f.options.At(i)
		if !f.enabled(key.String(), value) {
			continue
		}
		b.WriteString("\n/* " + key.String() + " */")
		b.WriteString(f.detect(key.String(), value, "rel"))
		if LooseEq(autoClick, key.String()) {
			trigger = Path(value, "options", "class", "default").String()
		}
		b.WriteString("\njQuery('" + Path(value, "options", "tag", "default").String() + "').each(function(){")
		var bind strings.Builder
		bind.WriteString("jQuery(this).fancybox(" + extend)
		more := 0
		opts := Path(value, "options").A
		for j := 0; j < opts.Len(); j++ {
			k, option := opts.At(j)
			parm := ""
			switch {
			case Isset(option, "id"):
				def := Str("")
				if Isset(option, "default") {
					def = Path(option, "default")
				}
				parm = o.Get(Path(option, "id").String(), def).String()
			case Isset(option, "default"):
				parm = Path(option, "default").String()
			}
			if Path(option, "input").String() == "checkbox" {
				parm = map[bool]string{true: "true", false: "false"}[isChecked(Str(parm))]
			}
			if !Isset(option, "hide") && parm != "" {
				if more > 0 {
					bind.WriteByte(',')
				}
				bind.WriteString("'" + k.String() + "':" + quoted(option, Str(parm)))
				more++
			}
		}
		bind.WriteString("}))")
		b.WriteString(f.site.filterText("easy_fancybox_bind", bind.String()))
		b.WriteString("});")
	}
	b.WriteString("\n};};")

	delay := "0"
	if !v.empty("delayClick") {
		delay = v["delayClick"].String()
	}
	b.WriteString(f.autoClick(autoClick, delay, trigger))
	b.WriteString("\n")
	f.inlineScript = f.inlineFilter(f.pdf(b.String(), pdf1))

	f.inlineStyle = f.styles1(v, legacy)
}

// inlineFilter is apply_filters( 'easy_fancybox_inline_script' ) with the
// plugin's own onready_callback() at 10 among the other extensions'.
func (f *front) inlineFilter(script string) string {
	mine := func(v Value) Value { return Str(f.onready(v.String())) }
	if f.site.Filters == nil {
		return mine(Str(script)).String()
	}
	return f.site.Filters.Filter("easy_fancybox_inline_script", Str(script), mine).String()
}

// pdf1 are the PDF embed shortcodes of the first two lightboxes.
var pdf1 = [][2]string{
	{"{{object}}", "function(a,i,o){o.type='pdf';}"},
	{"{{embed}}", `function(a,i,o){o.type='html';var href=(a[i]&&a[i].href)||"";var e=jQuery("<embed/>",{type:"application/pdf",height:"100%",width:"100%"});e.attr("src",href);o.content=jQuery("<div/>").append(e).html();}`},
	{"{{googleviewer}}", "function(a,i,o){o.href='https://docs.google.com/viewer?embedded=true&url='+a[i].href;}"},
}

// pdf replaces the PDF shortcodes when PDFs are on.
func (f *front) pdf(script string, replaces [][2]string) string {
	o := f.site.Opts
	if Empty(o.GetNoDefault("fancybox_enablePDF")) || Empty(o.GetText("fancybox_PDFonStart", "{{object}}")) {
		return script
	}
	for _, r := range replaces {
		script = strings.ReplaceAll(script, r[0], r[1])
	}
	return script
}

func (f *front) styles1(v vars, legacy bool) string {
	url := f.pluginURL()
	styles := ""
	if s, ok := v.get("overlaySpotlight"); ok && s.K == String && s.S == "true" {
		styles += `#fancybox-overlay{background-attachment:fixed;background-image:url("` + url + `images/light-mask.png");background-position:center;background-repeat:no-repeat;background-size:100% 100%}`
	}
	if !v.empty("borderRadius") {
		r := v["borderRadius"].String()
		styles += "#fancybox-outer,#fancybox-content{border-radius:" + r + "px}.fancybox-title-inside{padding-top:" + r + "px;margin-top:-" + r + "px !important;border-radius: 0 0 " + r + "px " + r + "px}"
	}
	content := ""
	if !v.empty("backgroundColor") {
		content += "background:" + v["backgroundColor"].String() + ";"
	}
	if !v.empty("paddingColor") {
		content += "border-color:" + v["paddingColor"].String() + ";"
	}
	if !v.empty("textColor") {
		content += "color:" + v["textColor"].String() + ";"
		styles += "#fancybox-outer{background:" + v["paddingColor"].String() + "}"
	}
	if content != "" {
		styles += "#fancybox-content{" + content + "}"
	}
	if !v.empty("titleColor") {
		styles += "#fancybox-title,#fancybox-title-float-main{color:" + v["titleColor"].String() + "}"
	}
	if legacy {
		styles += ".fancybox-hidden{display:none}#fancybox-content .fancybox-hidden,#fancybox-tmp .fancybox-hidden{display:revert}"
		if c, ok := v.get("compatIE8"); ok && LooseEq(c, "true") {
			f.inlineStyleIE = ieStyles(url + "fancybox/1.3.28/")
			if s, ok := v.get("overlaySpotlight"); ok && LooseEq(s, "true") {
				f.inlineStyleIE += "\n#fancybox-overlay{filter:progid:DXImageTransform.Microsoft.AlphaImageLoader(src=\"" + url + "images/light-mask.png\",sizingMethod=\"scale\")}"
			}
		}
	}
	styles = f.site.filterText("easy_fancybox_inline_style", styles)
	if Empty(Str(styles)) {
		return ""
	}
	return StripAllTags(styles)
}

// ieStyles are the legacy lightbox's AlphaImageLoader rules for old IE.
func ieStyles(dir string) string {
	loader := func(sel, file, more string) string {
		return sel + "{background:transparent;filter:progid:DXImageTransform.Microsoft.AlphaImageLoader(src=\"" + dir + file + "\",sizingMethod=\"scale\")" + more + "}\n"
	}
	shadow := func(edge string) string {
		return ".fancybox-ie #fancybox-bg-" + edge + "{filter:progid:DXImageTransform.Microsoft.AlphaImageLoader(src=\"" + dir + "fancy_shadow_" + edge + ".png\",sizingMethod=\"scale\")}\n"
	}
	s := "/* IE6 */\n" +
		loader(".fancybox-ie6 #fancybox-close", "fancy_close.png", "") +
		loader(".fancybox-ie6 #fancybox-left-ico", "fancy_nav_left.png", "") +
		loader(".fancybox-ie6 #fancybox-right-ico", "fancy_nav_right.png", "") +
		loader(".fancybox-ie6 #fancybox-title-over", "fancy_title_over.png", ";zoom:1") +
		loader(".fancybox-ie6 #fancybox-title-float-left", "fancy_title_left.png", "") +
		loader(".fancybox-ie6 #fancybox-title-float-main", "fancy_title_main.png", "") +
		loader(".fancybox-ie6 #fancybox-title-float-right", "fancy_title_right.png", "") +
		loader("#fancybox-loading.fancybox-ie6 div", "fancy_loading.png", "") +
		"/* IE6, IE7, IE8 */\n" +
		".fancybox-ie #fancybox-title-over{background-image:url(" + dir + "fancy_title_over.png)}\n"
	for _, edge := range []string{"n", "ne", "e", "se", "s", "sw", "w", "nw"} {
		s += shadow(edge)
	}
	return s + ".fancybox-ie #fancybox-left, .fancybox-ie #fancybox-right{background-image:url(\"" + dir + "blank.gif\");}"
}

// addEasing1 is add_easing() of the first two lightboxes.
func (f *front) addEasing1() bool {
	o := f.site.Opts
	elastic := func(v Value) bool { return v.K == String && v.S == "elastic" }
	img := Path(ArrV(f.options), "Global", "options", "Enable", "options", "IMG", "default")
	if o.Get("fancybox_enableImg", img).Truthy() && (elastic(o.GetText("fancybox_transitionIn", "elastic")) || elastic(o.GetText("fancybox_transitionOut", "elastic"))) {
		return true
	}
	return o.Get("fancybox_enableInline", Value{K: Bool}).Truthy() && (elastic(o.GetNoDefault("fancybox_transitionInInline")) || elastic(o.GetNoDefault("fancybox_transitionOutInline")))
}

func (f *front) prepareClassic() {
	if !f.add {
		return
	}
	f.prepareInline1(false)
	dir := "fancybox/" + fancyboxVersions["classic"] + "/"
	f.styles = []*Asset{{Style: true, Handle: "fancybox", Src: dir + "jquery.fancybox" + f.min() + ".css", Deps: []string{}, Ver: f.ver(), Media: "screen"}}
	f.scripts = []*Asset{{Handle: "jquery-fancybox", Src: dir + "jquery.fancybox" + f.min() + ".js", Deps: f.dep(), Ver: f.ver(), Footer: f.footer()}}
	f.vendor(true)
}

func (f *front) prepareLegacy() {
	if !f.add {
		return
	}
	f.prepareInline1(true)
	dir := "fancybox/" + fancyboxVersions["legacy"] + "/"
	f.styleURL = dir + "jquery.fancybox" + f.min() + ".css"
	f.styleIEURL = dir + "jquery.fancybox-ie" + f.min() + ".css"
	f.scriptURL = dir + "jquery.fancybox" + f.min() + ".js"
	f.vendor(false)
}

// vendor sets the easing, mousewheel and metadata scripts: the classic
// lightbox queues metadata among its scripts, always minified, the legacy
// one through its URL.
func (f *front) vendor(classic bool) {
	o := f.site.Opts
	if f.addEasing1() {
		f.easingURL = "vendor/jquery.easing" + f.min() + ".js"
	}
	if o.Get("fancybox_mouseWheel", Value{K: Bool, B: true}).Truthy() {
		f.mousewheelURL = "vendor/jquery.mousewheel" + f.min() + ".js"
	}
	if !o.GetNoDefault("fancybox_metaData").Truthy() {
		return
	}
	if classic {
		f.scripts = append(f.scripts, &Asset{Handle: "jquery-metadata", Src: "vendor/jquery.metadata.min.js", Deps: f.dep(), Ver: sp(metadataVersion), Footer: f.footer()})
		return
	}
	f.metadataURL = "vendor/jquery.metadata" + f.min() + ".js"
}

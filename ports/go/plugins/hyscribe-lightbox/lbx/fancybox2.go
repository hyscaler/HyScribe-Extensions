// SPDX-License-Identifier: GPL-3.0-only

package lbx

import (
	"math"
	"strconv"
	"strings"
)

// FancyBox V2 (2.2.0): inc/fancybox-2.php.

// RenameFB2 is easyFancyBox_Admin::rename_fb2_options(): each option with a
// fancybox2_name is copied under that name too, in place where the name is
// taken, else at the end of its list.
func RenameFB2(options *Array) *Array {
	t := DeepCopy(ArrV(options)).A
	for i := 0; i < options.Len(); i++ {
		category, value := options.At(i)
		if category.String() == "Global" {
			globals := Path(value, "options")
			for j := 0; j < globals.A.Len(); j++ {
				group, global := globals.A.At(j)
				renameIn(Path(ArrV(t), "Global", "options", group.String(), "options").A, Path(global, "options").A)
			}
			continue
		}
		renameIn(Path(ArrV(t), category.String(), "options").A, Path(value, "options").A)
	}
	return t
}

func renameIn(into, from *Array) {
	for i := 0; i < from.Len(); i++ {
		_, option := from.At(i)
		if Has(option, "fancybox2_name") {
			into.Set(Path(option, "fancybox2_name").String(), DeepCopy(option))
		}
	}
}

// NumericCheck is a value as json_encode() with JSON_NUMERIC_CHECK writes
// it: each numeric string as the number it is.
func NumericCheck(v Value) Value {
	switch v.K {
	case String:
		f, ok, isInt := numeric(v.S)
		if !ok {
			return v
		}
		if isInt {
			n, _ := strconv.ParseInt(strings.Trim(v.S, " \t\n\r\v\f"), 10, 64)
			return IntV(n)
		}
		if math.IsInf(f, 0) {
			return v
		}
		return Value{K: Float, F: f}
	case Arr:
		c := &Array{Object: v.A.Object}
		for i := 0; i < v.A.Len(); i++ {
			k, item := v.A.At(i)
			c.SetKey(k, NumericCheck(item))
		}
		return ArrV(c)
	}
	return v
}

// encodeNumeric is json_encode( $v, JSON_NUMERIC_CHECK ), "" for false.
func encodeNumeric(v Value) string {
	s, _ := EncodeJSON(NumericCheck(v))
	return s
}

// setIn is $a[$k1]...[$kn] = $v, making the arrays on the way.
func setIn(a *Array, v Value, keys ...string) {
	for _, k := range keys[:len(keys)-1] {
		next, ok := a.Get(k)
		if !ok || next.K != Arr {
			next = ArrV(NewArray())
			a.Set(k, next)
		}
		a = next.A
	}
	a.Set(keys[len(keys)-1], v)
}

func boolV(b bool) Value { return Value{K: Bool, B: b} }

var titleFromAlt = `function(){var alt=DOMPurify.sanitize(this.element.find('img').attr('alt'));this.inner.find('img').attr('alt',alt);this.title=DOMPurify.sanitize(this.title)||alt;}`

var pdf2 = [][2]string{
	{`"{{object}}"`, `function(){this.type="html";var href=(this.href||"");var label=(this.title||"");if(typeof DOMPurify!=="undefined"){label=DOMPurify.sanitize(label,{ALLOWED_TAGS:[],ALLOWED_ATTR:[]});}var o=jQuery("<object/>",{type:"application/pdf",height:this.width,width:this.height,"aria-label":label});o.attr("data",href);this.content=jQuery("<div/>").append(o).html();}`},
	{`"{{embed}}"`, `function(){this.type="html";this.autoSize=false;var href=(this.href||"");var label=(this.title||"");if(typeof DOMPurify!=="undefined"){label=DOMPurify.sanitize(label,{ALLOWED_TAGS:[],ALLOWED_ATTR:[]});}var e=jQuery("<embed/>",{type:"application/pdf",height:this.width,width:this.height,"aria-label":label});e.attr("src",href);this.content=jQuery("<div/>").append(e).html();}`},
	{`"{{googleviewer}}"`, `function(){this.href='https://docs.google.com/viewer?embedded=true&url='+this.href;}`},
}

// convertFB2 are the keys the bind renames, or skips with "".
var convertFB2 = map[string]string{"easingIn": "openEasing", "easingOut": "closeEasing", "onStart": "", "onComplete": "", "onCleanup": ""}

func (f *front) addMedia() bool {
	if f.media != nil {
		return *f.media
	}
	o := f.site.Opts
	add := false
	for _, name := range []string{"fancybox_enableYoutube", "fancybox_enableVimeo", "fancybox_enableDailymotion", "fancybox_enableInstagram", "fancybox_enableGoogleMaps"} {
		if o.GetNoDefault(name).Truthy() {
			add = true
			break
		}
	}
	got := f.site.filter("easy_fancybox_add_media", boolV(add)).Truthy()
	f.media = &got
	return got
}

func (f *front) addThumbs() bool {
	if f.thumbs != nil {
		return *f.thumbs
	}
	got := f.site.filter("easy_fancybox_add_thumbs", boolV(false)).Truthy()
	f.thumbs = &got
	return got
}

func (f *front) inlineScripts2() {
	o := f.site.Opts
	root := ArrV(f.options)
	fbOpts := NewArray()
	v := vars{}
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
				parm = boolV(isChecked(parm))
			}
			if !Isset(option, "hide") && !(parm.K == String && parm.S == "") {
				fbOpts.SetKey(k, parm)
			} else {
				v[k.String()] = parm
			}
		}
	}

	if got := o.GetNoDefault("fancybox_pixelRatio"); !(got.K == String && got.S == "1") {
		fbOpts.Set("pixelRatio", Str("1"))
	} else {
		fbOpts.Delete("pixelRatio")
	}
	if t := o.GetNoDefault("fancybox_transition"); t.Truthy() {
		fbOpts.Set("prevEffect", t)
		fbOpts.Set("nextEffect", t)
	}
	if s := o.GetNoDefault("fancybox_changeSpeed"); s.Truthy() {
		fbOpts.Set("prevSpeed", IntV(Intval(s)))
		fbOpts.Set("nextSpeed", IntV(Intval(s)))
	}
	if !o.Get("fancybox_enableEscapeButton", boolV(true)).Truthy() {
		keys := NewArray()
		keys.Set("close", Value{})
		fbOpts.Set("keys", ArrV(keys))
	}
	if o.Get("fancybox_overlayShow", boolV(true)).Truthy() {
		if !o.Get("fancybox_hideOnOverlayClick", boolV(true)).Truthy() {
			setIn(fbOpts, boolV(false), "helpers", "overlay", "closeClick")
		}
		if c := o.GetNoDefault("fancybox_overlayColor2"); c.Truthy() {
			css := NewArray()
			css.Set("background", Str(EscAttr(c.String())))
			setIn(fbOpts, ArrV(css), "helpers", "overlay", "css")
		}
	} else {
		setIn(fbOpts, Value{}, "helpers", "overlay")
	}
	if f.addMedia() {
		setIn(fbOpts, ArrV(NewArray()), "helpers", "media")
		for _, m := range [][2]string{{"fancybox_enableYoutube", "youtube"}, {"fancybox_enableVimeo", "vimeo"}, {"fancybox_enableDailymotion", "dailymotion"}, {"fancybox_enableInstagram", "instagram"}, {"fancybox_enableGoogleMaps", "google_maps"}} {
			if !o.GetNoDefault(m[0]).Truthy() {
				setIn(fbOpts, Value{}, "helpers", "media", m[1])
			}
		}
	}
	opts := f.site.filter("easy_fancybox_fb_opts", ArrV(fbOpts))

	var h strings.Builder
	h.WriteString("function(){")
	if ex := f.exclude(); ex != "" {
		h.WriteString("\n" + ex)
	}
	h.WriteString("\njQuery('a.fancybox-close').on('click',function(e){e.preventDefault();jQuery.fancybox.close()});")

	autoClick := v["autoClick"]
	trigger := ""
	for i := 0; i < f.options.Len(); i++ {
		key, value := f.options.At(i)
		if !f.enabled(key.String(), value) {
			continue
		}
		h.WriteString("\n/* " + key.String() + " */")
		h.WriteString(f.detect(key.String(), value, "data-fancybox-group"))
		trigger = ""
		if LooseEq(autoClick, key.String()) {
			trigger = Path(value, "options", "class", "default").String()
		}

		bind := NewArray()
		options := Path(value, "options")
		for j := 0; j < options.A.Len(); j++ {
			k, option := options.A.At(j)
			name := k.String()
			if to, ok := convertFB2[name]; ok {
				if to == "" {
					continue
				}
				name = to
			}
			parm := Str("")
			switch {
			case Path(option, "id").Truthy():
				def := Str("")
				if Isset(option, "default") {
					def = Path(option, "default")
				}
				parm = Str(o.Get(Path(option, "id").String(), def).String())
			case Isset(option, "id") || Isset(option, "default"):
				parm = Str(Path(option, "default").String())
			}
			if Path(option, "input").String() == "checkbox" {
				parm = boolV(isChecked(parm))
			}
			if !Isset(option, "hide") && !(parm.K == String && parm.S == "") {
				bind.Set(name, parm)
			}
		}

		titleShow := Path(options, "titleShow")
		if Isset(options, "titleShow") && Path(titleShow, "id").Truthy() && o.GetNoDefault(Path(titleShow, "id").String()).Truthy() {
			title := NewArray()
			helpers := NewArray()
			helpers.Set("title", ArrV(title))
			bind.Set("helpers", ArrV(helpers))
			if Isset(options, "titlePosition") {
				position := f.opt(Path(options, "titlePosition")).String()
				parts := strings.Split(position, "-")
				title.Set("type", Str(parts[0]))
				if len(parts) > 1 {
					title.Set("position", Str(parts[1]))
				}
			}
			if Isset(options, "titleFromAlt") && o.GetNoDefault(Path(options, "titleFromAlt", "id").String()).Truthy() {
				bind.Set("beforeShow", Str("{{titleFromAlt}}"))
			}
		} else {
			helpers := NewArray()
			helpers.Set("title", Value{})
			bind.Set("helpers", ArrV(helpers))
		}
		if Isset(options, "allowFullScreen") && !f.opt(Path(options, "allowFullScreen")).Truthy() {
			iframe := NewArray()
			iframe.Set("allowfullscreen", boolV(false))
			bind.Set("iframe", ArrV(iframe))
		}
		if nav := Path(options, "enableKeyboardNav"); Isset(options, "enableKeyboardNav") && Path(nav, "id").Truthy() && !o.Get(Path(nav, "id").String(), boolV(true)).Truthy() {
			keys := NewArray()
			keys.Set("next", Value{})
			keys.Set("prev", Value{})
			bind.Set("keys", ArrV(keys))
		}
		if loop := Path(options, "loop"); Isset(options, "loop") && Path(loop, "id").Truthy() && !o.GetNoDefault(Path(loop, "id").String()).Truthy() {
			bind.Set("loop", boolV(false))
		}
		if key.String() == "PDF" {
			bind.Delete("autoDimensions")
			bind.Set("autoSize", boolV(false))
		}
		h.WriteString("\njQuery('" + Path(options, "tag", "default").String() + "').fancybox(jQuery.extend(true,{},fb_opts," + encodeNumeric(ArrV(bind)) + "));")
	}
	h.WriteString("};")

	handler := strings.ReplaceAll(h.String(), `"{{titleFromAlt}}"`, titleFromAlt)
	handler = f.pdf(handler, pdf2)

	script := "var fb_timeout,fb_opts=" + encodeNumeric(opts) + ",\neasy_fancybox_handler=easy_fancybox_handler||" + handler + "\n"
	delay := "0"
	if !v.empty("delayClick") {
		delay = v["delayClick"].String()
	}
	script += f.autoClick(autoClick, delay, trigger)
	script += "jQuery(easy_fancybox_handler);jQuery(document).on('post-load',easy_fancybox_handler);\n"
	if f.onreadyAuto {
		script += f.site.filterText("easy_fancybox_onready_auto", "jQuery(easy_fancybox_auto);")
	}
	script = f.site.filterText("easy_fancybox_inline_script", script)
	f.inlineScripts = append(f.inlineScripts, inline{handle: "jquery-fancybox", data: script})
}

func (f *front) inlineStyles2() {
	o := f.site.Opts
	get := func(name string) Value { return o.GetNoDefault(name) }
	content := ""
	if c := get("fancybox_backgroundColor"); c.Truthy() {
		content += "background:" + c.String() + ";"
	}
	if c := get("fancybox_textColor"); c.Truthy() {
		content += "color:" + c.String() + ";"
	}
	skin := ""
	if c := get("fancybox_borderRadius"); c.Truthy() {
		skin += "border-radius:" + c.String() + "px;"
	}
	if c := get("fancybox_paddingColor"); c.Truthy() {
		skin += "background:" + c.String() + ";"
	}
	styles := ""
	if get("fancybox_overlaySpotlight").Truthy() {
		styles += `.fancybox-overlay{background-image:url("` + f.pluginURL() + `images/light-mask.png")!important;background-repeat:no-repeat!important;background-size:100% 100% !important}`
	}
	if content != "" {
		styles += ".fancybox-inner{" + content + "}"
	}
	if skin != "" {
		styles += ".fancybox-skin{" + skin + "}"
	}
	if c := get("fancybox_titleColor"); c.Truthy() {
		styles += ".fancybox-title{color:" + c.String() + "}"
	}
	styles = f.site.filterText("easy_fancybox_inline_style", styles)
	f.inlineStyles = append(f.inlineStyles, inline{handle: "fancybox", data: StripAllTagsBreaks(styles)})
}

// addEasing2 is fancybox-2.php's add_easing().
func (f *front) addEasing2() bool {
	o := f.site.Opts
	eased := func(name string) bool {
		v := o.GetText(name, "")
		return !(v.K == String && (v.S == "linear" || v.S == ""))
	}
	img := Path(ArrV(f.options), "Global", "options", "Enable", "options", "IMG", "default")
	if o.Get("fancybox_enableImg", img).Truthy() && (eased("fancybox_easingIn") || eased("fancybox_easingOut")) {
		return true
	}
	return o.Get("fancybox_enableInline", boolV(false)).Truthy() && (eased("fancybox_easingInInline") || eased("fancybox_easingOutInline"))
}

func (f *front) prepareFB2() {
	if !f.add {
		return
	}
	f.inlineScripts2()
	f.inlineStyles2()
	dir := "fancybox/" + fancyboxVersions["fancyBox2"] + "/"
	ver, footer, dep, min := f.ver(), f.footer(), f.dep(), f.min()
	f.styles = []*Asset{{Style: true, Handle: "fancybox", Src: dir + "jquery.fancybox" + min + ".css", Deps: []string{}, Ver: ver, Media: "screen"}}
	f.scripts = []*Asset{{Handle: "jquery-fancybox", Src: dir + "jquery.fancybox" + min + ".js", Deps: dep, Ver: ver, Footer: footer}}
	helper := func(name string) {
		f.scripts = append(f.scripts, &Asset{Handle: "jquery-fancybox-" + name, Src: dir + "helpers/jquery.fancybox-" + name + min + ".js", Deps: []string{"jquery-fancybox"}, Ver: ver, Footer: footer})
	}
	if f.addMedia() {
		helper("media")
	}
	// The buttons follow add_thumbs() too, as in the original.
	for _, name := range []string{"thumbs", "buttons"} {
		if f.addThumbs() {
			f.styles = append(f.styles, &Asset{Style: true, Handle: "fancybox-" + name, Src: dir + "helpers/jquery.fancybox-" + name + min + ".css", Deps: []string{"fancybox"}, Ver: ver, Media: "screen"})
			helper(name)
		}
	}
	if f.addEasing2() {
		f.easingURL = "vendor/jquery.easing.min.js"
	}
	if f.site.Opts.Get("fancybox_mouseWheel", boolV(true)).Truthy() {
		f.mousewheelURL = "vendor/jquery.mousewheel.min.js"
	}
	if f.site.Opts.GetNoDefault("fancybox_metaData").Truthy() {
		f.scripts = append(f.scripts, &Asset{Handle: "jquery-metadata", Src: "vendor/jquery.metadata.min.js", Deps: dep, Ver: sp(metadataVersion), Footer: footer})
	}
}

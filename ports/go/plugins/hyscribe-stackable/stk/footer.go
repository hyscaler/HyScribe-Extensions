// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"math"
	"strconv"
	"strings"
)

// faqSchema is render_block_accordion_faq_schema().
func (p *Page) faqSchema(b Block) {
	inner := b.Inner()
	if len(inner) < 2 {
		return
	}
	if enable, ok := b.Attr("enableFAQ"); !ok || !enable.Truthy() {
		return
	}
	label := nth(nth(inner[0].Inner(), 0).Inner(), 0)
	if label.Name() != "stackable/heading" {
		label = nth(nth(inner[0].Inner(), 0).Inner(), 1)
	}
	html, _ := label.HTML()
	question := phpTrim(StripAllTags(html, false))
	answer := faqAnswer(inner[1], "")
	q, _ := EncodeJSONFlags(Str(question), UnescapedUnicode)
	a, _ := EncodeJSONFlags(Str(answer), UnescapedUnicode)
	p.faq = append(p.faq, `{
						"@type": "Question",
						"name": `+q+`,
						"acceptedAnswer": {
							"@type": "Answer",
							"text": `+a+`
						}
					}`)
}

func nth(blocks []Block, i int) Block {
	if i < len(blocks) {
		return blocks[i]
	}
	return BlockOf(Value{})
}

// faqAnswer is get_faq_answer().
func faqAnswer(b Block, answer string) string {
	inner := b.Inner()
	if len(inner) == 0 {
		html, ok := b.HTML()
		if !ok {
			return answer
		}
		text := phpTrim(StripTags(stripScriptStyle(html), []string{"<br>"}))
		return phpTrim(answer + " " + text)
	}
	for _, child := range inner {
		answer = faqAnswer(child, answer)
	}
	return answer
}

// VideoPost is what the video schema reads of the page's post: its title
// and get_the_date( 'c' ).
type VideoPost struct{ Title, Date string }

// VideoSchema is render_block_video_popup_schema(), with the site's GMT
// offset, the page's post and esc_url() given.
func (p *Page) VideoSchema(b Block, gmtOffset Value, post VideoPost, escURL func(string) string) {
	attrs := b.Attrs()
	schema := NewArray()
	schema.Set("@context", Str("https://schema.org"))
	schema.Set("@type", Str("VideoObject"))
	name := Str(post.Title)
	if v, ok := attrs.Get("videoName"); ok && v.K != Null {
		name = v
	}
	upload := Str(post.Date)
	if v, ok := attrs.Get("videoUploadDate"); ok && v.K != Null {
		zone := Value{K: Bool}
		if z, ok := attrs.Get("videoUploadDateTimezone"); ok && z.K != Null {
			zone = z
		}
		upload = Str(v.String() + UploadDateZone(zone, gmtOffset))
	}
	description, link := Str(""), Str("")
	if v, ok := attrs.Get("videoDescription"); ok && v.K != Null {
		description = v
	}
	if v, ok := attrs.Get("videoLink"); ok && v.K != Null {
		link = v
	}
	schema.Set("name", Str(EscAttr(name.String())))
	schema.Set("description", Str(EscAttr(description.String())))
	schema.Set("uploadDate", Str(EscAttr(upload.String())))
	schema.Set("contentUrl", Str(escURL(link.String())))
	if inner := b.Inner(); len(inner) == 2 && inner[1].Name() == "stackable/image" {
		image := inner[1].Attrs()
		thumb := Str("")
		if v, ok := image.Get("imageUrl"); ok && v.K != Null {
			thumb = v
		} else if v, ok := image.Get("imageExternalUrl"); ok && v.K != Null {
			thumb = v
		}
		schema.Set("thumbnailUrl", Str(escURL(thumb.String())))
	}
	if js, ok := EncodeJSONFlags(ArrV(schema), UnescapedSlashes); ok {
		p.videos = append(p.videos, js)
	}
}

// UploadDateZone is get_upload_date_timezone(): the site's offset for no
// zone, a fixed offset as itself; a named zone other than UTC is not known
// here and answers +00:00.
func UploadDateZone(zone Value, gmtOffset Value) string {
	if !zone.Truthy() {
		offset := num(gmtOffset)
		if gmtOffset.K == String {
			f, _ := strconv.ParseFloat(leadingFloat(gmtOffset.S), 64)
			offset = f
		}
		hours := math.Trunc(offset)
		minutes := offset - hours
		sign := "+"
		if offset < 0 {
			sign = "-"
		}
		return sign + pad2(int64(math.Abs(hours))) + ":" + pad2(int64(math.Abs(minutes*60)))
	}
	z := zone.String()
	if len(z) == 6 && (z[0] == '+' || z[0] == '-') && z[3] == ':' {
		return z
	}
	return "+00:00"
}

func pad2(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) < 2 {
		s = "0" + s
	}
	return s
}

// registerFont is Stackable_Google_Fonts::register_font().
func (p *Page) registerFont(name string) {
	// Kept past the callback, whose arguments the next one's take the
	// place of (hs/realloc.go).
	name = strings.Clone(name)
	if p.fontsDone == nil {
		p.fontsDone = map[string]bool{}
	}
	if p.fontsDone[name] {
		return
	}
	switch strings.ToLower(name) {
	case "serif", "sans-serif", "monospace", "serif-alt":
		p.fontsDone[name] = true
		return
	}
	for _, f := range p.Theme.Fonts {
		if f == strings.ToLower(name) {
			p.fontsDone[name] = true
			return
		}
	}
	if !p.filter("stackable_enqueue_font", Value{K: Bool, B: true}, Str(name)).Truthy() {
		return
	}
	p.fonts = append(p.fonts, name)
	p.fontsDone[name] = true
}

// gatherFonts is gather_google_fonts().
func (p *Page) gatherFonts(content string, b Block) {
	name := b.Name()
	if !strings.Contains(name, "stackable/") && !strings.Contains(name, "ugb/") {
		return
	}
	if !stripos(content, "family") {
		return
	}
	attrs := b.Attrs()
	for i := 0; i < attrs.Len(); i++ {
		k, v := attrs.At(i)
		key := k.String()
		if len(key) >= 10 && strings.EqualFold(key[len(key)-10:], "fontfamily") {
			p.registerFont(v.String())
		}
	}
}

var fontSubsets = map[string]string{
	"ru_RU": "cyrillic", "bg_BG": "cyrillic", "he_IL": "hebrew", "el": "greek", "vi": "vietnamese",
	"uk": "cyrillic", "cs_CZ": "latin-ext", "ro_RO": "latin-ext", "pl_PL": "latin-ext",
}

// FontsURL is the Google Fonts stylesheet enqueue_google_fonts() enqueues,
// "" for no fonts. Typography's fonts are registered first, as PHP
// registers them in after_setup_theme.
func (p *Page) FontsURL() string {
	if HasGlobalTypography(p.Opts) {
		p.Typography()
	}
	if len(p.fonts) == 0 {
		return ""
	}
	list := make([]string, len(p.fonts))
	for i, f := range p.fonts {
		list[i] = f
		if f != "" && f != "0" {
			list[i] = strings.ReplaceAll(f, " ", "+") + ":100,100italic,200,200italic,300,300italic,400,400italic,500,500italic,600,600italic,700,700italic,800,800italic,900,900italic"
		}
	}
	url := "https://fonts.googleapis.com/css?family=" + strings.Join(list, "%7C") + "&display=swap"
	if subset, ok := fontSubsets[p.Locale]; ok {
		url += "&subset=" + subset
	}
	return url
}

// Footer is what Stackable's wp_footer callbacks at 10 print: the
// front end variables another plugin may add, the FAQ and video schemas
// and the animation class.
func (p *Page) Footer(vars Value) string {
	var out strings.Builder
	if vars.Truthy() {
		js, _ := EncodeJSON(vars)
		out.WriteString("<script>stackable = " + js + "</script>")
	}
	if len(p.faq) > 0 {
		out.WriteString(`<script type="application/ld+json">
				{
					"@context": "https://schema.org",
					"@type": "FAQPage",
					"mainEntity": [` + strings.Join(p.faq, ", ") + `]
				}
				</script>`)
	}
	if len(p.videos) > 0 {
		out.WriteString(`<script type="application/ld+json"> [ ` + strings.Join(p.videos, ", ") + ` ] </script>`)
	}
	if p.anim {
		out.WriteString(`<script>requestAnimationFrame(() => document.body.classList.add( "stk--anim-init" ))</script>`)
	}
	return out.String()
}

// NativeColorsCSS is stackable_deprecated_global_colors_for_native_blocks()'s
// CSS, "" when the compatibility option is off.
func NativeColorsCSS(o Options) string {
	if !o.Get("stackable_global_colors_native_compatibility").Truthy() {
		return ""
	}
	colors := o.Get("stackable_global_colors")
	if !colors.Truthy() || colors.K != Arr {
		return ""
	}
	css := ""
	for _, palette := range colors.A.Values() {
		if palette.K != Arr {
			continue
		}
		for _, color := range palette.A.Values() {
			if color.K != Arr {
				continue
			}
			slug, ok1 := color.A.Get("slug")
			c, ok2 := color.A.Get("color")
			_, ok3 := color.A.Get("rgb")
			if !ok1 || !ok2 || !ok3 {
				continue
			}
			name := strings.Join(strings.Split(strings.ToLower(slug.String()), " "), "-")
			if c.Truthy() && slug.Truthy() {
				css += "body .has-" + name + "-color{color:" + c.String() + " !important;}"
				css += "body .has-" + name + "-background-color{background-color:" + c.String() + " !important;}"
			}
		}
	}
	return css
}

// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import "strings"

// Post is what get_post() answers that the plugin reads.
type Post struct {
	ID      int64
	Type    string
	Status  string
	Content string
}

// Host is what the plugin asks of WordPress, answered by the host in the
// component and by a fake in tests.
type Host interface {
	// Filter is apply_filters() of one of the plugin's hooks over the
	// other extensions' callbacks.
	Filter(hook string, value V, args ...V) V
	DidAction(hook string) int
	GetPost(id int64) (Post, bool)
	// BlockTheme is wp_is_block_theme(), Feed is_feed().
	BlockTheme() bool
	Feed() bool
	// KadenceTheme is class_exists( 'Kadence\Theme' ).
	KadenceTheme() bool
	// RTL is is_rtl().
	RTL() bool
	// LoggedIn is is_user_logged_in(), UserCan current_user_can().
	LoggedIn() bool
	UserCan(capability string) bool
	// Shortcodes is do_shortcode().
	Shortcodes(s string) string
	// Enqueue is wp_enqueue_style() or wp_enqueue_script() of one of the
	// handles of Assets, registered first.
	Enqueue(a Asset)
	// Localize is wp_localize_script() of a registered script.
	Localize(handle, object string, l10n V)
	// URL is the URL of a file of the plugin's.
	URL(path string) string
}

// Page is one request's state: PHP's statics of Kadence_Blocks_CSS,
// Kadence_Blocks_Google_Fonts and Kadence_Blocks_Frontend.
type Page struct {
	Host Host

	Styles     omap
	HeadStyles omap
	Custom     omap
	// Fonts and FooterFonts are Kadence_Blocks_Google_Fonts's, merged into
	// Kadence_Blocks_Frontend's Front and FrontFooter when printed.
	Fonts       Fonts
	FooterFonts Fonts
	Front       Fonts
	FrontFooter Fonts
	FAQ         *string
	// Footer are the inline styles of blocks that print theirs in the
	// footer (render_styles_footer()).
	Footer []Asset

	css      *CSS
	walking  map[int64]bool
	enqueued map[string]bool
	defaults map[string]V
	theme    *themeData
}

// NewPage is a request's state over its host.
func NewPage(h Host) *Page {
	p := &Page{Host: h, walking: map[int64]bool{}, enqueued: map[string]bool{}, defaults: map[string]V{}}
	p.css = &CSS{page: p, mediaState: "desktop"}
	return p
}

func (p *Page) filterString(hook, value string, args ...V) string {
	return p.Host.Filter(hook, S(value), args...).String()
}

func (p *Page) filterBool(hook string, value bool, args ...V) bool {
	return Truthy(p.Host.Filter(hook, B(value), args...))
}

// addFonts is Kadence_Blocks_Google_Fonts::add_fonts(): head fonts until
// wp_body_open has run, footer fonts after.
func (p *Page) addFonts(fonts *Fonts) {
	target := &p.Fonts
	if p.Host.DidAction("wp_body_open") >= 1 {
		target = &p.FooterFonts
	}
	for _, name := range fonts.Names {
		font := fonts.By[name]
		have := target.lookup(name)
		if have == nil {
			target.put(name, &Font{Family: font.Family, Variants: append([]V(nil), font.Variants...), Subsets: append([]V(nil), font.Subsets...)})
			continue
		}
		for _, v := range font.Variants {
			have.Variants = pushUnique(have.Variants, v)
		}
	}
}

// mergeFonts is frontend_gfonts() of Kadence_Blocks_Google_Fonts: its
// fonts into the frontend's.
func mergeFonts(into *Fonts, from *Fonts) {
	for _, name := range from.Names {
		font := from.By[name]
		have := into.lookup(name)
		if have == nil {
			into.put(name, &Font{Family: font.Family, Variants: append([]V(nil), font.Variants...), Subsets: append([]V(nil), font.Subsets...)})
			continue
		}
		for _, v := range font.Variants {
			have.Variants = pushUnique(have.Variants, v)
		}
	}
}

// HeadFonts is wp_head at 85 and 90: the Google Fonts link, "" for none.
func (p *Page) HeadFonts() string {
	mergeFonts(&p.Front, &p.Fonts)
	if len(p.Front.Names) == 0 || !p.filterBool("kadence_blocks_print_google_fonts", true) {
		return ""
	}
	return p.fontsLink(&p.Front)
}

// FooterFontsLink is wp_footer at 85 and 90.
func (p *Page) FooterFontsLink() string {
	mergeFonts(&p.FrontFooter, &p.FooterFonts)
	if len(p.FrontFooter.Names) == 0 || !p.filterBool("kadence_blocks_print_footer_google_fonts", true) {
		return ""
	}
	return p.fontsLink(&p.FrontFooter)
}

// fontsLink is print_gfonts(). Loading the fonts from the site
// (load_fonts_local) is not ported: it downloads them from Google.
func (p *Page) fontsLink(fonts *Fonts) string {
	var link strings.Builder
	var subsets []string
	for _, name := range fonts.Names {
		font := fonts.By[name]
		if link.Len() > 0 {
			link.WriteString("%7C")
		}
		link.WriteString(font.Family.String())
		if len(font.Variants) > 0 {
			link.WriteString(":")
			for i, v := range font.Variants {
				if i > 0 {
					link.WriteString(",")
				}
				link.WriteString(v.String())
			}
		}
		for _, s := range font.Subsets {
			if Empty(s) {
				continue
			}
			seen := false
			for _, have := range subsets {
				if Loose(S(have), s) {
					seen = true
				}
			}
			if !seen {
				subsets = append(subsets, s.String())
			}
		}
	}
	if len(subsets) > 0 {
		link.WriteString("&subset=" + strings.Join(subsets, ","))
	}
	if p.filterBool("kadence_display_swap_google_fonts", true) {
		link.WriteString("&display=swap")
	}
	full := "https://fonts.googleapis.com/css?family=" + strings.ReplaceAll(link.String(), "|", "%7C")
	return `<link href="` + EscURL(full) + `" rel="stylesheet">`
}

// FAQSchema is faq_schema() at wp_head 91.
func (p *Page) FAQSchema() string {
	if p.FAQ == nil || !p.filterBool("kadence_blocks_print_faq_schema", true) {
		return ""
	}
	return p.Host.Filter("kadence_blocks_faq_schema", S(*p.FAQ)).String()
}

// BlockCSS is frontend_block_css() at wp_enqueue_scripts 180: the inline
// styles of kadence_blocks_css and kadence_blocks_custom_css.
func (p *Page) BlockCSS() (css, custom string) {
	if p.Styles.empty() {
		return "", ""
	}
	p.HeadStyles = omap{keys: append([]string(nil), p.Styles.keys...), vals: map[string]string{}}
	for k, v := range p.Styles.vals {
		p.HeadStyles.vals[k] = v
	}
	return p.Styles.join(), p.Custom.join()
}

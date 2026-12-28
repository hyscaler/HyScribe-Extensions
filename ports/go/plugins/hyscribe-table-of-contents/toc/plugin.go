// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Plugin is the plugin's state for one request: the posts it processed,
// by ID, and the content the_content rendered before it.
type Plugin struct {
	Host     Host
	Opts     Options
	store    map[int64]*Processor
	rendered map[int64]string
	busy     map[int64]bool
	listing  *bool
	noTOC    bool
	// inContent is set while the_content runs, from priority 10 to 100.
	inContent bool
	// rendering is set while the host renders a post for the plugin, as
	// PHP takes its own filter and shortcodes out for that.
	rendering bool
	// registered is set once wp_enqueue_scripts registered the assets;
	// early holds what was enqueued before.
	registered bool
	early      map[string]bool
}

// New is the plugin over a request.
func New(h Host, opts Options) *Plugin {
	return &Plugin{Host: h, Opts: opts, store: map[int64]*Processor{}, rendered: map[int64]string{}, busy: map[int64]bool{}}
}

// Get is ezTOC::get( $id, $filtered ): the stored processing of a post, or
// a new one. Inside the_content it reads the content captured at priority
// 10, else the post's own content; outside, the post through the_content.
// raw is the schema's processing, which skips the_content.
func (pl *Plugin) Get(id int64, filtered string, raw bool) *Processor {
	if p, ok := pl.store[id]; ok && !pl.Host.PluginActive("js_composer_salient/js_composer.php") {
		return p
	}
	return pl.process(id, filtered, raw, nil)
}

func (pl *Plugin) process(id int64, filtered string, raw bool, override *Override) *Processor {
	postID := id
	if postID == 0 {
		postID = pl.Host.TheID()
	}
	if filtered == "" && pl.inContent {
		filtered = pl.rendered[postID]
	}
	post, ok := pl.Host.Post(postID)
	if !ok {
		return nil
	}
	whole := !strings.Contains(post.Content, "<!--nextpage-->")
	var content string
	switch {
	case filtered != "" && whole:
		content = filtered
	case pl.inContent && post.Content != "" && whole:
		content = post.Content
	default:
		content = pl.ownContent(post, raw || pl.filterOff())
	}
	p := NewProcessor(pl.Host, pl.Opts, post, content, override, pl.noTOC)
	pl.store[id] = p
	return p
}

// filterOff is apply_filter_status(): the plugins whose content the plugin
// does not run through the_content again.
func (pl *Plugin) filterOff() bool {
	for _, file := range []string{
		"booster-extension/booster-extension.php", "divi-bodycommerce/divi-bodyshop-woocommerce.php",
		"social-pug/index.php", "fusion-builder/fusion-builder.php", "modern-footnotes/modern-footnotes.php",
		"yet-another-stars-rating-premium/yet-another-stars-rating.php", "tasty-recipes/tasty-recipes.php",
	} {
		if pl.Host.PluginActive(file) {
			return true
		}
	}
	return pl.Host.ThemeName() == "McLuhan"
}

// ownContent is a post's content as the plugin renders it itself: through
// the_content, or, raw, its blocks rendered. Where the host cannot render
// it (inside another the_content), the post's own content.
func (pl *Plugin) ownContent(post Post, raw bool) string {
	if raw && !strings.Contains(post.Content, "<!-- wp:") {
		return post.Content
	}
	pl.rendering = true
	html, ok := pl.Host.Render(post.ID)
	pl.rendering = false
	if ok {
		return html
	}
	return post.Content
}

// Capture is capture_rendered_content(), on the_content at 10.
func (pl *Plugin) Capture(content string) string {
	pl.inContent = true
	if content == "" || pl.rendering {
		return content
	}
	if id := pl.Host.TheID(); id != 0 {
		pl.rendered[id] = content
	}
	return content
}

// NoTOC is the [no-ez-toc] and [no-toc] shortcodes: no headings for what
// the plugin processes after them.
func (pl *Plugin) NoTOC(content string) string {
	pl.noTOC = true
	return content
}

// IsEligible is ezTOC::is_eligible( $post ).
func (pl *Plugin) IsEligible(post Post, ok bool) bool {
	if !ok {
		return false
	}
	h, o := pl.Host, pl.Opts
	uri := SanitizeTextField(h.Server("REQUEST_URI"))
	if restrict := o.Get("restrict_url_text", false); Truthy(restrict) && !LooseEqual(restrict, "") {
		for _, line := range urlLines(Str(restrict)) {
			if strings.Contains(uri, Trim(line)) {
				return false
			}
		}
	}
	if HasShortcode(post.Content, "toc") || HasShortcode(post.Content, "ez-toc") {
		return true
	}
	if h.Is("is_front_page") && !o.Has("include_homepage") {
		return false
	}
	enabled := InArray(post.Type, o.Get("enabled_post_types", []any{}), true)
	insert := InArray(post.Type, o.Get("auto_insert_post_types", []any{}), true)
	if !insert && !enabled {
		return false
	}
	if path := o.Get("restrict_path", false); Truthy(path) {
		return !strings.Contains(Str(path), uri)
	}
	disabled := Int(h.Meta(post.ID, "_ez-toc-disabled"))
	switch {
	case insert && disabled == 1:
		return false
	case insert && disabled == 0:
		return true
	case enabled && Int(h.Meta(post.ID, "_ez-toc-insert")) == 1:
		return true
	}
	return enabled && insert
}

// urlLines are a list of URLs as the plugin splits a textarea: nl2br(),
// the breaks taken out, then explode( PHP_EOL ).
func urlLines(s string) []string { return strings.Split(strings.ReplaceAll(s, "<br />", ""), "\n") }

// globalPost is get_post(): the current post.
func (pl *Plugin) globalPost() (Post, bool) {
	id := pl.Host.TheID()
	if id == 0 {
		return Post{}, false
	}
	return pl.Host.Post(id)
}

// deviceOK is eztoc_auto_device_target_status().
func (pl *Plugin) deviceOK() bool {
	post, ok := pl.globalPost()
	if !ok {
		return true
	}
	target := pl.Host.Meta(post.ID, "_ez-toc-device-target")
	if !Truthy(target) {
		target = pl.Opts.Get("device_target", false)
	}
	switch {
	case LooseEqual(target, "mobile"):
		return IsMobile(pl.Host)
	case LooseEqual(target, "desktop"):
		return !IsMobile(pl.Host)
	}
	return true
}

// ScriptsEligible is is_enqueue_scripts_eligible().
func (pl *Plugin) ScriptsEligible() bool {
	eligible := pl.IsEligible(pl.globalPost())
	if eligible && !pl.deviceOK() {
		eligible = false
	}
	if !eligible && (pl.sidebarHasTOC() || pl.activeWidget("ezw_tco") || pl.activeWidget("ez_toc_widget_sticky") ||
		Truthy(pl.Host.Meta(pl.Host.TheID(), "_nectar_portfolio_extra_content"))) {
		eligible = true
	}
	return eligible
}

// StickyEligible is eztoc_stikcy_enable_support_status().
func (pl *Plugin) StickyEligible() bool {
	h, o := pl.Host, pl.Opts
	if !o.Has("sticky-toggle") {
		return false
	}
	status := false
	if types := o.Get("sticky-post-types", false); Truthy(types) && h.Is("is_singular") && !h.Is("is_front_page") {
		if post, ok := pl.globalPost(); ok && InArray(post.Type, types, false) {
			status = true
		}
	}
	if o.Has("sticky_include_homepage") && (h.Is("is_front_page") || h.Is("is_home")) {
		status = true
	}
	if o.Has("sticky_include_category") && h.Is("is_category") {
		status = true
	}
	if o.Has("sticky_include_tag") && h.Is("is_tag") {
		status = true
	}
	if o.Has("sticky_include_custom_tax") && h.Is("is_tax") {
		status = true
	}
	if restrict := o.Get("sticky_restrict_url_text", false); Truthy(restrict) && !LooseEqual(restrict, "") {
		uri := h.Server("REQUEST_URI")
		for _, line := range urlLines(Str(restrict)) {
			if uri != "" && strings.Contains(uri, Trim(line)) {
				status = false
				break
			}
		}
	}
	return status
}

// sidebarHasTOC is is_sidebar_hastoc(): a widget whose text has one of the
// plugin's shortcodes.
func (pl *Plugin) sidebarHasTOC() bool {
	if pl.Opts.Has("generate_toc_link_ids") {
		return true
	}
	for _, w := range []struct{ option, field string }{
		{"widget_block", "content"}, {"widget_text", "text"}, {"widget_custom_html", "content"},
	} {
		for _, widget := range Values(pl.Host.Option(w.option)) {
			m, ok := widget.(*Map)
			if !ok {
				continue
			}
			text, _ := m.Get(w.field)
			if !Truthy(text) {
				continue
			}
			s := Str(text)
			if HasShortcode(s, "toc") || HasShortcode(s, "ez-toc") || HasShortcode(s, "ez-toc-widget-sticky") {
				return true
			}
		}
	}
	return false
}

var widgetNumber = regexp.MustCompile(`-[0-9]+$`)

// activeWidget is is_active_widget( false, false, $base ).
func (pl *Plugin) activeWidget(base string) bool {
	sidebars, ok := pl.Host.Option("sidebars_widgets").(*Map)
	if !ok {
		return false
	}
	for _, sidebar := range sidebars.Keys() {
		if sidebar == "wp_inactive_widgets" || strings.HasPrefix(sidebar, "orphaned_widgets") {
			continue
		}
		widgets, _ := sidebars.Get(sidebar)
		for _, w := range Values(widgets) {
			if widgetNumber.ReplaceAllLiteralString(Str(w), "") == base {
				return true
			}
		}
	}
	return false
}

// isListing is capture_listing_context() as of template_redirect.
func (pl *Plugin) isListing() bool {
	if pl.listing == nil {
		pl.CaptureListing()
	}
	return *pl.listing
}

// CaptureListing is capture_listing_context(), on template_redirect at 0.
func (pl *Plugin) CaptureListing() {
	if pl.listing != nil {
		return
	}
	h := pl.Host
	listing := !h.Is("is_feed") && (h.Is("is_archive") || h.Is("is_search") || (h.Is("is_home") && !h.Is("is_front_page")))
	pl.listing = &listing
}

// maybeApply is maybe_apply_the_content_filter().
func (pl *Plugin) maybeApply() bool {
	h, o := pl.Host, pl.Opts
	apply := true
	if h.Is("is_feed") || h.Is("is_search") || h.Is("is_archive") {
		apply = (o.Is("include_category", false, true) && h.Is("is_category")) ||
			(o.Is("include_tag", false, true) && h.Is("is_tag")) ||
			(o.Is("include_custom_tax", false, true) && h.Is("is_tax"))
	}
	if apply && !h.Is("is_singular") && (h.Is("is_home") || (h.Is("in_the_loop") && h.Is("is_main_query"))) {
		if !(o.Is("include_homepage", false, true) && h.Is("is_front_page")) {
			apply = false
		}
	}
	if apply && h.Is("in_the_loop") && pl.isListing() {
		apply = false
	}
	return apply
}

// applyViewMore is apply_view_more_option().
func (pl *Plugin) applyViewMore(o TOCOptions, postID int64) TOCOptions {
	if pl.Opts.Has("ctrl_headings") {
		o.ViewMore = pl.Opts.Get("limit_headings_num", false)
	}
	if postID < 1 {
		return o
	}
	ctrl := pl.Host.Meta(postID, "_ez-toc-p_ctrl_headings")
	if !Truthy(ctrl) {
		ctrl = pl.Host.Meta(postID, "_ez-toc-p_ctrl_heading")
	}
	limit := pl.Host.Meta(postID, "_ez-toc-p_limit_headings_num")
	if Truthy(ctrl) && Greater(limit, 0) {
		o.ViewMore = limit
	}
	return o
}

// TheContent is ezTOC::the_content(), on the_content at 100.
func (pl *Plugin) TheContent(content string) string {
	defer func() { pl.inContent = false }()
	if pl.rendering {
		return content
	}
	return pl.theContent(content)
}

func (pl *Plugin) theContent(content string) string {
	h, o := pl.Host, pl.Opts
	current := h.QueriedID()
	if pl.busy[current] {
		return content
	}
	pl.busy[current] = true
	defer delete(pl.busy, current)
	if o.Has("disable_toc_links") || !pl.maybeApply() {
		return content
	}
	if h.Is("in_the_loop") && current != 0 && h.TheID() != 0 && h.TheID() != current {
		return content
	}
	eligible := pl.IsEligible(pl.globalPost())
	options := pl.applyViewMore(TOCOptions{}, current)
	if eligible && !pl.deviceOK() {
		eligible = false
	}
	anchorsOnly := false
	queried, _ := h.Post(current)
	if current == 0 {
		queried, _ = pl.globalPost()
	}
	sticky := InArray(queried.Type, o.Get("sticky-post-types", []any{}), true)
	if !eligible && (pl.sidebarHasTOC() || pl.activeWidget("ezw_tco") || pl.activeWidget("ez_toc_widget_sticky") ||
		(o.Has("sticky-toggle") && sticky)) {
		eligible, anchorsOnly = true, true
	}
	if !eligible {
		return content
	}
	post := pl.Get(h.TheID(), content, false)
	if post == nil {
		return content
	}
	if !post.HasItems() && !o.Is("no_heading_text", false, 1) {
		return content
	}
	find, replace := post.Headings(), post.HeadingsWithAnchors()
	toc := post.TOC(options)
	if anchorsOnly || strings.Index(content, "ez-toc-container") > 0 {
		return FindReplace(find, replace, content)
	}
	position := h.Meta(h.TheID(), "_ez-toc-position-specific")
	if !Truthy(position) {
		position = o.Get("position", false)
	}
	switch Str(position) {
	case "top":
		return toc + FindReplace(find, replace, content)
	case "bottom":
		return FindReplace(find, replace, content) + toc
	case "after":
		if len(replace) > 0 {
			replace[0] += toc
		} else {
			replace = []string{toc}
		}
		return FindReplace(find, replace, content)
	case "afterpara":
		quotes := h.Meta(h.TheID(), "_ez-toc-s_blockqoute_checkbox")
		if !Truthy(quotes) {
			quotes = o.Get("blockqoute_checkbox", false)
		}
		return pl.withQuotes(LooseEqual(quotes, true), content, func(c string) string {
			return afterParagraph(FindReplace(find, replace, c), toc)
		})
	case "aftercustompara":
		// The post's setting turns the site's on, as the plugin reads it.
		quotes := h.Meta(h.TheID(), "_ez-toc-s_blockqoute_checkbox")
		if Truthy(quotes) {
			quotes = o.Get("blockqoute_checkbox", false)
		}
		index := h.Meta(h.TheID(), "_ez-toc-s_custom_para_number")
		if !Truthy(index) {
			index = o.Get("custom_para_number", false)
		}
		return pl.withQuotes(LooseEqual(quotes, true), content, func(c string) string {
			return afterNthParagraph(c, toc, index, find, replace)
		})
	case "aftercustomimg":
		index := h.Meta(h.TheID(), "_ez-toc-s_custom_img_number")
		if !Truthy(index) {
			index = o.Get("custom_img_number", false)
		}
		return AfterFigure(FindReplace(find, replace, content), toc, max(1, int(Int(index))))
	}
	content = FindReplace(find, replace, content)
	if len(replace) == 0 {
		return content
	}
	if start := beforeHeading(content, replace[0]); start >= 0 {
		return content[:start] + toc + content[start:]
	}
	return content
}

// withQuotes runs insert with the content's blockquotes set aside when
// quotes says so, as eztoc_para_blockquote_replace() does.
func (pl *Plugin) withQuotes(quotes bool, content string, insert func(string) string) string {
	if !quotes {
		return insert(content)
	}
	found := blockquotes.FindAllString(content, -1)
	for i, q := range found {
		content = strings.ReplaceAll(content, Trim(q), "#eztocbq"+itoa(i)+"#")
	}
	content = insert(content)
	for i, q := range found {
		content = strings.ReplaceAll(content, "#eztocbq"+itoa(i)+"#", Trim(q))
	}
	return content
}

var blockquotes = regexp.MustCompile(`(?s)<blockquote(.*?)>(.*?)</blockquote>`)

// afterParagraph is insertElementByPTag(): after the first `</p>`.
func afterParagraph(content, toc string) string {
	return FindReplace([]string{"</p>"}, []string{"</p>" + toc}, content)
}

// afterNthParagraph is the `aftercustompara` position.
func afterNthParagraph(content, toc string, index any, find, replace []string) string {
	if !LooseEqual(index, 1) && Greater(index, 1) {
		paragraphs := strings.Split(content, "</p>")
		if compare(index, float64(len(paragraphs))) <= 0 {
			for i, para := range paragraphs {
				if Truthy(Trim(para)) {
					paragraphs[i] += "</p>"
				}
				if LooseEqual(index, int64(i+1)) && strings.Contains(para, "<p") {
					paragraphs[i] += toc
				}
			}
			return FindReplace(find, replace, strings.Join(paragraphs, ""))
		}
	}
	return afterParagraph(FindReplace(find, replace, content), toc)
}

// AfterFigure is insertElementByImgTag(): after the given figure, or the
// first `</figure>`.
func AfterFigure(content, toc string, index int) string {
	if at := figureEnd(content, index); at >= 0 {
		return content[:at] + toc + content[at:]
	}
	return FindReplace([]string{"</figure>"}, []string{"</figure>" + toc}, content)
}

// figureEnd is eztoc_get_figure_insert_position(): the end of the index-th
// closing `</figure>`, or of the outer figure a nested one closes in.
func figureEnd(content string, index int) int {
	count, pos, depth, waiting := 0, 0, 0, false
	for pos < len(content) {
		open := strings.Index(content[pos:], "<figure")
		close := strings.Index(content[pos:], "</figure>")
		if open < 0 && close < 0 {
			break
		}
		if open >= 0 && (close < 0 || open < close) {
			depth++
			pos += open + len("<figure")
			continue
		}
		end := pos + close + len("</figure>")
		count++
		if count == index && !waiting {
			if depth <= 1 {
				return end
			}
			waiting = true
		}
		depth--
		pos = end
		if waiting && depth == 0 {
			return end
		}
	}
	return -1
}

// beforeHeading is where the `before` position puts the list: the start
// of the first `<hN ...` element whose text begins with the first anchor.
func beforeHeading(content, anchor string) int {
	if !utf8.ValidString(content) {
		return -1
	}
	for i := 0; i+2 < len(content); i++ {
		if content[i] != '<' || content[i+1] != 'h' || content[i+2] < '1' || content[i+2] > '6' {
			continue
		}
		j := i + 3
		for j < len(content) && content[j] != '>' && !strings.HasPrefix(content[j:], anchor) {
			j++
		}
		if strings.HasPrefix(content[j:], anchor) {
			return i
		}
	}
	return -1
}

// HasShortcode is has_shortcode( $content, $tag ) for one of the plugin's
// tags: `[tag` not followed by a word character or `-`, closed by `]`.
func HasShortcode(content, tag string) bool {
	if !strings.Contains(content, "[") {
		return false
	}
	for from := 0; ; {
		at := strings.Index(content[from:], "["+tag)
		if at < 0 {
			return false
		}
		after := from + at + 1 + len(tag)
		from = from + at + 1
		if after < len(content) && (isWord(content[after]) || content[after] == '-') {
			continue
		}
		if strings.Contains(content[after:], "]") {
			return true
		}
	}
}

var (
	octet     = regexp.MustCompile(`(?i)%[a-f0-9]{2}`)
	textSpace = regexp.MustCompile(`[\r\n\t ]+`)
	spaceRuns = regexp.MustCompile(` +`)
)

// preKsesLessThan is wp_pre_kses_less_than(): a `<` that opens no tag,
// up to the next `<` or the end, escaped.
func preKsesLessThan(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '<')
		if i < 0 {
			return b.String() + s
		}
		b.WriteString(s[:i])
		j := i + 1
		for j < len(s) && s[j] != '>' && s[j] != '<' {
			j++
		}
		if j < len(s) && s[j] == '>' {
			b.WriteString(s[i : j+1])
			s = s[j+1:]
			continue
		}
		b.WriteString(EscHTML(s[i:j]))
		s = s[j:]
	}
}

// SanitizeTextField is sanitize_text_field() of a request URI.
func SanitizeTextField(s string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	if strings.Contains(s, "<") {
		s = strings.ReplaceAll(StripAllTags(preKsesLessThan(s)), "<\n", "&lt;\n")
	}
	s = Trim(textSpace.ReplaceAllLiteralString(s, " "))
	found := false
	for {
		m := octet.FindString(s)
		if m == "" {
			break
		}
		s, found = strings.ReplaceAll(s, m, ""), true
	}
	if found {
		s = Trim(spaceRuns.ReplaceAllLiteralString(s, " "))
	}
	return s
}

// TermDescription is toc_term_content_filter(), on term_description at
// 99: the table of contents in a category's, tag's or term's description
// where the settings include those pages.
func (pl *Plugin) TermDescription(description string) string {
	h, o := pl.Host, pl.Opts
	if (h.Is("is_category") && o.Is("include_category", false, true)) || (h.Is("is_tax") && o.Is("include_custom_tax", false, true)) ||
		(h.Is("is_tag") && o.Is("include_tag", false, true)) {
		if !h.Is("is_admin") && Truthy(description) {
			return pl.theContent(description)
		}
	}
	return description
}

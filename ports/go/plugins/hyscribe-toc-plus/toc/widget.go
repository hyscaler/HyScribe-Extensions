// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

// Widget is Widget::widget() for the queried page's post: args and instance
// as WordPress gives them.
func (p *Plugin) Widget(args, instance *Map) string {
	post, ok := p.globalPost()
	if !ok {
		return ""
	}
	// A post with a password shows its form, not its content: its headings
	// stay hidden too.
	if p.Host.Protected(post) || !p.IsEligible(false) {
		return ""
	}
	_, _, items := p.ExtractHeadings(texturize(post.Content))
	if !Truthy(items) {
		return ""
	}
	arg := func(name string) string { v, _ := args.Get(name); return Str(v) }
	title := ""
	if v, ok := instance.Get("title"); ok {
		title = p.pageTitle(WidgetTitle(Str(v)))
	}
	classes := " no_bullets"
	if p.Opts.On("bullet_spacing") {
		classes = " have_bullets"
	}
	html := arg("before_widget")
	if Truthy(title) {
		html += arg("before_title") + title + arg("after_title")
	}
	return p.Host.KsesPost(html + `<ul class="toc_widget_list` + classes + `">` + items + "</ul>" + arg("after_widget"))
}

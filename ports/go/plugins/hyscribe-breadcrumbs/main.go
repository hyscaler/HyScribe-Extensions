// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Breadcrumb NavXT: Breadcrumb NavXT 7.5.2's trail, its block, its
// REST routes and its settings page. The plugin's own logic is in package
// bcn; this file wires it to the host.
package main

import (
	"encoding/json"
	"strconv"

	"hyscribe-breadcrumbs/bcn"
	"hyscribe-breadcrumbs/hs"
)

const (
	pluginFile = "breadcrumb-navxt/breadcrumb-navxt.php"
	pageHook   = "settings_page_" + bcn.PageSlug
	restNS     = "bcn/v1"
	adminKit   = "3.1.2"
	assetDir   = "includes/adminKit/assets/"
)

// The callback numbers, the same in every instance.
const (
	cbBlock uint32 = iota
	cbTHA
	cbActionLinks
	cbAdminInit
	cbPage
	cbLoad
	cbNotices
	cbRestPost
	cbRestPostAllowed
	cbRestTerm
	cbRestAuthor
	cbRestAnyone
	cbValidID
	cbValidPostID
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:      register,
		Activate:  activate,
		Uninstall: uninstall,
		Callbacks: []hs.Callback{
			cbBlock:           block,
			cbTHA:             tha,
			cbActionLinks:     actionLinks,
			cbAdminInit:       adminInit,
			cbPage:            page,
			cbLoad:            load,
			cbNotices:         notices,
			cbRestPost:        restPost,
			cbRestPostAllowed: restPostAllowed,
			cbRestTerm:        restTerm,
			cbRestAuthor:      restAuthor,
			cbRestAnyone:      func([]hs.Value) (hs.Value, error) { return hs.Bool(true), nil },
			cbValidID:         validID,
			cbValidPostID:     validPostID,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.RegisterBlock("blocks/breadcrumb-trail", cbBlock) },
		func() error { return hs.AddFilter("tha_breadcrumb_navigation", cbTHA, 99, 1) },
		func() error { return hs.AddFilter("plugin_action_links", cbActionLinks, 10, 2) },
		func() error { return hs.AddAction("admin_init", cbAdminInit, 10, 0) },
		func() error {
			return hs.AddOptionsPage("Breadcrumb NavXT Settings", "Breadcrumb NavXT", bcn.Capability, bcn.PageSlug, cbPage)
		},
		func() error { return hs.AddAction("load-"+pageHook, cbLoad, 10, 0) },
		func() error { return hs.AddAction("admin_notices", cbNotices, 10, 0) },
		func() error { return hs.RegisterSetting("bcn_options", "bcn_options") },
		registerRoutes,
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// idArg is the routes' `id` argument.
func idArg(description string, validate uint32) string {
	return `"id":{"description":` + bcn.JSONString(description) + `,"type":"integer","required":true,"validate_callback":` + strconv.Itoa(int(validate)) + `}`
}

// registerRoutes is bcn_rest_controller::register_routes(). The post route
// is always registered, its permission answering as PHP's missing route for
// a user who cannot edit posts, since bcn_register_rest_endpoint decides it
// for the user of the request; the term and author routes only when another
// extension's filter turns them on, as nothing does in the plugin.
func registerRoutes() error {
	methods := []string{"GET"}
	err := hs.RegisterRoute(restNS, `/post/(?P<id>[\d]+)`, methods, cbRestPost, cbRestPostAllowed,
		"{"+idArg("The ID of the post (any type) to retrieve the breadcrumb trail for.", cbValidPostID)+"}")
	if err != nil {
		return err
	}
	enabled := func(endpoint string) bool {
		v, _ := hs.ApplyFilters("bcn_register_rest_endpoint", hs.Bool(false), hs.Text(endpoint), hs.Text("1"), hs.JSON(`["GET","OPTIONS"]`))
		return bcn.Truthy(fromHost(v))
	}
	if enabled("term") {
		args := "{" + idArg("The ID of the term to retrieve the breadcrumb trail for.", cbValidID) +
			`,"taxonomy":{"description":"The taxonomy of the term to retrieve the breadcrumb trail for.","type":"string","required":true}}`
		if err := hs.RegisterRoute(restNS, `/term/(?P<taxonomy>[\w-]+)/(?P<id>[\d]+)`, methods, cbRestTerm, cbRestAnyone, args); err != nil {
			return err
		}
	}
	if enabled("author") {
		args := "{" + idArg("The ID of the author to retrieve the breadcrumb trail for.", cbValidID) + "}"
		if err := hs.RegisterRoute(restNS, `/author/(?P<id>\d+)`, methods, cbRestAuthor, cbRestAnyone, args); err != nil {
			return err
		}
	}
	return nil
}

// fromHost is a value the host handed over as package bcn reads PHP's.
func fromHost(v hs.Value) any {
	switch v.F0 {
	case hs.KindBool:
		return v.F1 != 0
	case hs.KindInt:
		return json.Number(strconv.FormatInt(v.F1, 10))
	case hs.KindFloat:
		return json.Number(strconv.FormatFloat(v.F2, 'g', -1, 64))
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return bcn.DecodeJSON(v.F3)
	}
	return nil
}

// toHost is a value of package bcn as the host takes it.
func toHost(v any) hs.Value {
	switch x := v.(type) {
	case nil:
		return hs.Null()
	case bool:
		return hs.Bool(x)
	case string:
		return hs.Text(x)
	case int:
		return hs.Int(int64(x))
	case int64:
		return hs.Int(x)
	case json.Number:
		return hs.JSON(string(x))
	case bcn.RawJSON:
		return hs.JSON(string(x))
	case *bcn.Term:
		return hs.JSON(termJSON(*x))
	case []bcn.Term:
		out := "["
		for i, t := range x {
			if i > 0 {
				out += ","
			}
			out += termJSON(t)
		}
		return hs.JSON(out + "]")
	case []bcn.Pair:
		o := bcn.NewOpts()
		for _, p := range x {
			o.Set(p.Key, p.Value)
		}
		return toHost(o)
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return hs.Null()
	}
	return hs.JSON(string(raw))
}

func termJSON(t bcn.Term) string {
	return `{"term_id":` + strconv.FormatInt(t.ID, 10) + `,"name":` + bcn.JSONString(t.Name) +
		`,"taxonomy":` + bcn.JSONString(t.Taxonomy) + `,"parent":` + strconv.FormatInt(t.Parent, 10) + `}`
}

// like is a filtered value read back as the type its first value had; ok
// false where it cannot be.
func like(v hs.Value, was any) (any, bool) {
	got := fromHost(v)
	switch was.(type) {
	case bool:
		return bcn.Truthy(got), true
	case string:
		return bcn.Str(got), true
	case int64:
		return bcn.Int(got), true
	case []string:
		list, ok := got.([]any)
		out := make([]string, 0, len(list))
		for _, s := range list {
			out = append(out, bcn.Str(s))
		}
		return out, ok
	case bcn.RawJSON:
		raw, err := json.Marshal(got)
		return bcn.RawJSON(raw), err == nil && v.F0 == hs.KindJSON
	case *bcn.Term:
		t := termOf(got)
		return t, t != nil
	case []bcn.Term:
		list, ok := got.([]any)
		var out []bcn.Term
		for _, item := range list {
			if t := termOf(item); t != nil {
				out = append(out, *t)
			}
		}
		return out, ok
	case []bcn.Pair:
		o, ok := got.(*bcn.Opts)
		if !ok {
			return nil, false
		}
		var out []bcn.Pair
		for _, k := range o.Keys() {
			s, _ := o.Get(k)
			out = append(out, bcn.Pair{Key: k, Value: bcn.Str(s)})
		}
		return out, true
	}
	return nil, false
}

func termOf(v any) *bcn.Term {
	o, ok := v.(*bcn.Opts)
	if !ok {
		return nil
	}
	field := func(k string) any { x, _ := o.Get(k); return x }
	return &bcn.Term{ID: bcn.Int(field("term_id")), Name: bcn.Str(field("name")),
		Taxonomy: bcn.Str(field("taxonomy")), Parent: bcn.Int(field("parent"))}
}

func get(name string, args ...hs.Value) any {
	v, err := hs.Get(name, args...)
	if err != nil {
		return nil
	}
	return fromHost(v)
}

func text(name string, args ...hs.Value) string { return bcn.Str(get(name, args...)) }

func option(name string) string {
	v, ok := hs.GetOption(name)
	if !ok {
		return ""
	}
	return bcn.Str(fromHost(v))
}

// site is the request's WordPress as the trail asks it.
type site struct {
	others map[string]bool
}

func (s *site) Option(name string) string { return option(name) }

func (s *site) Is(tag string) bool { return hs.Is(tag) }

func (s *site) QueryVar(name string) string {
	v, _ := hs.QueryVar(name)
	return v
}

func (s *site) Queried() bcn.Queried {
	v, err := hs.Get("get_queried_object")
	if err != nil {
		// The posts page's own object is not served: it is page_for_posts.
		if id := bcn.Int(option("page_for_posts")); id > 0 && hs.Is("is_home") {
			return bcn.Queried{Kind: "post", ID: id, Type: "page"}
		}
		return bcn.Queried{}
	}
	o, ok := fromHost(v).(*bcn.Opts)
	if !ok {
		return bcn.Queried{}
	}
	field := func(k string) any { x, _ := o.Get(k); return x }
	switch {
	case field("term_id") != nil:
		return bcn.Queried{Kind: "term", ID: bcn.Int(field("term_id")), Type: bcn.Str(field("taxonomy"))}
	case field("post_type") != nil:
		return bcn.Queried{Kind: "post", ID: bcn.Int(field("ID")), Type: bcn.Str(field("post_type"))}
	}
	return bcn.Queried{Kind: "user", ID: bcn.Int(field("ID"))}
}

func (s *site) CurrentPost() *bcn.Post {
	v, err := hs.Get("get_the_ID")
	if err != nil {
		// Inside a block template the global post is the page's own.
		if q := s.Queried(); q.Kind == "post" && hs.Is("is_singular") {
			return s.Post(q.ID)
		}
		return nil
	}
	if id := bcn.Int(fromHost(v)); id > 0 {
		return s.Post(id)
	}
	return nil
}

func (s *site) Post(id int64) *bcn.Post {
	p, ok := hs.GetPost(id)
	if !ok {
		return nil
	}
	title := p.Title
	if v, err := hs.Get("the_title_attribute", hs.Int(id)); err == nil {
		var attribute *string
		if v.F0 == hs.KindText {
			attribute = &v.F3
		}
		title = bcn.TitleFrom(p.Title, attribute)
	}
	return &bcn.Post{ID: int64(p.ID), Type: p.PostType, Status: p.Status, Parent: int64(p.Parent),
		Date: hs.DateFromGMT(p.DateGmt), Title: title}
}

func (s *site) Permalink(id int64) string { return text("get_permalink", hs.Int(id)) }

func (s *site) Terms(post int64, taxonomy string) []bcn.Term {
	v, err := hs.Get("get_the_terms", hs.Int(post), hs.Text(taxonomy))
	if err != nil {
		return nil
	}
	terms, _ := like(v, []bcn.Term(nil))
	list, _ := terms.([]bcn.Term)
	return list
}

func (s *site) Term(id int64, taxonomy string) *bcn.Term {
	return termOf(get("get_term", hs.Int(id), hs.Text(taxonomy)))
}

func (s *site) TermLink(id int64, taxonomy string) string {
	return text("get_term_link", hs.Int(id), hs.Text(taxonomy))
}

func (s *site) AuthorMeta(field string, user int64) string {
	return text("get_the_author_meta", hs.Text(field), hs.Int(user))
}

func (s *site) AuthorLink(user int64) string { return text("get_author_posts_url", hs.Int(user)) }

func (s *site) SearchLink(search string) string { return text("get_search_link", hs.Text(search)) }

func (s *site) HomeURL() string { return text("home_url") }

func (s *site) Kses(html string) string {
	return text("wp_kses", hs.Text(html), hs.Text(bcn.AllowedHTML))
}

func (s *site) KsesPost(html string) string { return text("wp_kses_post", hs.Text(html)) }

func (s *site) EscURL(url string) string { return text("esc_url", hs.Text(url)) }

func (s *site) StripAllTags(t string) string { return text("wp_strip_all_tags", hs.Text(t)) }

// Filter runs the other extensions' callbacks on one of the plugin's
// hooks; a hook none attach to is asked of the host once a request.
func (s *site) Filter(hook string, value any, args ...any) any {
	if none, asked := s.others[hook]; asked && none {
		return value
	}
	crossing := make([]hs.Value, len(args))
	for i, a := range args {
		crossing[i] = toHost(a)
	}
	out, ran := hs.ApplyFilters(hook, toHost(value), crossing...)
	if !ran {
		s.others[hook] = true
		return value
	}
	if v, ok := like(out, value); ok {
		return v
	}
	return value
}

var (
	trail     *bcn.Trail
	frontSite = &site{others: map[string]bool{}}
)

// current is the request's trail: a fresh instance serves each request, so
// it lives as long as PHP's global $breadcrumb_navxt.
func current() *bcn.Trail {
	if trail != nil {
		return trail
	}
	s := frontSite
	front, posts := option("page_on_front"), option("page_for_posts")
	defaults := bcn.DefaultOpts(bcn.Settings(bcn.Int(front), bcn.Int(posts)))
	var stored *bcn.Opts
	if v, ok := hs.GetOption("bcn_options"); ok {
		stored, _ = fromHost(v).(*bcn.Opts)
	}
	trail = bcn.NewTrail(s, bcn.Load(stored, defaults, front, posts))
	return trail
}

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

// render is the block's render.php over its attributes as JSON.
func render(attrs string) hs.Value {
	t := current()
	return hs.Text(t.RenderBlock(bcn.ParseBlockAttrs(attrs), t.Opt.Bool("bpaged_display")))
}

// block is the block's render callback.
func block(args []hs.Value) (hs.Value, error) {
	return render(arg(args, 0).F3), nil
}

// tha is tha_compat(): the trail linked, filled once a request.
func tha([]hs.Value) (hs.Value, error) {
	t := current()
	t.Fill(false)
	return hs.Text(t.Display(true, false, bcn.TemplatePlain)), nil
}

// actionLinks is filter_plugin_actions(): Settings after the plugin's links.
func actionLinks(args []hs.Value) (hs.Value, error) {
	links := arg(args, 0)
	if bcn.Str(fromHost(arg(args, 1))) != pluginFile {
		return links, nil
	}
	link := `<a href="` + text("esc_url", hs.Text(text("admin_url", hs.Text("options-general.php?page="+bcn.PageSlug)))) + `">Settings</a>`
	switch got := fromHost(links).(type) {
	case *bcn.Opts:
		next := int64(0)
		for _, k := range got.Keys() {
			if n, err := strconv.ParseInt(k, 10, 64); err == nil && n >= next {
				next = n + 1
			}
		}
		got.Set(strconv.FormatInt(next, 10), link)
		return toHost(got), nil
	case []any:
		return toHost(append(got, link)), nil
	}
	return toHost([]any{link}), nil
}

// adminInit is adminKit::add_cap().
func adminInit([]hs.Value) (hs.Value, error) {
	return hs.Null(), hs.AddCap("administrator", bcn.Capability)
}

// adminSite is the settings page's request as bcn.Admin asks it.
type adminSite struct{ site }

func (a *adminSite) GetOption(name string) (any, bool) {
	v, ok := hs.GetOption(name)
	if !ok {
		return false, false
	}
	return fromHost(v), true
}

func (a *adminSite) UpdateOption(name string, v any, autoload string) bool {
	return hs.UpdateOption(name, toHost(v), autoload)
}

func (a *adminSite) AddOption(name string, v any, autoload string) bool {
	return hs.AddOption(name, toHost(v), autoload)
}

func (a *adminSite) AdminURL(path string) string { return text("admin_url", hs.Text(path)) }

func (a *adminSite) Nonce(action string) string { return hs.CreateNonce(action) }

func (a *adminSite) CheckReferer(action string) bool {
	return bcn.Truthy(get("check_admin_referer", hs.Text(action), hs.Text("_wpnonce")))
}

func (a *adminSite) Can(capability string) bool { return hs.Can(capability) }

func (a *adminSite) SettingsFields(group string) string { return hs.SettingsFields(group) }

func (a *adminSite) SanitizeText(t string) string {
	return text("sanitize_text_field", hs.Text(t))
}

func (a *adminSite) Pages() []bcn.PageItem {
	var out []bcn.PageItem
	for _, p := range hs.Posts(`{"post_type":"page","post_status":"publish","posts_per_page":-1,"orderby":"title","order":"ASC"}`) {
		out = append(out, bcn.PageItem{ID: int64(p.ID), Parent: int64(p.Parent), Title: p.Title})
	}
	return out
}

func (a *adminSite) Dismissed(uid string) bool {
	v, ok := hs.GetTransient(uid)
	return ok && bcn.Truthy(fromHost(v))
}

// admin is the plugin on its settings page's request, from its load- action.
var admin *bcn.Admin

func enqueueScripts() {
	for _, handle := range admin.Scripts {
		_ = hs.EnqueueScript(handle)
	}
	admin.Scripts = nil
}

// load runs what Breadcrumb NavXT does on init and admin_init for its page,
// then registers and enqueues its scripts and style as admin_init and
// admin_print_scripts do. A host that refuses a core handle still shows
// the page.
func load([]hs.Value) (hs.Value, error) {
	req := bcn.Request{Post: bcn.ParseOpts(hs.PostJSON()), Query: map[string]string{}}
	if q, ok := bcn.DecodeJSON(hs.GetJSON()).(*bcn.Opts); ok {
		for _, k := range q.Keys() {
			v, _ := q.Get(k)
			req.Query[k] = bcn.Str(v)
		}
	}
	a, die := bcn.NewAdmin(&adminSite{site{others: map[string]bool{}}}, req)
	if die != nil {
		title := ""
		if die.Status == 403 {
			title = "Something went wrong."
		}
		return hs.Null(), hs.WPDie(die.Message, title, uint16(die.Status))
	}
	admin = a
	_ = hs.RegisterScript("mtekk_adminkit_messages", assetDir+"mtekk_adminkit_messages.min.js", []string{"jquery"}, adminKit)
	_ = hs.RegisterScript("mtekk_adminkit_engroups", assetDir+"mtekk_adminkit_engroups.min.js", []string{"jquery"}, adminKit)
	_ = hs.RegisterScript("mtekk_adminkit_tabs", assetDir+"mtekk_adminkit_tabs.min.js", []string{"jquery-ui-tabs"}, adminKit)
	_ = hs.RegisterStyle("mtekk_adminkit_tabs", assetDir+"mtekk_adminkit_tabs.min.css", []string{}, adminKit)
	_ = hs.EnqueueStyle("mtekk_adminkit_tabs")
	_ = hs.EnqueueScript("jquery-ui-tabs")
	_ = hs.EnqueueScript("mtekk_adminkit_tabs")
	_ = hs.LocalizeScript("mtekk_adminkit_tabs", "objectL10n",
		`{"mtad_uid":"bcn_admin","mtad_import":"Import","mtad_export":"Export","mtad_reset":"Reset"}`)
	_ = hs.EnqueueScript("mtekk_adminkit_engroups")
	return hs.Null(), nil
}

func notices([]hs.Value) (hs.Value, error) {
	if admin == nil {
		return hs.Null(), nil
	}
	out := admin.Notices()
	enqueueScripts()
	return hs.Text(out), nil
}

func page([]hs.Value) (hs.Value, error) {
	if admin == nil {
		return hs.Text(""), nil
	}
	out := admin.Page()
	enqueueScripts()
	return hs.Text(out), nil
}

func activate() error {
	if err := hs.AddCap("administrator", bcn.Capability); err != nil {
		return err
	}
	bcn.Install(&adminSite{site{others: map[string]bool{}}})
	return nil
}

func uninstall() error {
	for _, name := range []string{"bcn_options", "bcn_options_bk", "bcn_version"} {
		if err := hs.DeleteOption(name); err != nil {
			return err
		}
	}
	return nil
}

// The REST routes.

type restRequest struct {
	Params map[string]any `json:"params"`
}

func params(args []hs.Value) map[string]any {
	var r restRequest
	_ = json.Unmarshal([]byte(arg(args, 0).F3), &r)
	return r.Params
}

func absint(v any) int64 {
	n := bcn.Int(v)
	if n < 0 {
		return -n
	}
	return n
}

// validPostID is validID for the post route; a user without the route
// passes, for its permission to answer as PHP's missing route.
func validPostID(args []hs.Value) (hs.Value, error) {
	if !hs.Can("edit_posts") {
		return hs.Bool(true), nil
	}
	return validID(args)
}

// validID is validate_id(): is_numeric() and above zero.
func validID(args []hs.Value) (hs.Value, error) {
	v := fromHost(arg(args, 0))
	numeric := false
	switch x := v.(type) {
	case json.Number:
		numeric = true
	case string:
		_, err := strconv.ParseFloat(x, 64)
		numeric = err == nil
	}
	return hs.Bool(numeric && absint(v) > 0), nil
}

// readable is check_post_read_permission() of the core post types, which
// are the ones show_in_rest and served.
func readable(p *hs.Post) bool {
	switch p.PostType {
	case "post", "page", "attachment":
	default:
		return false
	}
	if p.Status == "publish" || hs.Can("read_post", hs.Int(int64(p.ID))) {
		return true
	}
	if p.Status == "inherit" && p.Parent > 0 {
		if parent, ok := hs.GetPost(int64(p.Parent)); ok {
			return readable(&parent)
		}
	}
	return p.Status == "inherit"
}

// restPostAllowed is display_rest_post_permissions_check(), behind the
// route's registration for users who can edit posts.
func restPostAllowed(args []hs.Value) (hs.Value, error) {
	if !hs.Can("edit_posts") {
		return hs.RestError("rest_no_route", "No route was found matching the URL and request method.", 404), nil
	}
	p, ok := hs.GetPost(absint(params(args)["id"]))
	if !ok {
		return hs.Bool(true), nil
	}
	return hs.Bool(readable(&p)), nil
}

func jsonLD(fill func(t *bcn.Trail)) hs.Value {
	t := current()
	t.Breadcrumbs = nil
	fill(t)
	return hs.JSON(t.DisplayJSONLD(false))
}

func restPost(args []hs.Value) (hs.Value, error) {
	p := frontSite.Post(absint(params(args)["id"]))
	if p == nil {
		return hs.Null(), nil
	}
	return jsonLD(func(t *bcn.Trail) { t.FillPost(p) }), nil
}

func restTerm(args []hs.Value) (hs.Value, error) {
	ps := params(args)
	term := frontSite.Term(absint(ps["id"]), bcn.EscAttr(bcn.Str(ps["taxonomy"])))
	if term == nil {
		return hs.Null(), nil
	}
	return jsonLD(func(t *bcn.Trail) { t.FillTerm(term) }), nil
}

func restAuthor(args []hs.Value) (hs.Value, error) {
	id := absint(params(args)["id"])
	if text("get_the_author_meta", hs.Text("display_name"), hs.Int(id)) == "" {
		return hs.Null(), nil
	}
	return jsonLD(func(t *bcn.Trail) { t.FillAuthor(id) }), nil
}

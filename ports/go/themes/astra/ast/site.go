// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import (
	"errors"
	"sort"
	"strings"
)

// Version is ASTRA_THEME_VERSION.
const Version = "4.12.6"

// SettingsOption is ASTRA_THEME_SETTINGS: the option that holds the theme's settings.
const SettingsOption = "astra-settings"

// unserved is the error a host answers for a function it does not serve yet.
const unserved = "not served by this host yet"

// Hook is one of the theme's own callbacks: add_action() or add_filter().
// An action's callback answers what it prints.
type Hook struct {
	Name     string
	Filter   bool
	Priority int32
	Accepted uint32
	Fn       func(args []V) V
}

// Hooks are the theme's callbacks, in the order its files add them;
// a callback's number is its index.
var Hooks []Hook

// action is add_action() of a callback that writes through w().
func action(name string, priority int32, accepted uint32, fn func(args []V)) {
	Hooks = append(Hooks, Hook{Name: name, Priority: priority, Accepted: accepted, Fn: func(args []V) V {
		return S(capture(func() { fn(args) }))
	}})
}

// filter is add_filter().
func filter(name string, priority int32, accepted uint32, fn func(args []V) V) {
	Hooks = append(Hooks, Hook{Name: name, Filter: true, Priority: priority, Accepted: accepted, Fn: fn})
}

// own runs the theme's own callbacks of a hook in priority order, as the
// host's chain does when the theme is alone on it. Callbacks the theme adds
// only on some requests answer through their condition (see when).
func own(name string, args []V) (V, string) {
	var mine []Hook
	for _, h := range Hooks {
		if h.Name == name {
			mine = append(mine, h)
		}
	}
	sort.SliceStable(mine, func(i, j int) bool { return mine[i].Priority < mine[j].Priority })
	var out strings.Builder
	for _, h := range mine {
		given := args
		if int(h.Accepted) < len(given) {
			given = given[:h.Accepted]
		}
		v := h.Fn(append([]V(nil), given...))
		if h.Filter && len(args) > 0 {
			args[0] = v
		} else if !h.Filter {
			out.WriteString(v.String())
		}
	}
	if len(args) > 0 {
		return args[0], out.String()
	}
	return none, out.String()
}

// OwnFilter is apply_filters() over the theme's own callbacks alone.
func OwnFilter(name string, value V, args ...V) V {
	v, _ := own(name, append([]V{value}, args...))
	return v
}

// OwnAction is do_action() over the theme's own callbacks alone: what they print.
func OwnAction(name string, args ...V) string {
	_, out := own(name, args)
	return out
}

// Site is the state of one request: a fresh instance serves each.
type Site struct {
	h        Host
	err      error
	bufs     []*strings.Builder
	settings V
	read     bool
	values   map[string]V
	args     V
	// Unserved are the functions the host answered as not served, by name.
	Unserved []string
}

var site = &Site{}

// Bind makes h the host of the request.
func Bind(h Host) { site = &Site{h: h, values: map[string]V{}} }

// Err is the first error a host call answered in this request.
func Err() error { return site.err }

// Call runs callback n; its error is its own, so one failing callback
// leaves the others of the request alone.
func Call(n int, args []V) (V, error) {
	site.err = nil
	v := Hooks[n].Fn(args)
	return v, site.err
}

// fail keeps the first error; a function the host does not serve yet
// answers its zero value instead, so the page renders without it.
func (s *Site) fail(name string, err error) bool {
	if err == nil {
		return false
	}
	if strings.Contains(err.Error(), unserved) {
		s.Unserved = append(s.Unserved, name)
		return true
	}
	if s.err == nil {
		s.err = errors.New(name + ": " + err.Error())
	}
	return true
}

// w prints text, as PHP's echo, into what the current callback or template prints.
func w(parts ...string) {
	if len(site.bufs) == 0 {
		site.bufs = append(site.bufs, &strings.Builder{})
	}
	b := site.bufs[len(site.bufs)-1]
	for _, p := range parts {
		b.WriteString(p)
	}
}

// capture is ob_start() around fn: what it prints.
func capture(fn func()) string {
	b := &strings.Builder{}
	site.bufs = append(site.bufs, b)
	fn()
	site.bufs = site.bufs[:len(site.bufs)-1]
	return b.String()
}

// once is a value computed once per request, as the theme's static caches are.
func once(key string, fn func() V) V {
	if v, ok := site.values[key]; ok {
		return v
	}
	v := fn()
	site.values[key] = v
	return v
}

// The host calls a template makes; a failure is kept for Err and answers zero.

func is(name string, args ...V) bool {
	yes, err := site.h.Is(name, args...)
	site.fail(name, err)
	return yes
}

func tag(name string, args ...V) string {
	out, err := site.h.Print(name, args...)
	site.fail(name, err)
	return out
}

func get(name string, args ...V) V {
	v, err := site.h.Get(name, args...)
	if site.fail(name, err) {
		return none
	}
	return v
}

func ctx(name string, args ...V) V {
	v, err := site.h.Context(name, args...)
	if site.fail(name, err) {
		return none
	}
	return v
}

// echo prints a template tag.
func echo(name string, args ...V) { w(tag(name, args...)) }

// do is do_action(): it prints what the hook's callbacks print.
func do(hook string, args ...V) { w(site.h.Do(hook, args...)) }

// applyFilters is apply_filters().
func applyFilters(hook string, value V, args ...V) V { return site.h.Filter(hook, value, args...) }

// __ is __( $text, 'astra' ).
func __(text string) string { return site.h.Translate(text, "") }

// x is _x( $text, $context, 'astra' ).
func x(text, context string) string { return site.h.Translate(text, context) }

// n is _n( $single, $plural, $number, 'astra' ).
func n(single, plural string, number int64) string {
	return site.h.Plural(single, plural, number, "")
}

// escHTML__ is esc_html__( $text, 'astra' ); esc_attr__ is the same.
func escHTML__(text string) string { return EscHTML(__(text)) }

func option(name string) (V, bool) {
	v, ok, err := site.h.Option(name)
	site.fail("get_option", err)
	return v, ok
}

// getOption is get_option( $name, $default ).
func getOption(name string, def V) V {
	if v, ok := option(name); ok {
		return v
	}
	return def
}

// settings returns the stored astra-settings option, read once per request.
func settings() V {
	if !site.read {
		site.read = true
		site.settings, _ = option(SettingsOption)
	}
	return site.settings
}

// astraGetOption is astra_get_option( $option, $default ): the key of the
// astra-settings option, with the theme's defaults for keys not stored.
func astraGetOption(name string, def ...V) V {
	s := settings()
	if v := s.Get(name); v.K != Null {
		return v
	}
	if len(def) > 0 {
		return def[0]
	}
	// Fall back to the theme's defaults.
	if d, ok := defaults[name]; ok {
		return d
	}
	return none
}

// astraGetOptionMeta is astra_get_option_meta( $option ): the post meta
// override, "" when not set or empty.
func astraGetOptionMeta(key string) V {
	id := get("get_the_ID").Int()
	if id <= 0 {
		return S("")
	}
	v, err := site.h.Meta(id, key)
	if site.fail("get_post_meta", err) {
		return S("")
	}
	return v
}

// postMeta is get_post_meta( $id, $key, true ).
func postMeta(id int64, key string) V {
	if id <= 0 {
		return S("")
	}
	v, err := site.h.Meta(id, key)
	site.fail("get_post_meta", err)
	return v
}

// escURL is esc_url().
func escURL(u string) string { return ctx("esc_url", S(u)).String() }

// escAttr is esc_attr(): the same as esc_html() but for its filter.
func escAttr(s string) string { return EscHTML(s) }

// ksesPost is wp_kses_post().
func ksesPost(s string) string { return ctx("wp_kses_post", S(s)).String() }

// homeURL is esc_url( home_url( '/' ) ).
func homeURL() string { return escURL(get("home_url", S("/")).String()) }

// templateURI is get_template_directory_uri().
func templateURI() string {
	return once("template_uri", func() V { return get("get_template_directory_uri") }).String()
}

// arg is $args[i], null when the hook passed fewer.
func arg(a []V, i int) V {
	if i < len(a) {
		return a[i]
	}
	return none
}

// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import (
	"errors"
	"sort"
	"strings"
)

// Version is ASCENT_THEME_VERSION.
const Version = "3.9.0"

// ModsOption is where WordPress keeps the theme's mods, as get_theme_mod() reads them.
const ModsOption = "theme_mods_ascent"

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
	h      Host
	err    error
	bufs   []*strings.Builder
	mods   V
	read   bool
	values map[string]V
	args   V
	// Unserved are the functions the host answered as not served, by name.
	Unserved []string
}

var site = &Site{}

// Bind makes h the host of the request.
func Bind(h Host) { site = &Site{h: h, values: map[string]V{}} }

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

// __ is __( $text, 'ascent' ).
func __(text string) string { return site.h.Translate(text, "") }

// x is _x( $text, $context, 'ascent' ).
func x(text, context string) string { return site.h.Translate(text, context) }

// escHTML__ is esc_html__( $text, 'ascent' ); esc_attr__ is the same.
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

// opt is ascent_get_options( $id, $default ): the key of the theme mod
// ascent_theme_options, read from the stored mods (the customizer's
// defaults apply only in the customizer, so a site without them reads $default).
func opt(id string, def V) V {
	if !site.read {
		site.read = true
		mods, _ := option(ModsOption)
		site.mods = mods.Get("ascent_theme_options")
	}
	if v := site.mods.Get(id); v.K != Null {
		return v
	}
	return def
}

// on is ascent_get_options( $id ) as a condition.
func on(id string) bool { return Truthy(opt(id, B(false))) }

// text is ascent_get_options( $id ) as text.
func text(id string) string { return opt(id, B(false)).String() }

// themeURI is ASCENT_THEME_URI: trailingslashit( esc_url( get_template_directory_uri() ) ).
func themeURI() string {
	return once("theme_uri", func() V {
		return S(strings.TrimRight(escURL(get("get_template_directory_uri").String()), "/\\") + "/")
	}).String()
}

// escURL is esc_url().
func escURL(u string) string { return ctx("esc_url", S(u)).String() }

// escAttr is esc_attr(): the same as esc_html() but for its filter.
func escAttr(s string) string { return EscHTML(s) }

// homeURL is esc_url( home_url( '/' ) ).
func homeURL() string { return escURL(get("home_url", S("/")).String()) }

// ksesPost is wp_kses_post().
func ksesPost(s string) string { return ctx("wp_kses_post", S(s)).String() }

// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import "strings"

// Host is what the plugin asks of WordPress. The component answers it
// through the SDK; go test answers it from the values PHP recorded.
type Host interface {
	// Call answers a WordPress function or conditional tag by its name, with
	// PHP's arguments; "server" is a $_SERVER entry and "get" all of $_GET.
	Call(name string, args ...Value) Value
	// Filter applies the other extensions' callbacks on a hook the plugin
	// fires.
	Filter(hook string, v Value, args ...Value) Value
	// Action runs the other extensions' callbacks and answers what they print.
	Action(hook string, args ...Value) string
}

// Version is the plugin's version, HT_CTC_VERSION.
const Version = "4.49"

// Plugin is Click to Chat in one request.
type Plugin struct {
	H Host
	// cache holds the options read in this request, as WordPress's cache does.
	cache map[string]Value
}

// New is the plugin for one request.
func New(h Host) *Plugin { return &Plugin{H: h, cache: map[string]Value{}} }

// option is get_option( $name ): Null where WordPress answers false.
func (p *Plugin) option(name string) Value {
	if v, ok := p.cache[name]; ok {
		return v
	}
	v := p.H.Call("get_option", Str(name))
	if v.K == Bool && !v.B {
		v = Value{}
	}
	p.cache[name] = v
	return v
}

// stored is get_option( $name ) as an array, nil for one that is not.
func (p *Plugin) stored(name string) *Array {
	if v := p.option(name); v.K == Arr {
		return v.A
	}
	return nil
}

// Option is HT_CTC_Utils::get_option(): the stored value, or a settings
// group's defaults when nothing is stored, an empty array for none.
func (p *Plugin) Option(name string) Value {
	if v := p.option(name); v.K != Null {
		return v
	}
	if n := schema(name); n != nil {
		if d := defaultsOf(n); d.K == Arr {
			return d
		}
		return ArrV(NewArray())
	}
	return Value{K: Bool}
}

func (p *Plugin) is(tag string) bool { return p.H.Call(tag).Truthy() }

// text is a call's answer as a string.
func (p *Plugin) text(name string, args ...string) string {
	in := make([]Value, len(args))
	for i, a := range args {
		in[i] = Str(a)
	}
	return p.H.Call(name, in...).String()
}

// blogName is HT_CTC_BLOG_NAME, get_bloginfo( 'name' ).
func (p *Plugin) blogName() string { return p.text("get_bloginfo", "name") }

// IsMobile is HT_CTC_IsMobile::is_mobile(), wp_is_mobile() of the request.
func (p *Plugin) IsMobile() bool {
	mobile := IsMobile(p.text("server", "HTTP_SEC_CH_UA_MOBILE"), p.text("server", "HTTP_USER_AGENT"))
	return p.H.Filter("wp_is_mobile", Value{K: Bool, B: mobile}).Truthy()
}

// IsMobile is wp_is_mobile() before its filter: the client hint where the
// browser sends one, else the user agent's words for a mobile device.
func IsMobile(hint, agent string) bool {
	if hint != "" {
		return hint == "?1"
	}
	for _, word := range []string{"Mobile", "Android", "Silk/", "Kindle", "BlackBerry", "Opera Mini", "Opera Mobi"} {
		if strings.Contains(agent, word) {
			return true
		}
	}
	return false
}

// get is $a[$key] as a string, "" when it is not set.
func get(a *Array, key string) string {
	v, _ := a.Get(key)
	return v.String()
}

// attr is isset( $a[$key] ) ? esc_attr( $a[$key] ) : $def.
func attr(a *Array, key, def string) string {
	if a.Isset(key) {
		return EscAttr(get(a, key))
	}
	return def
}

// castArray is (array) of an array, nil for anything else.
func castArray(v Value) *Array {
	if v.K == Arr {
		return v.A
	}
	return nil
}

// Enabled is whether the other settings turn a feature on (enable_group,
// enable_share), which decides whether HT_CTC_Main loads it.
func (p *Plugin) Enabled(key string) bool { return p.stored("ht_ctc_othersettings").Isset(key) }

// LoadHook is the action HT_CTC_Chat::hooks() adds the chat to.
func (p *Plugin) LoadHook() string {
	hook := attr(p.stored("ht_ctc_othersettings"), "chat_load_hook", "wp_footer")
	return p.H.Filter("ht_ctc_chat_load_position", Str(hook)).String()
}

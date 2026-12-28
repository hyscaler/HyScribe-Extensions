// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"strings"
	"testing"
)

// optionsHost answers get_option from a map and nothing else.
type optionsHost map[string]Value

func (h optionsHost) Call(name string, args ...Value) Value {
	if name == "get_option" {
		if v, ok := h[args[0].String()]; ok {
			return v
		}
		if len(args) > 1 {
			return args[1]
		}
	}
	if name == "wp_kses" {
		return Str("kses(" + args[0].String() + "," + args[1].String() + ")")
	}
	return Value{K: Bool}
}

func (optionsHost) Filter(_ string, v Value, _ ...Value) Value { return v }
func (optionsHost) Action(string, ...Value) string             { return "" }

func arr(t *testing.T, s string) Value {
	t.Helper()
	v, ok := DecodeJSON(s, true)
	if !ok {
		t.Fatalf("bad JSON %s", s)
	}
	return v
}

func TestUninstall(t *testing.T) {
	if names := New(optionsHost{}).Uninstall(); names != nil {
		t.Errorf("deletes %v without the setting", names)
	}
	p := New(optionsHost{"ht_ctc_othersettings": arr(t, `{"delete_options":"1"}`)})
	names := p.Uninstall()
	for _, want := range []string{"ht_ctc_chat_options", "ht_ctc_othersettings", "ht_ctc_plugin_details", "ccw_options", "ht_ctc_greetings_2"} {
		if !strings.Contains(" "+strings.Join(names, " ")+" ", " "+want+" ") {
			t.Errorf("%s is not deleted", want)
		}
	}
}

func TestEnabled(t *testing.T) {
	p := New(optionsHost{"ht_ctc_othersettings": arr(t, `{"enable_group":"1","enable_share":""}`)})
	if !p.Enabled("enable_group") || !p.Enabled("enable_share") || p.Enabled("enable_other") {
		t.Error("Enabled is isset() of the stored settings")
	}
	if New(optionsHost{}).Enabled("enable_group") {
		t.Error("enabled with nothing stored")
	}
}

func TestLegacyName(t *testing.T) {
	migrated := arr(t, `{"auto_migrated":"1"}`)
	for _, c := range []struct {
		h    optionsHost
		want string
	}{
		{optionsHost{}, ""},
		{optionsHost{"ht_ctc_switch": migrated}, "chat"},
		{optionsHost{"ht_ctc_switch": migrated, "ccw_options": arr(t, `{"shortcode":"wa <chat>!"}`)}, "wachat"},
		{optionsHost{"ht_ctc_switch": migrated, "ccw_options": arr(t, `{"shortcode":"!!"}`)}, "chat"},
		{optionsHost{"ht_ctc_switch": migrated, "ccw_options": arr(t, `{"shortcode":"ht-ctc-chat"}`)}, ""},
	} {
		if got := New(c.h).LegacyName(); got != c.want {
			t.Errorf("LegacyName() = %q, want %q", got, c.want)
		}
	}
}

func TestFieldsVariants(t *testing.T) {
	plain, ok := New(optionsHost{}).Fields("general-settings")
	if !ok || !strings.HasPrefix(plain, "[") {
		t.Fatal("no general settings fields")
	}
	noIntl, _ := New(optionsHost{"ht_ctc_othersettings": arr(t, `{"no-intl":"1"}`)}).Fields("general-settings")
	if noIntl == plain {
		t.Error("the no-intl variant is the same")
	}
	warn := optionsHost{"ht_ctc_greetings_options": arr(t, `{"greetings_template":"greetings-1"}`),
		"ht_ctc_greetings_settings": arr(t, `{"g_init":"default"}`)}
	a, _ := New(optionsHost{}).Fields("advanced-settings")
	b, _ := New(warn).Fields("advanced-settings")
	if a == b {
		t.Error("the warning variant is the same")
	}
	warn["ht_ctc_greetings_options"] = arr(t, `{"greetings_template":"no"}`)
	if c, _ := New(warn).Fields("advanced-settings"); c != a {
		t.Error("no greetings gave the warning")
	}
	for _, g := range []string{"pro-features", "nope", ""} {
		if _, ok := New(optionsHost{}).Fields(g); ok {
			t.Errorf("fields for %q", g)
		}
	}
}

func TestPhoneStrings(t *testing.T) {
	if v := phoneStrings(""); v.K != Arr || v.A.Len() != 0 {
		t.Error("strings for English")
	}
	if v := phoneStrings("xx-nope"); v.K != Arr || v.A.Len() != 0 {
		t.Error("strings for an unknown locale")
	}
	if v := phoneStrings("de"); v.K != Arr || v.A.Len() == 0 {
		t.Error("no German strings")
	}
}

func TestAdminData(t *testing.T) {
	if got := AdminData(Str("<a>")); got != `var ht_ctc_admin_var = "\u003Ca\u003E";` {
		t.Errorf("AdminData = %s", got)
	}
	if got := AdminData(Str("\xff")); got != "var ht_ctc_admin_var = {};" {
		t.Errorf("AdminData of invalid UTF-8 = %s", got)
	}
}

func TestKsesData(t *testing.T) {
	p := New(optionsHost{})
	if got := p.ksesData("data-a='b' "); got != "data-a='b' " {
		t.Errorf("plain attributes changed: %s", got)
	}
	if got := p.ksesData("<b>&"); got != "kses(<b>&,data)" {
		t.Errorf("markup not through wp_kses_data: %s", got)
	}
}

func TestArrayAndTruthy(t *testing.T) {
	a := arr(t, `{"a":1,"b":2,"c":3}`).A
	a.Delete("b")
	a.Delete("nope")
	if got, _ := EncodeJSON(ArrV(a)); got != `{"a":1,"c":3}` {
		t.Errorf("after Delete: %s", got)
	}
	for _, c := range []struct {
		v    Value
		want bool
	}{
		{Value{}, false}, {Value{K: Bool, B: true}, true}, {IntV(0), false}, {IntV(-1), true},
		{Value{K: Float, F: 0}, false}, {Value{K: Float, F: 0.5}, true}, {Str(""), false}, {Str("0"), false},
		{Str("0.0"), true}, {Str(" "), true}, {ArrV(NewArray()), false}, {arr(t, `[0]`), true},
	} {
		if got := c.v.Truthy(); got != c.want {
			t.Errorf("Truthy(%#v) = %v", c.v, got)
		}
	}
}

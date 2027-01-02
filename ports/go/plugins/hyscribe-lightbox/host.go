// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"hyscribe-lightbox/hs"
	"hyscribe-lightbox/lbx"
)

// options is get_option() over the host, each value as PHP holds it.
func options(name string) (lbx.Value, bool) {
	v, ok := hs.GetOption(name)
	if !ok {
		return lbx.Value{}, false
	}
	return fromHost(v), true
}

// filters runs the plugin's own hooks over the other extensions'
// callbacks.
type filters struct{}

func (filters) Filter(hook string, v lbx.Value, mine func(lbx.Value) lbx.Value) lbx.Value {
	var own func(hs.Value) hs.Value
	if mine != nil {
		own = func(x hs.Value) hs.Value { return toHost(mine(fromHost(x))) }
	}
	return fromHost(hs.ApplyFilters(hook, toHost(v), own))
}

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

// text is a host function's answer as text, "" where it has none.
func text(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v).String()
}

// fromHost is a host value as package lbx reads it.
func fromHost(v hs.Value) lbx.Value {
	switch v.F0 {
	case hs.KindBool:
		return lbx.Value{K: lbx.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return lbx.IntV(v.F1)
	case hs.KindFloat:
		return lbx.Value{K: lbx.Float, F: v.F2}
	case hs.KindText:
		return lbx.Str(v.F3)
	case hs.KindJSON:
		x, _ := lbx.DecodeJSON(v.F3, true)
		return x
	}
	return lbx.Value{}
}

// toHost is a value of package lbx as the host takes it.
func toHost(v lbx.Value) hs.Value {
	switch v.K {
	case lbx.Bool:
		return hs.Bool(v.B)
	case lbx.Int:
		return hs.Int(v.I)
	case lbx.Float:
		return hs.Float(v.F)
	case lbx.String:
		return hs.Text(v.S)
	case lbx.Arr:
		if s, ok := lbx.EncodeJSON(v); ok {
			return hs.JSON(s)
		}
		return hs.JSON("[]")
	}
	return hs.Null()
}

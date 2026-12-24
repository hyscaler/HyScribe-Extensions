// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Taxonomy Switcher: drop-in port of Taxonomy Switcher 1.1.1
// (https://wordpress.org/plugins/taxonomy-switcher/) by WebDevStudios (https://webdevstudios.com).
//
// Ported by Dushmanta (https://dush.in/).
//
// Tools > Taxonomy Switcher moves terms from one taxonomy to another: every
// term of the "from" taxonomy, or only the term IDs given, or only the
// descendants of a parent term (whose direct children then become top
// level, since the parent stays behind). Menu items that link to a moved
// term follow it.
//
// PHP sends the form back to the page with GET. HyScribe serves an
// extension's admin page only when asked with `page` alone, so here the
// page's script sends the form to the plugin's REST route, with the user's
// REST nonce, and shows the notice the route answers. The route checks
// `manage_options` before it runs.
package main

import (
	"hyscribe-taxonomy-switcher/hs"
	"hyscribe-taxonomy-switcher/switcher"
)

// The callbacks' numbers, the same in every instance.
const (
	cbPage uint32 = iota
	cbSwitch
	cbCanManage
)

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbPage:      page,
			cbSwitch:    switchTerms,
			cbCanManage: func([]hs.Value) (hs.Value, error) { return hs.Bool(hs.Can("manage_options")), nil },
		},
	})
}

func main() {}

func register() error {
	if err := hs.AddManagementPage("Taxonomy Switcher", "Taxonomy Switcher", "manage_options",
		switcher.PageSlug, cbPage); err != nil {
		return err
	}
	return hs.RegisterRoute(switcher.Namespace, switcher.Route, []string{"POST"}, cbSwitch, cbCanManage,
		`{"from_tax":{"type":"string","required":true},"to_tax":{"type":"string","required":true},`+
			`"terms":{"type":"string"},"parent":{"type":"string"}}`)
}

// page is Tools > Taxonomy Switcher.
func page([]hs.Value) (hs.Value, error) {
	list, err := switcher.Taxonomies(hs.Site{})
	if err != nil {
		return hs.Null(), err
	}
	url, err := hs.RestURL(switcher.Namespace + switcher.Route)
	if err != nil {
		return hs.Null(), err
	}
	return hs.Text(switcher.Page(list, url, hs.CreateNonce("wp_rest"))), nil
}

// switchTerms is the REST route the page's form is sent to: it runs the
// switch and answers the notice to show.
func switchTerms(args []hs.Value) (hs.Value, error) {
	request := ""
	if len(args) > 0 {
		request = args[0].F3
	}
	r := switcher.ReadRequest(switcher.Params(request))
	outcome, err := switcher.Switch(hs.Site{}, r)
	if err != nil {
		return hs.Null(), err
	}
	return hs.Response(200, `{"result":`+switcher.JSONString(outcome.Result)+
		`,"notice":`+switcher.JSONString(switcher.NoticeFor(r, outcome))+`}`), nil
}

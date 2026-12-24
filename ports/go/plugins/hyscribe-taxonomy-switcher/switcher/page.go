// SPDX-License-Identifier: AGPL-3.0-or-later

package switcher

import (
	"strconv"
	"strings"
)

// Notices are the notices for a result the page was sent back with.
func Notices(q Query) string {
	lines, class := noticeLines(q)
	if lines == nil {
		return ""
	}
	var body strings.Builder
	for _, l := range lines {
		body.WriteString("<p>" + EscHTML(l) + "</p>")
	}
	return `<div id="message" class="` + class + ` notice is-dismissible">` + body.String() + "</div>"
}

func options(list []string, current string) string {
	var b strings.Builder
	for _, name := range list {
		selected := ""
		if name == current {
			selected = " selected='selected'"
		}
		name = EscAttr(name)
		b.WriteString(`<option value="` + name + `"` + selected + `>` + name + "</option>")
	}
	return b.String()
}

// noticeLines are the notices' lines, as PHP's Taxonomy_Switcher words
// them, and the notice's class; nil for no notice.
func noticeLines(q Query) ([]string, string) {
	from, to := q["from_tax"], q["to_tax"]
	class := "error"
	var lines []string
	switch q["ts_result"] {
	case "switched":
		count, _ := strconv.ParseUint(q["count"], 10, 64)
		terms := strconv.FormatUint(count, 10) + " terms"
		if count == 1 {
			terms = "1 term"
		}
		lines = append(lines, "Switching "+terms+" with the taxonomy '"+from+"' to the taxonomy '"+to+"'")
		if parent, only := q["parent_id"], q["terms"]; parent != "" && parent != "0" {
			lines = append(lines, "Limiting the switch by the parent term_id of "+parent)
		} else if only != "" {
			lines = append(lines, "Limiting the switch to these terms: "+strings.ReplaceAll(only, ",", ", "))
		}
		lines = append(lines, "Taxonomies switched for "+terms+"!")
		class = "updated"
	case "none":
		lines = []string{`No terms to be switched. Check if the term exists in your "from" taxonomy.`}
	case "invalid":
		lines = []string{q["message"]}
	case "failed":
		lines = []string{"The database refused the switch."}
	default:
		return nil, ""
	}
	return lines, class
}

// NoticeFor is the notice for what a switch asked by r did.
func NoticeFor(r Request, o Outcome) string { return Notices(noticeQuery(r, o)) }

// NoticeLines are the lines of NoticeFor.
func NoticeLines(r Request, o Outcome) []string {
	lines, _ := noticeLines(noticeQuery(r, o))
	return lines
}

func noticeQuery(r Request, o Outcome) Query {
	q := Query{"ts_result": o.Result, "from_tax": r.From, "to_tax": r.To, "parent_id": strconv.FormatUint(o.Parent, 10)}
	switch o.Result {
	case "switched":
		q["count"] = strconv.Itoa(o.Count)
	case "invalid":
		q["message"] = o.Message
	}
	if len(r.Terms) > 0 {
		list := make([]string, len(r.Terms))
		for i, id := range r.Terms {
			list[i] = strconv.FormatUint(id, 10)
		}
		q["terms"] = strings.Join(list, ",")
	}
	return q
}

// script sends the form to the REST route with the user's REST nonce, as
// the block editor sends its requests, and shows the notice it answers.
const script = `<script>
(function () {
	var form = document.getElementById('taxonomy-switcher-form');
	var notices = document.getElementById('taxonomy-switcher-notices');
	var button = document.getElementById('submit');
	form.addEventListener('submit', function (event) {
		event.preventDefault();
		var body = {};
		new FormData(form).forEach(function (value, key) { body[key] = value; });
		button.disabled = true;
		fetch(TS_URL, {
			method: 'POST',
			credentials: 'same-origin',
			headers: { 'Content-Type': 'application/json', 'X-WP-Nonce': TS_NONCE },
			body: JSON.stringify(body)
		}).then(function (response) {
			return response.json().then(function (data) {
				notices.innerHTML = data && data.notice ? data.notice :
					'<div class="error notice"><p>' + String(response.status) + ' ' +
					String((data && data.message) || response.statusText).replace(/[&<>"']/g, '') + '</p></div>';
			});
		}).catch(function () {
			notices.innerHTML = '<div class="error notice"><p>The switch could not be sent.</p></div>';
		}).then(function () { button.disabled = false; });
	});
})();
</script>`

// Page is Tools > Taxonomy Switcher: the form with the taxonomies offered,
// sent by its script to restURL with nonce, the user's REST nonce.
func Page(list []string, restURL, nonce string) string {
	js := strings.NewReplacer("TS_URL", JSString(restURL), "TS_NONCE", JSString(nonce)).Replace(script)
	return `<div id="wds-taxonomy-switcher" class="wrap ` + PageSlug + `"><h2>Taxonomy Switcher</h2>` +
		`<div id="taxonomy-switcher-notices"></div>` +
		`<noscript><div class="error notice"><p>Taxonomy Switcher needs JavaScript.</p></div></noscript>` +
		`<form method="post" id="taxonomy-switcher-form">` +
		`<table class="form-table"><tbody>` +
		`<tr><th scope="row"><label for="from_tax">Taxonomy to switch from:</label></th>` +
		`<td><select name="from_tax" id="from_tax">` + options(list, "") + `</select></td></tr>` +
		`<tr><th scope="row"><label for="to_tax">Taxonomy to switch to:</label></th>` +
		`<td><select name="to_tax" id="to_tax">` + options(list, "") + `</select></td></tr>` +
		`<tr><th scope="row"><label for="taxonomy-switcher-terms">Comma separated list of term ids to switch</label></th>` +
		`<td><input placeholder="1,2,13" class="regular-text" type="text" id="taxonomy-switcher-terms" name="terms" value="" /></td></tr>` +
		`<tr><th scope="row"><label for="taxonomy-switcher-parent">Limit taxonomy switch for child terms of a specific parent. Use term ID or slug.</label></th>` +
		`<td><input class="regular-text" type="text" id="taxonomy-switcher-parent" name="parent" value="" placeholder="Parent term ID or slug" /></td></tr>` +
		`</tbody></table>` +
		`<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Switch Taxonomies" /></p>` +
		`</form></div>` + js
}

// JSString is a JavaScript string literal safe inside a `<script>` element.
func JSString(text string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range text {
		if c < 0x20 || strings.ContainsRune("\"\\<>&'\u2028\u2029", c) {
			h := strconv.FormatInt(int64(c), 16)
			b.WriteString(`\u` + strings.Repeat("0", max(0, 4-len(h))) + h)
		} else {
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// JSONString is text as a JSON string: JSString's escaping, which JSON reads.
func JSONString(text string) string { return JSString(text) }

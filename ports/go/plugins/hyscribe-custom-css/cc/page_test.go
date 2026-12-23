// SPDX-License-Identifier: AGPL-3.0-or-later

package cc

import (
	"strings"
	"testing"
)

func TestRenderPageFields(t *testing.T) {
	html := RenderPage("body { color: red; }", "", "")
	for _, want := range []string{
		"Simple Custom CSS",
		`name="sccss_content"`,
		"Update Custom CSS",
		"body { color: red; }",
		"sccss-form",
		"templateside",
		"override the default CSS",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestRenderPageSavedNotice(t *testing.T) {
	html := RenderPage("", "saved", "")
	if !strings.Contains(html, "Custom CSS updated successfully.") {
		t.Error("missing saved notice")
	}
}

func TestRenderPageNoSavedNotice(t *testing.T) {
	html := RenderPage("", "", "")
	if strings.Contains(html, "Custom CSS updated successfully.") {
		t.Error("unexpected saved notice")
	}
}

func TestRenderPageDefaultContent(t *testing.T) {
	html := RenderPage("", "", "")
	if !strings.Contains(html, "Enter Your Custom CSS Here") {
		t.Error("missing default placeholder")
	}
}

func TestRenderPageEscapesContent(t *testing.T) {
	html := RenderPage(`<script>alert("xss")</script>`, "", "")
	if strings.Contains(html, "<script>") {
		t.Error("content should be escaped")
	}
}

func TestRenderPageNonce(t *testing.T) {
	html := RenderPage("", "", `<input type="hidden" name="_wpnonce" value="abc123" />`)
	if !strings.Contains(html, "abc123") {
		t.Error("missing nonce field")
	}
}

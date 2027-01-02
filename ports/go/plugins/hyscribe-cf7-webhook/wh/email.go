// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"regexp"
	"strings"
)

// PHP's FILTER_VALIDATE_EMAIL pattern, its lookaheads checked apart, as RE2
// has none.
var (
	localRE   = regexp.MustCompile(`^(?i:(?:[\x21\x23-\x27\x2A\x2B\x2D\x2F-\x39\x3D\x3F\x5E-\x7E]+|"(?:[\x01-\x08\x0B\x0C\x0E-\x1F\x21\x23-\x5B\x5D-\x7F]|\\[\x00-\x7F])*")(?:\.(?:[\x21\x23-\x27\x2A\x2B\x2D\x2F-\x39\x3D\x3F\x5E-\x7E]+|"(?:[\x01-\x08\x0B\x0C\x0E-\x1F\x21\x23-\x5B\x5D-\x7F]|\\[\x00-\x7F])*"))*)$`)
	hostRE    = regexp.MustCompile(`^(?i:(?:(?:xn--)?[a-z0-9]+(?:-+[a-z0-9]+)*\.)+(?:[a-z][a-z0-9]*|xn--[a-z0-9]+)(?:-+[a-z0-9]+)*)$`)
	full6RE   = regexp.MustCompile(`^(?i:[a-f0-9]{1,4}(?::[a-f0-9]{1,4}){7})$`)
	short6RE  = regexp.MustCompile(`^(?i:(?:[a-f0-9]{1,4}(?::[a-f0-9]{1,4}){0,5})?::(?:[a-f0-9]{1,4}(?::[a-f0-9]{1,4}){0,5})?)$`)
	v4RE      = regexp.MustCompile(`^(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])(?:\.(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])){3}$`)
	full4RE   = regexp.MustCompile(`^(?i:[a-f0-9]{1,4}(?::[a-f0-9]{1,4}){5}:)(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])(?:\.(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])){3}$`)
	short4RE  = regexp.MustCompile(`^(?i:(?:[a-f0-9]{1,4}(?::[a-f0-9]{1,4}){0,3})?::(?:[a-f0-9]{1,4}(?::[a-f0-9]{1,4}){0,3}:)?)(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])(?:\.(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])){3}$`)
	hexEndRE  = regexp.MustCompile(`(?i)[a-f0-9][:\]]`)
	hexColRE  = regexp.MustCompile(`(?i)[a-f0-9]:`)
	nonDotsRE = regexp.MustCompile(`[^.\n]{64,}`)
)

// ValidEmail is filter_var( $email, FILTER_VALIDATE_EMAIL ) !== false.
func ValidEmail(email string) bool {
	at := strings.LastIndexByte(email, '@')
	if len(email) > 320 || at < 0 || units(email, 255, false) || units(email, 65, true) {
		return false
	}
	local, domain := email[:at], email[at+1:]
	if !localRE.MatchString(local) {
		return false
	}
	if inner, ok := strings.CutPrefix(domain, "["); ok {
		inner, ok = strings.CutSuffix(inner, "]")
		return ok && literal(inner)
	}
	return hostRE.MatchString(domain) && !nonDotsRE.MatchString(domain)
}

// literal is a domain literal's inside: IPv6, IPv4 or IPv6 ending in IPv4.
func literal(s string) bool {
	if v4RE.MatchString(s) {
		return true
	}
	if len(s) < 5 || !strings.EqualFold(s[:5], "IPv6:") {
		return false
	}
	rest := s[5:]
	if full6RE.MatchString(rest) {
		return true
	}
	if short6RE.MatchString(rest) && len(hexEndRE.FindAllString(rest+"]", -1)) < 7 {
		return true
	}
	return full4RE.MatchString(rest) || short4RE.MatchString(rest) && len(hexColRE.FindAllString(rest, -1)) < 5
}

// units is the pattern's leading lookahead: at least n optionally quoted
// characters, then an @ when atSign.
func units(s string, n int, atSign bool) bool {
	best := make([]int, len(s)+1)
	for i := range best {
		best[i] = -1
	}
	best[0] = 0
	for i := 0; i <= len(s); i++ {
		if best[i] < 0 {
			continue
		}
		if best[i] >= n && (!atSign || i < len(s) && s[i] == '@') {
			return true
		}
		for _, j := range quotes(s, i) {
			for _, k := range core(s, j) {
				for _, end := range quotes(s, k) {
					best[end] = max(best[end], best[i]+1)
				}
			}
		}
	}
	return false
}

func quotes(s string, i int) []int {
	if i < len(s) && s[i] == '"' {
		return []int{i, i + 1}
	}
	return []int{i}
}

func core(s string, i int) []int {
	switch {
	case i >= len(s) || s[i] == '"':
		return nil
	case s[i] == '\\':
		if i+1 < len(s) && s[i+1] <= 0x7E {
			return []int{i + 2}
		}
		return nil
	}
	return []int{i + 1}
}

// Package simpleanalytics renders the Simple Analytics script for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same simple_analytics group as the PHP package.
// [Render] returns the HTML for your layout, [Script] renders given settings.
package simpleanalytics

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the simple_analytics settings group.
type Settings struct {
	// Enabled loads the Simple Analytics script.
	Enabled bool `json:"enabled"`
	// Hostname is an optional hostname to report the visits under (data-hostname).
	Hostname *string `json:"hostname"`
}

// Group is the settings group, the same as the PHP package's.
func (Settings) Group() string { return "simple_analytics" }

// HasValidHostname reports whether Hostname is letters, digits, dots and dashes, ending in a 2+
// letter TLD.
func (s Settings) HasValidHostname() bool {
	host := deref(s.Hostname)
	dot := strings.LastIndexByte(host, '.')
	if dot <= 0 {
		return false
	}
	name, tld := host[:dot], host[dot+1:]
	return strings.Trim(name, alnum+".-") == "" && len(tld) >= 2 && strings.Trim(tld, letters) == ""
}

const (
	letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	alnum   = letters + "0123456789"
)

// Script returns the Simple Analytics <script>, or "" when disabled.
// nonce is the CSP nonce, "" for none.
func Script(s Settings, nonce string) template.HTML {
	if !s.Enabled {
		return ""
	}
	hostname := ""
	if s.HasValidHostname() {
		hostname = ` data-hostname="` + e(*s.Hostname) + `"`
	}
	return template.HTML(fmt.Sprintf(`<script%s async src="https://scripts.simpleanalyticscdn.com/latest.js"%s></script>`, nonceAttribute(nonce), hostname))
}

// Noscript returns the <noscript> pixel, or "" when disabled. Leave it out when a cookie banner
// holds the script until consent.
func Noscript(s Settings) template.HTML {
	if !s.Enabled {
		return ""
	}
	return `<noscript><img src="https://queue.simpleanalyticscdn.com/noscript.gif" alt="" referrerpolicy="no-referrer-when-downgrade"></noscript>`
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce], set by
// e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes, like Blade's {{ }}.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

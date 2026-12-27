package amazon

import (
	"fmt"
	"sort"
	"strings"
)

// Site describes an Amazon marketplace that has an Amazon Photos presence.
type Site struct {
	// Key is the marketplace domain suffix, for example "com" or "co.uk".
	Key string `json:"key"`
	// Label is shown in the web interface.
	Label string `json:"label"`
	// CookieSuffix is used in regional cookie names such as "ubid-acbuk".
	CookieSuffix string `json:"-"`
}

// Domain returns the amazon.<domain> suffix for the marketplace.
func (s Site) Domain() string { return s.Key }

// Host returns the marketplace host name, for example "amazon.co.uk".
func (s Site) Host() string { return "amazon." + s.Key }

var sites = []Site{
	{Key: "com", Label: "United States", CookieSuffix: "main"},
	{Key: "ca", Label: "Canada", CookieSuffix: "ca"},
	{Key: "co.uk", Label: "United Kingdom", CookieSuffix: "uk"},
	{Key: "de", Label: "Germany", CookieSuffix: "de"},
	{Key: "fr", Label: "France", CookieSuffix: "fr"},
	{Key: "it", Label: "Italy", CookieSuffix: "it"},
	{Key: "es", Label: "Spain", CookieSuffix: "es"},
	{Key: "co.jp", Label: "Japan", CookieSuffix: "jp"},
	{Key: "com.au", Label: "Australia", CookieSuffix: "au"},
}

// Sites returns the supported marketplaces in display order.
func Sites() []Site {
	out := make([]Site, len(sites))
	copy(out, sites)
	return out
}

// SiteByKey looks up a marketplace by its domain suffix.
func SiteByKey(key string) (Site, bool) {
	key = strings.Trim(strings.ToLower(strings.TrimSpace(key)), ".")
	for _, s := range sites {
		if s.Key == key {
			return s, true
		}
	}
	return Site{}, false
}

func (s Site) atCookie() string   { return "at-" + s.cookieTag() }
func (s Site) ubidCookie() string { return "ubid-" + s.cookieTag() }

func (s Site) cookieTag() string {
	if s.CookieSuffix == "main" {
		return "main"
	}
	return "acb" + s.CookieSuffix
}

// DescribeCookies returns a human-readable list of the cookies required for a site.
func (s Site) DescribeCookies() string {
	return fmt.Sprintf("session-id, %s and %s", s.ubidCookie(), s.atCookie())
}

// CookieHeader renders cookies as a deterministic Cookie request header.
func CookieHeader(cookies map[string]string) string {
	keys := make([]string, 0, len(cookies))
	for k := range cookies {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+cookies[k])
	}
	return strings.Join(parts, "; ")
}

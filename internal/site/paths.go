package site

import (
	"net/url"
	"strings"
)

// Document IDs are opaque, case-sensitive identifiers, not editorial slugs.
func documentURL(id string, markdown bool) string {
	path := "/" + url.PathEscape(id)
	if markdown {
		return path + ".md"
	}
	return path + "/"
}

func (r *Renderer) pageIdentity(path string) (locale, key string, prefixed bool) {
	first, rest := splitLocale(path)
	if code := strings.ToLower(first); r.ValidLocale(code) {
		return code, rest, true
	}
	return "en", path, false
}

func authPage(key string) bool {
	return key == "/auth/device" || key == "/oauth/authorize"
}

// Localize only FastMD return pages; OAuth values and external addresses stay intact.
func (r *Renderer) LocalizeReturn(locale, value string) string {
	u, err := url.Parse(value)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
		return value
	}
	_, key, _ := r.pageIdentity(u.Path)
	key = strings.TrimRight(key, "/")
	if authPage(key) || key == "/dashboard" || key == "/dashboard/account" || key == "/dashboard/connections" {
		u.Path = URL(locale, key)
		query := u.Query()
		query.Del("lang")
		u.RawQuery = query.Encode()
	}
	return u.String()
}

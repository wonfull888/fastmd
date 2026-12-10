package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	fastmd "github.com/wonfull888/fastmd"
	"github.com/wonfull888/fastmd/internal/app"
	"github.com/wonfull888/fastmd/internal/site"
	"github.com/wonfull888/fastmd/internal/store"
	"golang.org/x/net/html"
)

var seoLocales = []string{"en", "es", "pt", "de", "fr", "ja", "ko", "zh-tw", "it", "id"}

const seoOrigin = "https://fastmd.test"
const seoDocumentID = "AbC9xY2Z"
const seoOriginal = "# Original 文档\n\nUser content is not translated by changing the interface.\n"

func seoPrefix(locale string) string {
	if locale == "en" {
		return ""
	}
	return "/" + locale
}

func seoFixture(t *testing.T) (*store.Store, func(string, string, string, int) *httptest.ResponseRecorder) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "seo.db")
	db, err := store.New(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sqlite, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlite.Exec("INSERT INTO documents(id,content,token_hash,created_at) VALUES(?,?,?,?)", seoDocumentID, seoOriginal, store.HashToken("seo-fixture"), time.Now().Unix())
	sqlite.Close()
	if err != nil {
		t.Fatal(err)
	}
	e, err := newServerWithOptions(db, app.Options{PublicURL: seoOrigin})
	if err != nil {
		t.Fatal(err)
	}
	e.Logger.SetOutput(io.Discard)
	return db, func(path, accept, cookie string, client int) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.Host = "fastmd.test"
		req.Header.Set("Accept", accept)
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		// Each language represents a separate test client; the production rate
		// limit remains enabled and its dedicated regression is unchanged.
		req.RemoteAddr = fmt.Sprintf("192.0.2.%d:12345", client+1)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}
}

type seoLink struct {
	Href, Locale string
}
type seoHTML struct {
	Lang, Canonical string
	Meta            map[string]string
	Alternates      map[string]string
	Languages       []seoLink
	JSONLD          map[string]any
	H1, Images      int
	ImageErrors     int
	Links           []string
}

func inspectSEO(body string) seoHTML {
	page := seoHTML{Meta: map[string]string{}, Alternates: map[string]string{}}
	doc, _ := html.Parse(strings.NewReader(body))
	var text func(*html.Node) string
	text = func(n *html.Node) string {
		if n.Type == html.TextNode {
			return n.Data
		}
		var value string
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			value += text(ch)
		}
		return value
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		a := map[string]string{}
		for _, attr := range n.Attr {
			a[attr.Key] = attr.Val
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "html":
				page.Lang = a["lang"]
			case "title":
				page.Meta["title"] = text(n)
			case "h1":
				page.H1++
			case "meta":
				key := a["name"]
				if key == "" {
					key = a["property"]
				}
				page.Meta[key] = a["content"]
			case "link":
				if a["rel"] == "canonical" {
					page.Canonical = a["href"]
				} else if a["rel"] == "alternate" {
					page.Alternates[a["hreflang"]] = a["href"]
				}
			case "a":
				if _, languageLink := a["data-language-link"]; languageLink {
					page.Languages = append(page.Languages, seoLink{a["href"], a["lang"]})
				} else {
					page.Links = append(page.Links, a["href"])
				}

			case "img":
				page.Images++
				if a["alt"] == "" || a["width"] == "" || a["height"] == "" {
					page.ImageErrors++
				}
			case "script":
				if a["type"] == "application/ld+json" {
					json.Unmarshal([]byte(text(n)), &page.JSONLD)
				}
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(doc)
	return page
}

// This contract is independent of the production URL builders. It follows the
// applicable aitestmag/seo.md rules; user document IDs are case-sensitive data.
func seoViolations(page seoHTML, locale, path string, indexable bool) []string {
	var failures []string
	check := func(ok bool, rule string) {
		if !ok {
			failures = append(failures, rule)
		}
	}
	htmlLang, ogLocale := locale, locale+"_"+strings.ToUpper(locale)
	if locale == "en" {
		ogLocale = "en_US"
	} else if locale == "ja" {
		ogLocale = "ja_JP"
	} else if locale == "ko" {
		ogLocale = "ko_KR"
	} else if locale == "zh-tw" {
		htmlLang, ogLocale = "zh-TW", "zh_TW"
	}
	check(page.Lang == htmlLang && page.Meta["og:locale"] == ogLocale, "language codes")
	check(page.Canonical == seoOrigin+path, "self canonical")
	check(page.Meta["og:url"] == page.Canonical, "share URL")
	check(page.H1 == 1 && page.Meta["title"] != "" && page.Meta["description"] != "", "localized title, description and H1")
	check(page.Meta["og:title"] == page.Meta["title"] && page.Meta["twitter:title"] == page.Meta["title"] && page.Meta["og:description"] == page.Meta["description"] && page.Meta["twitter:description"] == page.Meta["description"], "search and share content")
	check(page.ImageErrors == 0, "accessible media")
	check(strings.Contains(page.Meta["robots"], "noindex") != indexable, "indexing policy")
	check(len(page.Languages) == 10, "ten crawlable language entries")
	base := strings.TrimPrefix(path, seoPrefix(locale))
	for _, link := range page.Languages {
		code := strings.ToLower(link.Locale)
		u, err := url.Parse(link.Href)
		check(err == nil && u.Path == seoPrefix(code)+base && !u.Query().Has("lang"), "path language links")
	}
	if indexable {
		check(len(page.Alternates) == 11 && page.Alternates["x-default"] == seoOrigin+base, "real translations and x-default")
		for _, code := range seoLocales {
			lang := code
			if code == "zh-tw" {
				lang = "zh-TW"
			}
			check(page.Alternates[lang] == seoOrigin+seoPrefix(code)+base, "reciprocal translation paths")
		}
	} else {
		check(len(page.Alternates) == 0, "no invented indexed translation associations")
	}
	if page.JSONLD != nil {
		check(page.JSONLD["url"] == page.Canonical && page.JSONLD["inLanguage"] == htmlLang && page.JSONLD["description"] == page.Meta["description"], "structured data matches current page")
	}
	for _, href := range page.Links {
		if !strings.HasPrefix(href, "/") || strings.HasPrefix(href, "//") {
			continue
		}
		u, _ := url.Parse(href)
		check(!u.Query().Has("lang"), "no language query navigation")
		check(locale == "en" || strings.HasPrefix(u.Path, seoPrefix(locale)+"/"), "same-language navigation")
	}
	return failures
}

func TestMultilingualSEOAcceptance(t *testing.T) {
	t.Setenv("FASTMD_ALLOW_INDEXING", "true")
	_, request := seoFixture(t)
	r, err := site.New(fastmd.WebFS, seoOrigin, true)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for i, locale := range seoLocales {
		for _, page := range r.Bundle.Pages {
			if page.Locale != locale {
				continue
			}
			base := page.Key
			switch base {
			case "/mcp", "/cli", "/api":
				base = "/connect" + base
			}
			base = strings.Replace(base, "/read/", "/examples/", 1)
			path := seoPrefix(locale) + strings.TrimRight(base, "/") + "/"
			rec := request(path, "text/html", "fastmd_language=de", i)
			if rec.Code != 200 {
				t.Fatalf("canonical route %s returned %d", path, rec.Code)
			}
			if failures := seoViolations(inspectSEO(rec.Body.String()), locale, path, !page.Noindex); len(failures) != 0 {
				t.Errorf("%s: %v", path, failures)
			}
			if seen[path] {
				t.Fatal("duplicate page identity", path)
			}
			seen[path] = true
		}
	}
	if len(seen) != 210 {
		t.Fatal("expected 210 direct canonical pages")
	}
	if !t.Failed() {
		t.Log("SEO contract: 210 direct pages, ten languages and reciprocal translations passed; sitemap disabled")
	}
}

func TestDocumentsHaveNoLanguageVariants(t *testing.T) {
	t.Setenv("FASTMD_ALLOW_INDEXING", "true")
	_, request := seoFixture(t)
	for _, path := range []string{"/" + seoDocumentID + "/", "/" + seoDocumentID + ".md"} {
		baseline := request(path, "text/html", "", 1)
		rec := request(path+"?lang=ja", "text/html", "fastmd_language=fr", 1)
		if baseline.Code != 200 || rec.Code != 200 || rec.Body.String() != baseline.Body.String() || rec.Header().Get("Location") != "" {
			t.Fatal("document rendering must be independent of browser language preferences", path, rec.Code)
		}
		page := inspectSEO(rec.Body.String())
		if len(page.Languages) != 0 || len(page.Alternates) != 0 || page.Meta["og:locale"] != "" || strings.Contains(rec.Body.String(), `id="language-trigger"`) {
			t.Error("document page exposes language choices or translation metadata", path)
		}
		if !strings.Contains(page.Meta["robots"], "noindex") || !strings.Contains(rec.Header().Get("X-Robots-Tag"), "noindex") || page.Canonical != seoOrigin+path || page.Meta["og:url"] != page.Canonical || page.H1 != 1 {
			t.Error("document page must have its own root canonical, title and forced noindex", path)
		}
		if rec.Header().Get("Content-Language") != "" || rec.Header().Get("Set-Cookie") != "" {
			t.Error("document reader must not claim the author's language or reset site preferences", path)
		}
		for i, locale := range seoLocales {
			localized := request("/"+locale+path, "text/html", "", i+2)
			if localized.Code != 404 || localized.Header().Get("Location") != "" || strings.Contains(localized.Body.String(), "Original 文档") {
				t.Errorf("document language alias /%s%s must return 404 without redirect", locale, path)
			}
		}
	}
	for _, path := range []string{"/" + seoDocumentID, "/" + seoDocumentID + ".md"} {
		rec := request(path, "text/plain", "", 31)
		if rec.Code != 200 || rec.Body.String() != seoOriginal || rec.Header().Get("Location") != "" || !strings.Contains(rec.Header().Get("X-Robots-Tag"), "noindex") {
			t.Fatal("direct Markdown access must return the author's original bytes", path)
		}
	}
}

func TestDevelopmentSEOStaysClosed(t *testing.T) {
	t.Setenv("FASTMD_ALLOW_INDEXING", "")
	_, request := seoFixture(t)
	if page := inspectSEO(request("/fr/", "text/html", "", 1).Body.String()); !strings.Contains(page.Meta["robots"], "noindex") {
		t.Fatal("development must be noindex by default")
	}

	if body := request("/robots.txt", "text/plain", "", 1).Body.String(); !strings.Contains(body, "Disallow: /") {
		t.Fatal("development crawling must stay closed")
	}
}

func TestNoSitemapGeneration(t *testing.T) {
	for _, indexing := range []string{"", "true"} {
		t.Run("indexing="+indexing, func(t *testing.T) {
			t.Setenv("FASTMD_ALLOW_INDEXING", indexing)
			_, request := seoFixture(t)
			rec := request("/sitemap.xml", "application/xml", "", 1)
			if rec.Code != 404 || rec.Header().Get("Location") != "" || strings.Contains(rec.Body.String(), "<urlset") || strings.Contains(rec.Body.String(), "<sitemapindex") {
				t.Fatal("sitemap generation must be disabled", rec.Code)
			}
			robots := request("/robots.txt", "text/plain", "", 1).Body.String()
			if strings.Contains(strings.ToLower(robots), "sitemap:") {
				t.Fatal("robots must not advertise a sitemap")
			}
			for i, path := range []string{"/" + seoDocumentID + "/", "/" + seoDocumentID + ".md"} {
				page := request(path, "text/html", "", i+2)
				if page.Code != 200 || !strings.Contains(page.Header().Get("X-Robots-Tag"), "noindex") || !strings.Contains(inspectSEO(page.Body.String()).Meta["robots"], "noindex") {
					t.Fatal("user documents must always be noindex, independently of website indexing", path)
				}
			}
		})
	}
}

func TestLanguageRoutingProtectsProtocolsAndParameterPages(t *testing.T) {
	t.Setenv("FASTMD_ALLOW_INDEXING", "true")
	_, request := seoFixture(t)
	for _, accept := range []string{"", "text/event-stream", "text/html"} {
		rec := request("/mcp", accept, "", 1)
		if rec.Code != 401 || rec.Header().Get("Location") != "" || !strings.Contains(rec.Header().Get("WWW-Authenticate"), "/.well-known/oauth-protected-resource/mcp") {
			t.Error("language routes must not turn MCP GET into a landing-page redirect", accept, rec.Code)
		}
	}
	for i, locale := range seoLocales {
		path := seoPrefix(locale) + "/"
		rec := request(path+"?utm_source=KeepCASE", "text/html", "", i+2)
		page := inspectSEO(rec.Body.String())
		if rec.Code != 200 || page.Canonical != seoOrigin+path || !strings.Contains(page.Meta["robots"], "noindex") || len(page.Alternates) != 0 || rec.Header().Get("X-Robots-Tag") == "" {
			t.Error("parameter variants without independent content must stay out of the index", locale)
		}
	}
}

func TestSEOAcceptanceRejectsKnownRegressions(t *testing.T) {
	t.Setenv("FASTMD_ALLOW_INDEXING", "true")
	_, request := seoFixture(t)
	good := request("/fr/", "text/html", "", 1).Body.String()
	if failures := seoViolations(inspectSEO(good), "fr", "/fr/", true); len(failures) != 0 {
		t.Fatal("baseline contract failed", failures)
	}
	for _, mutated := range []string{
		strings.Replace(good, `rel="canonical" href="`+seoOrigin+`/fr/"`, `rel="canonical" href="`+seoOrigin+`/"`, 1),
		strings.Replace(good, `href="/de/" lang="de"`, `href="/?lang=de" lang="de"`, 1),
		strings.Replace(good, `hreflang="es" href="`+seoOrigin+`/es/"`, `hreflang="es" href="`+seoOrigin+`/missing/"`, 1),
		strings.Replace(good, `lang="fr"`, `lang="en"`, 1),
	} {
		if mutated == good || len(seoViolations(inspectSEO(mutated), "fr", "/fr/", true)) == 0 {
			t.Fatal("SEO gate accepted a known language/canonical/translation regression")
		}
	}
}

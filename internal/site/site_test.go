package site

import (
	"encoding/json"
	"encoding/xml"
	"github.com/labstack/echo/v4"
	fastmd "github.com/wonfull888/fastmd"
	"golang.org/x/net/html"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestHomepagePositioningInEveryLanguage(t *testing.T) {
	r := rendererForTest(t, true)
	categories := map[string]string{
		"en": "online Markdown documents", "es": "documentos Markdown en línea",
		"pt": "documentos Markdown online", "de": "Online-Markdown-Dokumente",
		"fr": "documents Markdown en ligne", "ja": "オンライン Markdown 文書",
		"ko": "온라인 Markdown 문서", "zh-tw": "在线 Markdown 文档",
		"it": "documenti Markdown online", "id": "dokumen Markdown online",
	}
	for locale, category := range categories {
		t.Run(locale, func(t *testing.T) {
			e := echo.New()
			rec := httptest.NewRecorder()
			if err := r.RenderPage(e.NewContext(httptest.NewRequest("GET", URL(locale, "/"), nil), rec), locale, "/"); err != nil {
				t.Fatal(err)
			}
			doc, err := html.Parse(strings.NewReader(rec.Body.String()))
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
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
				if n.Type == html.ElementNode {
					a := map[string]string{}
					for _, attr := range n.Attr {
						a[attr.Key] = attr.Val
					}
					if n.Data == "title" || n.Data == "h1" {
						fields[n.Data] = text(n)
					}
					if n.Data == "meta" {
						key := a["name"]
						if key == "" {
							key = a["property"]
						}
						fields[key] = a["content"]
					}
					if n.Data == "script" && a["type"] == "application/ld+json" {
						var ld map[string]any
						if err := json.Unmarshal([]byte(text(n)), &ld); err != nil {
							t.Fatal(err)
						}
						fields["structured description"], _ = ld["description"].(string)
					}
				}
				for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
					walk(ch)
				}
			}
			walk(doc)
			for _, field := range []string{"title", "h1", "description", "og:title", "og:description", "twitter:title", "twitter:description", "structured description"} {
				for _, required := range []string{category, "AI Agent", "AI bot"} {
					found := strings.Contains(fields[field], required)
					if required == category {
						found = strings.Contains(strings.ToLower(fields[field]), strings.ToLower(required))
					}
					if !found {
						t.Errorf("%s missing positioning %q: %s", field, required, fields[field])
					}
				}
			}
			if fields["title"] != fields["og:title"] || fields["title"] != fields["twitter:title"] || fields["description"] != fields["og:description"] || fields["description"] != fields["twitter:description"] {
				t.Fatal("search and share metadata disagree")
			}
			if strings.TrimSuffix(strings.TrimSuffix(fields["title"], " | FastMD"), "｜FastMD") == fields["h1"] {
				t.Fatal("homepage SEO title must remain independently authored")
			}
			for _, solution := range []string{"report", "status", "handoff"} {
				if !strings.Contains(rec.Body.String(), `href="`+URL(locale, "/solutions/"+solution)+`"`) {
					t.Error("missing use-case entry", solution)
				}
			}
		})
	}
}

func rendererForTest(t *testing.T, allow bool) *Renderer {
	t.Helper()
	r, err := New(fastmd.WebFS, "https://fastmd.dev", allow)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func TestAllLocalizedServerPages(t *testing.T) {
	r := rendererForTest(t, true)
	if len(r.Bundle.Pages) != 210 {
		t.Fatal("expected 21 complete identities in ten locales")
	}
	for _, page := range r.Bundle.Pages {
		t.Run(page.Locale+page.Key, func(t *testing.T) {
			e := echo.New()
			rec := httptest.NewRecorder()
			c := e.NewContext(httptest.NewRequest("GET", URL(page.Locale, page.Key), nil), rec)
			if err := r.RenderPage(c, page.Locale, page.Key); err != nil {
				t.Fatal(err)
			}
			if rec.Code != 200 {
				t.Fatal(rec.Code)
			}
			body := rec.Body.String()
			if strings.Contains(strings.ToLower(body), "skill") {
				t.Fatal("retired connection method still appears in a localized page")
			}
			if !strings.Contains(body, `lang="`+r.Locale(page.Locale).HTMLLang+`"`) || !strings.Contains(body, `rel="canonical" href="https://fastmd.dev`+URL(page.Locale, page.Key)+`"`) || strings.Contains(body, "#ZgotmplZ") {
				t.Fatal("invalid localized metadata")
			}
			if !strings.Contains(body, `property="og:locale" content="`+r.Locale(page.Locale).OGLocale+`"`) {
				t.Fatal("invalid OG locale")
			}
			doc, err := html.Parse(strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			h1 := 0
			langLinks := 0
			connectionDisclosures, connectionSummaries := 0, 0
			connectionLinks := map[string]string{}
			var walk func(*html.Node, bool)
			walk = func(n *html.Node, inConnections bool) {
				if n.Type == html.ElementNode {
					attrs := map[string]string{}
					for _, a := range n.Attr {
						attrs[a.Key] = a.Val
					}
					if attrs["id"] == "connection-dropdown" {
						connectionDisclosures++
						inConnections = true
						if n.Data != "details" {
							t.Error("connection navigation needs a native disclosure")
						}
					}
					if inConnections && n.Data == "summary" {
						connectionSummaries++
					}
					if inConnections && n.Data == "a" {
						connectionLinks[attrs["href"]] = attrs["aria-current"]
					}
					if n.Data == "h1" {
						h1++
					}
					for _, a := range n.Attr {
						if a.Key == "data-language-link" {
							langLinks++
							if n.Data != "a" {
								t.Error("language entry must be crawlable")
							}
						}
					}
				}
				for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
					walk(ch, inConnections)
				}
			}
			walk(doc, false)
			if connectionDisclosures != 1 || connectionSummaries != 1 || len(connectionLinks) != 3 {
				t.Fatal("header must expose all three connection pages in one disclosure")
			}
			for _, method := range []string{"/mcp", "/cli", "/api"} {
				current, exists := connectionLinks[URL(page.Locale, method)]
				if !exists || (current == "page") != (page.Key == method) {
					t.Fatal("connection navigation has an incorrect localized link or active page", method)
				}
			}
			if h1 != 1 || langLinks != 10 {
				t.Fatalf("h1=%d language anchors=%d", h1, langLinks)
			}
			if page.Noindex {
				if rec.Header().Get("X-Robots-Tag") == "" || strings.Contains(body, `<link rel="alternate" hreflang=`) {
					t.Fatal("sample indexing policy changed")
				}
			} else if strings.Count(body, `<link rel="alternate" hreflang=`) != 11 {
				t.Fatal("missing reciprocal alternates")
			}
			if strings.Contains(body, `href="#/`) {
				t.Fatal("prototype hash URL leaked into SSR")
			}
		})
	}
}
func TestIndexingAndMissingTranslations(t *testing.T) {
	closed := rendererForTest(t, false)
	if strings.Contains(closed.Sitemap(), "<url>") {
		t.Fatal("local default sitemap must be empty")
	}
	open := rendererForTest(t, true)
	var tree struct {
		URLs []struct {
			Location string `xml:"loc"`
			Links    []struct {
				Lang string `xml:"hreflang,attr"`
				Href string `xml:"href,attr"`
			} `xml:"link"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(open.Sitemap()), &tree); err != nil {
		t.Fatal(err)
	}
	if len(tree.URLs) != 170 {
		t.Fatalf("indexable language URLs=%d", len(tree.URLs))
	}
	for _, item := range tree.URLs {
		if strings.Contains(item.Location, "/examples/report/") || len(item.Links) != 11 {
			t.Fatal("invalid sitemap association")
		}
	}
	if strings.Contains(open.Sitemap(), "<lastmod>") {
		t.Fatal("do not invent per-page modification times from a locale aggregate")
	}
	delete(open.pages, "fr:/mcp")
	d := open.data(echo.New().NewContext(httptest.NewRequest("GET", "/connect/mcp/", nil), httptest.NewRecorder()), "en", "/mcp", "MCP", "MCP", false, false)
	for _, a := range d.Alternates {
		if a.Locale == "fr" {
			t.Fatal("missing translation declared")
		}
	}
	for _, a := range d.Languages {
		if a.Locale == "fr" {
			t.Fatal("missing translation linked")
		}
	}
}
func TestTemplatesHaveCompleteTranslations(t *testing.T) {
	r := rendererForTest(t, false)
	re := regexp.MustCompile(`\{\{t \.(?:Data)?\s+"([^"]+)"`)
	for _, name := range []string{"layout.html", "auth.html", "dashboard.html", "document.html"} {
		raw, _ := templates.ReadFile(name)
		for _, match := range re.FindAllStringSubmatch(string(raw), -1) {
			for _, locale := range r.Bundle.Locales {
				if r.Text(locale.Code, match[1]) == "" {
					t.Errorf("missing %s/%s", locale.Code, match[1])
				}
			}
		}
	}
}

func TestLoginLanguageLinksPreserveAuthorizationReturn(t *testing.T) {
	r := rendererForTest(t, false)
	next := "/oauth/authorize?client_id=KeepCASE&state=CaseSensitive&redirect_uri=http%3A%2F%2F127.0.0.1%3A5173%2Fcallback"
	rec := httptest.NewRecorder()
	c := echo.New().NewContext(httptest.NewRequest("GET", next, nil), rec)
	if err := r.RenderAuth(c, 200, "login", AuthData{Start: "/auth/github/start?next=" + url.QueryEscape(next)}); err != nil {
		t.Fatal(err)
	}
	doc, err := html.Parse(strings.NewReader(rec.Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		attrs := map[string]string{}
		for _, a := range n.Attr {
			attrs[a.Key] = a.Val
		}
		if _, ok := attrs["data-language-link"]; ok {
			count++
			u, err := url.Parse(attrs["href"])
			if err != nil || u.Query().Get("next") != next {
				t.Error("language change lost OAuth return", attrs["href"])
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(doc)
	if count != 10 {
		t.Fatal("missing login language links")
	}
}

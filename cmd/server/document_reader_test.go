package main

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wonfull888/fastmd/internal/app"
	"github.com/wonfull888/fastmd/internal/store"
	"golang.org/x/net/html"
)

func TestDocumentReadingModesAndOriginalSource(t *testing.T) {
	db, err := store.New(filepath.Join(t.TempDir(), "reader.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	content := "# Shared **report**\n\nOriginal 中文 text.\n\n[Back to title](#shared-report)\n\n| Item | Result |\n| --- | --- |\n| Source | Unchanged |\n\n```html\n<script>alert('example')</script>\n```\n"
	id, err := db.Create(content, store.HashToken("fixture"), "")
	if err != nil {
		t.Fatal(err)
	}
	e, err := newServerWithOptions(db, app.Options{PublicURL: "http://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	e.Logger.SetOutput(io.Discard)
	request := func(path, accept string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}
	for _, accept := range []string{"", "*/*", "text/plain", "text/plain; charset=utf-8"} {
		rec := request("/"+id+".md", accept)
		if rec.Code != 200 || rec.Body.String() != content || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain") {
			t.Fatalf("tool request must retrieve only the original Markdown: %q, %d", accept, rec.Code)
		}
		if !strings.Contains(strings.ReplaceAll(","+strings.Join(rec.Header().Values("Vary"), ",")+",", " ", ""), ",Accept,") || rec.Header().Get("X-Robots-Tag") == "" {
			t.Fatal("content negotiation or indexing headers lost")
		}
	}
	var nodeText func(*html.Node) string
	nodeText = func(n *html.Node) string {
		if n.Type == html.TextNode {
			return n.Data
		}
		var value string
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			value += nodeText(ch)
		}
		return value
	}
	for _, suffix := range []string{"/", ".md"} {
		t.Run(suffix, func(t *testing.T) {
			path := "/" + id + suffix
			rec := request(path, "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
			if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
				t.Fatal("browser reading page unavailable")
			}
			doc, err := html.Parse(strings.NewReader(rec.Body.String()))
			if err != nil {
				t.Fatal(err)
			}
			h1s, buttons, sourceViews := 0, 0, 0
			modes := map[string]string{}
			var walk func(*html.Node, bool, bool)
			walk = func(n *html.Node, inArticle, inModes bool) {
				a := map[string]string{}
				for _, attr := range n.Attr {
					a[attr.Key] = attr.Val
				}
				inArticle = inArticle || strings.Contains(a["class"], "document-reader")
				inModes = inModes || a["class"] == "document-modes"
				if n.Type == html.ElementNode {
					if inArticle && n.Data == "h1" {
						h1s++
						if nodeText(n) != "Shared report" || a["id"] != "shared-report" {
							t.Error("heading markup or bookmark changed")
						}
					}
					if inModes && n.Data == "a" {
						modes[a["href"]] = a["aria-current"]
					}
					if inArticle && n.Data == "button" {
						buttons++
						if a["data-action"] != "copy-document-link" || nodeText(n) == "" {
							t.Error("only one clearly labelled copy-link button is needed")
						}
					}
					if a["class"] == "document-source" {
						sourceViews++
						if nodeText(n) != content {
							t.Error("Markdown view changed the original content")
						}
					}
					if inArticle && n.Data == "footer" || strings.Contains(a["href"], "github.com/wonfull888/fastmd") {
						t.Error("redundant document footer or GitHub link remains")
					}
					if a["id"] == "site-config" {
						var config map[string]any
						if err := json.Unmarshal([]byte(nodeText(n)), &config); err != nil || config["documentURL"] != "http://example.com/"+id+".md" {
							t.Error("copy-link target must be usable by people and tools")
						}
					}
				}
				for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
					walk(ch, inArticle, inModes)
				}
			}
			walk(doc, false, false)
			for _, view := range []string{"/", ".md"} {
				path := "/" + id + view
				current, exists := modes[path]
				if !exists || (current == "page") != (view == suffix) {
					t.Error("reading switch must use the same document ID without a language prefix")
				}
			}
			if h1s != 1 || buttons != 1 || len(modes) != 2 || (sourceViews == 1) != (suffix == ".md") {
				t.Fatalf("unexpected document controls: h1=%d buttons=%d modes=%d source=%d", h1s, buttons, len(modes), sourceViews)
			}
			body := rec.Body.String()
			if strings.Index(body, "<h1") > strings.Index(body, `<time class="document-time"`) {
				t.Error("publication time must follow the title")
			}
		})
	}
}

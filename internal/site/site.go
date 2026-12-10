package site

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	"github.com/labstack/echo/v4"
	"golang.org/x/net/html"
)

//go:embed layout.html auth.html dashboard.html document.html live-ui.json
var templates embed.FS

const ContextKey = "fastmd.site"
const LocaleContextKey = "fastmd.site.locale"

type Locale struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Short    string `json:"short"`
	HTMLLang string `json:"htmlLang"`
	OGLocale string `json:"ogLocale"`
}
type Page struct {
	Key, Locale, Title, Description, Body string
	Noindex                               bool
	Markdown                              string
	HomeSample                            json.RawMessage
}
type Revision struct {
	SourceLocale, SourceRevision string
	PerLocale                    map[string]struct{ TranslatedFromRevision, ContentRevision, Lastmod string }
}
type Bundle struct {
	Locales  []Locale
	UI       map[string]map[string]string
	Pages    []Page
	Revision Revision
}
type Renderer struct {
	Bundle        Bundle
	BaseURL       string
	AllowIndexing bool
	pages         map[string]Page
	layouts       *template.Template
}
type Link struct {
	Locale, Name, Short, Href string
	Current                   bool
}
type Data struct {
	Locale                                                             Locale
	Labels                                                             map[string]string
	Title, Description, Canonical, Robots, Page, OGLocale              string
	Alternates                                                         []Link
	Languages                                                          []Link
	Home, Connect, Solutions, Docs, Examples, Dashboard, Login, Limits string
	Body                                                               template.HTML
	Config                                                             template.JS
	Source                                                             template.JS
	Auth                                                               bool
	Preview                                                            bool
	JSONLD                                                             template.JS
}

func New(files fs.FS, base string, allow bool) (*Renderer, error) {
	r := &Renderer{BaseURL: strings.TrimRight(base, "/"), AllowIndexing: allow, pages: map[string]Page{}}
	raw, err := fs.ReadFile(files, "web/site/pages.json")
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(raw, &r.Bundle); err != nil {
		return nil, err
	}
	extraRaw, _ := templates.ReadFile("live-ui.json")
	var extra map[string]map[string]string
	if err = json.Unmarshal(extraRaw, &extra); err != nil {
		return nil, err
	}
	if len(r.Bundle.Locales) != 10 {
		return nil, fmt.Errorf("site needs ten locales")
	}
	for _, locale := range r.Bundle.Locales {
		if r.Bundle.UI[locale.Code] == nil {
			return nil, fmt.Errorf("missing UI locale %s", locale.Code)
		}
		for key, value := range extra[locale.Code] {
			r.Bundle.UI[locale.Code][key] = value
		}
	}
	for key := range extra["en"] {
		for _, locale := range r.Bundle.Locales {
			if r.Bundle.UI[locale.Code][key] == "" {
				return nil, fmt.Errorf("missing live translation %s/%s", locale.Code, key)
			}
		}
	}
	for _, page := range r.Bundle.Pages {
		if page.Body == "" || page.Title == "" || !r.ValidLocale(page.Locale) {
			return nil, fmt.Errorf("invalid site page %s/%s", page.Locale, page.Key)
		}
		r.pages[page.Locale+":"+page.Key] = page
	}
	r.layouts, err = template.New("layout").Funcs(template.FuncMap{"t": func(d Data, key string) string { return d.Labels[key] }, "origin": func(value string) string { u, _ := url.Parse(value); return u.Scheme + "://" + u.Host }}).ParseFS(templates, "layout.html", "auth.html", "dashboard.html", "document.html")
	return r, err
}
func (r *Renderer) ValidLocale(code string) bool {
	for _, x := range r.Bundle.Locales {
		if x.Code == code {
			return true
		}
	}
	return false
}
func (r *Renderer) Locale(code string) Locale {
	for _, x := range r.Bundle.Locales {
		if x.Code == code {
			return x
		}
	}
	return r.Bundle.Locales[0]
}
func (r *Renderer) Text(locale, key string) string {
	if x := r.Bundle.UI[locale][key]; x != "" {
		return x
	}
	if locale == "en" {
		return key
	}
	return ""
}
func publicPath(key string) string {
	if strings.HasSuffix(key, ".md") {
		return key
	}
	switch key {
	case "/mcp", "/cli", "/api":
		return "/connect" + key + "/"
	}
	if strings.HasPrefix(key, "/read/") {
		return "/examples/" + strings.TrimPrefix(key, "/read/") + "/"
	}
	if key == "/" {
		return "/"
	}
	return strings.TrimRight(key, "/") + "/"
}
func URL(locale, key string) string {
	path := publicPath(key)
	if locale != "en" {
		path = "/" + locale + path
	}
	return path
}
func (r *Renderer) RequestLocale(c echo.Context) string {
	if code, ok := c.Get(LocaleContextKey).(string); ok && r.ValidLocale(code) {
		return code
	}
	locale, _, prefixed := r.pageIdentity(c.Request().URL.Path)
	if prefixed {
		return locale
	}
	// Callback errors retain the language of the login which initiated them.
	if strings.HasPrefix(c.Request().URL.Path, "/auth/github/") {
		if cookie, err := c.Cookie("fastmd_language"); err == nil && r.ValidLocale(cookie.Value) {
			return cookie.Value
		}
	}
	return "en"
}

func splitLocale(path string) (string, string) {
	parts := strings.SplitN(strings.TrimPrefix(path, "/"), "/", 2)
	rest := "/"
	if len(parts) > 1 {
		rest = "/" + parts[1]
	}
	return parts[0], rest
}
func (r *Renderer) remember(c echo.Context, locale string) {
	c.SetCookie(&http.Cookie{Name: "fastmd_language", Value: locale, Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode, Secure: strings.HasPrefix(r.BaseURL, "https://")})
}
func (r *Renderer) languageLinks(c echo.Context, locale, key string, operational bool) []Link {
	var links []Link
	for _, x := range r.Bundle.Locales {
		if !operational && key != "/login" && !strings.HasPrefix(key, "/dashboard") {
			if _, ok := r.pages[x.Code+":"+key]; !ok {
				continue
			}
		}
		href := URL(x.Code, key)
		if operational {
			_, currentKey, _ := r.pageIdentity(c.Request().URL.Path)
			if strings.TrimRight(currentKey, "/") == strings.TrimRight(key, "/") {
				query := c.Request().URL.Query()
				query.Del("lang")
				if encoded := query.Encode(); encoded != "" {
					href += "?" + encoded
				}
			}
		}
		if !operational && strings.HasPrefix(key, "/read/") && c.QueryParam("format") == "markdown" {
			href += "?format=markdown"
		}
		links = append(links, Link{Locale: x.HTMLLang, Name: x.Name, Short: x.Short, Href: href, Current: x.Code == locale})
	}
	return links
}
func (r *Renderer) data(c echo.Context, locale, key, title, description string, noindex, operational bool) Data {
	robots := "index, follow, max-image-preview:large"
	if !r.AllowIndexing || noindex {
		robots = "noindex, nofollow, noarchive"
	}
	brandSeparator := " · "
	if key == "/" {
		brandSeparator = " | "
		if locale == "zh-tw" {
			brandSeparator = "｜"
		}
	}
	d := Data{Locale: r.Locale(locale), Labels: r.Bundle.UI[locale], Title: title + brandSeparator + "FastMD", Description: description, Canonical: r.BaseURL + URL(locale, key), Robots: robots, Page: key, OGLocale: r.Locale(locale).OGLocale,
		Home: URL(locale, "/"), Connect: URL(locale, "/connect"), Solutions: URL(locale, "/solutions"), Docs: URL(locale, "/docs"), Examples: URL(locale, "/examples"), Dashboard: URL(locale, "/dashboard"), Login: URL(locale, "/login"), Limits: URL(locale, "/docs/limits")}
	d.Preview, _ = c.Get("fastmd.preview").(bool)
	d.Languages = r.languageLinks(c, locale, key, operational)
	if !noindex && !operational {
		for _, x := range r.Bundle.Locales {
			if translated, ok := r.pages[x.Code+":"+key]; ok && !translated.Noindex {
				d.Alternates = append(d.Alternates, Link{Locale: x.HTMLLang, Href: r.BaseURL + URL(x.Code, key)})
			}
		}
		if translated, ok := r.pages["en:"+key]; ok && !translated.Noindex {
			d.Alternates = append(d.Alternates, Link{Locale: "x-default", Href: r.BaseURL + URL("en", key)})
		}
	}
	return d
}
func (r *Renderer) config(d Data, extra map[string]any) template.JS {
	value := map[string]any{"locale": d.Locale.Code, "labels": d.Labels, "page": d.Page, "baseURL": r.BaseURL, "loginURL": d.Login, "dashboardURL": d.Dashboard, "connectURL": d.Connect}
	for k, v := range extra {
		value[k] = v
	}
	raw, _ := json.Marshal(value)
	return template.JS(raw)
}
func (r *Renderer) write(c echo.Context, status int, d Data) error {
	var body bytes.Buffer
	if err := r.layouts.ExecuteTemplate(&body, "layout", d); err != nil {
		return err
	}
	if strings.HasPrefix(d.Robots, "noindex") {
		c.Response().Header().Set("X-Robots-Tag", d.Robots)
	}
	c.Response().Header().Set("Referrer-Policy", "same-origin")
	if len(d.Languages) != 0 {
		c.Response().Header().Set("Content-Language", d.Locale.HTMLLang)
		r.remember(c, d.Locale.Code)
	}
	return c.HTML(status, body.String())
}
func (r *Renderer) RenderPage(c echo.Context, locale, key string) error {
	page, ok := r.pages[locale+":"+key]
	if !ok {
		return r.NotFound(c, locale)
	}
	// Parameter variants have no separate editorial content or sitemap identity.
	noindex := page.Noindex || c.Request().URL.RawQuery != ""
	d := r.data(c, locale, key, page.Title, page.Description, noindex, false)
	d.Body = template.HTML(r.rewrite(page.Body, locale))
	extra := map[string]any{}
	if len(page.HomeSample) > 0 {
		extra["homeSample"] = page.HomeSample
	}
	if page.Markdown != "" {
		source, _ := json.Marshal(page.Markdown)
		d.Source = template.JS(source)
		extra["sampleID"] = strings.TrimPrefix(key, "/read/")
		extra["rawURL"] = URL(locale, key) + "?format=markdown"
		if c.QueryParam("format") == "markdown" {
			d.Body = template.HTML("<section class=\"container reader-header\"><h1>" + template.HTMLEscapeString(page.Title) + "</h1><p class=\"demo-notice\">" + template.HTMLEscapeString(page.Description) + "</p><div class=\"reader-toolbar\"><a class=\"text-link\" href=\"" + URL(locale, key) + "\">" + template.HTMLEscapeString(r.Text(locale, "Read page")) + "</a><button class=\"text-link\" data-action=\"copy-markdown\">" + template.HTMLEscapeString(r.Text(locale, "Copy Markdown")) + "</button></div><pre class=\"raw-markdown\">" + template.HTMLEscapeString(page.Markdown) + "</pre></section>")
		}
	}
	d.Config = r.config(d, extra)
	ld := map[string]any{"@context": "https://schema.org", "@type": "WebPage", "name": page.Title, "description": page.Description, "url": d.Canonical, "inLanguage": d.Locale.HTMLLang}
	if key == "/" {
		ld["@type"] = "SoftwareApplication"
		ld["name"] = "FastMD"
		ld["applicationCategory"] = "DeveloperApplication"
		ld["isAccessibleForFree"] = true
	}
	raw, _ := json.Marshal(ld)
	d.JSONLD = template.JS(raw)
	return r.write(c, 200, d)
}
func (r *Renderer) rewrite(fragment, locale string) string {
	nodes, err := html.ParseFragment(strings.NewReader(fragment), nil)
	if err != nil {
		return ""
	}
	var visit func(*html.Node)
	visit = func(node *html.Node) {
		for i, a := range node.Attr {
			if a.Key == "data-route" {
				route := a.Val
				href := URL(locale, route)
				if strings.HasSuffix(route, "/raw") {
					href = URL(locale, strings.TrimSuffix(route, "/raw")) + "?format=markdown"
				}
				for j, b := range node.Attr {
					if b.Key == "href" {
						node.Attr[j].Val = href
					}
				}
			}
			if a.Key == "href" && a.Val == "#guide" {
				node.Attr[i].Val = "#guide"
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	var out bytes.Buffer
	for _, node := range nodes {
		visit(node)
		if node.Type == html.ElementNode && node.Data == "html" {
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				if child.Data == "body" {
					for n := child.FirstChild; n != nil; n = n.NextSibling {
						_ = html.Render(&out, n)
					}
				}
			}
		} else {
			_ = html.Render(&out, node)
		}
	}
	return out.String()
}
func (r *Renderer) NotFound(c echo.Context, locale string) error {
	d := r.data(c, locale, "/404", r.Text(locale, "This page was not found."), r.Text(locale, "Return home or start again from the setup guide."), true, true)
	d.Languages = r.languageLinks(c, locale, "/", false)
	d.Body = template.HTML("<section class=\"container error-page\"><h1>" + template.HTMLEscapeString(r.Text(locale, "This page was not found.")) + "</h1><p>" + template.HTMLEscapeString(r.Text(locale, "Return home or start again from the setup guide.")) + "</p><a class=\"btn\" href=\"" + d.Home + "\">" + template.HTMLEscapeString(r.Text(locale, "Back to home")) + "</a></section>")
	d.Config = r.config(d, nil)
	return r.write(c, 404, d)
}

func (r *Renderer) Register(e *echo.Echo, login, dashboard func(echo.Context, string) error) {
	for _, page := range r.Bundle.Pages {
		locale, key := page.Locale, page.Key
		path := URL(locale, key)
		e.GET(path, func(c echo.Context) error { return r.RenderPage(c, locale, key) })
	}
	for _, x := range r.Bundle.Locales {
		locale := x.Code
		for _, key := range []string{"/login", "/dashboard", "/dashboard/connections", "/dashboard/account"} {
			path := URL(locale, key)
			if key == "/login" {
				e.GET(path, func(c echo.Context) error { c.Set(LocaleContextKey, locale); return login(c, locale) })
			} else {
				section := strings.TrimPrefix(key, "/dashboard")
				e.GET(path, func(c echo.Context) error { c.Set(LocaleContextKey, locale); return dashboard(c, locale+":"+section) })
			}
		}
	}

	for _, x := range r.Bundle.Locales {
		if x.Code != "en" {
			prefix := x.Code
			e.GET("/"+prefix+"/*", func(c echo.Context) error { return r.NotFound(c, prefix) })
		}
	}
	e.GET("/robots.txt", func(c echo.Context) error {
		if !r.AllowIndexing {
			return c.String(200, "User-agent: *\nDisallow: /\n")
		}
		return c.String(200, "User-agent: *\nAllow: /\n")
	})
}

func SafeQuery(path string, values url.Values) string {
	u := url.URL{Path: path, RawQuery: values.Encode()}
	return u.RequestURI()
}

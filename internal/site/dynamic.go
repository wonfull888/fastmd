package site

import (
	"bytes"
	"html/template"
	"net/url"
	"strings"
	"sync"

	"github.com/labstack/echo/v4"
	fastmd "github.com/wonfull888/fastmd"
	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var fallbackOnce sync.Once
var fallback *Renderer
var fallbackErr error

func FromContext(c echo.Context) (*Renderer, error) {
	if renderer, ok := c.Get(ContextKey).(*Renderer); ok {
		return renderer, nil
	}
	fallbackOnce.Do(func() { fallback, fallbackErr = New(fastmd.WebFS, "https://fastmd.dev", false) })
	return fallback, fallbackErr
}

type Field struct{ Name, Value string }
type Permission struct{ Scope, Title, Description string }
type AuthData struct {
	Title, Start, Login, Code, CSRF, Name, Message, Error, Retry string
	Allowed                                                      bool
	Fields                                                       []Field
	Permissions                                                  []Permission
}
type authView struct {
	Data
	AuthData
	Kind, Heading, Login, DeviceAction, ConsentAction string
}

func (r *Renderer) RenderAuth(c echo.Context, status int, kind string, input AuthData) error {
	locale := r.RequestLocale(c)
	key := "/login"
	operational := kind != "login"
	titleKey := "Sign in to FastMD"
	description := r.Text(locale, "Publish Markdown for free. Use one account for documents, the CLI, and connected agents.")
	switch kind {
	case "device":
		titleKey = "Connect this terminal"
	case "consent":
		titleKey = "Authorize client"
	case "complete":
		titleKey = "Confirmation complete"
		if !input.Allowed {
			titleKey = "Connection cancelled"
		}
	case "error":
		titleKey = "Unable to connect"
		if strings.Contains(strings.ToLower(input.Title), "sign") {
			titleKey = "Unable to sign in"
		}
	}
	if operational {
		_, path, _ := r.pageIdentity(c.Request().URL.Path)
		path = strings.TrimRight(path, "/")
		if authPage(path) {
			key = path
		}
	}
	d := r.data(c, locale, key, r.Text(locale, titleKey), description, true, operational)
	d.Auth = true
	if !operational {
		for i := range d.Languages {
			q := url.Values{}
			if start, err := url.Parse(input.Start); err == nil {
				next := start.Query().Get("next")
				if target, err := url.Parse(next); err == nil && next != "" {
					next = r.LocalizeReturn(strings.ToLower(d.Languages[i].Locale), target.String())
					q.Set("next", next)
				}
			}
			if encoded := q.Encode(); encoded != "" {
				d.Languages[i].Href += "?" + encoded
			}
		}
	}
	for i, p := range input.Permissions {
		switch p.Scope {
		case "read":
			p.Title = r.Text(locale, "Read documents and account information")
			p.Description = r.Text(locale, "Read account information, list your documents, and retrieve Markdown by ID.")
		case "write":
			p.Title = r.Text(locale, "Create and update documents")
			p.Description = r.Text(locale, "Publish Markdown and replace content in documents you own.")
		case "delete":
			p.Title = r.Text(locale, "Delete documents")
			p.Description = r.Text(locale, "Delete documents you own.")
		}
		input.Permissions[i] = p
	}
	if kind == "error" {
		messageKey := "Request failed"
		lower := strings.ToLower(input.Message)
		switch {
		case strings.Contains(lower, "temporarily"), strings.Contains(lower, "not configured"):
			messageKey = "Sign-in is temporarily unavailable. Please try again later."
		case strings.Contains(lower, "cancelled"):
			messageKey = "Connection cancelled"
		case strings.Contains(lower, "permissions"):
			messageKey = "This app requested permissions FastMD does not support."
		case strings.Contains(lower, "different service"):
			messageKey = "This request is for a different service. Start again from your app."
		default:
			messageKey = "This connection request is incomplete or expired. Start again from your app."
		}
		input.Message = r.Text(locale, messageKey)
	}
	view := authView{Data: d, AuthData: input, Kind: kind, Heading: r.Text(locale, titleKey), Login: input.Login, DeviceAction: URL(locale, "/auth/device"), ConsentAction: URL(locale, "/oauth/authorize")}
	var body bytes.Buffer
	if err := r.layouts.ExecuteTemplate(&body, "auth-body", view); err != nil {
		return err
	}
	d.Body = template.HTML(body.String())
	d.Config = r.config(d, nil)
	c.Response().Header().Set("Cache-Control", "no-store")
	return r.write(c, status, d)
}
func (r *Renderer) RenderDashboard(c echo.Context, locale, section string) error {
	key := "/dashboard" + strings.TrimRight(section, "/")
	if key != "/dashboard" && key != "/dashboard/account" && key != "/dashboard/connections" {
		return r.NotFound(c, locale)
	}
	d := r.data(c, locale, key, r.Text(locale, "Your FastMD account"), r.Text(locale, "Manage documents, client connections, and account access."), true, false)
	var body bytes.Buffer
	if err := r.layouts.ExecuteTemplate(&body, "dashboard-body", d); err != nil {
		return err
	}
	d.Body = template.HTML(body.String())
	d.Config = r.config(d, map[string]any{"dashboardSection": strings.TrimPrefix(section, "/")})
	c.Response().Header().Set("Cache-Control", "no-store")
	return r.write(c, 200, d)
}

type documentView struct {
	Data
	Heading, HeadingID, CreatedAt, Raw, WebURL, MarkdownURL string
	HTML, HeadingHTML                                       template.HTML
	RawMode                                                 bool
}

// Move the first top-level heading into the header, preserving markup and anchors.
func splitDocumentHeading(rendered template.HTML) (template.HTML, template.HTML, string) {
	nodes, err := nethtml.ParseFragment(strings.NewReader(string(rendered)), &nethtml.Node{Type: nethtml.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return rendered, "", ""
	}
	var body, title bytes.Buffer
	var heading *nethtml.Node
	var headingID string
	for _, node := range nodes {
		if heading == nil && node.Type == nethtml.ElementNode && node.Data == "h1" {
			heading = node
			continue
		}
		if err := nethtml.Render(&body, node); err != nil {
			return rendered, "", ""
		}
	}
	if heading != nil {
		for _, attr := range heading.Attr {
			if attr.Key == "id" {
				headingID = attr.Val
			}
		}
		for child := heading.FirstChild; child != nil; child = child.NextSibling {
			if err := nethtml.Render(&title, child); err != nil {
				return rendered, "", ""
			}
		}
	}
	return template.HTML(body.String()), template.HTML(title.String()), headingID
}

func (r *Renderer) RenderLegacy(c echo.Context, status int, page string, values map[string]interface{}) error {
	if page == "404" {
		return r.NotFound(c, r.RequestLocale(c))
	}
	stringValue := func(key string) string {
		if value, ok := values[key].(string); ok {
			return value
		}
		return ""
	}
	id := stringValue("ID")
	title := stringValue("Title")
	title = strings.TrimSuffix(title, " | fastmd.dev")
	markdown := page == "md-hint"
	key := "/" + id
	if markdown {
		key += ".md"
	}
	// The reader has one address per format. Its controls use the default
	// labels and the author provides the document title and content.
	d := r.data(c, "en", key, title, stringValue("Description"), true, false)
	d.Canonical = r.BaseURL + documentURL(id, markdown)
	d.Languages = nil
	d.OGLocale = ""

	source := stringValue("RawContent")
	rendered, _ := values["HTML"].(template.HTML)
	bodyHTML, headingHTML, headingID := splitDocumentHeading(rendered)
	v := documentView{Data: d, Heading: title, HeadingHTML: headingHTML, HeadingID: headingID, CreatedAt: stringValue("CreatedAt"), Raw: source, HTML: bodyHTML, RawMode: markdown, WebURL: documentURL(id, false), MarkdownURL: documentURL(id, true)}
	var body bytes.Buffer
	if err := r.layouts.ExecuteTemplate(&body, "document-body", v); err != nil {
		return err
	}
	d.Body = template.HTML(body.String())
	d.Config = r.config(d, map[string]any{"documentURL": r.BaseURL + documentURL(id, true)})
	c.Response().Header().Set("Cache-Control", "no-cache")
	return r.write(c, status, d)
}
func Attach(e *echo.Echo, r *Renderer) {
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error { c.Set(ContextKey, r); return next(c) }
	})
}
func (r *Renderer) LoginTarget(c echo.Context, locale string) string {
	next := c.QueryParam("next")
	if next == "" {
		next = URL(locale, "/dashboard")
	}
	return next
}

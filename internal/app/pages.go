package app

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/wonfull888/fastmd/internal/site"
)

type authField struct{ Name, Value string }
type authPermission struct{ Scope, Title, Description string }
type authPageData struct {
	Title, Start, Login, Code, CSRF, Name string
	Message, Error, Retry                 string
	Allowed                               bool
	Fields                                []authField
	Permissions                           []authPermission
}

func renderAuth(c echo.Context, status int, page string, data authPageData) error {
	renderer, err := site.FromContext(c)
	if err != nil {
		return err
	}
	converted := site.AuthData{Title: data.Title, Start: data.Start, Login: data.Login, Code: data.Code, CSRF: data.CSRF, Name: data.Name, Message: data.Message, Error: data.Error, Retry: data.Retry, Allowed: data.Allowed}
	for _, field := range data.Fields {
		converted.Fields = append(converted.Fields, site.Field{Name: field.Name, Value: field.Value})
	}
	for _, permission := range data.Permissions {
		converted.Permissions = append(converted.Permissions, site.Permission{Scope: permission.Scope})
	}
	return renderer.RenderAuth(c, status, page, converted)
}

// Browser authorization endpoints share an error card. Protocol clients still
// receive the same JSON errors from endpoints used by CLI and MCP clients.
func authorizationError(c echo.Context, status int, code, message string) error {
	if strings.Contains(c.Request().Header.Get("Accept"), "text/html") {
		switch code {
		case "invalid_client", "invalid_request":
			message = "This connection request is incomplete or no longer valid. Start again from your app."
		case "invalid_target":
			message = "This request is for a different service. Start again from your app."
		case "invalid_scope":
			message = "This app requested permissions that fastmd does not support."
		case "login_required":
			message = "Your session expired. Sign in to fastmd, then start the connection again from your app."
		case "access_denied":
			message = "This authorization could not be verified. Start again from your app."
		}
		return renderAuth(c, status, "error", authPageData{
			Title: "Unable to connect", Message: message,
		})
	}
	return oauthError(c, status, code, message)
}

func consentPermissions(scopes string) []authPermission {
	var permissions []authPermission
	for _, scope := range strings.Fields(scopes) {
		switch scope {
		case "read":
			permissions = append(permissions, authPermission{scope, "Read documents and account usage", "Retrieve Markdown and list your documents."})
		case "write":
			permissions = append(permissions, authPermission{scope, "Create and update documents", "Publish new documents and edit existing ones."})
		case "delete":
			permissions = append(permissions, authPermission{scope, "Delete your documents", "Remove documents from your account."})
		}
	}
	return permissions
}

func renderDeviceResult(c echo.Context, allowed bool) error {
	title := "Connection cancelled"
	if allowed {
		title = "Terminal connected"
	}
	return renderAuth(c, http.StatusOK, "complete", authPageData{Title: title, Allowed: allowed})
}

// These aliases are browser pages. CLI/MCP protocol endpoints remain unchanged.
func (a *App) RegisterLocalizedPages(e *echo.Echo, renderer *site.Renderer) {
	for _, language := range renderer.Bundle.Locales {
		locale := language.Code
		for base, handlers := range map[string][2]echo.HandlerFunc{
			"/auth/device":     {a.devicePage, a.deviceDecision},
			"/oauth/authorize": {a.authorize, a.authorize},
		} {
			path := site.URL(locale, base)
			for _, method := range []string{http.MethodGet, http.MethodPost} {
				handler := handlers[0]
				if method == http.MethodPost {
					handler = handlers[1]
				}
				localized := func(c echo.Context) error { c.Set(site.LocaleContextKey, locale); return handler(c) }
				e.Add(method, path, localized)
				if locale != "en" {
					e.Add(method, strings.TrimRight(path, "/"), localized)
				}
			}
		}
	}
}

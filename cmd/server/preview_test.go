package main

// This harness is compiled only by go test. Production has no test login route
// or test provider. It exercises the real OAuth/session/UI on an isolated DB.
import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/wonfull888/fastmd/internal/app"
	"github.com/wonfull888/fastmd/internal/service"
	"github.com/wonfull888/fastmd/internal/store"
)

func TestLocalWebsitePreview(t *testing.T) {
	if os.Getenv("FASTMD_LOCAL_PREVIEW") != "1" {
		t.Skip("opt-in local acceptance server")
	}
	const origin = "http://127.0.0.1:8789"
	db, err := store.New(filepath.Join(t.TempDir(), "preview.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var mutex sync.Mutex
	exchanges := map[string]string{}
	var provider *httptest.Server
	var mcpClientID string
	provider = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/favicon.ico":
			w.WriteHeader(http.StatusNoContent)
		case "/authorize":
			code, err := store.RandomSecret("preview_")
			if err != nil {
				http.Error(w, "fixture failed", 500)
				return
			}
			mutex.Lock()
			exchanges[code] = r.URL.Query().Get("code_challenge")
			mutex.Unlock()
			target := origin + "/auth/github/callback?" + url.Values{"state": {r.URL.Query().Get("state")}, "code": {code}}.Encode()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<!doctype html><html lang="en"><meta name="robots" content="noindex,nofollow"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Local test identity provider</title><main style="max-width:560px;margin:70px auto;font:18px/1.7 system-ui;padding:24px"><h1>Local test identity provider</h1><p>This is an isolated FastMD acceptance environment. No real GitHub account, password or repository is accessed.</p><p>Test identity: fastmd-local-preview</p><a id="preview-authorize" href="%s" style="display:inline-block;padding:12px 20px;background:#f15a24;color:#14171c;border-radius:6px">Continue local test</a></main></html>`, template.HTMLEscapeString(target))
		case "/token":
			_ = r.ParseForm()
			code := r.Form.Get("code")
			mutex.Lock()
			challenge, ok := exchanges[code]
			delete(exchanges, code)
			mutex.Unlock()
			digest := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if !ok || r.Form.Get("client_secret") != "local-test-only" || base64.RawURLEncoding.EncodeToString(digest[:]) != challenge {
				http.Error(w, "invalid local exchange", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"access_token":"local-provider-only"}`)
		case "/user":
			if r.Header.Get("Authorization") != "Bearer local-provider-only" {
				http.Error(w, "invalid fixture access", 401)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"id":9000001,"login":"fastmd-local-preview"}`)
		case "/mcp-callback":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if r.URL.Query().Get("error") != "" {
				io.WriteString(w, `<h1>Local MCP connection cancelled</h1>`)
				return
			}
			// Exchange through the real token endpoint, creating an actual local grant.
			mutex.Lock()
			clientID := mcpClientID
			mutex.Unlock()
			form := url.Values{"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {r.URL.Query().Get("code")}, "redirect_uri": {provider.URL + "/mcp-callback"}, "resource": {origin + "/mcp"}, "code_verifier": {strings.Repeat("p", 43)}}
			response, err := http.PostForm(origin+"/oauth/token", form)
			if err != nil {
				http.Error(w, "local exchange failed", 500)
				return
			}
			defer response.Body.Close()
			var result map[string]any
			_ = json.NewDecoder(response.Body).Decode(&result)
			if response.StatusCode != 200 {
				http.Error(w, "local token exchange rejected", 500)
				return
			}
			io.WriteString(w, `<html lang="en"><meta name="robots" content="noindex,nofollow"><h1>Local MCP connection completed</h1><p>A test OAuth grant was created in the isolated local database.</p><a href="`+origin+`/dashboard/connections/">View connected clients</a></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()
	user, err := db.GitHubLogin(9000001, "fastmd-local-preview")
	if err != nil {
		t.Fatal(err)
	}
	token, err := db.DefaultToken(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	credential, err := db.Authenticate(token)
	if err != nil {
		t.Fatal(err)
	}
	docs := service.Documents{Store: db, BaseURL: origin}
	var ids []string
	contents := []string{"# Local acceptance report\n\nThis document belongs to the isolated local test account.\n\n| Check | Status |\n| --- | --- |\n| Publish | Ready |\n| Read and update | Ready |\n\n```sh\nfastmd whoami\n```", "# Bot status\n\nIllustrative test document. External bots schedule updates. FastMD stores the Markdown.", "# Task handoff\n\nVerify the page, original Markdown and stable URL before continuing."}
	if path := os.Getenv("FASTMD_PREVIEW_MARKDOWN"); path != "" {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		contents[0] = string(content)
	}
	for i, content := range contents {
		created, err := docs.Create(credential, content, fmt.Sprintf("preview-seed-%d", i))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, created.ID)
	}
	client, err := db.RegisterClient("Local MCP acceptance", []string{provider.URL + "/mcp-callback"})
	if err != nil {
		t.Fatal(err)
	}
	mutex.Lock()
	mcpClientID = client.ID
	mutex.Unlock()
	digest := sha256.Sum256([]byte(strings.Repeat("p", 43)))
	authorization := origin + "/oauth/authorize?" + url.Values{"client_id": {client.ID}, "redirect_uri": {provider.URL + "/mcp-callback"}, "response_type": {"code"}, "state": {"local-acceptance"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(digest[:])}, "code_challenge_method": {"S256"}, "resource": {origin + "/mcp"}, "scope": {"read write delete"}}.Encode()
	e, err := newServerWithOptions(db, app.Options{PublicURL: origin, GitHub: app.GitHubConfig{ClientID: "local-test", ClientSecret: "local-test-only", AuthorizeURL: provider.URL + "/authorize", TokenURL: provider.URL + "/token", UserURL: provider.URL + "/user"}})
	if err != nil {
		t.Fatal(err)
	}
	e.Logger.SetOutput(io.Discard)
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error { c.Set("fastmd.preview", true); return next(c) }
	})
	listener, err := net.Listen("tcp", "127.0.0.1:8789")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: e}
	defer server.Close()
	go server.Serve(listener)
	fmt.Printf("LOCAL_FASTMD_PREVIEW %s/zh-tw/\nLOCAL_DOCUMENT %s/%s\nLOCAL_MCP_AUTHORIZATION %s\n", origin, origin, ids[0], authorization)
	ready := make(chan os.Signal, 1)
	signal.Notify(ready, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(ready)
	<-ready
}

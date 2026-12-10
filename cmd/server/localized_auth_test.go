package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/wonfull888/fastmd/internal/app"
	"github.com/wonfull888/fastmd/internal/store"
	"golang.org/x/net/html"
)

func localizedForm(t *testing.T, body string) (string, url.Values) {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	action, values := "", url.Values{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		a := map[string]string{}
		for _, attr := range n.Attr {
			a[attr.Key] = attr.Val
		}
		if n.Data == "form" {
			action = a["action"]
		}
		if n.Data == "input" && a["name"] != "" {
			values.Set(a["name"], a["value"])
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	if action == "" || values.Get("csrf_token") == "" {
		t.Fatal("localized page did not expose its actual authorization form")
	}
	return action, values
}

func TestLocalizedAuthorizationFlows(t *testing.T) {
	db, err := store.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	e, err := newServerWithOptions(db, app.Options{PublicURL: seoOrigin})
	if err != nil {
		t.Fatal(err)
	}
	e.Logger.SetOutput(io.Discard)
	user, err := db.GitHubLogin(8001, "localized-test-account")
	if err != nil {
		t.Fatal(err)
	}
	session, _, err := db.IssueCredential(user.ID, "session", "localized fixture", "read write delete account", time.Now().Unix()+600)
	if err != nil {
		t.Fatal(err)
	}
	redirectURI := "http://127.0.0.1:5173/CallBack?existing=KeepCASE"
	client, err := db.RegisterClient("Localized test client", []string{redirectURI})
	if err != nil {
		t.Fatal(err)
	}
	verifier := strings.Repeat("v", 43)
	digest := sha256.Sum256([]byte(verifier))
	query := url.Values{"client_id": {client.ID}, "redirect_uri": {redirectURI}, "response_type": {"code"}, "state": {"CaseSensitive-State"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(digest[:])}, "code_challenge_method": {"S256"}, "resource": {seoOrigin + "/mcp"}, "scope": {"read write"}}
	request := func(method, path string, values url.Values, signedIn bool, language int) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(values.Encode()))
		req.Host = "fastmd.test"
		req.RemoteAddr = fmt.Sprintf("192.0.2.%d:12345", language+1)
		req.Header.Set("Accept", "text/html")
		if method == "POST" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Origin", seoOrigin)
		}
		if signedIn {
			req.Header.Set("Cookie", "fastmd_session="+session)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}
	for i, locale := range seoLocales {
		t.Run(locale, func(t *testing.T) {
			lang := locale
			if locale == "zh-tw" {
				lang = "zh-TW"
			}
			prefix := seoPrefix(locale)
			for _, decision := range []string{"allow", "deny"} {
				deviceCode, userCode, err := db.CreateDevice()
				if err != nil {
					t.Fatal(err)
				}
				path := prefix + "/auth/device/"
				page := request("GET", path+"?user_code="+url.QueryEscape(userCode), nil, true, i)
				if page.Code != 200 || inspectSEO(page.Body.String()).Lang != lang {
					t.Fatal("localized device verification page unavailable", page.Code)
				}
				action, form := localizedForm(t, page.Body.String())
				if action != path || form.Get("user_code") != userCode {
					t.Fatal("device form lost its language or confirmation code")
				}
				form.Set("decision", decision)
				result := request("POST", action, form, true, i)
				if result.Code != 200 || inspectSEO(result.Body.String()).Lang != lang {
					t.Fatal("device result lost its locale", result.Code)
				}
				token, _, err := db.PollDevice(deviceCode)
				if decision == "allow" && (err != nil || token == "") || decision == "deny" && (err == nil || token != "") {
					t.Fatal("localized device decision changed approval behavior")
				}
			}
			path := prefix + "/oauth/authorize/"
			login := request("GET", path+"?"+query.Encode(), nil, false, i)
			if login.Code != 200 || inspectSEO(login.Body.String()).Lang != lang {
				t.Fatal("OAuth login must keep the chosen language")
			}
			for _, link := range inspectSEO(login.Body.String()).Languages {
				u, _ := url.Parse(link.Href)
				next, _ := url.Parse(u.Query().Get("next"))
				if next.Path != seoPrefix(strings.ToLower(link.Locale))+"/oauth/authorize/" || next.Query().Encode() != query.Encode() || u.Query().Has("lang") {
					t.Fatal("login language switch damaged the authorization return")
				}
			}
			consent := request("GET", path+"?"+query.Encode(), nil, true, i)
			if consent.Code != 200 || inspectSEO(consent.Body.String()).Lang != lang {
				t.Fatal("localized OAuth consent unavailable", consent.Code)
			}
			action, form := localizedForm(t, consent.Body.String())
			if action != path || form.Get("state") != query.Get("state") || form.Get("redirect_uri") != redirectURI {
				t.Fatal("consent form damaged authorization parameters")
			}
			form.Set("decision", "allow")
			approved := request("POST", action, form, true, i)
			callback, _ := url.Parse(approved.Header().Get("Location"))
			if approved.Code != 303 || callback.Query().Get("state") != query.Get("state") || callback.Query().Get("existing") != "KeepCASE" || callback.Query().Get("code") == "" {
				t.Fatal("localized authorization did not preserve its callback")
			}
			exchange := request("POST", "/oauth/token", url.Values{"grant_type": {"authorization_code"}, "client_id": {client.ID}, "redirect_uri": {redirectURI}, "code": {callback.Query().Get("code")}, "code_verifier": {verifier}, "resource": {seoOrigin + "/mcp"}}, false, i)
			var tokens map[string]any
			if exchange.Code != 200 || json.Unmarshal(exchange.Body.Bytes(), &tokens) != nil || tokens["access_token"] == "" || tokens["access_token"] == nil {
				t.Fatal("localized authorization broke PKCE exchange", exchange.Code)
			}
		})
	}
}

package main

import (
	"database/sql"
	"github.com/wonfull888/fastmd/internal/app"
	"github.com/wonfull888/fastmd/internal/store"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWebsiteRoutesPreserveDocumentsAndProtocols(t *testing.T) {
	path := filepath.Join(t.TempDir(), "site.db")
	db, err := store.New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = raw.Exec("INSERT INTO documents(id,content,token_hash,created_at) VALUES(?,?,?,?)", "Examples", "# Exact case", store.HashToken("fixture"), time.Now().Unix())
	raw.Close()
	if err != nil {
		t.Fatal(err)
	}
	e, err := newServerWithOptions(db, app.Options{PublicURL: "http://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	e.Logger.SetOutput(io.Discard)
	request := func(path, accept, cookie string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}
	for _, path := range []string{"/Examples", "/Examples.md"} {
		rec := request(path, "text/plain", "")
		if rec.Code != 200 || rec.Body.String() != "# Exact case" || rec.Header().Get("Location") != "" {
			t.Fatal("case-sensitive document normalized", path, rec.Code)
		}
	}
	if rec := request("/examples/", "", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Open a document") {
		t.Fatal("marketing route unavailable")
	}
	rec := request("/ZH-TW/CONNECT/MCP?next=KeepCASE", "", "")
	if rec.Code != 308 || rec.Header().Get("Location") != "/zh-tw/connect/mcp/?next=KeepCASE" {
		t.Fatal("canonical URL normalization damaged query", rec.Code, rec.Header().Get("Location"))
	}
	for _, path := range []string{"/login/", "/fr/login/"} {
		rec := request(path, "", "fastmd_language=fr")
		want := `lang="en"`
		if strings.HasPrefix(path, "/fr/") {
			want = `lang="fr"`
		}
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatal("explicit language overridden by cookie", path)
		}
	}
	if rec := request("/fr/not-a-page/", "", ""); rec.Code != 404 || !strings.Contains(rec.Body.String(), `lang="fr"`) {
		t.Fatal("missing localized page must be localized404")
	}
	for _, prefix := range []string{"", "/es", "/pt", "/de", "/fr", "/ja", "/ko", "/zh-tw", "/it", "/id"} {
		if rec := request(prefix+"/connect/skill/", "", ""); rec.Code != 404 {
			t.Fatal("retired connection page remains available", prefix, rec.Code)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatal("MCP endpoint was replaced", rec.Code)
	}
}

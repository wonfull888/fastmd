package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wonfull888/fastmd/internal/app"
	"github.com/wonfull888/fastmd/internal/store"
)

type acceptanceBearer struct{ token string }

func (a acceptanceBearer) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	request.Header.Set("Authorization", "Bearer "+a.token)
	return http.DefaultTransport.RoundTrip(request)
}
func TestRealCLIAndMCPAgainstRedesignedServer(t *testing.T) {
	db, err := store.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server := httptest.NewUnstartedServer(nil)
	origin := "http://" + server.Listener.Addr().String()
	e, err := newServerWithOptions(db, app.Options{PublicURL: origin})
	if err != nil {
		t.Fatal(err)
	}
	e.Logger.SetOutput(io.Discard)
	server.Config.Handler = e
	server.Start()
	defer server.Close()
	user, err := db.GitHubLogin(900, "client-acceptance")
	if err != nil {
		t.Fatal(err)
	}
	token, err := db.DefaultToken(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	binary := filepath.Join(directory, "fastmd")
	build := exec.Command("go", "build", "-o", binary, "../cli")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("CLI build: %v %s", err, output)
	}
	callCLI := func(args ...string) map[string]any {
		t.Helper()
		command := exec.Command(binary, append([]string{"--server", origin, "--json"}, args...)...)
		command.Dir = directory
		command.Env = append(os.Environ(), "FASTMD_API_TOKEN="+token)
		output, err := command.Output()
		if err != nil {
			t.Fatalf("CLI %s failed: %v", args[0], err)
		}
		var value map[string]any
		if err = json.Unmarshal(output, &value); err != nil {
			t.Fatalf("CLI %s did not return JSON", args[0])
		}
		return value
	}
	path := filepath.Join(directory, "input.md")
	original := "# CLI acceptance\n\n中文 😀 and code.\n"
	if err = os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	created := callCLI("push", path)
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("missing CLI document ID: %+v", created)
	}
	if got := callCLI("get", id); got["content"] != original {
		t.Fatal("CLI source mismatch")
	}
	replacement := "# Updated through CLI\n\nSame link.\n"
	_ = os.WriteFile(path, []byte(replacement), 0600)
	updated := callCLI("update", id, path)
	if updated["id"] != id || updated["url"] != created["url"] {
		t.Fatal("CLI update changed stable URL")
	}
	callCLI("whoami")
	callCLI("list")
	callCLI("usage")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "site-acceptance", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: origin + "/mcp", HTTPClient: &http.Client{Transport: acceptanceBearer{token}}, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 6 {
		t.Fatal("MCP tools unavailable on full server", err)
	}
	callMCP := func(name string, args any) map[string]any {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || result.IsError {
			t.Fatalf("MCP %s failed: %v", name, err)
		}
		raw, _ := json.Marshal(result.StructuredContent)
		var value map[string]any
		_ = json.Unmarshal(raw, &value)
		return value
	}
	if got := callMCP("get_document", map[string]string{"id": id}); got["content"] != replacement {
		t.Fatal("MCP could not read CLI result")
	}
	mcpCreated := callMCP("create_document", map[string]string{"content": "# MCP acceptance", "request_id": "site-e2e"})
	mcpID, _ := mcpCreated["id"].(string)
	if mcpID == "" {
		t.Fatal("MCP ID missing")
	}
	callMCP("update_document", map[string]string{"id": mcpID, "content": "# MCP updated"})
	callMCP("list_documents", map[string]any{"limit": 20})
	callMCP("get_usage", map[string]any{})
	callMCP("delete_document", map[string]string{"id": mcpID})
	callCLI("delete", id)
}

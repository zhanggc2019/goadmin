package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"shadmin-cli/internal/config"
)

func connect(t *testing.T, load func() (*config.Config, error)) (*mcp.ClientSession, context.Context) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	st, ct := mcp.NewInMemoryTransports()
	ss, err := New("test", load).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs, ctx
}

func TestReadOnlyTools(t *testing.T) {
	var calls atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "GET" || r.UserAgent() != "shadmin-mcp" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected auth or method")
		}
		switch r.URL.Path {
		case "/api/v1/profile":
			fmt.Fprint(w, `{"code":0,"data":{"username":"alice","email":"private","password":"private","accessToken":"private"}}`)
		case "/api/v1/system/user":
			http.Error(w, "private", 403)
		case "/api/v1/system/role":
			fmt.Fprint(w, `{"code":0,"data":[{"name":"viewer","note":"private"}]}`)
		case "/api/v1/system/activity-logs/summary":
			fmt.Fprint(w, `{"code":0,"data":[{"day":"2026-06-05","total":10}]}`)
		case "/api/v1/system/activity-logs":
			if r.URL.RawQuery != "audit=true&page=2&page_size=5&result=denied" {
				t.Errorf("bad query %s", r.URL.RawQuery)
			}
			fmt.Fprint(w, `{"code":0,"data":{"list":[{"status":403,"audit":true,"ip":"private","actor_name":"private"}]}}`)
		case "/api/v1/system/login-logs":
			if r.URL.RawQuery != "page=1&page_size=10&status=failed" {
				t.Errorf("bad query %s", r.URL.RawQuery)
			}
			fmt.Fprint(w, `{"code":0,"data":{"list":[{"status":"failed","email":"private","user_agent":"private"}]}}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer api.Close()
	cs, ctx := connect(t, func() (*config.Config, error) {
		return &config.Config{ServerURL: api.URL, AccessToken: "test-token"}, nil
	})
	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 6 {
		t.Fatalf("tools: %v %v", tools, err)
	}
	for _, tool := range tools.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("missing readOnlyHint for %s", tool.Name)
		}
	}
	for _, tc := range []struct {
		name, want string
		args       map[string]any
		failed     bool
	}{
		{"whoami", "alice", nil, false},
		{"list_users", "permission denied", nil, true},
		{"list_roles", "viewer", nil, false},
		{"activity_summary", "2026-06-05", nil, false},
		{"list_activity_logs", "403", map[string]any{"page": 2, "page_size": 5, "audit": true, "result": "denied"}, false},
		{"list_login_logs", "failed", map[string]any{"status": "failed"}, false},
		{"list_users", "page_size", map[string]any{"page_size": 51}, true},
		{"list_login_logs", "invalid status", map[string]any{"status": "other"}, true},
	} {
		args := tc.args
		if args == nil {
			args = map[string]any{}
		}
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "shadmin_" + tc.name, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		encoded, _ := json.Marshal(res)
		body := string(encoded)
		if res.IsError != tc.failed || !strings.Contains(body, tc.want) || strings.Contains(body, "private") || strings.Contains(body, "test-token") {
			t.Fatalf("%s: %s", tc.name, body)
		}
	}
	if calls.Load() != 6 {
		t.Fatalf("invalid inputs reached REST: %d", calls.Load())
	}
}

func TestConfigAndErrors(t *testing.T) {
	for _, raw := range []string{"http://example.org", "https://u:p@example.org", "file:///tmp", "https://example.org?q=1", "http://localhost.other.org"} {
		if validServer(raw) {
			t.Errorf("accepted %q", raw)
		}
	}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "secret", 500) }))
	defer api.Close()
	var loggedIn atomic.Bool
	cs, ctx := connect(t, func() (*config.Config, error) {
		if loggedIn.Load() {
			return &config.Config{ServerURL: api.URL, AccessToken: "test"}, nil
		}
		return &config.Config{}, nil
	})
	for _, want := range []string{"login", "request failed"} {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "shadmin_whoami", Arguments: map[string]any{}})
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(res)
		if !res.IsError || !strings.Contains(string(raw), want) || strings.Contains(string(raw), "secret") {
			t.Errorf("unexpected error: %s", raw)
		}
		loggedIn.Store(true)
	}
}

// Package mcpserver exposes a fixed set of typed, read-only Shadmin tools.
package mcpserver

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"shadmin-cli/internal/client"
	"shadmin-cli/internal/clierr"
	"shadmin-cli/internal/config"
)

type gateway struct {
	load  func() (*config.Config, error)
	ready chan struct{}
}

func New(version string, load func() (*config.Config, error)) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "shadmin", Version: version}, nil)
	g := &gateway{load: load, ready: make(chan struct{}, 1)}
	register[empty, account](server, g, "whoami", "Get the current account ID, username and status.", "/api/v1/profile")
	register[pageInput, page[account]](server, g, "list_users", "List account IDs, usernames and status.", "/api/v1/system/user")
	register[empty, []role](server, g, "list_roles", "List available roles and their status.", "/api/v1/system/role")
	register[activityInput, page[activity]](server, g, "list_activity_logs", "List operations or audit events, most recent first.", "/api/v1/system/activity-logs")
	register[empty, []day](server, g, "activity_summary", "Count operations, audits, failures and denials by UTC day over the last 30 days.", "/api/v1/system/activity-logs/summary")
	register[loginInput, page[login]](server, g, "list_login_logs", "List sign-in outcomes and providers without contact or network details.", "/api/v1/system/login-logs")
	return server
}

type input interface{ query() (url.Values, error) }

// Use explicit result structs so future fields in API responses are never
// automatically exposed to the model. Tool arguments cannot select a URL.
func register[In input, Out any](server *mcp.Server, g *gateway, name, description, path string) {
	closed := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "shadmin_" + name, Description: description,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closed},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		var out Out
		q, err := in.query()
		if err != nil {
			return nil, out, err
		}
		err = g.get(ctx, path, q, &out)
		return nil, out, err
	})
}

func validServer(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	return u.Scheme == "https" || (u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()))
}

func (g *gateway) get(ctx context.Context, path string, q url.Values, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// Only one request at a time can rotate the CLI refresh token. Reload on
	// each call to honor logout and changes made by the separate login command.
	select {
	case g.ready <- struct{}{}:
		defer func() { <-g.ready }()
	case <-ctx.Done():
		return ctx.Err()
	}
	cfg, err := g.load()
	if err != nil {
		return errors.New("unable to load CLI configuration")
	}
	if cfg == nil || cfg.AccessToken == "" {
		return errors.New("run shadmin-cli login first")
	}
	if !validServer(cfg.ServerURL) {
		return errors.New("configure an HTTPS or loopback Shadmin server")
	}
	c, err := client.New(cfg)
	if err != nil {
		return errors.New("invalid CLI configuration")
	}
	c.UserAgent = "shadmin-mcp"
	c.HTTP.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	err = c.Do(ctx, http.MethodGet, path, q, nil, out)
	// REST errors may include request URLs or parts of a raw response.
	switch clierr.ExitCode(err) {
	case clierr.ExitOK:
		return nil
	case clierr.ExitForbidden:
		return errors.New("permission denied for this tool")
	case clierr.ExitUnauth:
		return errors.New("session expired, run shadmin-cli login")
	default:
		return errors.New("Shadmin request failed")
	}
}

package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"shadmin/domain"
	"shadmin/internal/constants"

	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
)

type ActivityRecorder interface {
	Record(context.Context, domain.ActivityLog) error
}

// ActivityLog runs outside authentication to include denied requests. A template
// and a validated entity ID are sufficient. Never copy raw URLs, payloads or tokens.
func ActivityLog(recorder ActivityRecorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		defer func() {
			failure := recover()
			status := c.Writer.Status()
			if failure != nil {
				status = http.StatusInternalServerError
			}
			method := c.Request.Method
			// Client identification is informational only. Never use it to authorize a request.
			source := "api"
			if c.Request.UserAgent() == "shadmin-mcp" {
				source = "mcp"
			}
			if source == "mcp" || status >= 400 || (method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions) {
				route := c.FullPath()
				actor := c.GetString(constants.UserID)
				target := ""
				if id, err := xid.FromString(c.Param("id")); err == nil {
					target = id.String()
				} else if strings.HasPrefix(route, "/api/v1/profile") {
					target = actor
				}
				event := domain.ActivityLog{
					OccurredAt: start, DurationMS: time.Since(start).Milliseconds(),
					ActorID: actor, ActorName: c.GetString(constants.UserName),
					Method: method, Route: route, TargetID: target, IP: c.ClientIP(),
					Status: status, Source: source, Audit: source == "mcp" || requiresAudit(route, method, status),
				}
				if err := recorder.Record(c.Request.Context(), event); err != nil {
					slog.Error("failed to append activity log", "route", route, "status", status, "error", err)
				}
			}
			if failure != nil {
				panic(failure)
			}
		}()
		c.Next()
	}
}

// Audit is a subset of operations. Include access failures, destructive
// operations, identity and authorization changes, and server errors.
func requiresAudit(route, method string, status int) bool {
	if method == http.MethodDelete || status == 401 || status == 403 || status >= 500 {
		return true
	}
	for _, prefix := range []string{"/api/v1/system/user", "/api/v1/system/role", "/api/v1/system/menu", "/api/v1/profile/password", "/api/v1/auth/device/activate"} {
		if route == prefix || strings.HasPrefix(route, prefix+"/") {
			return true
		}
	}
	return false
}

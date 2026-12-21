package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"shadmin/domain"
	"shadmin/internal/constants"

	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
)

type testRecorder struct{ events []domain.ActivityLog }

func (r *testRecorder) Record(_ context.Context, event domain.ActivityLog) error {
	r.events = append(r.events, event)
	return errors.New("unavailable") // must not replace the handler response
}

func TestMCPSuccessfulReadIsAudited(t *testing.T) {
	r := new(testRecorder)
	router := gin.New()
	router.Use(ActivityLog(r))
	router.GET("/api/v1/profile", func(c *gin.Context) { c.Set(constants.UserID, "verified"); c.JSON(200, gin.H{"private": "value"}) })
	req := httptest.NewRequest("GET", "/api/v1/profile", nil)
	req.Header.Set("User-Agent", "shadmin-mcp")
	router.ServeHTTP(httptest.NewRecorder(), req)
	if len(r.events) != 1 || !r.events[0].Audit || r.events[0].Source != "mcp" || r.events[0].ActorID != "verified" {
		t.Fatalf("unexpected events: %+v", r.events)
	}
}

func TestActivityLog(t *testing.T) {
	id := xid.New().String()
	for _, test := range []struct {
		method, route, target string
		status                int
		audit, skip           bool
	}{
		{"GET", "/system/activity-logs", "", 200, false, true},
		{"GET", "/system/role", "", 403, true, false},
		{"GET", "/resources", "", 401, true, false},
		{"POST", "/system/dict/types", "", 201, false, false},
		{"PUT", "/system/role/:id", id, 200, true, false},
		{"PUT", "/system/dict/types/:id", "secret-id", 400, false, false},
		{"PUT", "/profile/password", "", 200, true, false},
		{"DELETE", "/system/login-logs", "", 204, true, false},
		{"POST", "/system/department", "", 500, true, false},
	} {
		t.Run(test.method+test.route, func(t *testing.T) {
			r := new(testRecorder)
			router := gin.New()
			router.Use(Recovery(), ActivityLog(r))
			route := "/api/v1" + test.route
			router.Handle(test.method, route, func(c *gin.Context) {
				if test.status == 401 {
					c.AbortWithStatus(401)
					return
				}
				c.Set(constants.UserID, "actor")
				c.Set(constants.UserName, "admin")
				if test.status == 500 {
					panic("test")
				}
				c.AbortWithStatus(test.status)
			})
			req := httptest.NewRequest(test.method, strings.ReplaceAll(route, ":id", test.target)+"?password=secret-query", strings.NewReader("secret-body"))
			req.Header.Set("Authorization", "Bearer secret-token")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != test.status {
				t.Fatalf("HTTP status %d", w.Code)
			}
			if test.skip {
				if len(r.events) != 0 {
					t.Fatal("read generated noise")
				}
				return
			}
			if len(r.events) != 1 {
				t.Fatalf("unexpected events: %+v", r.events)
			}
			e := r.events[0]
			encoded, _ := json.Marshal(e)
			if e.Audit != test.audit || e.Status != test.status || e.Route != route || e.Method != test.method || strings.Contains(string(encoded), "secret") || (test.target == id && e.TargetID != id) || (test.status == 401) != (e.ActorID == "") {
				t.Fatalf("unexpected entry %s", encoded)
			}
		})
	}
}

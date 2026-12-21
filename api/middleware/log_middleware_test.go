package middleware

import (
	"bytes"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLogMiddlewareKeepsSecretsOutOfConsole(t *testing.T) {
	var out bytes.Buffer
	original := slog.Default()
	defer slog.SetDefault(original)
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	engine := gin.New()
	engine.Use(LogMiddleware())
	engine.POST("/auth/:id", func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil || string(body) != "secret-body" {
			t.Fatal("request body changed")
		}
		c.String(200, "secret-response")
	})
	req := httptest.NewRequest("POST", "/auth/secret-id?code=secret-query", strings.NewReader("secret-body"))
	req.Header.Set("Authorization", "Bearer secret-token")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Body.String() != "secret-response" || !strings.Contains(out.String(), "/auth/:id") || strings.Contains(out.String(), "secret") {
		t.Fatalf("unsafe or missing log: %s", out.String())
	}
}

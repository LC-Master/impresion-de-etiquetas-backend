package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestRequestLogger(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	t.Cleanup(func() {
		slog.SetDefault(prev)
	})

	e := echo.New()
	e.Use(RequestLogger())
	e.GET("/ok", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	e.GET("/fail", func(c *echo.Context) error {
		return errors.New("boom")
	})

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantLevel  string
	}{
		{name: "200 logs info", path: "/ok", wantStatus: http.StatusOK, wantLevel: "INFO"},
		{name: "404 logs warn", path: "/missing", wantStatus: http.StatusNotFound, wantLevel: "WARN"},
		{name: "500 logs error", path: "/fail", wantStatus: http.StatusInternalServerError, wantLevel: "ERROR"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf.Reset()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Bearer super-secret-token")
			req.Header.Set("User-Agent", "test-agent")
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}

			raw := strings.TrimSpace(buf.String())
			if raw == "" {
				t.Fatalf("expected log line, got empty output")
			}
			if strings.Contains(raw, "super-secret-token") {
				t.Fatalf("log leaked authorization token: %s", raw)
			}

			var entry map[string]any
			if err := json.Unmarshal([]byte(raw), &entry); err != nil {
				t.Fatalf("expected valid json log, got error %v: %s", err, raw)
			}
			if entry["msg"] != "http_request" {
				t.Fatalf("expected msg http_request, got %v", entry["msg"])
			}
			if entry["level"] != tc.wantLevel {
				t.Fatalf("expected level %s, got %v", tc.wantLevel, entry["level"])
			}
			if int(entry["status"].(float64)) != tc.wantStatus {
				t.Fatalf("expected logged status %d, got %v", tc.wantStatus, entry["status"])
			}
			if entry["path"] != tc.path {
				t.Fatalf("expected logged path %s, got %v", tc.path, entry["path"])
			}
		})
	}
}

package servercontrol

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jhalter/mobius/hotline"
	"github.com/jhalter/mobius/internal/htln/modules"
)

func testServer(t *testing.T) *hotline.Server {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv, err := hotline.NewServer(hotline.WithLogger(logger))
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	return srv
}

func TestBroadcastHandler(t *testing.T) {
	handler := broadcastHandler(testServer(t))

	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"valid message", `{"message":"hello everyone"}`, http.StatusOK, `{"msg":"broadcast sent"}`},
		{"invalid JSON", `{bad`, http.StatusBadRequest, "invalid request\n"},
		{"empty message", `{"message":""}`, http.StatusBadRequest, "message required\n"},
		{"missing message", `{}`, http.StatusBadRequest, "message required\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/broadcast", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status: got %d, want %d", rec.Code, tc.wantStatus)
			}
			if rec.Body.String() != tc.wantBody {
				t.Fatalf("body: got %q, want %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

func TestModuleRegistersBroadcastRoute(t *testing.T) {
	var found *modules.Module
	for _, m := range modules.Default.Registered() {
		if m.Name == "server-control" {
			found = &m
			break
		}
	}
	if found == nil {
		t.Fatal("server-control module did not register itself")
	}
	if found.Version == "" || found.Description == "" || found.Provides == "" {
		t.Fatalf("module metadata incomplete: %+v", found)
	}
	srv := testServer(t)
	routes := found.Routes(&modules.Host{Server: srv, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if len(routes) != 1 || routes[0].Pattern != "/api/v1/broadcast" {
		t.Fatalf("expected one /api/v1/broadcast route, got %+v", routes)
	}
}

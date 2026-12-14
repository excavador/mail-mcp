package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A client that connected before a restart must still be served after it, on
// both endpoints.
func TestClientSurvivesAServerRestart(t *testing.T) {
	newHandler := func() *http.ServeMux {
		s := mcp.NewServer(&mcp.Implementation{Name: "server", Version: "0"}, nil)
		mcp.AddTool(s, &mcp.Tool{Name: "ping", Description: "ping"}, func(
			context.Context, *mcp.CallToolRequest, struct{},
		) (*mcp.CallToolResult, any, error) {
			return &mcp.CallToolResult{}, nil, nil
		})

		return newMCPMux(slog.New(slog.NewTextHandler(io.Discard, nil)), true, s, s)
	}

	var current atomic.Pointer[http.ServeMux]
	current.Store(newHandler())

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current.Load().ServeHTTP(w, r)
	}))
	defer srv.Close()

	for _, path := range []string{"/mcp", "/mcp-admin"} {
		client := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "0"}, nil)

		session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: srv.URL + path}, nil)
		if err != nil {
			t.Fatal(err)
		}

		current.Store(newHandler()) // the restart

		if _, err := session.ListTools(t.Context(), nil); err != nil {
			t.Fatalf("%s: list tools after a restart: %v", path, err)
		}
		_ = session.Close()
	}
}

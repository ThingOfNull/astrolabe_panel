package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"astrolabe/internal/config"
	"astrolabe/internal/events"
	"astrolabe/internal/mcp"
	"astrolabe/internal/probe"
	"astrolabe/internal/store"
)

func TestMCPHTTPStreamableAndAuth(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{DBPath: filepath.Join(t.TempDir(), "mcp_http.db")})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	hub := events.NewHub()
	defer hub.Close()
	sched := probe.NewScheduler(st, probe.Options{DefaultIntervalSec: 30, DefaultTimeoutSec: 2})
	srv := mcp.NewServer(mcp.Deps{
		Version:   "test",
		Store:     st,
		Hub:       hub,
		Scheduler: sched,
	})

	liveCfg := config.MCPConfig{Enabled: true, APIKey: "secret-token"}
	r, err := New(Options{
		Events:      hub,
		Store:       st,
		MCPServer:   srv,
		MCPConfigFn: func() config.MCPConfig { return liveCfg },
	})
	if err != nil {
		t.Fatalf("new router: %v", err)
	}

	// Missing token -> 401.
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w.Code)
	}

	// Valid Bearer token -> initialize succeeds + returns Mcp-Session-Id.
	req = httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret-token")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on initialize, got %d body=%s", w.Code, w.Body.String())
	}
	if w.Header().Get("Mcp-Session-Id") == "" {
		t.Fatalf("expected Mcp-Session-Id header")
	}

	// GET /mcp discovery works with X-API-Key.
	req = httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set("X-API-Key", "secret-token")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /mcp, got %d", w.Code)
	}
	var disc map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &disc); err != nil {
		t.Fatalf("decode discovery: %v", err)
	}
	if disc["name"] != mcp.ServerName {
		t.Fatalf("unexpected discovery name: %v", disc["name"])
	}

	// Empty batch returns 400 JSON-RPC -32600.
	req = httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`[]`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret-token")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on empty batch, got %d", w.Code)
	}

	// Strict SSE-only Accept on POST /mcp wraps response in SSE event envelope.
	req = httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":9,"method":"ping"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer secret-token")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte("event: message")) {
		t.Fatalf("expected SSE envelope, got code=%d body=%s", w.Code, w.Body.String())
	}

	// Disabled MCP returns 503.
	liveCfg.Enabled = false
	req = httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":2,"method":"ping"}`))
	req.Header.Set("Authorization", "Bearer secret-token")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when disabled, got %d", w.Code)
	}
}

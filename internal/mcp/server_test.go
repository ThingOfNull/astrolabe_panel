package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"astrolabe/internal/events"
	"astrolabe/internal/probe"
	"astrolabe/internal/store"
)

func newTestServer(t *testing.T) (*Server, *store.Store, *events.Hub) {
	t.Helper()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(ctx, store.Options{DBPath: dbPath})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	hub := events.NewHub()
	t.Cleanup(hub.Close)
	sched := probe.NewScheduler(st, probe.Options{DefaultIntervalSec: 30, DefaultTimeoutSec: 2})
	sched.SetHub(hub)

	srv := NewServer(Deps{
		Version:   "test-v2",
		Store:     st,
		Hub:       hub,
		Scheduler: sched,
	})
	return srv, st, hub
}

func TestMCPHandshakeAndToolsList(t *testing.T) {
	srv, _, _ := newTestServer(t)
	ctx := context.Background()

	respBytes, isNotif, sid := srv.HandleRequest(ctx, []byte(`{
		"jsonrpc":"2.0",
		"id":1,
		"method":"initialize",
		"params":{"protocolVersion":"2025-03-26","clientInfo":{"name":"test"}}
	}`))
	if isNotif || sid == "" {
		t.Fatalf("expected non-notification with session id, got isNotif=%v sid=%q", isNotif, sid)
	}
	var initResp struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
			ServerInfo      struct {
				Name string `json:"name"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal(respBytes, &initResp); err != nil {
		t.Fatalf("unmarshal init: %v", err)
	}
	if initResp.Result.ProtocolVersion != "2025-03-26" || initResp.Result.ServerInfo.Name != ServerName {
		t.Fatalf("unexpected init result: %+v", initResp.Result)
	}

	// Notification produces no response body.
	notifResp, isNotif, _ := srv.HandleRequest(ctx, []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	if !isNotif || len(notifResp) != 0 {
		t.Fatalf("expected notification with empty response")
	}

	// tools/list returns all 9 tools.
	listBytes, _, _ := srv.HandleRequest(ctx, []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	var listResp struct {
		Result struct {
			Tools []ToolDefinition `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(listBytes, &listResp); err != nil {
		t.Fatalf("unmarshal tools/list: %v", err)
	}
	if len(listResp.Result.Tools) < 9 {
		t.Fatalf("expected at least 9 tools, got %d", len(listResp.Result.Tools))
	}
}

func TestMCPAppCRUDAndScalablePlacement(t *testing.T) {
	srv, _, hub := newTestServer(t)
	ctx := context.Background()
	sub := hub.Subscribe(ctx)
	defer sub.Close()

	// Add 25 apps in a row — must NEVER fail with overlap even well past 192x108!
	for i := 1; i <= 25; i++ {
		args := fmt.Sprintf(`{
			"title": "App %02d",
			"url": "http://192.168.10.101:%d",
			"description": "Auto-deployed service #%d",
			"category": "自建应用",
			"tags": ["docker", "auto"],
			"probe_enabled": false
		}`, i, 3000+i, i)
		res, err := srv.CallToolDirect(ctx, "add_app", json.RawMessage(args))
		if err != nil {
			t.Fatalf("add_app #%d failed: %v", i, err)
		}
		m := res.(map[string]any)
		if created, _ := m["created"].(bool); !created {
			t.Fatalf("expected created=true for app #%d, got %+v", i, m)
		}
	}

	// Verify SSE received widget.created event.
	select {
	case ev := <-sub.Events():
		if ev.Type != events.TypeWidgetCreated {
			t.Fatalf("expected widget.created event, got %s", ev.Type)
		}
	default:
		t.Fatalf("expected at least one SSE event")
	}

	// Duplicate URL detection without upsert.
	dupRes, err := srv.CallToolDirect(ctx, "add_app", json.RawMessage(`{
		"title": "App 01 Copy",
		"url": "http://192.168.10.101:3001/",
		"probe_enabled": false
	}`))
	if err != nil {
		t.Fatalf("dup check err: %v", err)
	}
	dupMap := dupRes.(map[string]any)
	if dup, _ := dupMap["duplicate"].(bool); !dup {
		t.Fatalf("expected duplicate=true, got %+v", dupMap)
	}

	// Upsert updates existing entry in place.
	upRes, err := srv.CallToolDirect(ctx, "add_app", json.RawMessage(`{
		"title": "App 01 Updated",
		"url": "http://192.168.10.101:3001",
		"description": "Updated desc",
		"pinned": true,
		"probe_enabled": false,
		"upsert": true
	}`))
	if err != nil {
		t.Fatalf("upsert err: %v", err)
	}
	upMap := upRes.(map[string]any)
	if ok, _ := upMap["upserted"].(bool); !ok {
		t.Fatalf("expected upserted=true, got %+v", upMap)
	}

	// get_network_inventory groups all 25 ports cleanly under 192.168.10.101.
	inv, err := srv.CallToolDirect(ctx, "get_network_inventory", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("inventory err: %v", err)
	}
	invMap := inv.(map[string]any)
	if invMap["host_count"].(int) != 1 {
		t.Fatalf("expected 1 host, got %v", invMap["host_count"])
	}

	// arrange_apps writes deterministic sort orders.
	arr, err := srv.CallToolDirect(ctx, "arrange_apps", json.RawMessage(`{"strategy":"smart","auto_categorize":true}`))
	if err != nil {
		t.Fatalf("arrange err: %v", err)
	}
	if arr.(map[string]any)["total_apps"].(int) != 25 {
		t.Fatalf("expected 25 arranged apps, got %+v", arr)
	}

	// remove_app by URL works.
	delRes, err := srv.CallToolDirect(ctx, "remove_app", json.RawMessage(`{"url":"http://192.168.10.101:3025"}`))
	if err != nil {
		t.Fatalf("remove_app err: %v", err)
	}
	if del, _ := delRes.(map[string]any)["deleted"].(bool); !del {
		t.Fatalf("expected deleted=true, got %+v", delRes)
	}

	// list_apps now returns 24 apps.
	listRes, err := srv.CallToolDirect(ctx, "list_apps", json.RawMessage(`{"host":"192.168.10.101"}`))
	if err != nil {
		t.Fatalf("list_apps err: %v", err)
	}
	if listRes.(map[string]any)["total"].(int) != 24 {
		t.Fatalf("expected 24 apps after delete, got %+v", listRes)
	}
}

func TestMCPRound1EdgeCasesAndRaceSafety(t *testing.T) {
	srv, st, _ := newTestServer(t)
	ctx := context.Background()

	// 1. Concurrent PushToSSESession + CloseSSESession must never panic or race.
	for i := 0; i < 40; i++ {
		sid, _ := srv.CreateSSESession()
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				srv.PushToSSESession(sid, []byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
			}
		}()
		go func() {
			defer wg.Done()
			srv.CloseSSESession(sid)
		}()
		wg.Wait()
	}

	// 2. probe_apps on a non-link widget must NOT nil-deref panic.
	wType := store.WidgetTypeClock
	x, y, w, h := 1, 1, 20, 10
	rawCfg := json.RawMessage(`{"variant":"flip"}`)
	clockW, err := st.CreateWidget(ctx, store.WidgetInput{
		Type: &wType, X: &x, Y: &y, W: &w, H: &h, Config: &rawCfg,
	})
	if err != nil {
		t.Fatalf("create clock: %v", err)
	}
	probeRes, err := srv.CallToolDirect(ctx, "probe_apps", json.RawMessage(fmt.Sprintf(`{"id":%d}`, clockW.ID)))
	if err != nil {
		t.Fatalf("probe non-link returned err: %v", err)
	}
	if probeRes.(map[string]any)["status"] != probe.StatusUnknown {
		t.Fatalf("expected unknown status for clock, got %+v", probeRes)
	}

	// 3. Bare icon name auto-prefixes mdi:, and update_app rejects empty title.
	addRes, err := srv.CallToolDirect(ctx, "add_app", json.RawMessage(`{
		"title": "DockerUI",
		"url": "http://192.168.10.101:9000",
		"icon": "docker",
		"probe_enabled": false
	}`))
	if err != nil {
		t.Fatalf("add_app bare icon err: %v", err)
	}
	app := addRes.(map[string]any)["app"].(AppSnapshot)
	if app.IconValue != "mdi:docker" {
		t.Fatalf("expected auto-prefixed mdi:docker, got %q", app.IconValue)
	}
	if _, err := srv.CallToolDirect(ctx, "update_app", json.RawMessage(fmt.Sprintf(`{"id":%d,"title":"   "}`, app.ID))); err == nil {
		t.Fatalf("expected error when updating title to blank")
	}
}

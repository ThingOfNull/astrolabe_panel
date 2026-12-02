package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"astrolabe/internal/events"
	"astrolabe/internal/probe"
	"astrolabe/internal/store"
	"astrolabe/internal/store/models"
)

var errResourceNotFound = errors.New("mcp: resource not found")

func (s *Server) registerTools() {
	s.addTool(ToolDefinition{
		Name:        "get_dashboard_layout",
		Description: "Return the full Astrolabe dashboard state: board theme/metadata, all system widgets (clock/search/weather/gauges/charts), all navigation apps (with descriptions, categories, tags, icons, IPs, ports, and live probe status), category breakdown, and IP inventory.",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}, s.toolGetDashboardLayout)

	s.addTool(ToolDefinition{
		Name:        "list_apps",
		Description: "List navigation apps on the dashboard with titles, URLs, hosts/IPs, ports, descriptions, categories, tags, icons, pinned state, and live reachability/latency. Supports optional filtering by category, host IP, status, or keyword.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"category":    map[string]any{"type": "string", "description": "Filter by category name (matches explicit or inferred category)."},
				"host":        map[string]any{"type": "string", "description": "Filter by host/IP substring, e.g. '192.168.10.101'."},
				"status":      map[string]any{"type": "string", "enum": []string{"ok", "down", "disabled", "unknown"}, "description": "Filter by probe status."},
				"search":      map[string]any{"type": "string", "description": "Keyword search across title, URL, description, category, and tags."},
				"pinned_only": map[string]any{"type": "boolean", "description": "If true, return only pinned apps."},
				"sort_by":     map[string]any{"type": "string", "enum": []string{"smart", "category", "status", "ip", "name"}, "description": "Sort strategy (default: 'smart')."},
			},
		},
	}, s.toolListApps)

	s.addTool(ToolDefinition{
		Name:        "get_network_inventory",
		Description: "List every host/IP and port currently used by dashboard apps and telemetry data sources, grouped by IP/host. Ideal for checking occupied ports before deploying a new NAS/Docker app.",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}, s.toolGetNetworkInventory)

	s.addTool(ToolDefinition{
		Name:        "add_app",
		Description: "Add a new web app to the Astrolabe navigation dashboard (with icon, description, category, tags, accent color, and auto-probe). Automatically assigns a non-overlapping layout slot, triggers an immediate reachability probe, and pushes a live SSE update to open browsers. If an app with the same URL already exists, returns a duplicate notice unless upsert=true.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"title", "url"},
			"properties": map[string]any{
				"title":           map[string]any{"type": "string", "description": "Display name of the app, e.g. 'Memos' or 'Open WebUI'."},
				"url":             map[string]any{"type": "string", "description": "Full HTTP/HTTPS URL, e.g. 'http://192.168.10.101:5230'."},
				"description":     map[string]any{"type": "string", "description": "Concise 1-line description explaining what the app does."},
				"category":        map[string]any{"type": "string", "description": "Category group (e.g. '自建应用', 'AI 与开发', '存储与运维', '网络与路由', '媒体影音', '下载工具', '系统监控', '智能家居', or custom). Auto-inferred if omitted."},
				"tags":            map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional searchable tags, e.g. ['docker', 'notes', 'ai']."},
				"icon":            map[string]any{"type": "string", "description": "Iconify ID (e.g. 'mdi:robot-outline', 'simple-icons:docker'), uploaded path ('/uploads/...'), or remote image URL. Use search_icons first to verify Iconify IDs; auto-suggested if omitted."},
				"accent_color":    map[string]any{"type": "string", "description": "Optional hex accent color for the app icon badge, e.g. '#38bdf8'."},
				"pinned":          map[string]any{"type": "boolean", "description": "Pin this app to the featured top strip (default: false)."},
				"sort_order":      map[string]any{"type": "integer", "description": "Optional manual sort weight (lower appears earlier)."},
				"probe_enabled":   map[string]any{"type": "boolean", "description": "Enable automatic HTTP/TCP reachability probing (default: true)."},
				"probe_type":      map[string]any{"type": "string", "enum": []string{"http", "tcp"}, "description": "Probe protocol (default: 'http')."},
				"open_in_new_tab": map[string]any{"type": "boolean", "description": "Open link in a new browser tab (default: true)."},
				"upsert":          map[string]any{"type": "boolean", "description": "If true and an app with the same normalized URL exists, update it in place instead of returning a duplicate warning."},
			},
		},
	}, s.toolAddApp)

	s.addTool(ToolDefinition{
		Name:        "update_app",
		Description: "Update an existing navigation app's metadata (title, url, description, category, tags, icon, accent_color, pinned, sort_order, probe_enabled) by widget id or matching current url/title. Pushes a live SSE update.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":              map[string]any{"type": "integer", "description": "Widget ID of the app to update."},
				"match_url":       map[string]any{"type": "string", "description": "Alternative lookup: match an existing app by its current URL."},
				"match_title":     map[string]any{"type": "string", "description": "Alternative lookup: match an existing app by its exact title (case-insensitive)."},
				"title":           map[string]any{"type": "string"},
				"url":             map[string]any{"type": "string"},
				"description":     map[string]any{"type": "string"},
				"category":        map[string]any{"type": "string"},
				"tags":            map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"icon":            map[string]any{"type": "string"},
				"accent_color":    map[string]any{"type": "string"},
				"pinned":          map[string]any{"type": "boolean"},
				"sort_order":      map[string]any{"type": "integer"},
				"probe_enabled":   map[string]any{"type": "boolean"},
				"probe_type":      map[string]any{"type": "string", "enum": []string{"http", "tcp"}},
				"open_in_new_tab": map[string]any{"type": "boolean"},
			},
		},
	}, s.toolUpdateApp)

	s.addTool(ToolDefinition{
		Name:        "remove_app",
		Description: "Remove a navigation app from the dashboard by widget id or exact URL. Broadcasts a live SSE delete event.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":  map[string]any{"type": "integer", "description": "Widget ID of the app to remove."},
				"url": map[string]any{"type": "string", "description": "Exact URL of the app to remove (used when id is omitted)."},
			},
		},
	}, s.toolRemoveApp)

	s.addTool(ToolDefinition{
		Name:        "arrange_apps",
		Description: "Organize navigation apps cleanly: optionally persist inferred categories for uncategorized apps and assign deterministic sort_order values according to a strategy ('smart', 'category', 'status', 'ip', 'name').",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"strategy":        map[string]any{"type": "string", "enum": []string{"smart", "category", "status", "ip", "name"}, "description": "Ordering strategy (default: 'smart')."},
				"auto_categorize": map[string]any{"type": "boolean", "description": "If true, persist inferred category onto apps whose category is currently empty."},
			},
		},
	}, s.toolArrangeApps)

	s.addTool(ToolDefinition{
		Name:        "probe_apps",
		Description: "Run an immediate reachability probe on one app (by id), an ad-hoc URL, or all probe-enabled apps on the dashboard.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":  map[string]any{"type": "integer", "description": "Probe a single app widget by ID."},
				"url": map[string]any{"type": "string", "description": "Ad-hoc HTTP/HTTPS URL to test reachability without saving."},
			},
		},
	}, s.toolProbeApps)

	s.addTool(ToolDefinition{
		Name:        "search_icons",
		Description: "Search Iconify via the NAS backend proxy for valid icon IDs (e.g. 'mdi:docker', 'simple-icons:jellyfin') before calling add_app or update_app.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"query"},
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "English keyword to search icons, e.g. 'docker', 'database', 'robot', 'notes'."},
				"limit": map[string]any{"type": "integer", "description": "Maximum number of icon IDs to return (default: 15, max: 50)."},
			},
		},
	}, s.toolSearchIcons)
}

func (s *Server) addTool(def ToolDefinition, fn ToolHandler) {
	s.tools = append(s.tools, def)
	s.handlers[def.Name] = fn
}

func (s *Server) registerResources() {
	s.resources = []ResourceDefinition{
		{
			URI:         "astrolabe://board/layout",
			Name:        "Dashboard Layout",
			Description: "Complete Astrolabe dashboard layout, widgets, apps, and network inventory",
			MimeType:    "application/json",
		},
		{
			URI:         "astrolabe://apps",
			Name:        "Navigation Apps",
			Description: "All registered navigation apps with metadata, categories, IPs, and probe status",
			MimeType:    "application/json",
		},
		{
			URI:         "astrolabe://network/inventory",
			Name:        "Network IP & Port Inventory",
			Description: "Hosts, IPs, and ports currently occupied across apps and telemetry data sources",
			MimeType:    "application/json",
		},
	}
}

func (s *Server) readResource(ctx context.Context, uri string) (any, error) {
	switch uri {
	case "astrolabe://board/layout":
		return s.toolGetDashboardLayout(ctx, json.RawMessage("{}"))
	case "astrolabe://apps":
		return s.toolListApps(ctx, json.RawMessage("{}"))
	case "astrolabe://network/inventory":
		return s.toolGetNetworkInventory(ctx, json.RawMessage("{}"))
	default:
		return nil, fmt.Errorf("%w: %s", errResourceNotFound, uri)
	}
}

func (s *Server) registerPrompts() {
	s.prompts = []PromptDefinition{
		{
			Name:        "register_new_app",
			Description: "Guided workflow for registering a newly built & deployed app onto Astrolabe Panel with verified icon, concise description, and proper category.",
			Arguments: []PromptArgument{
				{Name: "app_name", Description: "Name of the newly deployed app", Required: true},
				{Name: "url", Description: "Live URL of the app (e.g. http://192.168.10.101:3000)", Required: true},
				{Name: "summary", Description: "Brief summary of what the app does", Required: false},
			},
		},
	}
}

func (s *Server) getPrompt(name string, args map[string]string) (map[string]any, error) {
	if name != "register_new_app" {
		return nil, fmt.Errorf("unknown prompt: %s", name)
	}
	appName := strings.TrimSpace(args["app_name"])
	appURL := strings.TrimSpace(args["url"])
	summary := strings.TrimSpace(args["summary"])
	text := fmt.Sprintf(
		"Please register the newly deployed app on Astrolabe Panel:\n"+
			"- App Name: %s\n- URL: %s\n- Summary: %s\n\n"+
			"Steps:\n"+
			"1. Call `get_network_inventory` or `list_apps` to verify there is no conflicting entry for this URL.\n"+
			"2. Call `search_icons` with a relevant keyword to pick a clean Iconify icon ID.\n"+
			"3. Call `add_app` with `title`, `url`, a concise 1-line Chinese `description`, an appropriate `category` (e.g. '自建应用' or 'AI 与开发'), relevant `tags`, and the verified `icon`.\n"+
			"4. Confirm the returned probe status and report the live card details.",
		appName, appURL, summary,
	)
	return map[string]any{
		"description": "Workflow to register a newly built app on Astrolabe Panel",
		"messages": []map[string]any{
			{
				"role": "user",
				"content": map[string]any{
					"type": "text",
					"text": text,
				},
			},
		},
	}, nil
}

// ---- Tool Implementations ----

func (s *Server) loadProbeMap(ctx context.Context) map[int64]models.ProbeStatus {
	out := make(map[int64]models.ProbeStatus)
	if s.deps.Scheduler == nil {
		return out
	}
	rows, err := s.deps.Scheduler.ListStatuses(ctx, nil)
	if err != nil {
		return out
	}
	for _, r := range rows {
		out[r.WidgetID] = r
	}
	return out
}

func (s *Server) collectAppsAndWidgets(ctx context.Context) (apps []AppSnapshot, systemWidgets []map[string]any, rawWidgets []store.WidgetView, err error) {
	if s.deps.Store == nil {
		return nil, nil, nil, errors.New("store unavailable")
	}
	rawWidgets, err = s.deps.Store.ListWidgets(ctx, store.DefaultBoardID)
	if err != nil {
		return nil, nil, nil, err
	}
	probeMap := s.loadProbeMap(ctx)
	apps = make([]AppSnapshot, 0)
	systemWidgets = make([]map[string]any, 0)
	for _, w := range rawWidgets {
		if w.Type == store.WidgetTypeLink {
			ps, ok := probeMap[w.ID]
			st := "unknown"
			lat := -1
			if ok {
				st = ps.Status
				lat = ps.LatencyMs
			}
			apps = append(apps, ExtractAppSnapshot(w, st, lat))
			continue
		}
		cfg := LinkConfigMap(w.Config)
		title := strField(cfg, "title")
		if title == "" && w.Type == store.WidgetTypeWeather {
			title = strField(cfg, "city_label")
		}
		systemWidgets = append(systemWidgets, map[string]any{
			"id":             w.ID,
			"type":           w.Type,
			"title":          title,
			"data_source_id": w.DataSourceID,
			"geometry":       Rect{X: w.X, Y: w.Y, W: w.W, H: w.H},
		})
	}
	return apps, systemWidgets, rawWidgets, nil
}

func (s *Server) buildNetworkInventory(ctx context.Context, apps []AppSnapshot) map[string]any {
	type hostService struct {
		Kind      string `json:"kind"`
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Port      string `json:"port"`
		Scheme    string `json:"scheme"`
		URL       string `json:"url"`
		Category  string `json:"category,omitempty"`
		Status    string `json:"status"`
		LatencyMs int    `json:"latency_ms,omitempty"`
	}
	type hostEntry struct {
		Host     string        `json:"host"`
		IsIP     bool          `json:"is_ip"`
		Ports    []string      `json:"ports"`
		Services []hostService `json:"services"`
	}

	byHost := make(map[string]*hostEntry)
	portSeen := make(map[string]map[string]struct{})
	ensureHost := func(host string) *hostEntry {
		h := strings.TrimSpace(host)
		if h == "" {
			h = "(local)"
		}
		if e, ok := byHost[h]; ok {
			return e
		}
		e := &hostEntry{
			Host:     h,
			IsIP:     IsIPAddress(h),
			Ports:    []string{},
			Services: []hostService{},
		}
		byHost[h] = e
		portSeen[h] = make(map[string]struct{})
		return e
	}

	for _, a := range apps {
		entry := ensureHost(a.Host)
		if a.Port != "" {
			if _, ok := portSeen[entry.Host][a.Port]; !ok {
				portSeen[entry.Host][a.Port] = struct{}{}
				entry.Ports = append(entry.Ports, a.Port)
			}
		}
		entry.Services = append(entry.Services, hostService{
			Kind:      "app",
			ID:        a.ID,
			Title:     a.Title,
			Port:      a.Port,
			Scheme:    a.Scheme,
			URL:       a.URL,
			Category:  a.InferredCategory,
			Status:    a.Status,
			LatencyMs: a.LatencyMs,
		})
	}

	var datasources []map[string]any
	if s.deps.Store != nil {
		if dss, err := s.deps.Store.ListDataSources(ctx); err == nil {
			for _, ds := range dss {
				datasources = append(datasources, map[string]any{
					"id":          ds.ID,
					"name":        ds.Name,
					"type":        ds.Type,
					"endpoint":    ds.Endpoint,
					"last_health": ds.LastHealth,
				})
				if strings.HasPrefix(ds.Endpoint, "http://") || strings.HasPrefix(ds.Endpoint, "https://") {
					parts := ParseURLParts(ds.Endpoint)
					entry := ensureHost(parts.Host)
					if parts.Port != "" {
						if _, ok := portSeen[entry.Host][parts.Port]; !ok {
							portSeen[entry.Host][parts.Port] = struct{}{}
							entry.Ports = append(entry.Ports, parts.Port)
						}
					}
					entry.Services = append(entry.Services, hostService{
						Kind:   "datasource:" + ds.Type,
						ID:     ds.ID,
						Title:  ds.Name,
						Port:   parts.Port,
						Scheme: parts.Scheme,
						URL:    ds.Endpoint,
						Status: ds.LastHealth,
					})
				}
			}
		}
	}

	hosts := make([]*hostEntry, 0, len(byHost))
	for _, e := range byHost {
		sort.Strings(e.Ports)
		hosts = append(hosts, e)
	}
	sort.Slice(hosts, func(i, j int) bool {
		return compareHosts(hosts[i].Host, hosts[j].Host)
	})

	return map[string]any{
		"host_count":  len(hosts),
		"hosts":       hosts,
		"datasources": datasources,
	}
}

func (s *Server) toolGetDashboardLayout(ctx context.Context, _ json.RawMessage) (any, error) {
	board, err := s.deps.Store.GetBoard(ctx, store.DefaultBoardID)
	if err != nil {
		return nil, err
	}
	apps, sysWidgets, rawWidgets, err := s.collectAppsAndWidgets(ctx)
	if err != nil {
		return nil, err
	}
	sortedApps := SortApps(apps, "smart")

	catCounts := map[string]int{}
	onlineCount := 0
	for _, a := range sortedApps {
		catCounts[a.InferredCategory]++
		if a.Status == probe.StatusOK {
			onlineCount++
		}
	}

	nextSlot := FindFreeAppSlot(rawWidgets, 36, 9)

	return map[string]any{
		"board": map[string]any{
			"id":             board.ID,
			"name":           board.Name,
			"theme":          board.Theme,
			"wallpaper":      board.Wallpaper,
			"grid_base_unit": board.GridBaseUnit,
			"design_grid":    map[string]int{"width": 192, "height": 108},
			"layout_note":    "Astrolabe uses an adaptive Elastic Bento App Launcher (unlimited apps grouped by category/IP/status with smart sorting) while keeping backward-compatible coordinates for Canvas mode.",
		},
		"summary": map[string]any{
			"total_widgets":  len(rawWidgets),
			"app_count":      len(sortedApps),
			"system_widgets": len(sysWidgets),
			"apps_online":    onlineCount,
			"categories":     catCounts,
			"next_free_slot": nextSlot,
		},
		"system_widgets":    sysWidgets,
		"apps":              sortedApps,
		"network_inventory": s.buildNetworkInventory(ctx, sortedApps),
	}, nil
}

func (s *Server) toolListApps(ctx context.Context, raw json.RawMessage) (any, error) {
	var p struct {
		Category   string `json:"category"`
		Host       string `json:"host"`
		Status     string `json:"status"`
		Search     string `json:"search"`
		PinnedOnly bool   `json:"pinned_only"`
		SortBy     string `json:"sort_by"`
	}
	_ = json.Unmarshal(raw, &p)

	apps, _, _, err := s.collectAppsAndWidgets(ctx)
	if err != nil {
		return nil, err
	}

	catQ := strings.ToLower(strings.TrimSpace(p.Category))
	hostQ := strings.ToLower(strings.TrimSpace(p.Host))
	statusQ := strings.ToLower(strings.TrimSpace(p.Status))
	searchQ := strings.ToLower(strings.TrimSpace(p.Search))

	filtered := make([]AppSnapshot, 0, len(apps))
	for _, a := range apps {
		if p.PinnedOnly && !a.Pinned {
			continue
		}
		if catQ != "" &&
			!strings.Contains(strings.ToLower(a.Category), catQ) &&
			!strings.Contains(strings.ToLower(a.InferredCategory), catQ) {
			continue
		}
		if hostQ != "" && !strings.Contains(strings.ToLower(a.Host), hostQ) {
			continue
		}
		if statusQ != "" && strings.ToLower(a.Status) != statusQ {
			continue
		}
		if searchQ != "" {
			hay := strings.ToLower(a.Title + " " + a.URL + " " + a.Description + " " + a.InferredCategory + " " + strings.Join(a.Tags, " "))
			if !strings.Contains(hay, searchQ) {
				continue
			}
		}
		filtered = append(filtered, a)
	}

	sorted := SortApps(filtered, p.SortBy)
	hostsSummary := map[string][]string{}
	for _, a := range sorted {
		if a.Host != "" {
			label := a.Title
			if a.Port != "" {
				label = fmt.Sprintf(":%s (%s)", a.Port, a.Title)
			}
			hostsSummary[a.Host] = append(hostsSummary[a.Host], label)
		}
	}

	return map[string]any{
		"total":         len(sorted),
		"apps":          sorted,
		"hosts_summary": hostsSummary,
	}, nil
}

func (s *Server) toolGetNetworkInventory(ctx context.Context, _ json.RawMessage) (any, error) {
	apps, _, _, err := s.collectAppsAndWidgets(ctx)
	if err != nil {
		return nil, err
	}
	return s.buildNetworkInventory(ctx, apps), nil
}

func (s *Server) toolAddApp(ctx context.Context, raw json.RawMessage) (any, error) {
	var p struct {
		Title        string   `json:"title"`
		URL          string   `json:"url"`
		Description  string   `json:"description"`
		Category     string   `json:"category"`
		Tags         []string `json:"tags"`
		Icon         string   `json:"icon"`
		AccentColor  string   `json:"accent_color"`
		Pinned       bool     `json:"pinned"`
		SortOrder    *int     `json:"sort_order"`
		ProbeEnabled *bool    `json:"probe_enabled"`
		ProbeType    string   `json:"probe_type"`
		OpenInNewTab *bool    `json:"open_in_new_tab"`
		Upsert       bool     `json:"upsert"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	title := strings.TrimSpace(p.Title)
	rawURL := strings.TrimSpace(p.URL)
	if title == "" {
		return nil, errors.New("title is required")
	}
	if rawURL == "" {
		return nil, errors.New("url is required")
	}
	parts := ParseURLParts(rawURL)
	if parts.Scheme != "http" && parts.Scheme != "https" {
		return nil, fmt.Errorf("url must use http:// or https:// (got %q)", rawURL)
	}

	existingWidgets, err := s.deps.Store.ListWidgets(ctx, store.DefaultBoardID)
	if err != nil {
		return nil, err
	}

	// Deduplication / Upsert check by normalized URL.
	for _, w := range existingWidgets {
		if w.Type != store.WidgetTypeLink {
			continue
		}
		cfg := LinkConfigMap(w.Config)
		exParts := ParseURLParts(strField(cfg, "url"))
		if exParts.Normalized != "" && exParts.Normalized == parts.Normalized {
			if !p.Upsert {
				return map[string]any{
					"created":     false,
					"duplicate":   true,
					"existing_id": w.ID,
					"message":     fmt.Sprintf("An app with URL %q already exists (id=%d, title=%q). Pass upsert=true or use update_app to modify it.", rawURL, w.ID, strField(cfg, "title")),
				}, nil
			}
			// Delegate to update flow.
			patchArgs := map[string]any{
				"id":          w.ID,
				"title":       title,
				"url":         rawURL,
				"description": strings.TrimSpace(p.Description),
				"pinned":      p.Pinned,
			}
			if strings.TrimSpace(p.Category) != "" {
				patchArgs["category"] = strings.TrimSpace(p.Category)
			}
			if len(p.Tags) > 0 {
				patchArgs["tags"] = p.Tags
			}
			if strings.TrimSpace(p.Icon) != "" {
				patchArgs["icon"] = strings.TrimSpace(p.Icon)
			}
			if strings.TrimSpace(p.AccentColor) != "" {
				patchArgs["accent_color"] = strings.TrimSpace(p.AccentColor)
			}
			if p.SortOrder != nil {
				patchArgs["sort_order"] = *p.SortOrder
			}
			if p.ProbeEnabled != nil {
				patchArgs["probe_enabled"] = *p.ProbeEnabled
			}
			if strings.TrimSpace(p.ProbeType) != "" {
				patchArgs["probe_type"] = strings.TrimSpace(p.ProbeType)
			}
			if p.OpenInNewTab != nil {
				patchArgs["open_in_new_tab"] = *p.OpenInNewTab
			}
			patchBytes, _ := json.Marshal(patchArgs)
			res, err := s.toolUpdateApp(ctx, patchBytes)
			if err != nil {
				return nil, err
			}
			if m, ok := res.(map[string]any); ok {
				m["upserted"] = true
			}
			return res, nil
		}
	}

	category := strings.TrimSpace(p.Category)
	if category == "" {
		category = InferCategory(title, rawURL)
	}
	iconVal := strings.TrimSpace(p.Icon)
	if iconVal == "" {
		iconVal = SuggestIcon(title, category, rawURL)
	}
	iconType, cleanedIcon := DetectIconType(iconVal)

	probeEnabled := true
	if p.ProbeEnabled != nil {
		probeEnabled = *p.ProbeEnabled
	}
	probeType := strings.ToLower(strings.TrimSpace(p.ProbeType))
	if probeType != "tcp" {
		probeType = "http"
	}
	openNewTab := true
	if p.OpenInNewTab != nil {
		openNewTab = *p.OpenInNewTab
	}

	cleanTags := make([]string, 0, len(p.Tags))
	for _, t := range p.Tags {
		if ct := strings.TrimSpace(t); ct != "" {
			cleanTags = append(cleanTags, ct)
		}
	}

	cfg := map[string]any{
		"title":           title,
		"url":             rawURL,
		"description":     strings.TrimSpace(p.Description),
		"category":        category,
		"tags":            cleanTags,
		"pinned":          p.Pinned,
		"layout":          "horizontal",
		"display_mode":    "title_url",
		"show_icon":       true,
		"show_title":      true,
		"show_url":        true,
		"title_style":     map[string]any{},
		"url_style":       map[string]any{},
		"open_in_new_tab": openNewTab,
		"probe": map[string]any{
			"enabled":      probeEnabled,
			"type":         probeType,
			"interval_sec": 30,
			"timeout_sec":  4,
		},
	}
	if ac := strings.TrimSpace(p.AccentColor); ac != "" {
		cfg["accent_color"] = ac
	}
	if p.SortOrder != nil {
		cfg["sort_order"] = *p.SortOrder
	}

	cfgBytes, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	rawCfg := json.RawMessage(cfgBytes)

	slot := FindFreeAppSlot(existingWidgets, 36, 9)
	wType := store.WidgetTypeLink
	created, err := s.deps.Store.CreateWidget(ctx, store.WidgetInput{
		Type:      &wType,
		X:         &slot.X,
		Y:         &slot.Y,
		W:         &slot.W,
		H:         &slot.H,
		IconType:  &iconType,
		IconValue: &cleanedIcon,
		Config:    &rawCfg,
	})
	if err != nil {
		return nil, err
	}

	if s.deps.Hub != nil {
		s.deps.Hub.Broadcast(events.Event{Type: events.TypeWidgetCreated, Payload: created})
	}

	probeStatus := "disabled"
	latencyMs := -1
	probeDetail := ""
	if probeEnabled && s.deps.Scheduler != nil {
		pCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		ps, res, pErr := s.deps.Scheduler.ProbeWidgetNow(pCtx, created.ID)
		cancel()
		if pErr == nil && ps != nil {
			probeStatus = ps.Status
			latencyMs = ps.LatencyMs
			probeDetail = res.Error
		}
	}

	snap := ExtractAppSnapshot(*created, probeStatus, latencyMs)
	return map[string]any{
		"created":      true,
		"app":          snap,
		"probe_detail": probeDetail,
		"message":      fmt.Sprintf("Added app %q (%s) to category %q and pushed live update to connected dashboards.", title, rawURL, category),
	}, nil
}

func (s *Server) toolUpdateApp(ctx context.Context, raw json.RawMessage) (any, error) {
	var p struct {
		ID           *int64    `json:"id"`
		MatchURL     string    `json:"match_url"`
		MatchTitle   string    `json:"match_title"`
		Title        *string   `json:"title"`
		URL          *string   `json:"url"`
		Description  *string   `json:"description"`
		Category     *string   `json:"category"`
		Tags         *[]string `json:"tags"`
		Icon         *string   `json:"icon"`
		AccentColor  *string   `json:"accent_color"`
		Pinned       *bool     `json:"pinned"`
		SortOrder    *int      `json:"sort_order"`
		ProbeEnabled *bool     `json:"probe_enabled"`
		ProbeType    *string   `json:"probe_type"`
		OpenInNewTab *bool     `json:"open_in_new_tab"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	target, err := s.findAppWidget(ctx, p.ID, p.MatchURL, p.MatchTitle)
	if err != nil {
		return nil, err
	}

	cfg := LinkConfigMap(target.Config)
	if p.Title != nil {
		trimmedTitle := strings.TrimSpace(*p.Title)
		if trimmedTitle == "" {
			return nil, errors.New("title cannot be empty")
		}
		cfg["title"] = trimmedTitle
	}
	urlChanged := false
	if p.URL != nil {
		u := strings.TrimSpace(*p.URL)
		parts := ParseURLParts(u)
		if parts.Scheme != "http" && parts.Scheme != "https" {
			return nil, fmt.Errorf("url must use http:// or https:// (got %q)", u)
		}
		if strField(cfg, "url") != u {
			urlChanged = true
		}
		cfg["url"] = u
	}
	if p.Description != nil {
		cfg["description"] = strings.TrimSpace(*p.Description)
	}
	if p.Category != nil {
		cfg["category"] = strings.TrimSpace(*p.Category)
	}
	if p.Tags != nil {
		clean := make([]string, 0, len(*p.Tags))
		for _, t := range *p.Tags {
			if ct := strings.TrimSpace(t); ct != "" {
				clean = append(clean, ct)
			}
		}
		cfg["tags"] = clean
	}
	if p.AccentColor != nil {
		cfg["accent_color"] = strings.TrimSpace(*p.AccentColor)
	}
	if p.Pinned != nil {
		cfg["pinned"] = *p.Pinned
	}
	if p.SortOrder != nil {
		cfg["sort_order"] = *p.SortOrder
	}
	if p.OpenInNewTab != nil {
		cfg["open_in_new_tab"] = *p.OpenInNewTab
	}
	if p.ProbeEnabled != nil || p.ProbeType != nil {
		probeCfg, _ := cfg["probe"].(map[string]any)
		if probeCfg == nil {
			probeCfg = map[string]any{"enabled": true, "type": "http", "interval_sec": 30, "timeout_sec": 4}
		}
		if p.ProbeEnabled != nil {
			probeCfg["enabled"] = *p.ProbeEnabled
		}
		if p.ProbeType != nil {
			pt := strings.ToLower(strings.TrimSpace(*p.ProbeType))
			if pt == "http" || pt == "tcp" {
				probeCfg["type"] = pt
			}
		}
		cfg["probe"] = probeCfg
	}

	cfgBytes, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	rawCfg := json.RawMessage(cfgBytes)
	in := store.WidgetInput{Config: &rawCfg}
	if p.Icon != nil && strings.TrimSpace(*p.Icon) != "" {
		it, iv := DetectIconType(*p.Icon)
		in.IconType = &it
		in.IconValue = &iv
	}

	updated, err := s.deps.Store.UpdateWidget(ctx, target.ID, in)
	if err != nil {
		return nil, err
	}
	if s.deps.Hub != nil {
		s.deps.Hub.Broadcast(events.Event{Type: events.TypeWidgetChanged, Payload: updated})
	}

	if s.deps.Scheduler != nil {
		if p.ProbeEnabled != nil && !*p.ProbeEnabled {
			s.deps.Scheduler.ClearStatus(ctx, updated.ID)
		} else if urlChanged || (p.ProbeEnabled != nil && *p.ProbeEnabled) {
			pCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			_, _, _ = s.deps.Scheduler.ProbeWidgetNow(pCtx, updated.ID)
			cancel()
		}
	}

	pm := s.loadProbeMap(ctx)
	ps := pm[updated.ID]
	return map[string]any{
		"updated": true,
		"app":     ExtractAppSnapshot(*updated, ps.Status, ps.LatencyMs),
	}, nil
}

func (s *Server) toolRemoveApp(ctx context.Context, raw json.RawMessage) (any, error) {
	var p struct {
		ID  *int64 `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	target, err := s.findAppWidget(ctx, p.ID, p.URL, "")
	if err != nil {
		return nil, err
	}
	if err := s.deps.Store.DeleteWidget(ctx, target.ID); err != nil {
		return nil, err
	}
	if s.deps.Hub != nil {
		s.deps.Hub.Broadcast(events.Event{
			Type:    events.TypeWidgetDeleted,
			Payload: map[string]int64{"id": target.ID},
		})
	}
	return map[string]any{
		"deleted": true,
		"id":      target.ID,
		"title":   strField(LinkConfigMap(target.Config), "title"),
	}, nil
}

func (s *Server) toolArrangeApps(ctx context.Context, raw json.RawMessage) (any, error) {
	var p struct {
		Strategy       string `json:"strategy"`
		AutoCategorize bool   `json:"auto_categorize"`
	}
	_ = json.Unmarshal(raw, &p)
	if p.Strategy == "" {
		p.Strategy = "smart"
	}

	apps, _, rawWidgets, err := s.collectAppsAndWidgets(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]store.WidgetView, len(rawWidgets))
	for _, w := range rawWidgets {
		byID[w.ID] = w
	}

	sorted := SortApps(apps, p.Strategy)
	updatedCount := 0
	for idx, a := range sorted {
		orig, ok := byID[a.ID]
		if !ok {
			continue
		}
		cfg := LinkConfigMap(orig.Config)
		nextOrder := (idx + 1) * 10
		changed := intField(cfg, "sort_order", -1) != nextOrder
		cfg["sort_order"] = nextOrder
		if p.AutoCategorize && strField(cfg, "category") == "" {
			cfg["category"] = a.InferredCategory
			changed = true
		}
		if !changed {
			continue
		}
		b, err := json.Marshal(cfg)
		if err != nil {
			continue
		}
		rawCfg := json.RawMessage(b)
		u, err := s.deps.Store.UpdateWidget(ctx, orig.ID, store.WidgetInput{Config: &rawCfg})
		if err == nil && u != nil {
			updatedCount++
			if s.deps.Hub != nil {
				s.deps.Hub.Broadcast(events.Event{Type: events.TypeWidgetChanged, Payload: u})
			}
		}
	}

	return map[string]any{
		"ok":              true,
		"strategy":        p.Strategy,
		"auto_categorize": p.AutoCategorize,
		"updated_count":   updatedCount,
		"total_apps":      len(sorted),
	}, nil
}

func (s *Server) toolProbeApps(ctx context.Context, raw json.RawMessage) (any, error) {
	var p struct {
		ID  *int64 `json:"id"`
		URL string `json:"url"`
	}
	_ = json.Unmarshal(raw, &p)
	if s.deps.Scheduler == nil {
		return nil, errors.New("probe scheduler unavailable")
	}

	if p.ID != nil && *p.ID > 0 {
		ps, res, err := s.deps.Scheduler.ProbeWidgetNow(ctx, *p.ID)
		if err != nil {
			return nil, err
		}
		var checkedAt any
		if ps != nil {
			checkedAt = ps.CheckedAt
		}
		return map[string]any{
			"widget_id":   *p.ID,
			"status":      res.Status,
			"latency_ms":  res.LatencyMs,
			"status_code": res.StatusCode,
			"error":       res.Error,
			"checked_at":  checkedAt,
		}, nil
	}
	if strings.TrimSpace(p.URL) != "" {
		res := probe.Probe(ctx, probe.Spec{
			Type:    probe.TypeHTTP,
			URL:     strings.TrimSpace(p.URL),
			Timeout: 4 * time.Second,
		})
		return map[string]any{
			"url":         strings.TrimSpace(p.URL),
			"status":      res.Status,
			"latency_ms":  res.LatencyMs,
			"status_code": res.StatusCode,
			"error":       res.Error,
		}, nil
	}

	rows, err := s.deps.Scheduler.ProbeAllNow(ctx)
	if err != nil {
		return nil, err
	}
	okCount := 0
	for _, r := range rows {
		if r.Status == probe.StatusOK {
			okCount++
		}
	}
	return map[string]any{
		"checked": len(rows),
		"online":  okCount,
		"items":   rows,
	}, nil
}

func (s *Server) toolSearchIcons(ctx context.Context, raw json.RawMessage) (any, error) {
	var p struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	q := strings.TrimSpace(p.Query)
	if q == "" {
		return nil, errors.New("query is required")
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 15
	}
	if limit > 50 {
		limit = 50
	}
	if s.deps.Iconify == nil {
		return nil, errors.New("iconify proxy unavailable")
	}
	res, err := s.deps.Iconify.Search(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"query": q,
		"total": res.Total,
		"icons": res.Icons,
	}, nil
}

func (s *Server) findAppWidget(ctx context.Context, id *int64, matchURL, matchTitle string) (*store.WidgetView, error) {
	if id != nil && *id > 0 {
		w, err := s.deps.Store.GetWidget(ctx, *id)
		if err != nil {
			return nil, err
		}
		if w.Type != store.WidgetTypeLink {
			return nil, fmt.Errorf("widget %d is type %q, not a navigation app (link)", w.ID, w.Type)
		}
		return w, nil
	}

	widgets, err := s.deps.Store.ListWidgets(ctx, store.DefaultBoardID)
	if err != nil {
		return nil, err
	}
	normTarget := ParseURLParts(matchURL).Normalized
	titleTarget := strings.ToLower(strings.TrimSpace(matchTitle))
	for i := range widgets {
		w := &widgets[i]
		if w.Type != store.WidgetTypeLink {
			continue
		}
		cfg := LinkConfigMap(w.Config)
		if normTarget != "" && ParseURLParts(strField(cfg, "url")).Normalized == normTarget {
			return w, nil
		}
		if titleTarget != "" && strings.ToLower(strField(cfg, "title")) == titleTarget {
			return w, nil
		}
	}
	return nil, errors.New("matching app not found; supply id, match_url, or match_title")
}

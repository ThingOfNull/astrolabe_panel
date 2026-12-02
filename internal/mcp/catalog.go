package mcp

import (
	"encoding/json"
	"net"
	"net/url"
	"sort"
	"strings"

	"astrolabe/internal/store"
)

// Default app category taxonomy (matches frontend appCatalog.ts).
const (
	CatStorage    = "存储与运维"
	CatNetwork    = "网络与路由"
	CatMedia      = "媒体影音"
	CatDownloads  = "下载工具"
	CatMonitoring = "系统监控"
	CatSmartHome  = "智能家居"
	CatAIDev      = "AI 与开发"
	CatCustomApps = "自建应用"
)

var defaultCategoryOrder = map[string]int{
	CatStorage:    10,
	CatNetwork:    20,
	CatMedia:      30,
	CatDownloads:  40,
	CatMonitoring: 50,
	CatSmartHome:  60,
	CatAIDev:      70,
	CatCustomApps: 80,
}

// CategoryPriority returns a stable ordering key for known categories.
// Custom user categories follow default categories alphabetically.
func CategoryPriority(cat string) int {
	if p, ok := defaultCategoryOrder[strings.TrimSpace(cat)]; ok {
		return p
	}
	return 100
}

// URLParts represents parsed host/port information for network inventory.
type URLParts struct {
	Scheme     string `json:"scheme"`
	Host       string `json:"host"`
	Port       string `json:"port"`
	Normalized string `json:"normalized"`
}

// ParseURLParts extracts scheme, host, effective port, and normalized URL.
func ParseURLParts(raw string) URLParts {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return URLParts{}
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return URLParts{Normalized: strings.TrimRight(trimmed, "/")}
	}
	scheme := strings.ToLower(u.Scheme)
	host := u.Hostname()
	port := u.Port()
	if port == "" {
		switch scheme {
		case "https":
			port = "443"
		case "http":
			port = "80"
		}
	}
	norm := strings.ToLower(scheme) + "://" + strings.ToLower(u.Host) + strings.TrimRight(u.Path, "/")
	if u.RawQuery != "" {
		norm += "?" + u.RawQuery
	}
	return URLParts{
		Scheme:     scheme,
		Host:       host,
		Port:       port,
		Normalized: norm,
	}
}

// IsIPAddress reports whether host parses as an IPv4 or IPv6 literal.
func IsIPAddress(host string) bool {
	return net.ParseIP(strings.TrimSpace(host)) != nil
}

// InferCategory assigns a clean homelab category when an app has no explicit category.
func InferCategory(title, rawURL string) string {
	hay := strings.ToLower(strings.TrimSpace(title) + " " + strings.TrimSpace(rawURL))
	switch {
	case containsAny(hay, "truenas", "portainer", "docker", "filebrowser", "syncthing", "unraid", "proxmox", "pve", "esxi", "cockpit", "minio", "nextcloud", "owncloud", "openlist", "alist", "samba", "nas", "vaultwarden", "bitwarden"):
		return CatStorage
	case containsAny(hay, "route", "router", "openwrt", "switch", "clash", "mihomo", "metacube", "wifi", "ap", "ddns", "lucky", "nginx", "traefik", "caddy", "tailscale", "wireguard", "adguard", "pihole", "opnsense", "pfsense", "ikuai", "zerotier", "frp"):
		return CatNetwork
	case containsAny(hay, "jellyfin", "plex", "emby", "immich", "navidrome", "subsonic", "audiobookshelf", "komga", "kavita", "stash", "moviepilot", "sonarr", "radarr", "bazarr", "kodi", "youtube", "bilibili"):
		return CatMedia
	case containsAny(hay, "qbittorrent", "qbit", "transmission", "aria2", "aria", "deluge", "rtorrent", "jackett", "prowlarr", "metube", "yt-dlp", "download", "thunder", "xunlei", "pt"):
		return CatDownloads
	case containsAny(hay, "netdata", "scrutiny", "grafana", "prometheus", "uptime", "kuma", "beszel", "glances", "dozzle", "zabbix", "komari", "nezha", "monitor", "metrics", "loki"):
		return CatMonitoring
	case containsAny(hay, "xiaomi", "mijia", "homeassistant", "home-assistant", "hass", "zigbee", "mqtt", "esphome", "homekit", "homebridge", "gateway", "iot", "smart"):
		return CatSmartHome
	case containsAny(hay, "ollama", "open-webui", "webui", "dify", "n8n", "gitea", "gitlab", "forgejo", "github", "code-server", "vscode", "jupyter", "mcp", "llm", "chatgpt", "claude", "gemini", "ai", "agent", "rag", "comfyui", "stable-diffusion", "vllm"):
		return CatAIDev
	default:
		return CatCustomApps
	}
}

// SuggestIcon picks a reliable MDI Iconify icon ID when the caller does not provide one.
func SuggestIcon(title, category, rawURL string) string {
	hay := strings.ToLower(strings.TrimSpace(title) + " " + strings.TrimSpace(rawURL))
	switch {
	case containsAny(hay, "docker", "portainer", "container"):
		return "mdi:docker"
	case containsAny(hay, "git", "gitea", "gitlab", "repo"):
		return "mdi:git"
	case containsAny(hay, "ai", "llm", "gpt", "ollama", "dify", "agent", "bot", "chat", "webui"):
		return "mdi:robot-outline"
	case containsAny(hay, "note", "memo", "wiki", "doc", "obsidian", "notion", "blog"):
		return "mdi:notebook-outline"
	case containsAny(hay, "photo", "immich", "gallery", "image"):
		return "mdi:image-multiple-outline"
	case containsAny(hay, "music", "audio", "navidrome", "spotify"):
		return "mdi:music-circle-outline"
	case containsAny(hay, "video", "jellyfin", "plex", "emby", "movie", "tv"):
		return "mdi:movie-open-outline"
	case containsAny(hay, "file", "cloud", "drive", "nas", "storage", "syncthing"):
		return "mdi:folder-network-outline"
	case containsAny(hay, "download", "torrent", "aria", "transmission"):
		return "mdi:download-circle-outline"
	case containsAny(hay, "route", "wifi", "clash", "vpn", "proxy", "dns", "nginx"):
		return "mdi:router-network"
	case containsAny(hay, "monitor", "grafana", "netdata", "uptime", "status", "metric"):
		return "mdi:chart-areaspline"
	case containsAny(hay, "home", "iot", "xiaomi", "hass", "mqtt"):
		return "mdi:home-automation"
	case containsAny(hay, "db", "sql", "postgres", "redis", "mongo", "adminer"):
		return "mdi:database-outline"
	case containsAny(hay, "code", "dev", "ide", "terminal", "ssh"):
		return "mdi:code-braces"
	}

	switch strings.TrimSpace(category) {
	case CatStorage:
		return "mdi:server-network"
	case CatNetwork:
		return "mdi:router-network"
	case CatMedia:
		return "mdi:play-circle-outline"
	case CatDownloads:
		return "mdi:download-circle-outline"
	case CatMonitoring:
		return "mdi:chart-areaspline"
	case CatSmartHome:
		return "mdi:home-automation"
	case CatAIDev:
		return "mdi:robot-outline"
	default:
		return "mdi:rocket-launch-outline"
	}
}

// DetectIconType infers INTERNAL / REMOTE / ICONIFY from an icon string.
// Bare Iconify names without a collection prefix (e.g. "docker") are normalized to "mdi:<name>".
func DetectIconType(iconVal string) (iconType, cleaned string) {
	v := strings.TrimSpace(iconVal)
	if v == "" {
		return store.IconTypeIconify, ""
	}
	if strings.HasPrefix(v, "/uploads/") || strings.HasPrefix(v, "uploads/") {
		if !strings.HasPrefix(v, "/") {
			v = "/" + v
		}
		return store.IconTypeInternal, v
	}
	if strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") {
		return store.IconTypeRemote, v
	}
	v = strings.ToLower(v)
	if !strings.Contains(v, ":") {
		v = "mdi:" + v
	}
	return store.IconTypeIconify, v
}

// LinkConfigMap reads a link widget's JSON config as a generic map so unknown
// keys survive round-trips safely.
func LinkConfigMap(raw json.RawMessage) map[string]any {
	m := make(map[string]any)
	if len(raw) > 0 && string(raw) != "null" {
		_ = json.Unmarshal(raw, &m)
	}
	return m
}

// AppSnapshot is the rich structured representation returned by MCP tools.
type AppSnapshot struct {
	ID               int64    `json:"id"`
	Title            string   `json:"title"`
	URL              string   `json:"url"`
	Host             string   `json:"host"`
	Port             string   `json:"port"`
	Scheme           string   `json:"scheme"`
	Description      string   `json:"description"`
	Category         string   `json:"category"`
	InferredCategory string   `json:"inferred_category"`
	Tags             []string `json:"tags"`
	AccentColor      string   `json:"accent_color,omitempty"`
	Pinned           bool     `json:"pinned"`
	SortOrder        int      `json:"sort_order"`
	IconType         string   `json:"icon_type"`
	IconValue        string   `json:"icon_value"`
	OpenInNewTab     bool     `json:"open_in_new_tab"`
	ProbeEnabled     bool     `json:"probe_enabled"`
	ProbeType        string   `json:"probe_type"`
	Status           string   `json:"status"`
	LatencyMs        int      `json:"latency_ms"`
	Geometry         Rect     `json:"geometry"`
}

// Rect holds grid placement coordinates.
type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// ExtractAppSnapshot turns a stored link widget + optional probe status into an AppSnapshot.
func ExtractAppSnapshot(w store.WidgetView, status string, latencyMs int) AppSnapshot {
	cfg := LinkConfigMap(w.Config)
	title := strField(cfg, "title")
	rawURL := strField(cfg, "url")
	desc := strField(cfg, "description")
	cat := strField(cfg, "category")
	inferred := cat
	if inferred == "" {
		inferred = InferCategory(title, rawURL)
	}
	accent := strField(cfg, "accent_color")
	pinned := boolField(cfg, "pinned", false)
	sortOrder := intField(cfg, "sort_order", 0)
	openNewTab := boolField(cfg, "open_in_new_tab", true)
	tags := strSliceField(cfg, "tags")

	probeEnabled := true
	probeType := "http"
	if pRaw, ok := cfg["probe"].(map[string]any); ok {
		probeEnabled = boolField(pRaw, "enabled", true)
		if pt := strField(pRaw, "type"); pt != "" {
			probeType = pt
		}
	}

	parts := ParseURLParts(rawURL)
	st := status
	if !probeEnabled {
		st = "disabled"
		latencyMs = -1
	} else if st == "" {
		st = "unknown"
	}

	return AppSnapshot{
		ID:               w.ID,
		Title:            title,
		URL:              rawURL,
		Host:             parts.Host,
		Port:             parts.Port,
		Scheme:           parts.Scheme,
		Description:      desc,
		Category:         cat,
		InferredCategory: inferred,
		Tags:             tags,
		AccentColor:      accent,
		Pinned:           pinned,
		SortOrder:        sortOrder,
		IconType:         w.IconType,
		IconValue:        w.IconValue,
		OpenInNewTab:     openNewTab,
		ProbeEnabled:     probeEnabled,
		ProbeType:        probeType,
		Status:           st,
		LatencyMs:        latencyMs,
		Geometry:         Rect{X: w.X, Y: w.Y, W: w.W, H: w.H},
	}
}

// FindFreeAppSlot finds a guaranteed non-overlapping slot for a new link widget.
// It checks neat 4-column anchor slots aligned with the classic canvas first
// (x=15, 60, 106, 151; y=27, 42, 57, ...), automatically expanding vertically
// beyond y=108 so adding dozens or hundreds of apps never fails with overlap.
func FindFreeAppSlot(existing []store.WidgetView, w, h int) Rect {
	if w <= 0 {
		w = 36
	}
	if h <= 0 {
		h = 9
	}
	cols := []int{15, 60, 106, 151}
	for row := 0; row < 200; row++ {
		y := 27 + row*15
		if y+h > 4000 {
			break
		}
		for _, x := range cols {
			if x+w > 192 {
				continue
			}
			if !overlapsAny(x, y, w, h, existing) {
				return Rect{X: x, Y: y, W: w, H: h}
			}
		}
	}
	// Fallback: place cleanly below the lowest existing widget.
	maxY := 0
	for _, ex := range existing {
		if ex.Y+ex.H > maxY {
			maxY = ex.Y + ex.H
		}
	}
	return Rect{X: 15, Y: maxY + 3, W: w, H: h}
}

func overlapsAny(x, y, w, h int, existing []store.WidgetView) bool {
	for _, o := range existing {
		if x < o.X+o.W && x+w > o.X && y < o.Y+o.H && y+h > o.Y {
			return true
		}
	}
	return false
}

// SortApps orders apps according to a strategy: smart, category, status, ip, name.
func SortApps(apps []AppSnapshot, strategy string) []AppSnapshot {
	out := make([]AppSnapshot, len(apps))
	copy(out, apps)
	mode := strings.ToLower(strings.TrimSpace(strategy))
	if mode == "" {
		mode = "smart"
	}

	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		switch mode {
		case "name":
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		case "status":
			ra, rb := statusRank(a.Status), statusRank(b.Status)
			if ra != rb {
				return ra < rb
			}
			if a.Status == "ok" && b.Status == "ok" && a.LatencyMs != b.LatencyMs {
				return a.LatencyMs < b.LatencyMs
			}
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		case "ip":
			if a.Host != b.Host {
				return compareHosts(a.Host, b.Host)
			}
			if a.Port != b.Port {
				return a.Port < b.Port
			}
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		case "category":
			pa, pb := CategoryPriority(a.InferredCategory), CategoryPriority(b.InferredCategory)
			if pa != pb {
				return pa < pb
			}
			if a.InferredCategory != b.InferredCategory {
				return a.InferredCategory < b.InferredCategory
			}
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		default: // "smart"
			pa, pb := CategoryPriority(a.InferredCategory), CategoryPriority(b.InferredCategory)
			if pa != pb {
				return pa < pb
			}
			if a.InferredCategory != b.InferredCategory {
				return a.InferredCategory < b.InferredCategory
			}
			ra, rb := statusRank(a.Status), statusRank(b.Status)
			if ra != rb {
				return ra < rb
			}
			if a.SortOrder != b.SortOrder {
				return a.SortOrder < b.SortOrder
			}
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		}
	})
	return out
}

func statusRank(st string) int {
	switch st {
	case "ok":
		return 0
	case "disabled":
		return 1
	case "unknown":
		return 2
	default:
		return 3
	}
}

func compareHosts(a, b string) bool {
	ipa := net.ParseIP(a).To4()
	ipb := net.ParseIP(b).To4()
	if ipa != nil && ipb != nil {
		for k := 0; k < 4; k++ {
			if ipa[k] != ipb[k] {
				return ipa[k] < ipb[k]
			}
		}
		return false
	}
	return a < b
}

func containsAny(hay string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(hay, n) {
			return true
		}
	}
	return false
}

func strField(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return strings.TrimSpace(v)
}

func boolField(m map[string]any, key string, def bool) bool {
	v, ok := m[key].(bool)
	if !ok {
		return def
	}
	return v
}

func intField(m map[string]any, key string, def int) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return def
	}
}

func strSliceField(m map[string]any, key string) []string {
	raw, ok := m[key].([]any)
	if !ok || len(raw) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			if t := strings.TrimSpace(s); t != "" {
				out = append(out, t)
			}
		}
	}
	return out
}

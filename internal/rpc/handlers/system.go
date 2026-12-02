// Package handlers wires JSON-RPC methods onto an rpc.Registry.
//
// Handlers are transport-agnostic: they are registered once at startup and
// invoked by either HTTP (/api/rpc) or test harnesses.
package handlers

import (
	"context"
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"astrolabe/internal/adapter"
	"astrolabe/internal/config"
	"astrolabe/internal/core/iconify"
	"astrolabe/internal/core/upload"
	"astrolabe/internal/events"
	"astrolabe/internal/mcp"
	"astrolabe/internal/probe"
	"astrolabe/internal/rpc"
	"astrolabe/internal/store"
	"astrolabe/internal/store/models"
)

// PingResult is ping RPC payload.
type PingResult struct {
	Pong bool  `json:"pong"`
	Ts   int64 `json:"ts"`
}

// RegisterSystem exposes ping.
func RegisterSystem(reg *rpc.Registry) {
	reg.Register("ping", func(_ context.Context, _ json.RawMessage) (any, error) {
		return PingResult{Pong: true, Ts: time.Now().Unix()}, nil
	})
}

// AdminDeps holds runtime references for admin overview and config endpoints.
type AdminDeps struct {
	Version    string
	Commit     string
	StartedAt  time.Time
	Config     *config.Config
	Store      *store.Store
	Hub        *events.Hub
	Uploader   *upload.Uploader
	Iconify    *iconify.Proxy
	Scheduler  *probe.Scheduler
	MCPServer  *mcp.Server
	Adapters   []string
	configLock sync.Mutex
}

// RegisterAdmin exposes system.info, system.config.get/update, mcp.info, mcp.testTool, and widget.autoOrganize.
func RegisterAdmin(reg *rpc.Registry, deps *AdminDeps) {
	if deps == nil {
		return
	}
	if deps.StartedAt.IsZero() {
		deps.StartedAt = time.Now().UTC()
	}
	reg.Register("system.info", systemInfoHandler(deps))
	reg.Register("system.config.get", systemConfigGetHandler(deps))
	reg.Register("system.config.update", systemConfigUpdateHandler(deps))
	reg.Register("mcp.info", mcpInfoHandler(deps))
	reg.Register("mcp.testTool", mcpTestToolHandler(deps))
	reg.Register("widget.autoOrganize", widgetAutoOrganizeHandler(deps))
}

// MCPConfigSnapshot returns a lock-protected snapshot of live MCP config for the HTTP handler.
func (d *AdminDeps) MCPConfigSnapshot() config.MCPConfig {
	if d == nil || d.Config == nil {
		return config.MCPConfig{Enabled: true}
	}
	d.configLock.Lock()
	defer d.configLock.Unlock()
	return d.Config.MCP
}

func systemInfoHandler(d *AdminDeps) rpc.HandlerFn {
	return func(ctx context.Context, _ json.RawMessage) (any, error) {
		var dbSize int64
		dbPath := ""
		cfgPath := ""
		uploadDir := ""
		if d.Config != nil {
			dbPath = d.Config.Paths.DBPath
			cfgPath = d.Config.SourcePath
			uploadDir = d.Config.Paths.UploadDir
			if st, err := os.Stat(dbPath); err == nil {
				dbSize = st.Size()
			}
			// Include WAL size if present.
			if st, err := os.Stat(dbPath + "-wal"); err == nil {
				dbSize += st.Size()
			}
		}

		var uploadCount int
		var uploadBytes int64
		if d.Uploader != nil {
			if metas, err := d.Uploader.ListDetailed(); err == nil {
				uploadCount = len(metas)
				for _, m := range metas {
					uploadBytes += m.Size
				}
			}
		}

		widgetByType := map[string]int{}
		widgetTotal := 0
		dsTotal := 0
		dsHealthy := 0
		var metricSamples int64

		probeOK := 0
		probeDown := 0
		probeUnknown := 0
		probeDisabled := 0
		var latencySum int64
		var latencyCount int64

		if d.Store != nil {
			if widgets, err := d.Store.ListWidgets(ctx, store.DefaultBoardID); err == nil {
				widgetTotal = len(widgets)
				statusMap := map[int64]models.ProbeStatus{}
				if d.Scheduler != nil {
					if rows, err := d.Scheduler.ListStatuses(ctx, nil); err == nil {
						for _, r := range rows {
							statusMap[r.WidgetID] = r
						}
					}
				}
				for _, w := range widgets {
					widgetByType[w.Type]++
					if w.Type == store.WidgetTypeLink {
						var lcfg probe.LinkProbeConfig
						_ = json.Unmarshal(w.Config, &lcfg)
						if !lcfg.IsEnabled() {
							probeDisabled++
							continue
						}
						ps, ok := statusMap[w.ID]
						if !ok {
							probeUnknown++
							continue
						}
						switch ps.Status {
						case probe.StatusOK:
							probeOK++
							if ps.LatencyMs >= 0 {
								latencySum += int64(ps.LatencyMs)
								latencyCount++
							}
						case probe.StatusDown:
							probeDown++
						default:
							probeUnknown++
						}
					}
				}
			}
			if dss, err := d.Store.ListDataSources(ctx); err == nil {
				dsTotal = len(dss)
				for _, ds := range dss {
					if ds.LastHealth == "ok" {
						dsHealthy++
					}
				}
			}
			_ = d.Store.DB.WithContext(ctx).Model(&models.MetricSample{}).Count(&metricSamples).Error
		}

		avgLatency := int64(-1)
		if latencyCount > 0 {
			avgLatency = latencySum / latencyCount
		}

		sseClients := 0
		if d.Hub != nil {
			sseClients = d.Hub.Count()
		}

		adapters := d.Adapters
		if len(adapters) == 0 {
			adapters = adapter.DefaultRegistry.Types()
		}

		var memStats runtime.MemStats
		runtime.ReadMemStats(&memStats)

		mcpCfg := d.MCPConfigSnapshot()
		return map[string]any{
			"version":             d.Version,
			"commit":              d.Commit,
			"go_version":          runtime.Version(),
			"os":                  runtime.GOOS,
			"arch":                runtime.GOARCH,
			"started_at":          d.StartedAt.UTC().Format(time.RFC3339),
			"uptime_sec":          int64(time.Since(d.StartedAt).Seconds()),
			"goroutines":          runtime.NumGoroutine(),
			"mem_alloc_bytes":     memStats.Alloc,
			"sse_clients":         sseClients,
			"config_path":         cfgPath,
			"db_path":             dbPath,
			"db_size_bytes":       dbSize,
			"upload_dir":          uploadDir,
			"upload_count":        uploadCount,
			"upload_bytes":        uploadBytes,
			"metric_sample_count": metricSamples,
			"widget_count":        widgetTotal,
			"widget_by_type":      widgetByType,
			"datasource_count":    dsTotal,
			"datasource_healthy":  dsHealthy,
			"adapters":            adapters,
			"mcp_enabled":         mcpCfg.Enabled,
			"mcp_auth_required":   strings.TrimSpace(mcpCfg.APIKey) != "",
			"probe_summary": map[string]any{
				"ok":             probeOK,
				"down":           probeDown,
				"unknown":        probeUnknown,
				"disabled":       probeDisabled,
				"avg_latency_ms": avgLatency,
			},
		}, nil
	}
}

func systemConfigGetHandler(d *AdminDeps) rpc.HandlerFn {
	return func(_ context.Context, _ json.RawMessage) (any, error) {
		if d.Config == nil {
			return nil, rpc.NewAppError(rpc.ErrCodeInternal, "config unavailable")
		}
		d.configLock.Lock()
		defer d.configLock.Unlock()
		return map[string]any{
			"server":  d.Config.Server,
			"paths":   d.Config.Paths,
			"log":     d.Config.Log,
			"i18n":    d.Config.I18n,
			"iconify": d.Config.Iconify,
			"metric":  d.Config.Metric,
			"probe":   d.Config.Probe,
			"mcp":     d.Config.MCP,
		}, nil
	}
}

type systemConfigPatch struct {
	DefaultLocale          *string `json:"default_locale"`
	IconifyMirror          *string `json:"iconify_mirror"`
	LogLevel               *string `json:"log_level"`
	MetricRetentionMinutes *int    `json:"metric_retention_minutes"`
	MetricCleanupMinutes   *int    `json:"metric_cleanup_interval_minutes"`
	ProbeIntervalSec       *int    `json:"probe_default_interval_sec"`
	ProbeTimeoutSec        *int    `json:"probe_default_timeout_sec"`
	MCPEnabled             *bool   `json:"mcp_enabled"`
	MCPAPIKey              *string `json:"mcp_api_key"`
}

func systemConfigUpdateHandler(d *AdminDeps) rpc.HandlerFn {
	return func(_ context.Context, raw json.RawMessage) (any, error) {
		if d.Config == nil {
			return nil, rpc.NewAppError(rpc.ErrCodeInternal, "config unavailable")
		}
		var patch systemConfigPatch
		if err := json.Unmarshal(raw, &patch); err != nil {
			return nil, rpc.NewError(rpc.CodeInvalidParams, err.Error(), nil)
		}

		d.configLock.Lock()
		defer d.configLock.Unlock()

		if patch.DefaultLocale != nil {
			loc := strings.TrimSpace(*patch.DefaultLocale)
			if loc != "zh-CN" && loc != "en-US" {
				return nil, rpc.NewAppError(rpc.ErrCodeValidation, "invalid default_locale")
			}
			d.Config.I18n.DefaultLocale = loc
		}
		if patch.IconifyMirror != nil {
			m := strings.TrimSpace(*patch.IconifyMirror)
			if m != "" && !strings.HasPrefix(m, "http://") && !strings.HasPrefix(m, "https://") {
				return nil, rpc.NewAppError(rpc.ErrCodeValidation, "iconify_mirror must start with http:// or https://")
			}
			d.Config.Iconify.Mirror = m
			if d.Iconify != nil {
				d.Iconify.SetEndpoint(m)
			}
		}
		if patch.LogLevel != nil {
			lv := strings.ToLower(strings.TrimSpace(*patch.LogLevel))
			switch lv {
			case "debug", "info", "warn", "error":
				d.Config.Log.Level = lv
			default:
				return nil, rpc.NewAppError(rpc.ErrCodeValidation, "invalid log_level")
			}
		}
		if patch.MetricRetentionMinutes != nil {
			v := *patch.MetricRetentionMinutes
			if v < 5 || v > 10080 {
				return nil, rpc.NewAppError(rpc.ErrCodeValidation, "metric_retention_minutes out of range (5..10080)")
			}
			d.Config.Metric.RetentionMinutes = v
		}
		if patch.MetricCleanupMinutes != nil {
			v := *patch.MetricCleanupMinutes
			if v < 1 || v > 1440 {
				return nil, rpc.NewAppError(rpc.ErrCodeValidation, "metric_cleanup_interval_minutes out of range")
			}
			d.Config.Metric.CleanupIntervalMinutes = v
		}
		if patch.ProbeIntervalSec != nil {
			v := *patch.ProbeIntervalSec
			if v < 5 || v > 3600 {
				return nil, rpc.NewAppError(rpc.ErrCodeValidation, "probe_default_interval_sec out of range (5..3600)")
			}
			d.Config.Probe.DefaultIntervalSec = v
		}
		if patch.ProbeTimeoutSec != nil {
			v := *patch.ProbeTimeoutSec
			if v < 1 || v > 30 {
				return nil, rpc.NewAppError(rpc.ErrCodeValidation, "probe_default_timeout_sec out of range (1..30)")
			}
			d.Config.Probe.DefaultTimeoutSec = v
		}
		if patch.MCPEnabled != nil {
			d.Config.MCP.Enabled = *patch.MCPEnabled
		}
		if patch.MCPAPIKey != nil {
			d.Config.MCP.APIKey = strings.TrimSpace(*patch.MCPAPIKey)
		}
		if d.Scheduler != nil {
			d.Scheduler.UpdateDefaults(d.Config.Probe.DefaultIntervalSec, d.Config.Probe.DefaultTimeoutSec)
		}

		if err := d.Config.Save(); err != nil {
			return nil, rpc.NewAppError(rpc.ErrCodeInternal, err.Error())
		}

		return map[string]any{
			"ok":      true,
			"server":  d.Config.Server,
			"paths":   d.Config.Paths,
			"log":     d.Config.Log,
			"i18n":    d.Config.I18n,
			"iconify": d.Config.Iconify,
			"metric":  d.Config.Metric,
			"probe":   d.Config.Probe,
			"mcp":     d.Config.MCP,
		}, nil
	}
}

func mcpInfoHandler(d *AdminDeps) rpc.HandlerFn {
	return func(_ context.Context, _ json.RawMessage) (any, error) {
		cfg := d.MCPConfigSnapshot()
		var tools []mcp.ToolDefinition
		var resources []mcp.ResourceDefinition
		if d.MCPServer != nil {
			tools = d.MCPServer.ToolDefinitions()
			resources = d.MCPServer.ResourceDefinitions()
		}
		return map[string]any{
			"enabled":          cfg.Enabled,
			"api_key":          cfg.APIKey,
			"auth_required":    strings.TrimSpace(cfg.APIKey) != "",
			"server_name":      mcp.ServerName,
			"protocol_version": mcp.DefaultProtocolVersion,
			"streamable_path":  "/mcp",
			"sse_path":         "/mcp/sse",
			"tools":            tools,
			"resources":        resources,
		}, nil
	}
}

func mcpTestToolHandler(d *AdminDeps) rpc.HandlerFn {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		if d.MCPServer == nil {
			return nil, rpc.NewAppError(rpc.ErrCodeInternal, "MCP server unavailable")
		}
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(raw, &p); err != nil || strings.TrimSpace(p.Name) == "" {
			return nil, rpc.NewError(rpc.CodeInvalidParams, "name required", nil)
		}
		res, err := d.MCPServer.CallToolDirect(ctx, strings.TrimSpace(p.Name), p.Arguments)
		if err != nil {
			return nil, rpc.NewAppError(rpc.ErrCodeValidation, err.Error())
		}
		return res, nil
	}
}

func widgetAutoOrganizeHandler(d *AdminDeps) rpc.HandlerFn {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		if d.MCPServer == nil {
			return nil, rpc.NewAppError(rpc.ErrCodeInternal, "organizer unavailable")
		}
		if len(raw) == 0 || string(raw) == "null" {
			raw = json.RawMessage(`{"strategy":"smart","auto_categorize":true}`)
		}
		res, err := d.MCPServer.CallToolDirect(ctx, "arrange_apps", raw)
		if err != nil {
			return nil, rpc.NewAppError(rpc.ErrCodeInternal, err.Error())
		}
		return res, nil
	}
}

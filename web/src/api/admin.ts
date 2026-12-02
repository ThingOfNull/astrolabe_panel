import { getRpc } from './jsonrpc';

export interface SystemInfo {
  version: string;
  commit: string;
  go_version: string;
  os: string;
  arch: string;
  started_at: string;
  uptime_sec: number;
  goroutines: number;
  mem_alloc_bytes: number;
  sse_clients: number;
  config_path: string;
  db_path: string;
  db_size_bytes: number;
  upload_dir: string;
  upload_count: number;
  upload_bytes: number;
  metric_sample_count: number;
  widget_count: number;
  widget_by_type: Record<string, number>;
  datasource_count: number;
  datasource_healthy: number;
  adapters: string[];
  mcp_enabled?: boolean;
  mcp_auth_required?: boolean;
  probe_summary: {
    ok: number;
    down: number;
    unknown: number;
    disabled: number;
    avg_latency_ms: number;
  };
}

export interface SystemConfigPayload {
  server: {
    listen_host: string;
    listen_port: number;
    base_url: string;
  };
  paths: {
    data_dir: string;
    db_path: string;
    upload_dir: string;
    log_dir: string;
  };
  log: {
    level: string;
    format: string;
  };
  i18n: {
    default_locale: string;
  };
  iconify: {
    mirror: string;
  };
  metric: {
    retention_minutes: number;
    cleanup_interval_minutes: number;
  };
  probe: {
    default_interval_sec: number;
    default_timeout_sec: number;
  };
  mcp?: {
    enabled: boolean;
    api_key: string;
  };
}

export interface SystemConfigPatch {
  default_locale?: string;
  iconify_mirror?: string;
  log_level?: string;
  metric_retention_minutes?: number;
  metric_cleanup_interval_minutes?: number;
  probe_default_interval_sec?: number;
  probe_default_timeout_sec?: number;
  mcp_enabled?: boolean;
  mcp_api_key?: string;
}

export interface MCPToolDef {
  name: string;
  description: string;
  inputSchema: Record<string, unknown>;
}

export interface MCPResourceDef {
  uri: string;
  name: string;
  description: string;
  mimeType: string;
}

export interface MCPInfoPayload {
  enabled: boolean;
  api_key: string;
  auth_required: boolean;
  server_name: string;
  protocol_version: string;
  streamable_path: string;
  sse_path: string;
  tools: MCPToolDef[];
  resources: MCPResourceDef[];
}

export function fetchSystemInfo(): Promise<SystemInfo> {
  return getRpc().call<SystemInfo>('system.info');
}

export function fetchSystemConfig(): Promise<SystemConfigPayload> {
  return getRpc().call<SystemConfigPayload>('system.config.get');
}

export function updateSystemConfig(patch: SystemConfigPatch): Promise<SystemConfigPayload> {
  return getRpc().call<SystemConfigPayload>('system.config.update', patch as Record<string, unknown>);
}

export function fetchMCPInfo(): Promise<MCPInfoPayload> {
  return getRpc().call<MCPInfoPayload>('mcp.info');
}

export function testMCPTool(name: string, args: Record<string, unknown> = {}): Promise<unknown> {
  return getRpc().call('mcp.testTool', { name, arguments: args });
}

export function autoOrganizeApps(
  strategy: 'smart' | 'category' | 'status' | 'ip' | 'name' = 'smart',
  autoCategorize = true,
): Promise<{ ok: boolean; updated_count: number; total_apps: number }> {
  return getRpc().call('widget.autoOrganize', {
    strategy,
    auto_categorize: autoCategorize,
  });
}

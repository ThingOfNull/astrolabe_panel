/**
 * Smart App Catalog: category inference, URL/IP parsing, sorting, and grouping
 * shared between HomePage Bento Launcher, CommandPalette, and Admin Console.
 * Keeps category names 100% aligned with backend internal/mcp/catalog.go.
 */
import type { Widget } from '@/canvas/types';
import type { ProbeStatusItem } from '@/stores/probe';
import type { SmartLinkConfig } from '@/widgets/types';

export interface CategoryMeta {
  id: string;
  labelZh: string;
  labelEn: string;
  icon: string;
  color: string;
  priority: number;
}

export const BUILTIN_CATEGORIES: CategoryMeta[] = [
  {
    id: '存储与运维',
    labelZh: '存储与运维',
    labelEn: 'Storage & Ops',
    icon: 'mdi:server-network',
    color: '#38bdf8',
    priority: 10,
  },
  {
    id: '网络与路由',
    labelZh: '网络与路由',
    labelEn: 'Networking',
    icon: 'mdi:router-network',
    color: '#2dd4bf',
    priority: 20,
  },
  {
    id: '媒体影音',
    labelZh: '媒体影音',
    labelEn: 'Media',
    icon: 'mdi:play-circle-outline',
    color: '#fb923c',
    priority: 30,
  },
  {
    id: '下载工具',
    labelZh: '下载工具',
    labelEn: 'Downloads',
    icon: 'mdi:download-circle-outline',
    color: '#22d3ee',
    priority: 40,
  },
  {
    id: '系统监控',
    labelZh: '系统监控',
    labelEn: 'Monitoring',
    icon: 'mdi:chart-areaspline',
    color: '#34d399',
    priority: 50,
  },
  {
    id: '智能家居',
    labelZh: '智能家居',
    labelEn: 'Smart Home',
    icon: 'mdi:home-automation',
    color: '#fbbf24',
    priority: 60,
  },
  {
    id: 'AI 与开发',
    labelZh: 'AI 与开发',
    labelEn: 'AI & Dev',
    icon: 'mdi:robot-outline',
    color: '#60a5fa',
    priority: 70,
  },
  {
    id: '自建应用',
    labelZh: '自建应用',
    labelEn: 'Custom Apps',
    icon: 'mdi:rocket-launch-outline',
    color: '#fb7185',
    priority: 80,
  },
];

const CATEGORY_MAP = new Map(BUILTIN_CATEGORIES.map((c) => [c.id, c]));

export type AppSortMode = 'smart' | 'category' | 'status' | 'ip' | 'name' | 'manual';
export type AppDensity = 'comfortable' | 'compact';
export type HomeViewMode = 'bento' | 'canvas';

export interface AppEntry {
  id: number;
  widget: Widget;
  title: string;
  url: string;
  displayUrl: string;
  host: string;
  port: string;
  description: string;
  explicitCategory: string;
  category: string;
  tags: string[];
  accentColor: string;
  pinned: boolean;
  sortOrder: number;
  openInNewTab: boolean;
  probeEnabled: boolean;
  status: 'ok' | 'down' | 'unknown' | 'disabled';
  latencyMs: number;
}

export interface AppGroup {
  key: string;
  title: string;
  subtitle?: string;
  icon: string;
  color: string;
  items: AppEntry[];
  onlineCount: number;
  probedCount: number;
}

function containsAny(hay: string, needles: string[]): boolean {
  return needles.some((n) => hay.includes(n));
}

export function inferAppCategory(title: string, url: string): string {
  const hay = `${title} ${url}`.toLowerCase();
  if (
    containsAny(hay, [
      'truenas',
      'portainer',
      'docker',
      'filebrowser',
      'syncthing',
      'unraid',
      'proxmox',
      'pve',
      'esxi',
      'cockpit',
      'minio',
      'nextcloud',
      'owncloud',
      'openlist',
      'alist',
      'samba',
      'nas',
      'vaultwarden',
      'bitwarden',
    ])
  ) {
    return '存储与运维';
  }
  if (
    containsAny(hay, [
      'route',
      'router',
      'openwrt',
      'switch',
      'clash',
      'mihomo',
      'metacube',
      'wifi',
      'ap',
      'ddns',
      'lucky',
      'nginx',
      'traefik',
      'caddy',
      'tailscale',
      'wireguard',
      'adguard',
      'pihole',
      'opnsense',
      'pfsense',
      'ikuai',
      'zerotier',
      'frp',
    ])
  ) {
    return '网络与路由';
  }
  if (
    containsAny(hay, [
      'jellyfin',
      'plex',
      'emby',
      'immich',
      'navidrome',
      'subsonic',
      'audiobookshelf',
      'komga',
      'kavita',
      'stash',
      'moviepilot',
      'sonarr',
      'radarr',
      'bazarr',
      'kodi',
      'youtube',
      'bilibili',
    ])
  ) {
    return '媒体影音';
  }
  if (
    containsAny(hay, [
      'qbittorrent',
      'qbit',
      'transmission',
      'aria2',
      'aria',
      'deluge',
      'rtorrent',
      'jackett',
      'prowlarr',
      'metube',
      'yt-dlp',
      'download',
      'thunder',
      'xunlei',
    ])
  ) {
    return '下载工具';
  }
  if (
    containsAny(hay, [
      'netdata',
      'scrutiny',
      'grafana',
      'prometheus',
      'uptime',
      'kuma',
      'beszel',
      'glances',
      'dozzle',
      'zabbix',
      'komari',
      'nezha',
      'monitor',
      'metrics',
      'loki',
    ])
  ) {
    return '系统监控';
  }
  if (
    containsAny(hay, [
      'xiaomi',
      'mijia',
      'homeassistant',
      'home-assistant',
      'hass',
      'zigbee',
      'mqtt',
      'esphome',
      'homekit',
      'homebridge',
      'gateway',
      'iot',
      'smart',
    ])
  ) {
    return '智能家居';
  }
  if (
    containsAny(hay, [
      'ollama',
      'open-webui',
      'webui',
      'dify',
      'n8n',
      'gitea',
      'gitlab',
      'forgejo',
      'github',
      'code-server',
      'vscode',
      'jupyter',
      'mcp',
      'llm',
      'chatgpt',
      'claude',
      'gemini',
      'ai',
      'agent',
      'rag',
      'comfyui',
      'vllm',
    ])
  ) {
    return 'AI 与开发';
  }
  return '自建应用';
}

export function categoryMetaOf(category: string, locale = 'zh-CN'): {
  label: string;
  icon: string;
  color: string;
  priority: number;
} {
  const m = CATEGORY_MAP.get(category);
  if (m) {
    return {
      label: locale === 'en-US' ? m.labelEn : m.labelZh,
      icon: m.icon,
      color: m.color,
      priority: m.priority,
    };
  }
  return {
    label: category || (locale === 'en-US' ? 'Custom Apps' : '自建应用'),
    icon: 'mdi:apps',
    color: '#94a3b8',
    priority: 100,
  };
}

export function parseHostPort(rawUrl: string): { host: string; port: string; displayUrl: string } {
  const trimmed = rawUrl.trim();
  if (!trimmed) return { host: '', port: '', displayUrl: '' };
  const displayUrl = trimmed.replace(/^https?:\/\//i, '').replace(/\/+$/, '');
  try {
    const u = new URL(trimmed);
    const port = u.port || (u.protocol === 'https:' ? '443' : u.protocol === 'http:' ? '80' : '');
    return { host: u.hostname, port, displayUrl };
  } catch {
    return { host: '', port: '', displayUrl };
  }
}

export function toAppEntry(
  w: Widget,
  probeItem: ProbeStatusItem | undefined,
  defaultTitle: string,
): AppEntry {
  const cfg = (w.config ?? {}) as Partial<SmartLinkConfig>;
  const title = (cfg.title ?? '').trim() || defaultTitle;
  const url = (cfg.url ?? '').trim();
  const { host, port, displayUrl } = parseHostPort(url);
  const explicitCategory = (cfg.category ?? '').trim();
  const category = explicitCategory || inferAppCategory(title, url);
  const probeEnabled = cfg.probe?.enabled !== false;
  const status: AppEntry['status'] = !probeEnabled
    ? 'disabled'
    : (probeItem?.status ?? 'unknown');

  return {
    id: w.id,
    widget: w,
    title,
    url,
    displayUrl,
    host,
    port,
    description: (cfg.description ?? '').trim(),
    explicitCategory,
    category,
    tags: Array.isArray(cfg.tags) ? cfg.tags.map((t) => String(t).trim()).filter(Boolean) : [],
    accentColor: (cfg.accent_color ?? '').trim(),
    pinned: Boolean(cfg.pinned),
    sortOrder: typeof cfg.sort_order === 'number' ? cfg.sort_order : 0,
    openInNewTab: cfg.open_in_new_tab !== false,
    probeEnabled,
    status,
    latencyMs: probeEnabled ? (probeItem?.latency_ms ?? -1) : -1,
  };
}

function statusRank(st: AppEntry['status']): number {
  switch (st) {
    case 'ok':
      return 0;
    case 'disabled':
      return 1;
    case 'unknown':
      return 2;
    default:
      return 3;
  }
}

export function compareHosts(a: string, b: string): number {
  const pa = a.split('.').map(Number);
  const pb = b.split('.').map(Number);
  if (pa.length === 4 && pb.length === 4 && pa.every((n) => !Number.isNaN(n)) && pb.every((n) => !Number.isNaN(n))) {
    for (let i = 0; i < 4; i++) {
      if (pa[i] !== pb[i]) return pa[i] - pb[i];
    }
    return 0;
  }
  return a.localeCompare(b);
}

export function sortAppEntries(entries: AppEntry[], mode: AppSortMode): AppEntry[] {
  const list = [...entries];
  list.sort((a, b) => {
    if (mode !== 'manual' && a.pinned !== b.pinned) {
      return a.pinned ? -1 : 1;
    }
    switch (mode) {
      case 'name':
        return a.title.localeCompare(b.title);
      case 'status': {
        const sr = statusRank(a.status) - statusRank(b.status);
        if (sr !== 0) return sr;
        if (a.status === 'ok' && b.status === 'ok' && a.latencyMs !== b.latencyMs) {
          return (a.latencyMs < 0 ? 99999 : a.latencyMs) - (b.latencyMs < 0 ? 99999 : b.latencyMs);
        }
        return a.title.localeCompare(b.title);
      }
      case 'ip': {
        const hr = compareHosts(a.host || 'zzz', b.host || 'zzz');
        if (hr !== 0) return hr;
        const pDiff = Number(a.port || 0) - Number(b.port || 0);
        if (pDiff !== 0) return pDiff;
        return a.title.localeCompare(b.title);
      }
      case 'manual': {
        if (a.sortOrder !== b.sortOrder) return a.sortOrder - b.sortOrder;
        if (a.widget.y !== b.widget.y) return a.widget.y - b.widget.y;
        return a.widget.x - b.widget.x;
      }
      case 'category': {
        const pa = categoryMetaOf(a.category).priority;
        const pb = categoryMetaOf(b.category).priority;
        if (pa !== pb) return pa - pb;
        if (a.category !== b.category) return a.category.localeCompare(b.category);
        if (a.sortOrder !== b.sortOrder) return a.sortOrder - b.sortOrder;
        return a.title.localeCompare(b.title);
      }
      case 'smart':
      default: {
        const pa = categoryMetaOf(a.category).priority;
        const pb = categoryMetaOf(b.category).priority;
        if (pa !== pb) return pa - pb;
        if (a.category !== b.category) return a.category.localeCompare(b.category);
        const sr = statusRank(a.status) - statusRank(b.status);
        if (sr !== 0) return sr;
        if (a.sortOrder !== b.sortOrder) return a.sortOrder - b.sortOrder;
        return a.title.localeCompare(b.title);
      }
    }
  });
  return list;
}

export function groupAppEntries(
  entries: AppEntry[],
  mode: AppSortMode,
  locale: string,
  pinnedTitle: string,
): AppGroup[] {
  const sorted = sortAppEntries(entries, mode);
  if (mode === 'status' || mode === 'name' || mode === 'manual') {
    return [
      {
        key: '__all__',
        title: '',
        icon: 'mdi:apps',
        color: '#38bdf8',
        items: sorted,
        onlineCount: sorted.filter((i) => i.status === 'ok').length,
        probedCount: sorted.filter((i) => i.probeEnabled).length,
      },
    ];
  }

  const groups: AppGroup[] = [];

  if (mode === 'ip') {
    const byHost = new Map<string, AppEntry[]>();
    for (const item of sorted) {
      const key = item.host || 'other';
      const arr = byHost.get(key) ?? [];
      arr.push(item);
      byHost.set(key, arr);
    }
    const keys = [...byHost.keys()].sort((a, b) => compareHosts(a, b));
    for (const key of keys) {
      const items = byHost.get(key)!;
      const ports = [...new Set(items.map((i) => i.port).filter(Boolean))];
      groups.push({
        key: `ip:${key}`,
        title: key,
        subtitle: ports.length > 0 ? `:${ports.slice(0, 5).join(' · :')}${ports.length > 5 ? ' …' : ''}` : undefined,
        icon: 'mdi:ip-network-outline',
        color: '#38bdf8',
        items,
        onlineCount: items.filter((i) => i.status === 'ok').length,
        probedCount: items.filter((i) => i.probeEnabled).length,
      });
    }
    return groups;
  }

  // 'smart' or 'category'
  const pinned = sorted.filter((i) => i.pinned);
  const rest = sorted.filter((i) => !i.pinned);
  if (pinned.length > 0) {
    groups.push({
      key: '__pinned__',
      title: pinnedTitle,
      icon: 'mdi:pin-outline',
      color: '#fbbf24',
      items: pinned,
      onlineCount: pinned.filter((i) => i.status === 'ok').length,
      probedCount: pinned.filter((i) => i.probeEnabled).length,
    });
  }

  const byCat = new Map<string, AppEntry[]>();
  for (const item of rest) {
    const arr = byCat.get(item.category) ?? [];
    arr.push(item);
    byCat.set(item.category, arr);
  }
  const catKeys = [...byCat.keys()].sort((a, b) => {
    const pa = categoryMetaOf(a, locale).priority;
    const pb = categoryMetaOf(b, locale).priority;
    if (pa !== pb) return pa - pb;
    return a.localeCompare(b);
  });

  for (const cat of catKeys) {
    const items = byCat.get(cat)!;
    const meta = categoryMetaOf(cat, locale);
    groups.push({
      key: `cat:${cat}`,
      title: meta.label,
      icon: meta.icon,
      color: meta.color,
      items,
      onlineCount: items.filter((i) => i.status === 'ok').length,
      probedCount: items.filter((i) => i.probeEnabled).length,
    });
  }

  return groups;
}

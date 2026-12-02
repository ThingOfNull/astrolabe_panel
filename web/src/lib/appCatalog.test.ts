import { describe, expect, it } from 'vitest';

import type { Widget } from '@/canvas/types';

import {
  compareHosts,
  groupAppEntries,
  inferAppCategory,
  toAppEntry,
} from './appCatalog';

function makeLinkWidget(id: number, title: string, url: string, extra: Record<string, unknown> = {}): Widget {
  return {
    id,
    board_id: 1,
    type: 'link',
    x: 0,
    y: 0,
    w: 36,
    h: 9,
    z_index: 0,
    icon_type: 'ICONIFY',
    icon_value: 'mdi:web',
    data_source_id: null,
    metric_query: null,
    config: { title, url, ...extra },
  };
}

describe('appCatalog', () => {
  it('infers clean homelab categories', () => {
    expect(inferAppCategory('Truenas', 'http://192.168.10.101')).toBe('存储与运维');
    expect(inferAppCategory('Portainer', 'https://192.168.10.101:31015')).toBe('存储与运维');
    expect(inferAppCategory('Clash', 'http://192.168.10.4/ui/#')).toBe('网络与路由');
    expect(inferAppCategory('jellyfin', 'http://192.168.10.101:8096')).toBe('媒体影音');
    expect(inferAppCategory('Qbittorrent', 'http://192.168.10.201:8085')).toBe('下载工具');
    expect(inferAppCategory('netdata', 'http://192.168.10.206:20489')).toBe('系统监控');
    expect(inferAppCategory('Xiaomi Center Gateway', 'http://192.168.10.98')).toBe('智能家居');
    expect(inferAppCategory('Open WebUI', 'http://192.168.10.101:3000')).toBe('AI 与开发');
    expect(inferAppCategory('My Custom Notes', 'http://192.168.10.101:5230')).toBe('自建应用');
  });

  it('compares IPv4 addresses numerically', () => {
    expect(compareHosts('192.168.10.2', '192.168.10.101')).toBeLessThan(0);
    expect(compareHosts('192.168.10.101', '192.168.10.201')).toBeLessThan(0);
  });

  it('groups pinned first, then categories with online before offline in smart mode', () => {
    const entries = [
      toAppEntry(makeLinkWidget(1, 'Qbittorrent', 'http://192.168.10.201:8085'), { widget_id: 1, status: 'down', latency_ms: -1, checked_at: '' }, 'Link'),
      toAppEntry(makeLinkWidget(2, 'Truenas', 'http://192.168.10.101'), { widget_id: 2, status: 'ok', latency_ms: 1, checked_at: '' }, 'Link'),
      toAppEntry(makeLinkWidget(3, 'Memos', 'http://192.168.10.101:5230', { pinned: true, description: 'Notes' }), { widget_id: 3, status: 'ok', latency_ms: 5, checked_at: '' }, 'Link'),
    ];
    const groups = groupAppEntries(entries, 'smart', 'zh-CN', '置顶常用');
    expect(groups[0].key).toBe('__pinned__');
    expect(groups[0].items.map((i) => i.title)).toEqual(['Memos']);
    expect(groups[1].title).toBe('存储与运维');
    expect(groups[2].title).toBe('下载工具');
  });

  it('groups cleanly by host IP in ip mode', () => {
    const entries = [
      toAppEntry(makeLinkWidget(1, 'Portainer', 'https://192.168.10.101:31015'), undefined, 'Link'),
      toAppEntry(makeLinkWidget(2, 'Route', 'http://192.168.10.1'), undefined, 'Link'),
      toAppEntry(makeLinkWidget(3, 'Jellyfin', 'http://192.168.10.101:8096'), undefined, 'Link'),
    ];
    const groups = groupAppEntries(entries, 'ip', 'zh-CN', '置顶常用');
    expect(groups.map((g) => g.title)).toEqual(['192.168.10.1', '192.168.10.101']);
    expect(groups[1].items.map((i) => i.title)).toEqual(['Jellyfin', 'Portainer']);
  });
});

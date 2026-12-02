import { defineStore } from 'pinia';
import { computed, ref } from 'vue';

import { getEvents } from '@/api/events';
import { getRpc } from '@/api/jsonrpc';

export interface ProbeStatusItem {
  widget_id: number;
  status: 'ok' | 'down' | 'unknown';
  latency_ms: number;
  checked_at: string;
}

export interface ProbeCheckSingleResult {
  item: ProbeStatusItem | null;
  status_code?: number;
  error?: string;
}

export interface ProbeAdHocResult {
  status: 'ok' | 'down' | 'unknown';
  latency_ms: number;
  status_code?: number;
  error?: string;
}

export const useProbeStore = defineStore('probe', () => {
  const statuses = ref<Record<number, ProbeStatusItem>>({});
  const checking = ref(false);

  async function fetchAll(): Promise<void> {
    try {
      const res = await getRpc().call<{ items: ProbeStatusItem[] }>('probe.status');
      const next: Record<number, ProbeStatusItem> = {};
      for (const item of res.items ?? []) {
        next[item.widget_id] = item;
      }
      statuses.value = next;
    } catch (err) {
      console.warn('[probe] fetch failed', err);
    }
  }

  async function checkWidget(widgetId: number): Promise<ProbeCheckSingleResult> {
    const res = await getRpc().call<ProbeCheckSingleResult>('probe.check', {
      widget_id: widgetId,
    });
    if (res.item) {
      statuses.value = {
        ...statuses.value,
        [widgetId]: res.item,
      };
    }
    return res;
  }

  async function checkAll(): Promise<ProbeStatusItem[]> {
    checking.value = true;
    try {
      const res = await getRpc().call<{ items: ProbeStatusItem[] }>('probe.check', {});
      const next = { ...statuses.value };
      for (const item of res.items ?? []) {
        next[item.widget_id] = item;
      }
      statuses.value = next;
      return res.items ?? [];
    } finally {
      checking.value = false;
    }
  }

  async function testAdHoc(params: {
    url?: string;
    type?: 'http' | 'tcp';
    host?: string;
    timeout_sec?: number;
  }): Promise<ProbeAdHocResult> {
    return getRpc().call<ProbeAdHocResult>('probe.check', params as Record<string, unknown>);
  }

  const statusOf = computed(() => (id: number): 'ok' | 'down' | 'unknown' => {
    return statuses.value[id]?.status ?? 'unknown';
  });

  const itemOf = computed(() => (id: number): ProbeStatusItem | undefined => {
    return statuses.value[id];
  });

  function subscribeEvents(): () => void {
    const ev = getEvents();
    const offProbe = ev.on('probe.changed', (p) => {
      if (!p || typeof p.widget_id !== 'number') return;
      statuses.value = {
        ...statuses.value,
        [p.widget_id]: {
          widget_id: p.widget_id,
          status: p.status,
          latency_ms: p.latency_ms,
          checked_at: p.checked_at,
        },
      };
    });
    const offDeleted = ev.on('widget.deleted', (p) => {
      if (!p || typeof p.id !== 'number') return;
      if (p.id in statuses.value) {
        const next = { ...statuses.value };
        delete next[p.id];
        statuses.value = next;
      }
    });
    const offImported = ev.on('datasource.changed', (p) => {
      if (p?.imported) void fetchAll();
    });
    return () => {
      offProbe();
      offDeleted();
      offImported();
    };
  }

  return {
    statuses,
    checking,
    fetchAll,
    checkWidget,
    checkAll,
    testAdHoc,
    statusOf,
    itemOf,
    subscribeEvents,
  };
});

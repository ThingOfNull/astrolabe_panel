<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import type { EntityListItem, EntityListPayload } from '@/api/types';
import type { Widget } from '@/canvas/types';
import { useMetricStore } from '@/stores/metric';

interface StatusGridConfig {
  title?: string;
  cell_min_px?: number;
}

const props = defineProps<{ widget: Widget }>();

const { t } = useI18n();
const metricStore = useMetricStore();

const cfg = computed<StatusGridConfig>(() => (props.widget.config ?? {}) as StatusGridConfig);

const items = computed<EntityListItem[]>(() => {
  const ent = metricStore.payloadOf(props.widget.id)?.entity_list as EntityListPayload | undefined;
  return ent?.items ?? [];
});

const errorMsg = computed(() => metricStore.errorOf(props.widget.id));

const okCount = computed(() => items.value.filter((i) => i.status === 'ok').length);

function dotColor(s: EntityListItem['status']): string {
  switch (s) {
    case 'ok':
      return 'var(--astro-status-ok)';
    case 'warn':
      return 'var(--astro-status-warn, #fbbf24)';
    case 'down':
      return 'var(--astro-status-err)';
    default:
      return 'var(--astro-status-unknown)';
  }
}

function cellClass(s: EntityListItem['status']): string {
  switch (s) {
    case 'ok':
      return 'border-emerald-400/25 bg-emerald-500/10 hover:bg-emerald-500/15';
    case 'warn':
      return 'border-amber-400/30 bg-amber-500/10 hover:bg-amber-500/15';
    case 'down':
      return 'border-rose-400/30 bg-rose-500/12 hover:bg-rose-500/20';
    default:
      return 'border-white/10 bg-white/[0.04]';
  }
}

function tooltip(item: EntityListItem): string {
  const parts = [`${item.label}`, t('statusgrid.statusLabel', { status: item.status })];
  if (item.extra) {
    for (const [k, v] of Object.entries(item.extra)) {
      if (typeof v === 'string' || typeof v === 'number' || typeof v === 'boolean') {
        parts.push(`${k}: ${v}`);
      }
    }
  }
  return parts.join('\n');
}
</script>

<template>
  <div class="relative flex h-full w-full flex-col p-3">
    <div
      v-if="cfg.title || items.length > 0"
      class="mb-2 flex items-center justify-between gap-2"
    >
      <span class="truncate text-xs font-semibold tracking-wide text-[color:var(--astro-text-secondary)]">
        {{ cfg.title || t('widget.default_title.grid') }}
      </span>
      <span
        v-if="items.length > 0"
        class="astro-mono-num shrink-0 rounded-full bg-white/[0.06] px-2 py-0.5 text-[10px] text-[color:var(--astro-text-secondary)]"
      >
        {{ okCount }}/{{ items.length }}
      </span>
    </div>
    <div
      class="grid flex-1 auto-rows-max gap-1.5 overflow-auto"
      :style="{ gridTemplateColumns: `repeat(auto-fill, minmax(${cfg.cell_min_px ?? 84}px, 1fr))` }"
    >
      <div
        v-for="item in items"
        :key="item.id"
        :title="tooltip(item)"
        class="flex h-9 items-center gap-2 truncate rounded-lg border px-2.5 text-xs font-medium text-[color:var(--astro-text-primary)] transition"
        :class="cellClass(item.status)"
      >
        <span
          class="h-2 w-2 shrink-0 rounded-full"
          :style="{ backgroundColor: dotColor(item.status), boxShadow: `0 0 6px ${dotColor(item.status)}` }"
        />
        <span class="astro-mono-num truncate text-[11px]">{{ item.label }}</span>
      </div>
      <p
        v-if="items.length === 0"
        class="col-span-full py-4 text-center text-xs text-[color:var(--astro-text-secondary)]"
      >
        {{ t('statusgrid.empty') }}
      </p>
    </div>
    <div
      v-if="errorMsg"
      class="absolute inset-x-3 bottom-2 truncate rounded-md border border-rose-500/30 bg-rose-950/75 px-2.5 py-1 text-[11px] text-rose-200"
      :title="errorMsg"
    >
      {{ errorMsg }}
    </div>
  </div>
</template>

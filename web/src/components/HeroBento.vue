<script setup lang="ts">
/**
 * HeroBento: renders all non-link widgets (Spotlight Search, Clock, Weather,
 * CPU/MEM Gauges, Charts, Status Grids, Text) at native 1:1 sharpness inside a
 * symmetrical Bento strip above the Elastic Smart App Launcher.
 */
import { Icon } from '@iconify/vue';
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Widget } from '@/canvas/types';
import WidgetTile from '@/canvas/WidgetTile.vue';
import WidgetRenderer from '@/widgets/WidgetRenderer.vue';

const props = defineProps<{
  widgets: Widget[];
  basePx: number;
  searchFocusKey: number;
}>();

const { t } = useI18n();
const bentoCollapsed = ref(false);

const nonLinkWidgets = computed(() =>
  props.widgets
    .filter((w) => w.type !== 'link' && w.type !== 'divider')
    .sort((a, b) => a.y - b.y || a.x - b.x),
);

const searchWidget = computed(() => nonLinkWidgets.value.find((w) => w.type === 'search') ?? null);

// Order Bento cards thoughtfully: Clock -> Weather -> Gauges/BigNumbers -> Wide Charts/Grids
const bentoCards = computed(() => {
  const rank = (type: string): number => {
    if (type === 'clock') return 10;
    if (type === 'weather') return 20;
    if (type === 'gauge' || type === 'bignumber' || type === 'liquid' || type === 'progress_ring' || type === 'radial3d') return 30;
    return 40;
  };
  return nonLinkWidgets.value
    .filter((w) => w.id !== searchWidget.value?.id)
    .sort((a, b) => rank(a.type) - rank(b.type) || a.x - b.x || a.y - b.y);
});

function cardSpanClass(w: Widget, total: number): string {
  if (w.type === 'line' || w.type === 'bar' || w.type === 'grid' || w.type === 'heatmap' || w.type === 'timeline') {
    return 'col-span-12 lg:col-span-6 h-[184px]';
  }
  if (total === 1) return 'col-span-12 sm:col-span-6 lg:col-span-4 h-[142px]';
  if (total === 2) return 'col-span-12 sm:col-span-6 h-[142px]';
  if (total === 3) return 'col-span-12 sm:col-span-4 h-[142px]';
  // 4+ cards (e.g. Clock + Weather + CPU + MEM): symmetrical 4-column Bento strip!
  return 'col-span-12 sm:col-span-6 lg:col-span-3 h-[142px]';
}
</script>

<template>
  <section
    v-if="searchWidget || bentoCards.length > 0"
    class="w-full space-y-3"
  >
    <!-- Tier 1: Centered Spotlight Search Bar -->
    <div
      v-if="searchWidget"
      class="mx-auto w-full max-w-3xl"
    >
      <WidgetTile
        :widget="searchWidget"
        :base-px="basePx"
        layout="flow"
        class="h-[56px] w-full"
      >
        <WidgetRenderer
          :widget="searchWidget"
          :interactive="true"
          :search-focus-key="searchFocusKey"
        />
      </WidgetTile>
    </div>

    <!-- Tier 2: Symmetrical Utility & Telemetry Bento Row -->
    <div
      v-if="bentoCards.length > 0"
      class="space-y-1.5"
    >
      <div
        v-show="!bentoCollapsed"
        class="grid grid-cols-12 gap-3"
      >
        <div
          v-for="w in bentoCards"
          :key="w.id"
          :class="cardSpanClass(w, bentoCards.length)"
        >
          <WidgetTile
            :widget="w"
            :base-px="basePx"
            layout="flow"
            class="h-full w-full"
          >
            <WidgetRenderer
              :widget="w"
              :interactive="true"
              :search-focus-key="searchFocusKey"
            />
          </WidgetTile>
        </div>
      </div>

      <!-- Subtle collapse toggle so users with huge app libraries can maximize vertical space -->
      <div class="flex justify-end px-1">
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] text-[color:var(--astro-text-secondary)] opacity-65 transition hover:bg-white/[0.08] hover:text-[color:var(--astro-text-primary)] hover:opacity-100"
          @click="bentoCollapsed = !bentoCollapsed"
        >
          <Icon
            :icon="bentoCollapsed ? 'mdi:chevron-down' : 'mdi:chevron-up'"
            width="14"
            height="14"
          />
          <span>{{ bentoCollapsed ? t('launcher.showWidgets', { n: bentoCards.length }) : t('launcher.hideWidgets') }}</span>
        </button>
      </div>
    </div>
  </section>
</template>

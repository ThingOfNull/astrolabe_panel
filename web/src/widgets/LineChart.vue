<script setup lang="ts">
import * as echarts from 'echarts/core';
import { LineChart } from 'echarts/charts';
import {
  GridComponent,
  LegendComponent,
  TitleComponent,
  TooltipComponent,
} from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

import type { TimeSeriesPayload } from '@/api/types';
import type { Widget } from '@/canvas/types';
import { toCanvasRGBA, useEChartsTheme } from '@/composables/useEChartsTheme';
import { useMetricStore } from '@/stores/metric';
import { normalizeThresholds, pickColor } from '@/widgets/thresholds';
import type { Threshold } from '@/widgets/thresholds';

echarts.use([
  LineChart,
  CanvasRenderer,
  GridComponent,
  LegendComponent,
  TitleComponent,
  TooltipComponent,
]);

interface LineConfig {
  title?: string;
  smooth?: boolean;
  area_fill?: boolean;
  thresholds?: Threshold[];
}

const props = defineProps<{ widget: Widget }>();

const metricStore = useMetricStore();
const theme = useEChartsTheme();
const containerRef = ref<HTMLDivElement | null>(null);
let chart: echarts.ECharts | null = null;
let ro: ResizeObserver | null = null;

const cfg = computed<LineConfig>(() => {
  const raw = (props.widget.config ?? {}) as LineConfig;
  return { ...raw, thresholds: normalizeThresholds(raw.thresholds) };
});

const payload = computed(() => metricStore.payloadOf(props.widget.id));
const errorMsg = computed(() => metricStore.errorOf(props.widget.id));

const PALETTE = ['#38bdf8', '#2dd4bf', '#34d399', '#fbbf24', '#fb7185', '#60a5fa'];

function buildOption(): echarts.EChartsCoreOption {
  const ts = payload.value?.time_series as TimeSeriesPayload | undefined;
  const allSeries = ts?.series ?? [];
  let last: number | null = null;
  for (const s of allSeries) {
    const tail = s.points[s.points.length - 1];
    if (tail && (last === null || tail[1] > last)) last = tail[1];
  }
  const t = theme.value;
  const primaryColor = pickColor(last, cfg.value.thresholds, t.accentBrand);

  const seriesData = allSeries.map((s, idx) => {
    const col = idx === 0 ? primaryColor : PALETTE[idx % PALETTE.length];
    return {
      name: s.name,
      type: 'line' as const,
      showSymbol: false,
      symbolSize: 6,
      smooth: cfg.value.smooth ?? true,
      areaStyle: cfg.value.area_fill
        ? {
            color: {
              type: 'linear',
              x: 0,
              y: 0,
              x2: 0,
              y2: 1,
              colorStops: [
                { offset: 0, color: toCanvasRGBA(col, 0.32) },
                { offset: 1, color: toCanvasRGBA(col, 0.01) },
              ],
            },
          }
        : undefined,
      lineStyle: { color: col, width: 2.2 },
      itemStyle: { color: col },
      data: s.points.map(([ptT, v]) => [ptT * 1000, v]),
    };
  });

  return {
    animationDuration: 350,
    grid: {
      left: 42,
      right: 14,
      top: cfg.value.title || allSeries.length > 1 ? 34 : 16,
      bottom: 24,
    },
    legend:
      allSeries.length > 1
        ? {
            textStyle: { color: t.textSecondary, fontSize: 10 },
            top: 4,
            right: 8,
            icon: 'roundRect',
            itemWidth: 10,
            itemHeight: 3,
          }
        : undefined,
    tooltip: {
      trigger: 'axis',
      backgroundColor: t.surface,
      borderColor: t.border,
      borderWidth: 1,
      textStyle: { color: t.textPrimary, fontSize: 12 },
    },
    xAxis: {
      type: 'time',
      axisLine: { lineStyle: { color: t.splitLine } },
      axisTick: { show: false },
      axisLabel: { color: t.textSecondary, fontSize: 10 },
    },
    yAxis: {
      type: 'value',
      name: ts?.unit ?? '',
      nameTextStyle: { color: t.textSecondary, fontSize: 10 },
      splitLine: { lineStyle: { color: t.splitLine, type: 'dashed' } },
      axisLabel: { color: t.textSecondary, fontSize: 10 },
    },
    series: seriesData,
  };
}

function render(): void {
  if (!chart) return;
  chart.setOption(buildOption(), { notMerge: true });
}

onMounted(() => {
  if (containerRef.value) {
    chart = echarts.init(containerRef.value, undefined, { renderer: 'canvas' });
    render();
    ro = new ResizeObserver(() => {
      requestAnimationFrame(() => chart?.resize());
    });
    ro.observe(containerRef.value);
  }
});

onBeforeUnmount(() => {
  ro?.disconnect();
  ro = null;
  if (chart) {
    chart.dispose();
    chart = null;
  }
});

watch([payload, cfg, theme], render, { deep: true });
</script>

<template>
  <div class="relative flex h-full w-full flex-col p-3">
    <div
      v-if="cfg.title"
      class="mb-1 flex items-center justify-between text-xs font-semibold tracking-wide text-[color:var(--astro-text-secondary)]"
    >
      <span class="truncate">{{ cfg.title }}</span>
    </div>
    <div
      ref="containerRef"
      class="min-h-0 flex-1 w-full"
    />
    <div
      v-if="errorMsg"
      class="absolute inset-x-3 bottom-2 truncate rounded-md border border-rose-500/30 bg-rose-950/75 px-2.5 py-1 text-[11px] text-rose-200"
      :title="errorMsg"
    >
      {{ errorMsg }}
    </div>
  </div>
</template>

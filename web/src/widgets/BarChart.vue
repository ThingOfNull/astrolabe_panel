<script setup lang="ts">
import * as echarts from 'echarts/core';
import { BarChart } from 'echarts/charts';
import { GridComponent, TitleComponent, TooltipComponent } from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

import type { CategoricalPayload } from '@/api/types';
import type { Widget } from '@/canvas/types';
import { toCanvasRGBA, useEChartsTheme } from '@/composables/useEChartsTheme';
import { useMetricStore } from '@/stores/metric';
import { normalizeThresholds, pickColor } from '@/widgets/thresholds';
import type { Threshold } from '@/widgets/thresholds';

echarts.use([BarChart, CanvasRenderer, GridComponent, TitleComponent, TooltipComponent]);

interface BarConfig {
  title?: string;
  horizontal?: boolean;
  top_n?: number;
  thresholds?: Threshold[];
}

const props = defineProps<{ widget: Widget }>();

const metricStore = useMetricStore();
const theme = useEChartsTheme();
const containerRef = ref<HTMLDivElement | null>(null);
let chart: echarts.ECharts | null = null;
let ro: ResizeObserver | null = null;

const cfg = computed<BarConfig>(() => {
  const raw = (props.widget.config ?? {}) as BarConfig;
  return { ...raw, thresholds: normalizeThresholds(raw.thresholds) };
});

const payload = computed(() => metricStore.payloadOf(props.widget.id));
const errorMsg = computed(() => metricStore.errorOf(props.widget.id));

function buildOption(): echarts.EChartsCoreOption {
  const cat = payload.value?.categorical as CategoricalPayload | undefined;
  let items = cat?.items ?? [];
  if (cfg.value.top_n && cfg.value.top_n > 0) {
    items = [...items].sort((a, b) => b.value - a.value).slice(0, cfg.value.top_n);
  }
  const labels = items.map((i) => i.label);
  const values = items.map((i) => i.value);
  const horizontal = cfg.value.horizontal ?? true;
  const t = theme.value;
  const labelStyle = { color: t.textSecondary, fontSize: 10 };
  const splitLine = { lineStyle: { color: t.splitLine, type: 'dashed' as const } };
  const axisLine = { lineStyle: { color: t.splitLine } };
  const valueAxis = {
    type: 'value' as const,
    axisLabel: labelStyle,
    splitLine,
    axisLine: { show: false },
    name: cat?.unit ?? '',
    nameTextStyle: { color: t.textSecondary, fontSize: 10 },
  };
  const categoryAxis = {
    type: 'category' as const,
    data: labels,
    inverse: horizontal,
    axisTick: { show: false },
    axisLabel: { ...labelStyle, interval: 0, rotate: horizontal ? 0 : 28 },
    axisLine,
  };
  return {
    animationDuration: 350,
    grid: {
      left: horizontal ? 86 : 38,
      right: 16,
      top: 12,
      bottom: horizontal ? 24 : 52,
    },
    tooltip: {
      trigger: 'axis',
      backgroundColor: t.surface,
      borderColor: t.border,
      borderWidth: 1,
      textStyle: { color: t.textPrimary, fontSize: 12 },
    },
    xAxis: horizontal ? valueAxis : categoryAxis,
    yAxis: horizontal ? categoryAxis : valueAxis,
    series: [
      {
        type: 'bar',
        showBackground: true,
        backgroundStyle: {
          color: t.trackBg,
          borderRadius: 6,
        },
        data: values.map((v) => {
          const col = pickColor(v, cfg.value.thresholds, t.accentInteractive);
          return {
            value: v,
            itemStyle: {
              color: {
                type: 'linear',
                x: 0,
                y: 0,
                x2: horizontal ? 1 : 0,
                y2: horizontal ? 0 : 1,
                colorStops: [
                  { offset: 0, color: toCanvasRGBA(col, 0.72) },
                  { offset: 1, color: col },
                ],
              },
              borderRadius: 6,
            },
          };
        }),
        barMaxWidth: 16,
      },
    ],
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
      class="mb-1 text-xs font-semibold tracking-wide text-[color:var(--astro-text-secondary)]"
    >
      {{ cfg.title }}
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

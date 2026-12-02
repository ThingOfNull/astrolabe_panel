<script setup lang="ts">
/**
 * Gauge: modern rounded-cap glowing arc telemetry widget.
 * Replaces legacy speedometer ticks/arrows with a clean Linear/Grafana-style
 * progress arc, centered tabular JetBrains Mono readout, and threshold accent glow.
 */
import * as echarts from 'echarts/core';
import { GaugeChart } from 'echarts/charts';
import { CanvasRenderer } from 'echarts/renderers';
import { TooltipComponent } from 'echarts/components';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

import type { ScalarPayload } from '@/api/types';
import type { Widget } from '@/canvas/types';
import { toCanvasRGBA, useEChartsTheme } from '@/composables/useEChartsTheme';
import { useMetricStore } from '@/stores/metric';
import { normalizeThresholds, pickColor } from '@/widgets/thresholds';
import type { GaugeConfig } from '@/widgets/types';

echarts.use([GaugeChart, CanvasRenderer, TooltipComponent]);

const props = defineProps<{
  widget: Widget;
}>();

const metricStore = useMetricStore();
const theme = useEChartsTheme();
const containerRef = ref<HTMLDivElement | null>(null);
const cardWidth = ref(240);
const cardHeight = ref(180);
let chart: echarts.ECharts | null = null;
let ro: ResizeObserver | null = null;

const cfg = computed<GaugeConfig>(() => {
  const c = (props.widget.config ?? {}) as Partial<GaugeConfig>;
  return {
    title: c.title ?? '',
    min: c.min ?? 0,
    max: c.max ?? 100,
    unit: c.unit ?? '',
    thresholds: normalizeThresholds(c.thresholds),
  };
});

const payload = computed(() => metricStore.payloadOf(props.widget.id));
const errorMsg = computed(() => metricStore.errorOf(props.widget.id));

const rawValue = computed<number | null>(() => {
  const p = payload.value;
  if (!p || p.shape !== 'Scalar' || !p.scalar) return null;
  return (p.scalar as ScalarPayload).value;
});

const unitText = computed(() => {
  if (cfg.value.unit) return cfg.value.unit;
  return payload.value?.scalar?.unit ?? '';
});

const accentColor = computed(() =>
  pickColor(rawValue.value, cfg.value.thresholds, theme.value.accentBrand),
);

function buildOption(): echarts.EChartsCoreOption {
  const v = rawValue.value ?? 0;
  const min = cfg.value.min ?? 0;
  const max = cfg.value.max ?? 100;
  const t = theme.value;
  const accent = accentColor.value;
  const minDim = Math.min(cardWidth.value, cardHeight.value);
  const arcWidth = Math.max(8, Math.min(15, Math.round(minDim * 0.075)));
  const detailSize = Math.max(18, Math.min(34, Math.round(minDim * 0.165)));
  const titleSize = Math.max(10, Math.min(13, Math.round(minDim * 0.062)));

  // Subtle colored halo showing threshold zones at the outer edge (only 2.5px thin)
  const range = Math.max(1, max - min);
  const stops = (cfg.value.thresholds ?? [])
    .map((th) => [Math.min(1, Math.max(0, (th.value - min) / range)), th.color] as [number, string])
    .sort((a, b) => a[0] - b[0]);

  const outerStops: [number, string][] = [];
  if (stops.length > 0) {
    let cursor = 0;
    let prevColor = toCanvasRGBA(t.accentBrand, 0.35);
    for (const [pos, col] of stops) {
      if (pos > cursor) outerStops.push([pos, prevColor]);
      prevColor = toCanvasRGBA(col, 0.55);
      cursor = pos;
    }
    if (cursor < 1) outerStops.push([1, prevColor]);
  }

  return {
    animationDuration: 450,
    animationDurationUpdate: 420,
    animationEasingUpdate: 'cubicOut',
    series: [
      // Thin outer threshold reference ring (only if thresholds exist)
      ...(outerStops.length > 0
        ? [
            {
              type: 'gauge',
              startAngle: 215,
              endAngle: -35,
              center: ['50%', '56%'],
              radius: '92%',
              min,
              max,
              axisLine: {
                roundCap: true,
                lineStyle: {
                  width: 2.5,
                  color: outerStops,
                },
              },
              pointer: { show: false },
              axisTick: { show: false },
              splitLine: { show: false },
              axisLabel: { show: false },
              detail: { show: false },
              data: [{ value: v }],
            },
          ]
        : []),
      // Primary sleek rounded-cap arc gauge
      {
        type: 'gauge',
        startAngle: 215,
        endAngle: -35,
        center: ['50%', '56%'],
        radius: '83%',
        min,
        max,
        progress: {
          show: true,
          roundCap: true,
          width: arcWidth,
          itemStyle: {
            color: accent,
            shadowBlur: 14,
            shadowColor: toCanvasRGBA(accent, 0.5),
          },
        },
        axisLine: {
          roundCap: true,
          lineStyle: {
            width: arcWidth,
            color: [[1, t.trackBg]],
          },
        },
        pointer: { show: false },
        anchor: { show: false },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        title: {
          show: Boolean(cfg.value.title),
          offsetCenter: [0, '56%'],
          fontSize: titleSize,
          fontWeight: 600,
          fontFamily: 'Inter, system-ui, sans-serif',
          color: t.textSecondary,
        },
        detail: {
          valueAnimation: true,
          offsetCenter: [0, '4%'],
          formatter: (val: number) => {
            if (rawValue.value === null) return '—';
            const str = new Intl.NumberFormat(undefined, {
              minimumFractionDigits: 1,
              maximumFractionDigits: 1,
            }).format(val);
            return `{val|${str}}{unit|${unitText.value}}`;
          },
          rich: {
            val: {
              fontSize: detailSize,
              fontWeight: 600,
              fontFamily: 'JetBrains Mono, ui-monospace, monospace',
              color: t.textPrimary,
            },
            unit: {
              fontSize: Math.max(11, Math.round(detailSize * 0.52)),
              fontWeight: 500,
              fontFamily: 'JetBrains Mono, ui-monospace, monospace',
              color: accent,
              padding: [0, 0, 2, 3],
            },
          },
        },
        data: [{ value: v, name: cfg.value.title ?? '' }],
      },
    ],
  };
}

function render(): void {
  if (!chart) return;
  chart.setOption(buildOption(), { notMerge: true });
}

function resize(): void {
  if (!containerRef.value) return;
  cardWidth.value = containerRef.value.clientWidth || 240;
  cardHeight.value = containerRef.value.clientHeight || 180;
  if (chart) {
    chart.resize();
    render();
  }
}

onMounted(() => {
  if (containerRef.value) {
    cardWidth.value = containerRef.value.clientWidth || 240;
    cardHeight.value = containerRef.value.clientHeight || 180;
    chart = echarts.init(containerRef.value, undefined, { renderer: 'canvas' });
    render();
    ro = new ResizeObserver(() => {
      requestAnimationFrame(resize);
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
  <div class="relative flex h-full w-full flex-col p-2.5">
    <!-- Subtle colored ambient glow behind the arc -->
    <div
      class="pointer-events-none absolute inset-0 opacity-20 transition-colors duration-500"
      :style="{
        background: `radial-gradient(circle at 50% 55%, ${accentColor}, transparent 68%)`,
      }"
    />
    <div
      ref="containerRef"
      class="relative z-[1] h-full w-full"
    />
    <div
      v-if="errorMsg"
      class="absolute inset-x-3 bottom-2 z-10 truncate rounded-md border border-rose-500/30 bg-rose-950/75 px-2.5 py-1 text-[11px] text-rose-200 backdrop-blur-sm"
      :title="errorMsg"
    >
      {{ errorMsg }}
    </div>
  </div>
</template>

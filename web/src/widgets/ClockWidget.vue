<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Widget } from '@/canvas/types';

import ClockFlipDigit from './ClockFlipDigit.vue';
import { defaultClockWidgetConfig, type ClockWidgetConfig } from './types';

const { t: i18n, locale } = useI18n();

const props = defineProps<{
  widget: Widget;
}>();

const rootRef = ref<HTMLElement | null>(null);
const boxSize = ref<{ w: number; h: number } | null>(null);
let ro: ResizeObserver | null = null;

const DEFAULT_W = 22;
const DEFAULT_H = 10;
const scale = computed(() => {
  if (boxSize.value && boxSize.value.w > 0 && boxSize.value.h > 0) {
    const rw = boxSize.value.w / 245;
    const rh = boxSize.value.h / 118;
    return Math.max(0.72, Math.min(1.35, Math.min(rw, rh)));
  }
  const rw = props.widget.w / DEFAULT_W;
  const rh = props.widget.h / DEFAULT_H;
  return Math.max(0.75, Math.min(1.4, Math.min(rw, rh)));
});

const cfg = computed<ClockWidgetConfig>(() => {
  const c = (props.widget.config ?? {}) as Partial<ClockWidgetConfig>;
  const base = defaultClockWidgetConfig();
  return {
    ...base,
    ...c,
    variant: c.variant === 'flip' ? 'flip' : 'digital',
    show_seconds: c.show_seconds !== false,
    show_date: c.show_date !== false,
    use_24h: c.use_24h !== false,
    timezone: typeof c.timezone === 'string' ? c.timezone : '',
  };
});

const now = ref(new Date());
let timer: number | null = null;

function tick(): void {
  now.value = new Date();
}

onMounted(() => {
  tick();
  timer = window.setInterval(tick, 1000);
  if (rootRef.value) {
    boxSize.value = { w: rootRef.value.clientWidth, h: rootRef.value.clientHeight };
    ro = new ResizeObserver((entries) => {
      const cr = entries[0]?.contentRect;
      if (cr) requestAnimationFrame(() => { boxSize.value = { w: cr.width, h: cr.height }; });
    });
    ro.observe(rootRef.value);
  }
});

onBeforeUnmount(() => {
  if (timer !== null) window.clearInterval(timer);
  ro?.disconnect();
  ro = null;
});

watch(
  () => [cfg.value.timezone, cfg.value.use_24h, cfg.value.show_seconds],
  () => tick(),
);

interface TimeParts {
  h: string;
  m: string;
  s: string;
  ampms: '' | 'AM' | 'PM';
  dateStr: string;
}

function formatParts(date: Date, c: ClockWidgetConfig, loc: string): TimeParts {
  const tzRaw = (c.timezone ?? '').trim();
  const tz = tzRaw !== '' ? tzRaw : undefined;
  const use24 = c.use_24h !== false;
  const showSec = c.show_seconds !== false;

  const tryOnce = (
    tzOpt: string | undefined,
  ): Omit<TimeParts, 'dateStr'> & { dateLine: string } => {
    const hourCycle = use24 ? 'h23' : 'h12';
    const fmt = new Intl.DateTimeFormat('en-GB', {
      hour: '2-digit',
      minute: '2-digit',
      ...(showSec ? { second: '2-digit' as const } : {}),
      hourCycle,
      ...(tzOpt !== undefined ? { timeZone: tzOpt } : {}),
    });
    const partsIn = fmt.formatToParts(date);
    const v = (t: Intl.DateTimeFormatPartTypes) =>
      partsIn.find((p) => p.type === t)?.value ?? '';
    let h = v('hour');
    const m = v('minute').padStart(2, '0');
    const s = showSec ? v('second').padStart(2, '0') : '';
    if (!/^\d{1,2}$/.test(h)) h = '00';
    h = h.padStart(2, '0');

    let ampms: TimeParts['ampms'] = '';
    if (!use24) {
      const ap = v('dayPeriod').toUpperCase();
      ampms = ap === 'AM' || ap === 'PM' ? ap : '';
    }

    let dateLine = '';
    if (c.show_date !== false) {
      try {
        const df = new Intl.DateTimeFormat(loc || 'zh-CN', {
          weekday: 'short',
          month: 'short',
          day: 'numeric',
          ...(tzOpt !== undefined ? { timeZone: tzOpt } : {}),
        });
        dateLine = df.format(date);
      } catch {
        dateLine = '';
      }
    }
    return { h, m, s, ampms, dateLine };
  };

  try {
    const r = tryOnce(tz);
    return { ...r, dateStr: c.show_date === false ? '' : r.dateLine };
  } catch {
    const r = tryOnce(undefined);
    return { ...r, dateStr: c.show_date === false ? '' : r.dateLine };
  }
}

const parts = computed(() => formatParts(now.value, cfg.value, locale.value));

const tzHint = computed(() => {
  const t = (cfg.value.timezone ?? '').trim();
  return t !== '' ? t : i18n('clock.localTzFallback');
});

const flipDigitHeight = computed(() => Math.round(42 * scale.value));
const sepSize = computed(() => `${Math.round(24 * scale.value)}px`);
const digitFont = computed(() => `${Math.round(38 * scale.value)}px`);

const flipSlots = computed(() => {
  const p = parts.value;
  const showSec = cfg.value.show_seconds !== false;
  const slots: (
    | { kind: 'd'; ch: string }
    | { kind: 'sep' }
    | { kind: 'ampm'; text: string }
  )[] = [];
  for (const ch of p.h) slots.push({ kind: 'd', ch });
  slots.push({ kind: 'sep' });
  for (const ch of p.m) slots.push({ kind: 'd', ch });
  if (showSec && p.s) {
    slots.push({ kind: 'sep' });
    for (const ch of p.s) slots.push({ kind: 'd', ch });
  }
  if (!cfg.value.use_24h && p.ampms) {
    slots.push({ kind: 'ampm', text: p.ampms });
  }
  return slots;
});
</script>

<template>
  <div
    ref="rootRef"
    class="relative flex h-full min-h-0 min-w-0 flex-col justify-between overflow-hidden rounded-[inherit] text-[color:var(--astro-text-primary)]"
    :style="{ padding: `${Math.round(10 * scale)}px ${Math.round(14 * scale)}px` }"
  >
    <div
      class="pointer-events-none absolute left-1/2 top-0 h-[55%] w-[80%] -translate-x-1/2 rounded-full opacity-[0.14]"
      style="background: radial-gradient(circle at 50% 20%, var(--astro-accent), transparent 72%)"
    />

    <!-- Top date & timezone pill row -->
    <div class="relative z-[1] flex items-center justify-between gap-2">
      <span
        v-if="cfg.show_date !== false && parts.dateStr"
        class="truncate font-medium text-[color:var(--astro-text-secondary)]"
        :style="{ fontSize: `${Math.round(11.5 * scale)}px` }"
      >
        {{ parts.dateStr }}
      </span>
      <span
        class="clock-tz-pill ml-auto shrink-0 rounded-full px-2 py-0.5 font-medium text-[color:var(--astro-text-secondary)]"
        :style="{ fontSize: `${Math.round(10 * scale)}px` }"
      >
        {{ tzHint }}
      </span>
    </div>

    <!-- Digital display -->
    <div
      v-if="cfg.variant === 'digital'"
      class="relative z-[1] flex flex-1 items-center justify-center gap-1.5"
    >
      <div
        class="astro-mono-num font-semibold tracking-tight text-[color:var(--astro-text-primary)]"
        :style="{
          fontSize: digitFont,
          textShadow: '0 0 24px color-mix(in srgb, var(--astro-accent) 32%, transparent)',
        }"
      >
        <span>{{ parts.h }}</span>
        <span class="mx-0.5 text-[color:var(--astro-accent)] opacity-85">:</span>
        <span>{{ parts.m }}</span>
        <template v-if="cfg.show_seconds !== false && parts.s">
          <span class="mx-0.5 opacity-45">:</span>
          <span class="opacity-75">{{ parts.s }}</span>
        </template>
      </div>
      <span
        v-if="!cfg.use_24h && parts.ampms"
        class="self-start pt-1 font-semibold tracking-wider text-[color:var(--astro-accent)]"
        :style="{ fontSize: `${Math.round(12 * scale)}px` }"
      >
        {{ parts.ampms }}
      </span>
    </div>

    <!-- Split-flap flip clock -->
    <div
      v-else
      class="relative z-[1] flex flex-1 items-center justify-center"
    >
      <div class="flex items-center justify-center gap-[3px]">
        <template
          v-for="(slot, i) in flipSlots"
          :key="i"
        >
          <ClockFlipDigit
            v-if="slot.kind === 'd'"
            :digit="slot.ch"
            :height-px="flipDigitHeight"
          />
          <span
            v-else-if="slot.kind === 'sep'"
            class="mx-0.5 font-semibold leading-none text-[color:var(--astro-accent)] opacity-85"
            :style="{ fontSize: sepSize }"
          >
            :
          </span>
          <span
            v-else
            class="ml-1.5 font-semibold tracking-wider text-[color:var(--astro-accent)]"
            :style="{ fontSize: `${Math.round(flipDigitHeight * 0.34)}px` }"
          >
            {{ slot.text }}
          </span>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.clock-tz-pill {
  border: 1px solid rgba(255, 255, 255, 0.22);
  background: rgba(255, 255, 255, 0.1);
}

:root[data-theme='light'] .clock-tz-pill {
  border-color: rgba(15, 23, 42, 0.1);
  background: rgba(255, 255, 255, 0.62);
}
</style>

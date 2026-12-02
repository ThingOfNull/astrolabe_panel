<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Widget } from '@/canvas/types';

import { defaultWeatherWidgetConfig, type WeatherWidgetConfig } from './types';

const DASH = '--';

const { t } = useI18n();

const props = defineProps<{
  widget: Widget;
}>();

const rootRef = ref<HTMLElement | null>(null);
const boxSize = ref<{ w: number; h: number } | null>(null);
let ro: ResizeObserver | null = null;

const DEFAULT_W = 16;
const DEFAULT_H = 12;
const scale = computed(() => {
  if (boxSize.value && boxSize.value.w > 0 && boxSize.value.h > 0) {
    const rw = boxSize.value.w / 245;
    const rh = boxSize.value.h / 146;
    return Math.max(0.76, Math.min(1.35, Math.min(rw, rh)));
  }
  const rw = props.widget.w / DEFAULT_W;
  const rh = props.widget.h / DEFAULT_H;
  return Math.max(0.8, Math.min(1.35, Math.min(rw, rh)));
});

const cfg = computed<WeatherWidgetConfig>(() => {
  const c = (props.widget.config ?? {}) as Partial<WeatherWidgetConfig>;
  const base = defaultWeatherWidgetConfig();
  const id = typeof c.city_id === 'number' && c.city_id > 0 ? c.city_id : base.city_id;
  return { ...base, ...c, city_id: id };
});

const cityName = ref(DASH);
const temp = ref(DASH);
const condition = ref(DASH);
const wind = ref(DASH);
const humidity = ref('');
const tempRange = ref('');
const aqiLabel = ref('');
const loading = ref(false);

function setDash(): void {
  cityName.value = cfg.value.city_label?.trim() || DASH;
  temp.value = DASH;
  condition.value = DASH;
  wind.value = DASH;
  humidity.value = '';
  tempRange.value = '';
  aqiLabel.value = '';
}

interface MeizuWeatherPayload {
  code?: string | number;
  value?: Array<{
    city?: string;
    realtime?: {
      temp?: string;
      weather?: string;
      wD?: string;
      wS?: string;
      sD?: string;
    };
    weathers?: Array<{
      temp_day_c?: string;
      temp_night_c?: string;
    }>;
    pm25?: {
      aqi?: string;
      quality?: string;
    };
  }>;
}

const weatherVisual = computed(() => {
  const w = condition.value;
  if (w.includes('雷')) return { icon: 'mdi:weather-lightning-rainy', color: '#f59e0b' };
  if (w.includes('雪')) return { icon: 'mdi:weather-snowy', color: '#93c5fd' };
  if (w.includes('暴雨') || w.includes('大雨')) return { icon: 'mdi:weather-pouring', color: '#60a5fa' };
  if (w.includes('雨')) return { icon: 'mdi:weather-rainy', color: '#60a5fa' };
  if (w.includes('雾') || w.includes('霾')) return { icon: 'mdi:weather-fog', color: '#cbd5e1' };
  if (w.includes('阴')) return { icon: 'mdi:weather-cloudy', color: '#94a3b8' };
  if (w.includes('云')) return { icon: 'mdi:weather-partly-cloudy', color: '#38bdf8' };
  if (w.includes('晴')) return { icon: 'mdi:weather-sunny', color: '#fbbf24' };
  return { icon: 'mdi:weather-partly-cloudy', color: 'var(--astro-accent)' };
});

let timer: number | null = null;
const POLL_MS = 20 * 60 * 1000;

async function fetchWeather(): Promise<void> {
  const id = cfg.value.city_id;
  if (!id || id <= 0) {
    setDash();
    return;
  }
  loading.value = true;
  try {
    const res = await fetch(`/api/weather?city_id=${encodeURIComponent(String(id))}`);
    if (!res.ok) throw new Error('http');
    const j = (await res.json()) as MeizuWeatherPayload;
    const ok = j.code === '200' || j.code === 200;
    const block = ok ? j.value?.[0] : undefined;
    const rt = block?.realtime;
    if (!rt || !block) throw new Error('empty');

    cityName.value = block.city?.trim() || cfg.value.city_label?.trim() || DASH;
    temp.value = rt.temp?.trim() || DASH;
    condition.value = rt.weather?.trim() || DASH;
    const wParts = [rt.wD?.trim(), rt.wS?.trim()].filter(Boolean);
    wind.value = wParts.join(' ') || DASH;
    humidity.value = rt.sD?.trim() ? `${rt.sD.trim()}%` : '';

    const today = block.weathers?.[0];
    if (today?.temp_night_c && today?.temp_day_c) {
      tempRange.value = `${today.temp_night_c}° / ${today.temp_day_c}°`;
    } else {
      tempRange.value = '';
    }
    if (block.pm25?.quality) {
      aqiLabel.value = block.pm25.aqi
        ? `AQI ${block.pm25.aqi} ${block.pm25.quality}`
        : block.pm25.quality;
    } else {
      aqiLabel.value = '';
    }
  } catch {
    setDash();
  } finally {
    loading.value = false;
  }
}

function restartTimer(): void {
  if (timer !== null) clearInterval(timer);
  timer = window.setInterval(() => void fetchWeather(), POLL_MS);
}

onMounted(() => {
  setDash();
  void fetchWeather();
  restartTimer();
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
  if (timer !== null) clearInterval(timer);
  ro?.disconnect();
  ro = null;
});

watch(
  () => cfg.value.city_id,
  () => {
    setDash();
    void fetchWeather();
    restartTimer();
  },
);

const pad = computed(() => `${Math.round(14 * scale.value)}px`);
const titleSize = computed(() => `${Math.round(13.5 * scale.value)}px`);
const tempSize = computed(() => `${Math.round(38 * scale.value)}px`);
const unitSize = computed(() => `${Math.round(17 * scale.value)}px`);
const metaSize = computed(() => `${Math.round(11 * scale.value)}px`);
const iconSize = computed(() => Math.round(42 * scale.value));
</script>

<template>
  <div
    ref="rootRef"
    class="weather-widget relative flex h-full min-h-0 min-w-0 flex-col justify-between overflow-hidden rounded-[inherit] text-[color:var(--astro-text-primary)]"
    :style="{ padding: pad }"
  >
    <!-- Soft atmospheric corner glow matched to weather condition -->
    <div
      class="pointer-events-none absolute -right-[15%] -top-[25%] h-[85%] w-[85%] rounded-full opacity-[0.18]"
      :style="{
        background: `radial-gradient(circle at 35% 35%, ${weatherVisual.color}, transparent 70%)`,
      }"
    />

    <!-- Top row: City + Condition pill -->
    <div class="relative z-[1] flex items-center justify-between gap-2">
      <div class="flex min-w-0 items-center gap-1.5">
        <Icon
          icon="mdi:map-marker-outline"
          :width="Math.round(14 * scale)"
          :height="Math.round(14 * scale)"
          class="shrink-0 text-[color:var(--astro-accent)] opacity-85"
        />
        <span
          class="truncate font-semibold leading-tight"
          :style="{ fontSize: titleSize }"
        >
          {{ loading && cityName === DASH ? t('weather.loading') : cityName }}
        </span>
      </div>
      <span
        v-if="condition !== DASH"
        class="weather-cond-pill shrink-0 rounded-full px-2.5 py-0.5 font-medium text-[color:var(--astro-text-primary)]"
        :style="{ fontSize: metaSize }"
      >
        {{ condition }}
      </span>
    </div>

    <!-- Center hero temperature + dynamic weather icon -->
    <div class="relative z-[1] my-auto flex items-center justify-between gap-2 py-1">
      <div class="flex items-start">
        <span
          class="astro-mono-num font-semibold leading-none tracking-tight text-[color:var(--astro-text-primary)]"
          :style="{ fontSize: tempSize }"
        >
          {{ temp }}
        </span>
        <span
          v-if="temp !== DASH"
          class="ml-0.5 mt-0.5 font-medium text-[color:var(--astro-text-secondary)]"
          :style="{ fontSize: unitSize }"
        >
          °C
        </span>
      </div>
      <div class="flex flex-col items-end">
        <Icon
          :icon="weatherVisual.icon"
          :width="iconSize"
          :height="iconSize"
          :style="{ color: weatherVisual.color, filter: `drop-shadow(0 0 12px ${weatherVisual.color}44)` }"
        />
        <span
          v-if="tempRange"
          class="astro-mono-num mt-0.5 text-[color:var(--astro-text-secondary)]"
          :style="{ fontSize: metaSize }"
        >
          {{ tempRange }}
        </span>
      </div>
    </div>

    <!-- Bottom telemetry strip: wind + humidity + AQI -->
    <div
      class="weather-footer relative z-[1] flex flex-wrap items-center justify-between gap-x-3 gap-y-1 pt-2 text-[color:var(--astro-text-secondary)]"
      :style="{ fontSize: metaSize }"
    >
      <span class="inline-flex items-center gap-1 truncate">
        <Icon
          icon="mdi:weather-windy"
          width="13"
          height="13"
          class="shrink-0 opacity-75"
        />
        <span class="truncate font-medium text-[color:var(--astro-text-primary)]">{{ wind }}</span>
      </span>
      <span
        v-if="humidity"
        class="astro-mono-num inline-flex items-center gap-1"
      >
        <Icon
          icon="mdi:water-percent"
          width="13"
          height="13"
          class="opacity-75"
        />
        {{ humidity }}
      </span>
      <span
        v-if="aqiLabel"
        class="weather-aqi-pill rounded px-1.5 py-0.5 text-[10px] font-medium"
      >
        {{ aqiLabel }}
      </span>
    </div>
  </div>
</template>

<style scoped>
.weather-cond-pill {
  border: 1px solid rgba(255, 255, 255, 0.16);
  background: rgba(255, 255, 255, 0.08);
}

.weather-footer {
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.weather-aqi-pill {
  background: rgba(16, 185, 129, 0.15);
  color: #6ee7b7;
}

:root[data-theme='light'] .weather-cond-pill {
  border-color: rgba(15, 23, 42, 0.12);
  background: rgba(15, 23, 42, 0.05);
}

:root[data-theme='light'] .weather-footer {
  border-top-color: rgba(15, 23, 42, 0.1);
}

:root[data-theme='light'] .weather-aqi-pill {
  background: rgba(5, 150, 105, 0.12);
  color: #047857;
}
</style>

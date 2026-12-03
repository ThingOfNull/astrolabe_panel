<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { NDropdown, type DropdownOption } from 'naive-ui';
import { computed, h, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Widget } from '@/canvas/types';

import { DEFAULT_SEARCH_ENGINES, type AggregatedSearchConfig, type SearchEngine } from './types';

const props = defineProps<{
  widget: Widget;
  interactive: boolean;
  focusKey?: number;
}>();

const { t } = useI18n();
const STORAGE_KEY = 'astrolabe.search.engineId';

const cfg = computed<AggregatedSearchConfig>(() => {
  const c = (props.widget.config ?? {}) as Partial<AggregatedSearchConfig>;
  const engines = c.engines && c.engines.length > 0 ? c.engines : DEFAULT_SEARCH_ENGINES;
  return {
    engines,
    default_engine_id: c.default_engine_id ?? engines[0]?.id ?? 'google',
  };
});

const rootRef = ref<HTMLElement | null>(null);
const boxHeight = ref<number | null>(null);
let ro: ResizeObserver | null = null;

const DEFAULT_W = 60;
const DEFAULT_H = 6;
const s = computed(() => {
  if (boxHeight.value && boxHeight.value > 0) {
    return Math.max(0.92, Math.min(1.15, boxHeight.value / 56));
  }
  const rw = props.widget.w / DEFAULT_W;
  const rh = props.widget.h / DEFAULT_H;
  return Math.max(0.95, Math.min(1.25, Math.min(rw, rh)));
});

const inputRef = ref<HTMLInputElement | null>(null);
const query = ref('');
const currentEngineId = ref<string>('');
const focused = ref(false);

function ensureEngineSelected(): void {
  const engines = cfg.value.engines;
  const stored = typeof window !== 'undefined' ? window.localStorage.getItem(STORAGE_KEY) : null;
  const fromStorage = engines.find((e) => e.id === stored);
  const fromDefault = engines.find((e) => e.id === cfg.value.default_engine_id);
  currentEngineId.value = fromStorage?.id ?? fromDefault?.id ?? engines[0]?.id ?? 'google';
}

const currentEngine = computed<SearchEngine | undefined>(() =>
  cfg.value.engines.find((e) => e.id === currentEngineId.value),
);

const dropdownOptions = computed<DropdownOption[]>(() =>
  cfg.value.engines.map((eng) => ({
    label: eng.label,
    key: eng.id,
    icon: eng.icon?.value
      ? () => h(Icon, { icon: eng.icon!.value, width: 16, height: 16 })
      : undefined,
  })),
);

function selectEngine(key: string | number): void {
  const id = String(key);
  currentEngineId.value = id;
  if (typeof window !== 'undefined') {
    window.localStorage.setItem(STORAGE_KEY, id);
  }
  inputRef.value?.focus();
}

function submit(): void {
  if (!props.interactive) return;
  const q = query.value.trim();
  if (!q) return;
  const eng = currentEngine.value;
  if (!eng) return;
  const target = eng.url.replace('{q}', encodeURIComponent(q));
  window.open(target, '_blank', 'noopener');
  query.value = '';
}

function focusInput(): void {
  inputRef.value?.focus();
  inputRef.value?.select();
}

onMounted(() => {
  ensureEngineSelected();
  if (rootRef.value) {
    boxHeight.value = rootRef.value.clientHeight;
    ro = new ResizeObserver((entries) => {
      const h = entries[0]?.contentRect.height;
      if (h) requestAnimationFrame(() => { boxHeight.value = h; });
    });
    ro.observe(rootRef.value);
  }
});

onBeforeUnmount(() => {
  ro?.disconnect();
  ro = null;
});
watch(() => cfg.value.engines.length, ensureEngineSelected);
watch(
  () => props.focusKey,
  () => {
    if (props.interactive) focusInput();
  },
);

const formStyle = computed(() => ({
  gap: `${Math.round(10 * s.value)}px`,
  paddingLeft: `${Math.round(14 * s.value)}px`,
  paddingRight: `${Math.round(12 * s.value)}px`,
}));
const fontSizePx = computed(() => `${Math.round(14.5 * s.value)}px`);
const iconPx = computed(() => Math.round(18 * s.value));
</script>

<template>
  <form
    ref="rootRef"
    class="search-bar flex h-full w-full items-center transition-all duration-200"
    :class="[
      { 'pointer-events-none opacity-80': !interactive },
      { 'search-bar--focused': focused },
    ]"
    :style="formStyle"
    @submit.prevent="submit"
  >
    <!-- Teleported Naive UI dropdown so engine menu is NEVER clipped by overflow-hidden -->
    <NDropdown
      trigger="click"
      :options="dropdownOptions"
      placement="bottom-start"
      @select="selectEngine"
    >
      <button
        type="button"
        class="search-engine-pill flex shrink-0 items-center gap-2 rounded-full px-3 py-1.5 font-medium text-[color:var(--astro-text-primary)] transition hover:bg-white/15"
        :style="{ fontSize: fontSizePx }"
      >
        <Icon
          v-if="currentEngine?.icon?.value"
          :icon="currentEngine.icon.value"
          :width="iconPx"
          :height="iconPx"
        />
        <span class="hidden sm:inline">{{ currentEngine?.label ?? t('search.defaultButton') }}</span>
        <Icon
          icon="mdi:chevron-down"
          :width="Math.round(15 * s)"
          :height="Math.round(15 * s)"
          class="opacity-65"
        />
      </button>
    </NDropdown>

    <span class="h-5 w-px shrink-0 bg-white/15" />

    <!-- Borderless unified Spotlight-style input -->
    <div class="relative flex min-w-0 flex-1 items-center">
      <input
        ref="inputRef"
        v-model="query"
        type="search"
        :placeholder="t('search.focusPlaceholder')"
        class="w-full bg-transparent px-1 py-2 text-[color:var(--astro-text-primary)] placeholder:text-[color:var(--astro-text-secondary)]/85 focus:outline-none"
        :style="{ fontSize: fontSizePx }"
        @focus="focused = true"
        @blur="focused = false"
      >
      <button
        v-if="query"
        type="button"
        class="mr-1 rounded-full p-1 text-[color:var(--astro-text-secondary)] transition hover:bg-white/10 hover:text-[color:var(--astro-text-primary)]"
        @click="query = ''; inputRef?.focus()"
      >
        <Icon
          icon="mdi:close-circle"
          width="16"
          height="16"
        />
      </button>
    </div>

    <kbd
      v-if="!query"
      class="search-kbd astro-mono-num hidden shrink-0 rounded-full px-2.5 py-0.5 text-[11px] text-[color:var(--astro-text-secondary)] md:inline-flex"
    >
      Ctrl K
    </kbd>

    <button
      type="submit"
      class="search-submit-btn flex shrink-0 items-center gap-1.5 rounded-full px-4 py-2 font-semibold transition hover:brightness-110 active:scale-95"
      :style="{ fontSize: `${Math.round(13.5 * s)}px` }"
    >
      <Icon
        icon="mdi:magnify"
        :width="Math.round(17 * s)"
        :height="Math.round(17 * s)"
      />
      <span>{{ t('search.button') }}</span>
    </button>
  </form>
</template>

<style scoped>
.search-bar--focused {
  box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--astro-accent) 70%, transparent);
}

.search-engine-pill {
  background: rgba(255, 255, 255, 0.07);
  border: 1px solid rgba(255, 255, 255, 0.11);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.12);
}

.search-kbd {
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
}

:root[data-theme='light'] .search-engine-pill {
  background: rgba(255, 255, 255, 0.62);
  border-color: rgba(255, 255, 255, 0.85);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.96),
    0 2px 6px -2px rgba(15, 23, 42, 0.08);
}

:root[data-theme='light'] .search-kbd {
  background: rgba(15, 23, 42, 0.05);
  border-color: rgba(15, 23, 42, 0.12);
}

.search-submit-btn {
  background: linear-gradient(
    135deg,
    color-mix(in srgb, var(--astro-accent) 95%, #ffffff),
    color-mix(in srgb, var(--astro-accent) 82%, #0284c7)
  );
  color: var(--astro-on-accent-text);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.52),
    0 6px 18px -6px color-mix(in srgb, var(--astro-accent) 55%, rgba(0, 0, 0, 0.55));
  text-shadow: none;
}
</style>

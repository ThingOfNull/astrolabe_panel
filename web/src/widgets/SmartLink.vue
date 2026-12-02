<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { NTooltip } from 'naive-ui';
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Widget } from '@/canvas/types';

import WidgetIcon from './WidgetIcon.vue';
import type { SmartLinkConfig, TextStyle } from './types';

const props = defineProps<{
  widget: Widget;
  status: 'ok' | 'down' | 'unknown';
  latencyMs?: number;
  interactive: boolean;
}>();

const { t } = useI18n();

const cfg = computed<SmartLinkConfig>(() => {
  const c = (props.widget.config ?? {}) as Partial<SmartLinkConfig>;
  const mode = resolveDisplayMode(c);
  const explicitHideIcon = c.show_icon === false && mode !== 'icon_only';
  return {
    title: c.title && c.title.trim().length > 0 ? c.title.trim() : t('smartlink.defaultTitle'),
    url: c.url ?? '',
    layout: c.layout === 'vertical' ? 'vertical' : 'horizontal',
    display_mode: mode,
    show_icon: !explicitHideIcon,
    show_title: mode === 'title_only' || mode === 'title_url',
    show_url: mode === 'url_only' || mode === 'title_url',
    title_style: { ...(c.title_style ?? {}) },
    url_style: { ...(c.url_style ?? {}) },
    open_in_new_tab: c.open_in_new_tab ?? true,
    probe: c.probe,
  };
});

function resolveDisplayMode(
  c: Partial<SmartLinkConfig>,
): NonNullable<SmartLinkConfig['display_mode']> {
  if (
    c.display_mode === 'icon_only' ||
    c.display_mode === 'title_only' ||
    c.display_mode === 'title_url' ||
    c.display_mode === 'url_only'
  ) {
    return c.display_mode;
  }
  const showI = c.show_icon !== false;
  const showT = c.show_title !== false;
  const showU = c.show_url !== false;
  if (showT && showU) return 'title_url';
  if (showT && !showU) return 'title_only';
  if (!showT && showU) return 'url_only';
  if (showI) return 'icon_only';
  return 'title_url';
}

const probeEnabled = computed(() => cfg.value.probe?.enabled !== false);

const DEFAULT_W = 12;
const DEFAULT_H = 8;
const s = computed(() => {
  const rw = props.widget.w / DEFAULT_W;
  const rh = props.widget.h / DEFAULT_H;
  return Math.max(0.92, Math.min(1.45, Math.min(rw, rh)));
});

const statusMeta = computed(() => {
  const ms = typeof props.latencyMs === 'number' && props.latencyMs >= 0 ? `${props.latencyMs} ms` : '';
  switch (props.status) {
    case 'ok':
      return {
        color: 'var(--astro-status-ok)',
        glow: '0 0 8px var(--astro-status-ok)',
        label: ms ? `${t('admin.statusOnline')} · ${ms}` : t('admin.statusOnline'),
        latencyText: ms,
      };
    case 'down':
      return {
        color: 'var(--astro-status-err)',
        glow: '0 0 8px var(--astro-status-err)',
        label: t('admin.statusOffline'),
        latencyText: '',
      };
    default:
      return {
        color: 'var(--astro-status-unknown)',
        glow: 'none',
        label: t('admin.statusUnknown'),
        latencyText: '',
      };
  }
});

const displayUrl = computed(() => {
  const raw = (cfg.value.url ?? '').trim();
  if (!raw) return '';
  return raw.replace(/^https?:\/\//i, '').replace(/\/+$/, '');
});

const titleCss = computed(() => textStyleToCss(cfg.value.title_style, false));
const urlCss = computed(() => textStyleToCss(cfg.value.url_style, true));

function textStyleToCss(st: TextStyle | undefined, isUrl: boolean): Record<string, string> {
  const out: Record<string, string> = {};
  if (st?.font_size) {
    out.fontSize = st.font_size;
  } else {
    out.fontSize = `${Math.round((isUrl ? 11.5 : 14.5) * s.value)}px`;
  }
  if (st?.font_weight) {
    out.fontWeight = String(st.font_weight);
  }
  if (st?.color && st.color.trim() !== '') {
    out.color = st.color;
  } else {
    out.color = isUrl ? 'var(--astro-text-secondary)' : 'var(--astro-text-primary)';
  }
  return out;
}

const isVertical = computed(() => cfg.value.layout === 'vertical');

const linkStyle = computed((): Record<string, string> => {
  const padX = Math.round(14 * s.value);
  const padY = Math.round(10 * s.value);
  const gap = Math.round((isVertical.value ? 8 : 13) * s.value);
  return {
    padding: `${padY}px ${padX}px`,
    gap: `${gap}px`,
  };
});

const iconWrapSize = computed(() => `${Math.round(42 * s.value)}px`);
const iconSize = computed(() => `${Math.round(26 * s.value)}px`);
const dotSize = computed(() => `${Math.round(7.5 * s.value)}px`);

function onClick(e: MouseEvent): void {
  if (!props.interactive || !cfg.value.url) {
    e.preventDefault();
  }
}
</script>

<template>
  <a
    :href="cfg.url || undefined"
    :target="cfg.open_in_new_tab ? '_blank' : '_self'"
    rel="noopener noreferrer"
    class="smart-link group relative flex h-full w-full min-h-0 min-w-0 select-none no-underline"
    :class="[
      isVertical ? 'flex-col items-center justify-center text-center' : 'flex-row items-center text-left',
      { 'pointer-events-none': !interactive },
    ]"
    :style="linkStyle"
    @click="onClick"
  >
    <!-- Crisp rounded icon container -->
    <div
      v-if="cfg.show_icon"
      class="smart-link__icon relative flex shrink-0 items-center justify-center rounded-xl transition-transform duration-200 group-hover:scale-105"
      :style="{ width: iconWrapSize, height: iconWrapSize }"
    >
      <WidgetIcon
        :type="widget.icon_type"
        :value="widget.icon_value"
        :size="iconSize"
        fallback="mdi:web"
      />
      <!-- Compact status dot anchored on icon corner for icon_only mode -->
      <span
        v-if="probeEnabled && cfg.display_mode === 'icon_only'"
        class="absolute -bottom-0.5 -right-0.5 rounded-full ring-2 ring-slate-950/80"
        :style="{
          backgroundColor: statusMeta.color,
          boxShadow: statusMeta.glow,
          width: dotSize,
          height: dotSize,
        }"
        :title="statusMeta.label"
      />
    </div>

    <!-- Title + clean host subtitle -->
    <div
      v-if="cfg.show_title || cfg.show_url"
      class="flex min-w-0 flex-1 flex-col justify-center overflow-hidden"
      :class="isVertical ? 'items-center' : 'items-start'"
      style="gap: 3px"
    >
      <div
        v-if="cfg.show_title"
        class="flex max-w-full items-center gap-2"
        :class="isVertical ? 'justify-center' : 'w-full'"
      >
        <span
          class="truncate font-semibold tracking-[-0.01em] leading-snug"
          :title="cfg.title"
          :style="titleCss"
        >
          {{ cfg.title }}
        </span>
      </div>

      <span
        v-if="cfg.show_url && displayUrl"
        class="astro-mono-num block max-w-full truncate opacity-80 leading-tight"
        :title="cfg.url"
        :style="urlCss"
      >
        {{ displayUrl }}
      </span>
    </div>

    <!-- Right-side status dot + subtle hover latency/launch cue (horizontal layout) -->
    <div
      v-if="!isVertical && cfg.display_mode !== 'icon_only'"
      class="flex shrink-0 flex-col items-end justify-center gap-1 self-stretch"
    >
      <NTooltip
        v-if="probeEnabled && interactive"
        trigger="hover"
        placement="top"
      >
        <template #trigger>
          <span class="inline-flex items-center gap-1.5 rounded-full bg-white/[0.06] px-2 py-0.5">
            <span
              class="inline-block shrink-0 rounded-full"
              :style="{
                backgroundColor: statusMeta.color,
                boxShadow: statusMeta.glow,
                width: dotSize,
                height: dotSize,
              }"
            />
            <span
              v-if="status === 'ok' && statusMeta.latencyText"
              class="astro-mono-num hidden text-[10px] text-[color:var(--astro-text-secondary)] opacity-85 sm:inline"
            >
              {{ statusMeta.latencyText }}
            </span>
          </span>
        </template>
        {{ statusMeta.label }}
      </NTooltip>
      <span
        v-else-if="probeEnabled"
        class="inline-block shrink-0 rounded-full"
        :style="{
          backgroundColor: statusMeta.color,
          boxShadow: statusMeta.glow,
          width: dotSize,
          height: dotSize,
        }"
      />

      <Icon
        v-if="interactive"
        icon="mdi:arrow-top-right"
        width="14"
        height="14"
        class="text-[color:var(--astro-text-secondary)] opacity-0 transition-all duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:text-[color:var(--astro-accent)] group-hover:opacity-90"
      />
    </div>
  </a>
</template>

<style scoped>
.smart-link__icon {
  background: radial-gradient(circle at 50% 35%, rgba(255, 255, 255, 0.22), rgba(255, 255, 255, 0.09));
  border: 1px solid rgba(255, 255, 255, 0.14);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.18);
}

.smart-link__icon :deep(img) {
  filter: drop-shadow(0 0 1.5px rgba(255, 255, 255, 0.35));
}

:root[data-theme='light'] .smart-link__icon {
  background: rgba(15, 23, 42, 0.05);
  border: 1px solid rgba(15, 23, 42, 0.08);
  box-shadow: none;
}

:root[data-theme='light'] .smart-link__icon :deep(img) {
  filter: none;
}
</style>

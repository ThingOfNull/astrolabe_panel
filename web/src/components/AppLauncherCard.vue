<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { NTooltip } from 'naive-ui';
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import type { AppDensity, AppEntry } from '@/lib/appCatalog';
import WidgetIcon from '@/widgets/WidgetIcon.vue';

const props = withDefaults(
  defineProps<{
    app: AppEntry;
    density?: AppDensity;
    isNew?: boolean;
    hideCategory?: boolean;
  }>(),
  {
    density: 'comfortable',
    isNew: false,
    hideCategory: false,
  },
);

const emit = defineEmits<{
  (e: 'edit', app: AppEntry): void;
  (e: 'copy-url', app: AppEntry): void;
}>();

const { t } = useI18n();

const statusMeta = computed(() => {
  const ms = props.app.latencyMs >= 0 ? `${props.app.latencyMs}ms` : '';
  switch (props.app.status) {
    case 'ok':
      return {
        dotColor: 'var(--astro-status-ok)',
        glow: '0 0 8px var(--astro-status-ok)',
        pillClass: 'app-pill--ok',
        label: ms ? `${t('admin.statusOnline')} · ${ms}` : t('admin.statusOnline'),
        shortText: ms || t('admin.statusOnline'),
      };
    case 'down':
      return {
        dotColor: 'var(--astro-status-err)',
        glow: '0 0 6px var(--astro-status-err)',
        pillClass: 'app-pill--down',
        label: t('admin.statusOffline'),
        shortText: '',
      };
    default:
      return {
        dotColor: 'var(--astro-status-unknown)',
        glow: 'none',
        pillClass: 'app-pill--unknown',
        label: t('admin.statusUnknown'),
        shortText: '',
      };
  }
});

const urlScheme = computed(() =>
  props.app.url.trim().toLowerCase().startsWith('https://') ? 'HTTPS' : 'HTTP',
);

const iconWrapStyle = computed<Record<string, string>>(() => {
  if (!props.app.accentColor) return {} as Record<string, string>;
  return {
    background: `radial-gradient(circle at 50% 30%, color-mix(in srgb, ${props.app.accentColor} 32%, rgba(255,255,255,0.16)), color-mix(in srgb, ${props.app.accentColor} 14%, rgba(255,255,255,0.06)))`,
    borderColor: `color-mix(in srgb, ${props.app.accentColor} 40%, rgba(255,255,255,0.14))`,
  };
});
</script>

<template>
  <a
    :href="app.url || undefined"
    :target="app.openInNewTab ? '_blank' : '_self'"
    rel="noopener noreferrer"
    class="app-card group relative flex min-w-0 select-none flex-col justify-between overflow-hidden no-underline transition-all duration-200"
    :class="[
      density === 'compact' ? 'rounded-xl px-3 py-2.5' : 'rounded-2xl p-3.5',
      { 'app-card--new': isNew, 'app-card--offline': app.probeEnabled && app.status === 'down' },
    ]"
  >
    <!-- Main row: icon + title/description + status -->
    <div
      class="flex items-start"
      :class="density === 'compact' ? 'items-center gap-2.5' : 'gap-3'"
    >
      <!-- Squircle Icon Container -->
      <div
        class="app-card__icon relative flex shrink-0 items-center justify-center transition-transform duration-200 group-hover:scale-105"
        :class="density === 'compact' ? 'h-9 w-9 rounded-lg' : 'h-11 w-11 rounded-xl'"
        :style="iconWrapStyle"
      >
        <WidgetIcon
          :type="app.widget.icon_type"
          :value="app.widget.icon_value"
          :size="density === 'compact' ? '21px' : '26px'"
          fallback="mdi:web"
        />
      </div>

      <!-- Title & Description -->
      <div class="min-w-0 flex-1">
        <div class="flex items-center justify-between gap-1.5">
          <div class="flex min-w-0 items-center gap-1.5">
            <span
              class="truncate font-semibold tracking-[-0.01em] text-[color:var(--astro-text-primary)]"
              :class="density === 'compact' ? 'text-[13.5px]' : 'text-[14.5px]'"
              :title="app.title"
            >
              {{ app.title }}
            </span>
            <Icon
              v-if="app.pinned"
              icon="mdi:pin"
              width="12"
              height="12"
              class="shrink-0 text-amber-400"
            />
            <span
              v-if="isNew"
              class="shrink-0 rounded-full bg-[color:var(--astro-accent)]/25 px-1.5 py-0.2 text-[9px] font-bold uppercase tracking-wider text-[color:var(--astro-accent)]"
            >
              NEW
            </span>
          </div>

          <!-- Status & latency pill -->
          <NTooltip
            v-if="app.probeEnabled"
            trigger="hover"
            placement="top"
          >
            <template #trigger>
              <span
                class="inline-flex shrink-0 items-center gap-1 rounded-full border px-1.5 py-0.5 text-[10px] leading-none"
                :class="statusMeta.pillClass"
              >
                <span
                  class="inline-block h-1.5 w-1.5 rounded-full"
                  :style="{ backgroundColor: statusMeta.dotColor, boxShadow: statusMeta.glow }"
                />
                <span
                  v-if="app.status === 'ok' && statusMeta.shortText"
                  class="astro-mono-num"
                >
                  {{ statusMeta.shortText }}
                </span>
              </span>
            </template>
            {{ statusMeta.label }}
          </NTooltip>
        </div>

        <!-- Description or Host fallback -->
        <p
          v-if="density === 'comfortable' && app.description"
          class="mt-1 line-clamp-1 text-xs leading-relaxed text-[color:var(--astro-text-secondary)]"
          :title="app.description"
        >
          {{ app.description }}
        </p>
        <div
          v-else
          class="astro-mono-num mt-0.5 truncate text-[11px] text-[color:var(--astro-text-secondary)] opacity-80"
          :title="app.url"
        >
          {{ app.displayUrl }}
        </div>
      </div>
    </div>

    <!-- Comfortable footer: host:port + tags + hover quick actions -->
    <div
      v-if="density === 'comfortable'"
      class="app-card__footer mt-2.5 flex items-center justify-between gap-2 pt-2"
    >
      <div class="flex min-w-0 items-center gap-1.5">
        <span
          v-if="app.description"
          class="astro-mono-num truncate text-[11px] text-[color:var(--astro-text-secondary)] opacity-75"
          :title="app.url"
        >
          {{ app.displayUrl }}
        </span>
        <template v-if="app.tags.length > 0">
          <span
            v-for="tag in app.tags.slice(0, 2)"
            :key="tag"
            class="app-card__tag shrink-0 rounded-md px-1.5 py-0.5 text-[10px] text-[color:var(--astro-text-secondary)]"
          >
            #{{ tag }}
          </span>
        </template>
        <span
          v-else-if="!app.description && !hideCategory"
          class="truncate text-[10px] text-[color:var(--astro-text-secondary)] opacity-60"
        >
          {{ app.category }}
        </span>
        <span
          v-else-if="!app.description"
          class="astro-mono-num truncate text-[10px] uppercase tracking-wide text-[color:var(--astro-text-secondary)] opacity-55"
        >
          {{ urlScheme }}{{ app.port ? ` · :${app.port}` : '' }}
        </span>
      </div>

      <!-- Subtle hover action buttons -->
      <div class="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity duration-150 group-hover:opacity-100">
        <button
          type="button"
          class="rounded-md p-1 text-[color:var(--astro-text-secondary)] transition hover:bg-white/10 hover:text-[color:var(--astro-text-primary)]"
          :title="t('admin.assets.copyUrl')"
          @click.prevent.stop="emit('copy-url', app)"
        >
          <Icon
            icon="mdi:content-copy"
            width="13"
            height="13"
          />
        </button>
        <button
          type="button"
          class="rounded-md p-1 text-[color:var(--astro-text-secondary)] transition hover:bg-white/10 hover:text-[color:var(--astro-text-primary)]"
          :title="t('widget.edit')"
          @click.prevent.stop="emit('edit', app)"
        >
          <Icon
            icon="mdi:pencil-outline"
            width="13"
            height="13"
          />
        </button>
        <Icon
          icon="mdi:arrow-top-right"
          width="14"
          height="14"
          class="ml-0.5 text-[color:var(--astro-accent)]"
        />
      </div>
    </div>
  </a>
</template>

<style scoped>
.app-card {
  background: var(--astro-surface-1, var(--astro-glass-bg));
  backdrop-filter: blur(18px) saturate(175%);
  -webkit-backdrop-filter: blur(18px) saturate(175%);
  border: 1px solid var(--astro-glass-border);
  box-shadow: var(--elev-1);
}

.app-card::before {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  border-top: 1px solid var(--astro-glass-highlight);
}

.app-card:hover {
  transform: translateY(-2px);
  border-color: rgba(255, 255, 255, 0.24);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.22),
    0 12px 28px -10px rgba(0, 0, 0, 0.55),
    0 0 0 1px color-mix(in srgb, var(--astro-accent) 26%, transparent);
}

.app-card--offline {
  opacity: 0.88;
}

.app-card--offline:hover {
  opacity: 1;
}

.app-card--new {
  border-color: var(--astro-accent);
  box-shadow:
    0 0 0 1px var(--astro-accent),
    0 0 24px -4px color-mix(in srgb, var(--astro-accent) 55%, transparent);
}

.app-card__icon {
  background: radial-gradient(circle at 50% 35%, rgba(255, 255, 255, 0.22), rgba(255, 255, 255, 0.09));
  border: 1px solid rgba(255, 255, 255, 0.14);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.18);
}

.app-card__icon :deep(img) {
  filter: drop-shadow(0 0 1.5px rgba(255, 255, 255, 0.35));
}

:root[data-theme='light'] .app-card__icon {
  background: rgba(15, 23, 42, 0.05);
  border: 1px solid rgba(15, 23, 42, 0.08);
  box-shadow: none;
}

:root[data-theme='light'] .app-card__icon :deep(img) {
  filter: none;
}

.app-card__footer {
  border-top: 1px solid rgba(255, 255, 255, 0.07);
}

.app-card__tag {
  background: rgba(255, 255, 255, 0.08);
}

.app-pill--ok {
  background: rgba(16, 185, 129, 0.14);
  border-color: rgba(52, 211, 153, 0.24);
  color: #6ee7b7;
}

.app-pill--down {
  background: rgba(244, 63, 94, 0.14);
  border-color: rgba(251, 113, 133, 0.24);
  color: #fda4af;
}

.app-pill--unknown {
  background: rgba(255, 255, 255, 0.06);
  border-color: rgba(255, 255, 255, 0.1);
  color: var(--astro-text-secondary);
}

:root[data-theme='light'] .app-card:hover {
  border-color: rgba(15, 23, 42, 0.18);
  box-shadow:
    0 10px 24px -10px rgba(15, 23, 42, 0.18),
    0 0 0 1px color-mix(in srgb, var(--astro-accent) 28%, transparent);
}

:root[data-theme='light'] .app-card__footer {
  border-top-color: rgba(15, 23, 42, 0.08);
}

:root[data-theme='light'] .app-card__tag {
  background: rgba(15, 23, 42, 0.06);
}

:root[data-theme='light'] .app-pill--ok {
  background: rgba(5, 150, 105, 0.12);
  border-color: rgba(5, 150, 105, 0.24);
  color: #047857;
}

:root[data-theme='light'] .app-pill--down {
  background: rgba(225, 29, 72, 0.1);
  border-color: rgba(225, 29, 72, 0.22);
  color: #be123c;
}

:root[data-theme='light'] .app-pill--unknown {
  background: rgba(15, 23, 42, 0.05);
  border-color: rgba(15, 23, 42, 0.1);
}
</style>

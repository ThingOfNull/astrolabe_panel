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
  switch (props.app.status) {
    case 'ok':
      return {
        dotClass: 'app-status-dot--ok',
        label: t('admin.statusOnline'),
      };
    case 'down':
      return {
        dotClass: 'app-status-dot--down',
        label: t('admin.statusOffline'),
      };
    default:
      return {
        dotClass: 'app-status-dot--unknown',
        label: t('admin.statusUnknown'),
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
    class="app-card liquid-glass liquid-glass--interactive group relative flex min-w-0 select-none flex-col justify-between overflow-hidden no-underline"
    :class="[
      density === 'compact' ? 'rounded-2xl px-3 py-2.5' : 'rounded-[20px] p-3.5',
      { 'app-card--new': isNew, 'app-card--offline': app.probeEnabled && app.status === 'down' },
    ]"
  >
    <!-- Main row: icon + title/description + minimal status jewel dot -->
    <div
      class="relative z-[2] flex items-start"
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

          <!-- Minimal luminous online/offline jewel dot -->
          <NTooltip
            v-if="app.probeEnabled"
            trigger="hover"
            placement="top"
          >
            <template #trigger>
              <span
                class="app-status-dot shrink-0 rounded-full"
                :class="statusMeta.dotClass"
                :aria-label="statusMeta.label"
              />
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
      class="app-card__footer relative z-[2] mt-2.5 flex items-center justify-between gap-2 pt-2"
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
.app-card--offline {
  opacity: 0.9;
}

.app-card--offline:hover {
  opacity: 1;
}

.app-card--new {
  box-shadow:
    0 0 0 1px var(--astro-accent),
    0 0 28px -4px color-mix(in srgb, var(--astro-accent) 55%, transparent),
    var(--lg-shadow);
}

.app-card__icon {
  background: linear-gradient(
    150deg,
    rgba(255, 255, 255, 0.28) 0%,
    rgba(255, 255, 255, 0.1) 55%,
    rgba(255, 255, 255, 0.05) 100%
  );
  border: 1px solid rgba(255, 255, 255, 0.24);
  box-shadow:
    inset 0 1.5px 1px rgba(255, 255, 255, 0.44),
    inset 0 -1px 1px rgba(0, 0, 0, 0.22),
    0 4px 12px -4px rgba(0, 0, 0, 0.34);
}

.app-card__icon :deep(img) {
  filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.28));
}

:root[data-theme='light'] .app-card__icon {
  background: linear-gradient(
    150deg,
    rgba(255, 255, 255, 0.92) 0%,
    rgba(241, 247, 255, 0.65) 100%
  );
  border: 1px solid rgba(255, 255, 255, 0.95);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 1),
    0 3px 8px -2px rgba(15, 23, 42, 0.12);
}

:root[data-theme='light'] .app-card__icon :deep(img) {
  filter: none;
}

.app-card__footer {
  border-top: 1px solid rgba(255, 255, 255, 0.12);
}

.app-card__tag {
  background: rgba(255, 255, 255, 0.12);
  border: 1px solid rgba(255, 255, 255, 0.14);
}

.app-status-dot {
  display: inline-block;
  width: 7.5px;
  height: 7.5px;
  margin-top: 2px;
}

.app-status-dot--ok {
  background: var(--astro-status-ok);
  box-shadow:
    0 0 0 2.5px rgba(52, 211, 153, 0.18),
    0 0 10px rgba(52, 211, 153, 0.72);
}

.app-status-dot--down {
  background: var(--astro-status-err);
  box-shadow:
    0 0 0 2.5px rgba(251, 113, 133, 0.16),
    0 0 8px rgba(251, 113, 133, 0.55);
}

.app-status-dot--unknown {
  background: var(--astro-status-unknown);
  opacity: 0.55;
}

:root[data-theme='light'] .app-card__footer {
  border-top-color: rgba(15, 23, 42, 0.08);
}

:root[data-theme='light'] .app-card__tag {
  background: rgba(255, 255, 255, 0.65);
  border-color: rgba(15, 23, 42, 0.08);
}

:root[data-theme='light'] .app-status-dot--ok {
  box-shadow:
    0 0 0 2.5px rgba(5, 150, 105, 0.16),
    0 0 6px rgba(5, 150, 105, 0.4);
}

:root[data-theme='light'] .app-status-dot--down {
  box-shadow:
    0 0 0 2.5px rgba(225, 29, 72, 0.14),
    0 0 6px rgba(225, 29, 72, 0.32);
}
</style>

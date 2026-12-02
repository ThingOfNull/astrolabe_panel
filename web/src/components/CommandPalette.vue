<script setup lang="ts">
/**
 * CommandPalette: Raycast / Spotlight-style quick launcher for Ctrl+K / Cmd+K.
 * Searches all Smart Links (with live online/offline status & latency),
 * quick admin routes, AND falls back to web search engines on Enter.
 */
import { Icon } from '@iconify/vue';
import { NModal, NTag } from 'naive-ui';
import { computed, nextTick, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';

import { inferAppCategory } from '@/lib/appCatalog';
import { useProbeStore } from '@/stores/probe';
import { useWidgetStore } from '@/stores/widgets';
import WidgetIcon from '@/widgets/WidgetIcon.vue';
import { DEFAULT_SEARCH_ENGINES, type AggregatedSearchConfig, type SmartLinkConfig } from '@/widgets/types';

const props = defineProps<{
  show: boolean;
}>();

const emit = defineEmits<{
  (e: 'update:show', v: boolean): void;
}>();

const { t } = useI18n();
const router = useRouter();
const widgetStore = useWidgetStore();
const probeStore = useProbeStore();

const query = ref('');
const activeIndex = ref(0);
const inputRef = ref<HTMLInputElement | null>(null);

function focusSearchInput(): void {
  inputRef.value?.focus();
}

watch(
  () => props.show,
  (open) => {
    if (open) {
      query.value = '';
      activeIndex.value = 0;
      if (typeof document !== 'undefined' && document.activeElement instanceof HTMLElement) {
        document.activeElement.blur();
      }
      void nextTick(() => {
        focusSearchInput();
        setTimeout(focusSearchInput, 60);
      });
    }
  },
);

interface PaletteAction {
  id: string;
  kind: 'link' | 'route' | 'web';
  title: string;
  subtitle: string;
  category?: string;
  searchHaystack?: string;
  iconType?: '' | 'INTERNAL' | 'REMOTE' | 'ICONIFY';
  iconValue?: string;
  status?: 'ok' | 'down' | 'unknown';
  latencyMs?: number;
  probeEnabled?: boolean;
  run: () => void;
}

const searchEngine = computed(() => {
  const searchWidget = widgetStore.widgets.find((w) => w.type === 'search');
  const cfg = (searchWidget?.config ?? {}) as Partial<AggregatedSearchConfig>;
  const engines = cfg.engines && cfg.engines.length > 0 ? cfg.engines : DEFAULT_SEARCH_ENGINES;
  const stored =
    typeof window !== 'undefined' ? window.localStorage.getItem('astrolabe.search.engineId') : null;
  return (
    engines.find((e) => e.id === stored) ??
    engines.find((e) => e.id === cfg.default_engine_id) ??
    engines[0]
  );
});

const allLinkActions = computed<PaletteAction[]>(() => {
  return widgetStore.widgets
    .filter((w) => w.type === 'link')
    .map((w) => {
      const cfg = (w.config ?? {}) as Partial<SmartLinkConfig>;
      const title = (cfg.title ?? '').trim() || t('smartlink.defaultTitle');
      const url = (cfg.url ?? '').trim();
      const desc = (cfg.description ?? '').trim();
      const category = (cfg.category ?? '').trim() || inferAppCategory(title, url);
      const tags = Array.isArray(cfg.tags) ? cfg.tags.join(' ') : '';
      const hostStr = url.replace(/^https?:\/\//i, '').replace(/\/+$/, '');
      const probe = probeStore.itemOf(w.id);
      return {
        id: `link-${w.id}`,
        kind: 'link' as const,
        title,
        subtitle: desc ? `${desc} · ${hostStr}` : hostStr,
        category,
        searchHaystack: `${title} ${url} ${desc} ${category} ${tags}`.toLowerCase(),
        iconType: w.icon_type,
        iconValue: w.icon_value,
        status: probe?.status ?? 'unknown',
        latencyMs: probe?.latency_ms,
        probeEnabled: cfg.probe?.enabled !== false,
        run: () => {
          if (!url) return;
          if (cfg.open_in_new_tab !== false) {
            window.open(url, '_blank', 'noopener,noreferrer');
          } else {
            window.location.href = url;
          }
          close();
        },
      };
    });
});

const routeActions = computed<PaletteAction[]>(() => [
  {
    id: 'nav-admin-overview',
    kind: 'route',
    title: t('admin.navOverview'),
    subtitle: '/admin',
    iconType: 'ICONIFY',
    iconValue: 'mdi:view-dashboard-outline',
    run: () => {
      close();
      void router.push('/admin');
    },
  },
  {
    id: 'nav-admin-canvas',
    kind: 'route',
    title: t('admin.navCanvas'),
    subtitle: '/admin/canvas',
    iconType: 'ICONIFY',
    iconValue: 'mdi:palette-swatch-outline',
    run: () => {
      close();
      void router.push('/admin/canvas');
    },
  },
  {
    id: 'nav-admin-widgets',
    kind: 'route',
    title: t('admin.navWidgets'),
    subtitle: '/admin/widgets',
    iconType: 'ICONIFY',
    iconValue: 'mdi:apps',
    run: () => {
      close();
      void router.push('/admin/widgets');
    },
  },
  {
    id: 'nav-admin-datasources',
    kind: 'route',
    title: t('admin.navDatasources'),
    subtitle: '/admin/datasources',
    iconType: 'ICONIFY',
    iconValue: 'mdi:database-outline',
    run: () => {
      close();
      void router.push('/admin/datasources');
    },
  },
  {
    id: 'nav-admin-appearance',
    kind: 'route',
    title: t('admin.navAppearance'),
    subtitle: '/admin/appearance',
    iconType: 'ICONIFY',
    iconValue: 'mdi:brush-variant',
    run: () => {
      close();
      void router.push('/admin/appearance');
    },
  },
  {
    id: 'nav-admin-mcp',
    kind: 'route',
    title: t('admin.navMcp'),
    subtitle: '/admin/mcp',
    iconType: 'ICONIFY',
    iconValue: 'mdi:robot-outline',
    run: () => {
      close();
      void router.push('/admin/mcp');
    },
  },
]);

const results = computed<PaletteAction[]>(() => {
  const q = query.value.trim().toLowerCase();
  const links = q
    ? allLinkActions.value.filter(
        (a) =>
          (a.searchHaystack ?? '').includes(q) ||
          a.title.toLowerCase().includes(q) ||
          a.subtitle.toLowerCase().includes(q),
      )
    : allLinkActions.value;
  const routes = q
    ? routeActions.value.filter(
        (a) => a.title.toLowerCase().includes(q) || a.subtitle.toLowerCase().includes(q),
      )
    : routeActions.value;

  const list: PaletteAction[] = [...links, ...routes];

  if (q && searchEngine.value) {
    const eng = searchEngine.value;
    list.push({
      id: 'web-search',
      kind: 'web',
      title: `${eng.label}: "${query.value.trim()}"`,
      subtitle: t('home.webSearchFallback'),
      iconType: 'ICONIFY',
      iconValue: eng.icon?.value || 'mdi:magnify',
      run: () => {
        const target = eng.url.replace('{q}', encodeURIComponent(query.value.trim()));
        window.open(target, '_blank', 'noopener,noreferrer');
        close();
      },
    });
  }
  return list;
});

watch(results, () => {
  activeIndex.value = 0;
});

function close(): void {
  emit('update:show', false);
}

function onKeydown(e: KeyboardEvent): void {
  const len = results.value.length;
  if (e.key === 'Escape') {
    e.preventDefault();
    close();
  } else if (e.key === 'ArrowDown') {
    e.preventDefault();
    if (len > 0) activeIndex.value = (activeIndex.value + 1) % len;
  } else if (e.key === 'ArrowUp') {
    e.preventDefault();
    if (len > 0) activeIndex.value = (activeIndex.value - 1 + len) % len;
  } else if (e.key === 'Enter') {
    e.preventDefault();
    const item = results.value[activeIndex.value];
    if (item) item.run();
  }
}
</script>

<template>
  <NModal
    :show="show"
    :mask-closable="true"
    :auto-focus="false"
    transform-origin="center"
    @update:show="emit('update:show', $event)"
    @after-enter="focusSearchInput"
  >
    <div
      class="cmd-palette mx-auto w-[min(600px,92vw)] overflow-hidden rounded-2xl shadow-2xl backdrop-blur-2xl"
      @keydown.stop="onKeydown"
    >
      <!-- Top search input -->
      <div class="cmd-palette__bar flex items-center gap-3 px-4 py-3.5">
        <Icon
          icon="mdi:magnify"
          width="20"
          height="20"
          class="shrink-0 text-[color:var(--astro-accent)]"
        />
        <input
          ref="inputRef"
          v-model="query"
          type="text"
          :placeholder="t('home.commandPlaceholder')"
          class="w-full bg-transparent text-sm text-[color:var(--astro-text-primary)] placeholder:text-[color:var(--astro-text-secondary)] focus:outline-none"
        >
        <kbd class="cmd-palette__kbd astro-mono-num rounded px-1.5 py-0.5 text-[10px]">
          ESC
        </kbd>
      </div>

      <!-- Result list -->
      <div class="max-h-[400px] overflow-y-auto p-2">
        <div
          v-if="results.length === 0"
          class="py-10 text-center text-xs text-[color:var(--astro-text-secondary)]"
        >
          {{ t('home.commandEmpty') }}
        </div>
        <button
          v-for="(item, idx) in results"
          :key="item.id"
          type="button"
          class="cmd-palette__item flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left transition"
          :class="{ 'cmd-palette__item--active': idx === activeIndex }"
          @mouseenter="activeIndex = idx"
          @click="item.run()"
        >
          <div class="cmd-palette__icon flex h-8 w-8 shrink-0 items-center justify-center rounded-lg">
            <WidgetIcon
              :type="item.iconType ?? 'ICONIFY'"
              :value="item.iconValue ?? 'mdi:web'"
              size="18px"
            />
          </div>
          <div class="min-w-0 flex-1">
            <div class="truncate text-sm font-medium text-[color:var(--astro-text-primary)]">
              {{ item.title }}
            </div>
            <div class="astro-mono-num truncate text-[11px] text-[color:var(--astro-text-secondary)]">
              {{ item.subtitle }}
            </div>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <NTag
              v-if="item.kind === 'link' && item.probeEnabled && item.status === 'ok'"
              size="tiny"
              type="success"
              round
              :bordered="false"
            >
              {{ item.latencyMs != null && item.latencyMs >= 0 ? `${item.latencyMs}ms` : t('admin.statusOnline') }}
            </NTag>
            <NTag
              v-else-if="item.kind === 'link' && item.probeEnabled && item.status === 'down'"
              size="tiny"
              type="error"
              round
              :bordered="false"
            >
              {{ t('admin.statusOffline') }}
            </NTag>
            <NTag
              v-else-if="item.kind === 'route'"
              size="tiny"
              type="info"
              round
              :bordered="false"
            >
              {{ t('admin.consoleTag') }}
            </NTag>
            <NTag
              v-else-if="item.kind === 'web'"
              size="tiny"
              round
              :bordered="false"
            >
              Web
            </NTag>
          </div>
        </button>
      </div>

      <!-- Footer hints -->
      <div class="cmd-palette__footer flex items-center justify-between px-4 py-2 text-[11px] text-[color:var(--astro-text-secondary)]">
        <div class="flex items-center gap-3">
          <span><kbd class="cmd-palette__kbd astro-mono-num rounded px-1 py-0.5">↑↓</kbd> {{ t('home.commandNavigate') }}</span>
          <span><kbd class="cmd-palette__kbd astro-mono-num rounded px-1 py-0.5">↵</kbd> {{ t('home.commandOpen') }}</span>
        </div>
        <span>{{ t('home.commandTotalLinks', { n: allLinkActions.length }) }}</span>
      </div>
    </div>
  </NModal>
</template>

<style scoped>
.cmd-palette {
  background: var(--astro-surface-2, rgba(13, 19, 31, 0.92));
  border: 1px solid var(--astro-glass-border);
}

.cmd-palette__bar {
  border-bottom: 1px solid var(--astro-glass-border);
}

.cmd-palette__footer {
  border-top: 1px solid var(--astro-glass-border);
  background: rgba(255, 255, 255, 0.02);
}

.cmd-palette__kbd {
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.14);
  color: var(--astro-text-secondary);
}

.cmd-palette__icon {
  background: rgba(255, 255, 255, 0.12);
  border: 1px solid rgba(255, 255, 255, 0.14);
}

.cmd-palette__item:hover {
  background: rgba(255, 255, 255, 0.06);
}

.cmd-palette__item--active {
  background: color-mix(in srgb, var(--astro-accent) 16%, transparent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--astro-accent) 38%, transparent);
}

:root[data-theme='light'] .cmd-palette__footer {
  background: rgba(15, 23, 42, 0.025);
}

:root[data-theme='light'] .cmd-palette__kbd {
  background: rgba(15, 23, 42, 0.06);
  border-color: rgba(15, 23, 42, 0.12);
}

:root[data-theme='light'] .cmd-palette__icon {
  background: rgba(15, 23, 42, 0.05);
  border-color: rgba(15, 23, 42, 0.1);
}

:root[data-theme='light'] .cmd-palette__item:hover {
  background: rgba(15, 23, 42, 0.05);
}
</style>

<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NButton,
  NDynamicTags,
  NForm,
  NFormItem,
  NInput,
  NModal,
  NSelect,
  NSwitch,
  NTooltip,
  useMessage,
} from 'naive-ui';
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';

import { getEvents, type EventStatus } from '@/api/events';
import { getRpc } from '@/api/jsonrpc';
import Canvas from '@/canvas/Canvas.vue';
import WidgetTile from '@/canvas/WidgetTile.vue';
import { findFreeSpot } from '@/canvas/geometry';
import { responsiveModeOf } from '@/canvas/responsive';
import { DESIGN_GRID_HEIGHT, DESIGN_GRID_WIDTH } from '@/canvas/types';
import type { Widget } from '@/canvas/types';
import AppLauncherSection from '@/components/AppLauncherSection.vue';
import CommandPalette from '@/components/CommandPalette.vue';
import HeroBento from '@/components/HeroBento.vue';
import { useViewportMode } from '@/composables/useViewportMode';
import {
  BUILTIN_CATEGORIES,
  inferAppCategory,
  toAppEntry,
  type AppDensity,
  type AppEntry,
  type AppSortMode,
  type HomeViewMode,
} from '@/lib/appCatalog';
import { formatRpcError } from '@/lib/rpcError';
import WidgetEditModal from '@/pages/settings/WidgetEditModal.vue';
import { useBoardStore } from '@/stores/board';
import { useProbeStore } from '@/stores/probe';
import { useWidgetStore } from '@/stores/widgets';
import WidgetIcon from '@/widgets/WidgetIcon.vue';
import WidgetRenderer from '@/widgets/WidgetRenderer.vue';
import { defaultLinkConfig, type SmartLinkConfig } from '@/widgets/types';

const STORAGE_VIEW_MODE = 'astrolabe.home.viewMode';
const STORAGE_SORT_MODE = 'astrolabe.home.sortMode';
const STORAGE_DENSITY = 'astrolabe.home.density';

const { t, locale } = useI18n();
const router = useRouter();
const message = useMessage();
const boardStore = useBoardStore();
const widgetStore = useWidgetStore();
const probeStore = useProbeStore();

const searchFocusKey = ref(0);
const commandOpen = ref(false);
const sseStatus = ref<EventStatus>('connecting');

function loadStored<T extends string>(key: string, allowed: readonly T[], fallback: T): T {
  if (typeof window === 'undefined') return fallback;
  const v = window.localStorage.getItem(key);
  return allowed.includes(v as T) ? (v as T) : fallback;
}

const viewMode = ref<HomeViewMode>(loadStored(STORAGE_VIEW_MODE, ['bento', 'canvas'] as const, 'bento'));
const sortMode = ref<AppSortMode>(
  loadStored(STORAGE_SORT_MODE, ['smart', 'category', 'ip', 'status', 'name', 'manual'] as const, 'smart'),
);
const density = ref<AppDensity>(
  loadStored(STORAGE_DENSITY, ['comfortable', 'compact'] as const, 'comfortable'),
);

watch(viewMode, (v) => window.localStorage.setItem(STORAGE_VIEW_MODE, v));
watch(sortMode, (v) => window.localStorage.setItem(STORAGE_SORT_MODE, v));
watch(density, (v) => window.localStorage.setItem(STORAGE_DENSITY, v));

// Track apps freshly added via MCP / another client for subtle highlight shimmer.
const newlyAddedIds = ref<Set<number>>(new Set());
const highlightTimers = new Map<number, number>();

function markNewlyAdded(id: number, title?: string): void {
  const next = new Set(newlyAddedIds.value);
  next.add(id);
  newlyAddedIds.value = next;
  const prev = highlightTimers.get(id);
  if (prev !== undefined) window.clearTimeout(prev);
  highlightTimers.set(
    id,
    window.setTimeout(() => {
      const updated = new Set(newlyAddedIds.value);
      updated.delete(id);
      newlyAddedIds.value = updated;
      highlightTimers.delete(id);
    }, 6000),
  );
  if (title) {
    message.success(t('launcher.newAppArrived', { title }));
  }
}

// Inline Quick Edit & Quick Add modals
const editOpen = ref(false);
const editTarget = ref<Widget | null>(null);
const addModalOpen = ref(false);
const addSubmitting = ref(false);
const addForm = ref({
  title: '',
  url: 'http://192.168.10.',
  description: '',
  category: '',
  tags: [] as string[],
  icon_value: 'mdi:rocket-launch-outline',
  pinned: false,
  probe_enabled: true,
});

const categorySelectOptions = computed(() =>
  BUILTIN_CATEGORIES.map((c) => ({
    label: locale.value === 'en-US' ? c.labelEn : c.labelZh,
    value: c.id,
  })),
);

let unsubscribeRpc: (() => void) | null = null;
let unsubscribeSse: (() => void) | null = null;
let unsubscribeCreated: (() => void) | null = null;

const basePx = computed(() => boardStore.board?.grid_base_unit ?? 10);
const { mode, scale } = useViewportMode(() => basePx.value);

const canvasVisualWidth = computed(() => DESIGN_GRID_WIDTH * basePx.value * scale.value);
const canvasVisualHeight = computed(() => DESIGN_GRID_HEIGHT * basePx.value * scale.value);

const compactWidgets = computed<Widget[]>(() =>
  [...widgetStore.widgets]
    .filter((w) => responsiveModeOf(w) !== 'hide')
    .sort((a, b) => a.y - b.y || a.x - b.x),
);

const appEntries = computed<AppEntry[]>(() =>
  widgetStore.widgets
    .filter((w) => w.type === 'link')
    .map((w) => toAppEntry(w, probeStore.itemOf(w.id), t('smartlink.defaultTitle'))),
);

const linkSummary = computed(() => {
  let probed = 0;
  let online = 0;
  for (const a of appEntries.value) {
    if (!a.probeEnabled) continue;
    probed++;
    if (a.status === 'ok') online++;
  }
  return { total: appEntries.value.length, probed, online };
});

onMounted(() => {
  const rpc = getRpc();
  unsubscribeRpc = rpc.onStatus((s) => {
    if (s === 'connected') {
      void refresh();
    }
  });
  const ev = getEvents();
  let hasOpenedOnce = false;
  let needsResync = false;
  unsubscribeSse = ev.onStatus((s) => {
    sseStatus.value = s;
    if (s === 'open') {
      if (hasOpenedOnce && needsResync) {
        needsResync = false;
        void refresh();
      }
      hasOpenedOnce = true;
    } else if (hasOpenedOnce) {
      needsResync = true;
    }
  });
  unsubscribeCreated = ev.on('widget.created', (payload) => {
    if (payload && typeof payload === 'object' && 'id' in payload && (payload as Widget).type === 'link') {
      const w = payload as Widget;
      const title = String(((w.config ?? {}) as Record<string, unknown>).title ?? '').trim();
      markNewlyAdded(w.id, title || undefined);
    }
  });
  document.addEventListener('keydown', onGlobalKey);
});

onUnmounted(() => {
  unsubscribeRpc?.();
  unsubscribeSse?.();
  unsubscribeCreated?.();
  for (const timer of highlightTimers.values()) window.clearTimeout(timer);
  highlightTimers.clear();
  document.removeEventListener('keydown', onGlobalKey);
});

async function refresh(): Promise<void> {
  await Promise.all([boardStore.fetchBoard(), widgetStore.fetchAll(), probeStore.fetchAll()]);
}

function onGlobalKey(e: KeyboardEvent): void {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault();
    commandOpen.value = !commandOpen.value;
  }
}

const STORAGE_LAST_DARK_THEME = 'astrolabe.home.lastDarkTheme';

async function quickToggleDarkLight(): Promise<void> {
  if (!boardStore.board) return;
  const cur = boardStore.board.theme;
  if (cur === 'light') {
    const remembered =
      typeof window !== 'undefined' ? window.localStorage.getItem(STORAGE_LAST_DARK_THEME) : null;
    const fallback = boardStore.board.wallpaper?.trim() ? 'custom_image' : 'dark';
    const next =
      remembered === 'custom_image' || remembered === 'custom' || remembered === 'dark'
        ? remembered === 'custom_image' && !boardStore.board.wallpaper?.trim()
          ? 'dark'
          : remembered
        : fallback;
    await boardStore.update({ theme: next });
  } else {
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(STORAGE_LAST_DARK_THEME, cur);
    }
    await boardStore.update({ theme: 'light' });
  }
}

function onEditApp(app: AppEntry): void {
  editTarget.value = app.widget;
  editOpen.value = true;
}

async function onEditSubmit({ id, patch }: { id: number; patch: Partial<Widget> }): Promise<void> {
  try {
    await widgetStore.update(id, patch);
    editOpen.value = false;
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function onCopyUrl(app: AppEntry): Promise<void> {
  try {
    await navigator.clipboard.writeText(app.url);
    message.success(t('admin.copySuccess'));
  } catch {
    message.info(app.url);
  }
}

async function submitQuickAdd(): Promise<void> {
  const title = addForm.value.title.trim();
  const url = addForm.value.url.trim();
  if (!title || !url) {
    message.warning(t('widgetEdit.validationEmpty'));
    return;
  }
  addSubmitting.value = true;
  try {
    const obstacles = widgetStore.widgets.map((w) => ({ x: w.x, y: w.y, w: w.w, h: w.h }));
    const free = findFreeSpot({ x: 15, y: 27, w: 36, h: 9 }, obstacles);
    const cfg: SmartLinkConfig = {
      ...defaultLinkConfig(),
      title,
      url,
      description: addForm.value.description.trim(),
      category: addForm.value.category.trim() || inferAppCategory(title, url),
      tags: addForm.value.tags,
      pinned: addForm.value.pinned,
      probe: {
        enabled: addForm.value.probe_enabled,
        type: 'http',
        interval_sec: 30,
        timeout_sec: 4,
      },
    };
    const created = await widgetStore.create({
      type: 'link',
      ...free,
      icon_type: 'ICONIFY',
      icon_value: addForm.value.icon_value.trim() || 'mdi:rocket-launch-outline',
      config: cfg as unknown as Record<string, unknown>,
    } as Partial<Widget>);
    addModalOpen.value = false;
    addForm.value = {
      title: '',
      url: 'http://192.168.10.',
      description: '',
      category: '',
      tags: [],
      icon_value: 'mdi:rocket-launch-outline',
      pinned: false,
      probe_enabled: true,
    };
    markNewlyAdded(created.id);
    message.success(t('admin.saveSuccess'));
    if (cfg.probe?.enabled) {
      void probeStore.checkWidget(created.id).catch(() => {});
    }
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    addSubmitting.value = false;
  }
}
</script>

<template>
  <main class="relative flex min-h-screen w-full flex-col justify-between overflow-x-hidden px-4 py-3 sm:px-6 sm:py-4">
    <!-- Sleek floating top command header -->
    <header class="home-topbar mx-auto mb-3.5 flex w-full max-w-[1480px] items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-2.5">
        <!-- Brand emblem + title pill -->
        <div class="liquid-glass liquid-glass--pill flex items-center gap-2.5 rounded-full px-3.5 py-1.5">
          <span class="flex h-6 w-6 items-center justify-center rounded-full bg-[color:var(--astro-accent)]/20 text-[color:var(--astro-accent)]">
            <Icon
              icon="mdi:compass-rose"
              width="16"
              height="16"
            />
          </span>
          <h1 class="truncate text-sm font-semibold tracking-tight text-[color:var(--astro-text-primary)] sm:text-base">
            {{ boardStore.board?.name ?? t('app.name') }}
          </h1>
          <NTooltip
            trigger="hover"
            placement="bottom"
          >
            <template #trigger>
              <span
                class="h-2 w-2 shrink-0 rounded-full"
                :class="
                  sseStatus === 'open'
                    ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]'
                    : sseStatus === 'connecting'
                      ? 'bg-amber-400 animate-pulse'
                      : 'bg-rose-400'
                "
              />
            </template>
            {{
              sseStatus === 'open'
                ? t('home.sseLive')
                : sseStatus === 'connecting'
                  ? t('rpc.connecting')
                  : t('rpc.disconnected')
            }}
          </NTooltip>
        </div>

        <!-- Live service health pill -->
        <button
          v-if="linkSummary.probed > 0"
          type="button"
          class="liquid-glass liquid-glass--pill liquid-glass--interactive hidden items-center gap-2 rounded-full px-3 py-1.5 text-xs font-medium text-[color:var(--astro-text-secondary)] transition hover:text-[color:var(--astro-text-primary)] md:inline-flex"
          @click="commandOpen = true"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" />
          <span class="astro-mono-num">
            {{ linkSummary.online }}/{{ linkSummary.probed }}
          </span>
          <span>{{ t('admin.statusOnline') }}</span>
        </button>

        <!-- MCP Ready quick badge -->
        <NTooltip
          trigger="hover"
          placement="bottom"
        >
          <template #trigger>
            <button
              type="button"
              class="liquid-glass liquid-glass--pill liquid-glass--interactive hidden items-center gap-1.5 rounded-full px-2.5 py-1.5 text-xs font-medium text-[color:var(--astro-text-secondary)] transition hover:text-[color:var(--astro-accent)] lg:inline-flex"
              @click="router.push('/admin/mcp')"
            >
              <Icon
                icon="mdi:robot-outline"
                width="14"
                height="14"
                class="text-[color:var(--astro-accent)]"
              />
              <span class="astro-mono-num text-[11px]">MCP</span>
            </button>
          </template>
          {{ t('admin.mcp.headerHint') }}
        </NTooltip>
      </div>

      <!-- Right floating controls -->
      <div class="liquid-glass liquid-glass--pill flex items-center gap-1 rounded-full p-1">
        <NTooltip
          trigger="hover"
          placement="bottom"
        >
          <template #trigger>
            <button
              type="button"
              class="home-nav-btn inline-flex items-center gap-1.5 rounded-full px-2.5 py-1.5 text-xs font-medium"
              @click="commandOpen = true"
            >
              <Icon
                icon="mdi:magnify"
                width="16"
                height="16"
              />
              <span class="hidden sm:inline">{{ t('home.quickLaunch') }}</span>
              <kbd class="home-kbd astro-mono-num hidden rounded px-1.5 py-0.5 text-[10px] opacity-80 lg:inline">
                ⌘K
              </kbd>
            </button>
          </template>
          {{ t('home.quickLaunchTip') }}
        </NTooltip>

        <NTooltip
          trigger="hover"
          placement="bottom"
        >
          <template #trigger>
            <button
              type="button"
              class="home-nav-btn inline-flex items-center justify-center rounded-full p-1.5"
              @click="quickToggleDarkLight"
            >
              <Icon
                :icon="boardStore.board?.theme === 'light' ? 'mdi:weather-night' : 'mdi:white-balance-sunny'"
                width="17"
                height="17"
              />
            </button>
          </template>
          {{ t('home.toggleTheme') }}
        </NTooltip>

        <NTooltip
          trigger="hover"
          placement="bottom"
        >
          <template #trigger>
            <button
              type="button"
              class="home-nav-btn inline-flex items-center gap-1.5 rounded-full px-2.5 py-1.5 text-xs font-medium"
              @click="viewMode = viewMode === 'bento' ? 'canvas' : 'bento'"
            >
              <Icon
                :icon="viewMode === 'bento' ? 'mdi:artboard' : 'mdi:view-dashboard-variant-outline'"
                width="16"
                height="16"
              />
              <span class="hidden md:inline">
                {{ viewMode === 'bento' ? t('launcher.viewCanvas') : t('launcher.viewBento') }}
              </span>
            </button>
          </template>
          {{ viewMode === 'bento' ? t('launcher.switchToCanvasTip') : t('launcher.switchToBentoTip') }}
        </NTooltip>

        <button
          type="button"
          class="home-admin-cta inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-semibold transition hover:brightness-110 active:scale-95"
          :title="t('home.openAdmin')"
          @click="router.push('/admin')"
        >
          <Icon
            icon="mdi:cog-outline"
            width="16"
            height="16"
          />
          <span class="hidden sm:inline">{{ t('home.openAdmin') }}</span>
        </button>
      </div>
    </header>

    <!-- Empty board state -->
    <section
      v-if="widgetStore.widgets.length === 0 && !widgetStore.loading"
      class="astro-glass mx-auto my-auto max-w-md p-8 text-center"
    >
      <div class="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-2xl bg-[color:var(--astro-accent)]/15 text-[color:var(--astro-accent)]">
        <Icon
          icon="mdi:compass-rose"
          width="28"
          height="28"
        />
      </div>
      <p class="text-sm text-[color:var(--astro-text-secondary)]">
        {{ t('home.empty') }}
      </p>
      <div class="mt-5 flex justify-center gap-2">
        <NButton
          type="primary"
          @click="addModalOpen = true"
        >
          {{ t('launcher.addApp') }}
        </NButton>
        <NButton
          secondary
          @click="router.push('/admin')"
        >
          {{ t('home.openAdmin') }}
        </NButton>
      </div>
    </section>

    <!-- MODE 1 (DEFAULT): Adaptive Bento Hero + Elastic Smart App Launcher -->
    <div
      v-else-if="viewMode === 'bento'"
      class="mx-auto flex w-full max-w-[1480px] flex-1 flex-col gap-4 pb-6"
    >
      <HeroBento
        :widgets="widgetStore.widgets"
        :base-px="basePx"
        :search-focus-key="searchFocusKey"
      />

      <AppLauncherSection
        :apps="appEntries"
        :sort-mode="sortMode"
        :density="density"
        :view-mode="viewMode"
        :newly-added-ids="newlyAddedIds"
        @update:sort-mode="sortMode = $event"
        @update:density="density = $event"
        @update:view-mode="viewMode = $event"
        @edit="onEditApp"
        @copy-url="onCopyUrl"
        @add-app="addModalOpen = true"
      />
    </div>

    <!-- MODE 2 (LEGACY CANVAS): Compact mobile fallback or pixel-exact 192x108 scaled canvas -->
    <section
      v-else-if="mode === 'compact'"
      class="grid grid-cols-2 gap-3 select-none"
    >
      <WidgetTile
        v-for="w in compactWidgets"
        :key="w.id"
        :widget="w"
        :base-px="basePx"
        layout="flow"
        :class="
          w.type === 'link'
            ? 'col-span-2 sm:col-span-1 min-h-[76px]'
            : w.type === 'search'
              ? 'col-span-2 min-h-[60px]'
              : 'col-span-2 min-h-[150px]'
        "
      >
        <WidgetRenderer
          :widget="w"
          :interactive="true"
          :search-focus-key="searchFocusKey"
        />
      </WidgetTile>
    </section>

    <div
      v-else
      class="canvas-shell mx-auto my-auto select-none"
      :style="{
        width: `${canvasVisualWidth}px`,
        height: `${canvasVisualHeight}px`,
      }"
    >
      <Canvas
        mode="view"
        :widgets="widgetStore.widgets"
        :base-px="basePx"
        :scale="scale"
      >
        <template #widget="{ widget }">
          <WidgetRenderer
            :widget="widget"
            :interactive="true"
            :search-focus-key="searchFocusKey"
          />
        </template>
      </Canvas>
    </div>

    <!-- Subtle footer -->
    <footer class="mt-4 flex items-center justify-center gap-3 text-[11px] tracking-wide text-[color:var(--astro-text-secondary)] opacity-60">
      <a
        href="https://github.com/ThingOfNull/astrolabe_panel"
        class="transition hover:text-[color:var(--astro-text-primary)] hover:opacity-100"
        target="_blank"
        rel="noopener noreferrer"
      >
        Astrolabe Panel
      </a>
      <span>·</span>
      <button
        type="button"
        class="transition hover:text-[color:var(--astro-accent)]"
        @click="router.push('/admin/mcp')"
      >
        MCP Ready (/mcp)
      </button>
    </footer>

    <!-- Quick Add App Modal -->
    <NModal
      v-model:show="addModalOpen"
      preset="card"
      :title="t('launcher.addApp')"
      style="width: min(520px, 92vw)"
    >
      <NForm
        label-placement="top"
        size="small"
      >
        <div class="grid grid-cols-1 gap-x-3 sm:grid-cols-2">
          <NFormItem :label="t('widgetEdit.titleField')">
            <NInput
              v-model:value="addForm.title"
              placeholder="Memos / Open WebUI / Immich"
            />
          </NFormItem>
          <NFormItem :label="t('widgetEdit.categoryField')">
            <NSelect
              v-model:value="addForm.category"
              filterable
              tag
              clearable
              :options="categorySelectOptions"
              :placeholder="t('widgetEdit.categoryPlaceholder')"
            />
          </NFormItem>
        </div>
        <NFormItem :label="t('widgetEdit.urlField')">
          <NInput
            v-model:value="addForm.url"
            placeholder="http://192.168.10.101:5230"
          />
        </NFormItem>
        <NFormItem :label="t('widgetEdit.descriptionField')">
          <NInput
            v-model:value="addForm.description"
            :placeholder="t('widgetEdit.descriptionPlaceholder')"
          />
        </NFormItem>
        <NFormItem :label="t('iconPicker.currentIcon')">
          <div class="flex w-full items-center gap-2">
            <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-white/15 bg-white/[0.1]">
              <WidgetIcon
                type="ICONIFY"
                :value="addForm.icon_value"
                size="18px"
              />
            </div>
            <NInput
              v-model:value="addForm.icon_value"
              placeholder="mdi:rocket-launch-outline"
            />
          </div>
        </NFormItem>
        <NFormItem :label="t('widgetEdit.tagsField')">
          <NDynamicTags v-model:value="addForm.tags" />
        </NFormItem>
        <div class="flex items-center gap-6">
          <NFormItem
            :label="t('widgetEdit.probeEnable')"
            label-placement="left"
          >
            <NSwitch v-model:value="addForm.probe_enabled" />
          </NFormItem>
          <NFormItem
            :label="t('widgetEdit.pinnedField')"
            label-placement="left"
          >
            <NSwitch v-model:value="addForm.pinned" />
          </NFormItem>
        </div>
      </NForm>
      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton @click="addModalOpen = false">
            {{ t('widgetEdit.cancel') }}
          </NButton>
          <NButton
            type="primary"
            :loading="addSubmitting"
            @click="submitQuickAdd"
          >
            {{ t('widgetEdit.save') }}
          </NButton>
        </div>
      </template>
    </NModal>

    <WidgetEditModal
      :widget="editTarget"
      :open="editOpen"
      @close="editOpen = false"
      @submit="onEditSubmit"
    />

    <CommandPalette v-model:show="commandOpen" />
  </main>
</template>

<style scoped>
.canvas-shell {
  position: relative;
  overflow: visible;
}

.home-nav-btn {
  color: var(--astro-text-secondary);
  transition: background-color 160ms ease, color 160ms ease;
}

.home-nav-btn:hover {
  background: rgba(255, 255, 255, 0.14);
  color: var(--astro-text-primary);
}

:root[data-theme='light'] .home-nav-btn:hover {
  background: rgba(15, 23, 42, 0.07);
}

.home-kbd {
  border: 1px solid rgba(255, 255, 255, 0.22);
  background: rgba(255, 255, 255, 0.1);
}

:root[data-theme='light'] .home-kbd {
  border-color: rgba(15, 23, 42, 0.14);
  background: rgba(15, 23, 42, 0.06);
}

.home-admin-cta {
  background: linear-gradient(
    135deg,
    color-mix(in srgb, var(--astro-accent) 95%, #ffffff),
    color-mix(in srgb, var(--astro-accent) 82%, #0284c7)
  );
  color: var(--astro-on-accent-text);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.55),
    0 6px 18px -6px color-mix(in srgb, var(--astro-accent) 55%, rgba(0, 0, 0, 0.55));
  text-shadow: none;
}
</style>

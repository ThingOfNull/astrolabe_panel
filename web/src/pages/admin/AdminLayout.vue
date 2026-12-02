<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NButton,
  NDropdown,
  NLayout,
  NLayoutContent,
  NLayoutHeader,
  NLayoutSider,
  NMenu,
  NTag,
  NTooltip,
  type MenuOption,
} from 'naive-ui';
import { computed, h, onMounted, onUnmounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

import { getEvents, type EventStatus } from '@/api/events';
import { getRpc } from '@/api/jsonrpc';
import { setLocale, type SupportedLocale } from '@/i18n';
import { useBoardStore } from '@/stores/board';
import { useDataSourceStore } from '@/stores/datasources';
import { useProbeStore } from '@/stores/probe';
import { useWidgetStore } from '@/stores/widgets';

const { t, locale } = useI18n();
const route = useRoute();
const router = useRouter();

const boardStore = useBoardStore();
const widgetStore = useWidgetStore();
const probeStore = useProbeStore();
const dsStore = useDataSourceStore();

const isNarrow = () => (typeof window !== 'undefined' ? window.innerWidth < 900 : false);
const collapsed = ref(isNarrow());
const sseStatus = ref<EventStatus>('connecting');

function onViewportResize(): void {
  if (isNarrow()) {
    collapsed.value = true;
  }
}

let unsubRpc: (() => void) | null = null;
let unsubSse: (() => void) | null = null;

function renderIcon(name: string) {
  return () => h(Icon, { icon: name, width: 18, height: 18 });
}

const menuOptions = computed<MenuOption[]>(() => [
  {
    label: t('admin.navOverview'),
    key: 'admin-overview',
    icon: renderIcon('mdi:view-dashboard-outline'),
  },
  {
    label: t('admin.navCanvas'),
    key: 'admin-canvas',
    icon: renderIcon('mdi:view-grid-plus-outline'),
  },
  {
    label: t('admin.navWidgets'),
    key: 'admin-widgets',
    icon: renderIcon('mdi:apps'),
  },
  {
    label: t('admin.navDatasources'),
    key: 'admin-datasources',
    icon: renderIcon('mdi:database-outline'),
  },
  {
    label: t('admin.navAppearance'),
    key: 'admin-appearance',
    icon: renderIcon('mdi:palette-outline'),
  },
  {
    label: t('admin.navAssets'),
    key: 'admin-assets',
    icon: renderIcon('mdi:folder-multiple-image'),
  },
  {
    label: t('admin.navMcp'),
    key: 'admin-mcp',
    icon: renderIcon('mdi:robot-outline'),
  },
  {
    label: t('admin.navSystem'),
    key: 'admin-system',
    icon: renderIcon('mdi:cog-outline'),
  },
]);

const activeKey = computed(() => String(route.name ?? 'admin-overview'));
const isCanvasRoute = computed(() => route.name === 'admin-canvas');

const currentTitle = computed(() => {
  const found = menuOptions.value.find((m) => m.key === activeKey.value);
  return (found?.label as string) ?? t('admin.consoleTitle');
});

function onMenuSelect(key: string): void {
  void router.push({ name: key });
}

const localeOptions = [
  { label: '简体中文', key: 'zh-CN' },
  { label: 'English', key: 'en-US' },
];

function onLocaleSelect(key: string | number): void {
  if (key === 'zh-CN' || key === 'en-US') {
    setLocale(key as SupportedLocale);
  }
}

async function hydrateAll(): Promise<void> {
  await Promise.all([
    boardStore.fetchBoard(),
    widgetStore.fetchAll(),
    probeStore.fetchAll(),
    dsStore.fetchTypes(),
    dsStore.fetchAll(),
  ]);
}

onMounted(() => {
  window.addEventListener('resize', onViewportResize);
  unsubRpc = getRpc().onStatus((s) => {
    if (s === 'connected') {
      void hydrateAll();
    }
  });
  let hasOpenedOnce = false;
  let needsResync = false;
  unsubSse = getEvents().onStatus((s) => {
    sseStatus.value = s;
    if (s === 'open') {
      if (hasOpenedOnce && needsResync) {
        needsResync = false;
        void hydrateAll();
      }
      hasOpenedOnce = true;
    } else if (hasOpenedOnce) {
      needsResync = true;
    }
  });
});

onUnmounted(() => {
  window.removeEventListener('resize', onViewportResize);
  unsubRpc?.();
  unsubSse?.();
});
</script>

<template>
  <NLayout
    has-sider
    class="astro-admin-shell h-screen w-screen overflow-hidden"
  >
    <NLayoutSider
      bordered
      collapse-mode="width"
      :collapsed-width="64"
      :width="228"
      :collapsed="collapsed"
      show-trigger="bar"
      @collapse="collapsed = true"
      @expand="collapsed = false"
    >
      <div class="flex h-full flex-col">
        <!-- Brand header -->
        <button
          type="button"
          class="flex h-14 items-center gap-2.5 border-b border-[color:var(--astro-admin-border)] px-4 text-left transition hover:bg-white/[0.03]"
          @click="router.push('/')"
        >
          <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-[color:var(--astro-accent)]/18 text-[color:var(--astro-accent)]">
            <Icon
              icon="mdi:compass-rose"
              width="20"
              height="20"
            />
          </span>
          <div
            v-if="!collapsed"
            class="min-w-0 flex-1"
          >
            <div class="truncate text-sm font-semibold tracking-tight text-[color:var(--astro-text-primary)]">
              {{ boardStore.board?.name || t('app.name') }}
            </div>
            <div class="truncate text-[10px] uppercase tracking-wider text-[color:var(--astro-text-secondary)]">
              {{ t('admin.consoleTitle') }}
            </div>
          </div>
        </button>

        <!-- Navigation menu -->
        <div class="flex-1 overflow-y-auto py-2">
          <NMenu
            :collapsed="collapsed"
            :collapsed-width="64"
            :collapsed-icon-size="20"
            :options="menuOptions"
            :value="activeKey"
            @update:value="onMenuSelect"
          />
        </div>

        <!-- Bottom quick return to dashboard -->
        <div class="border-t border-[color:var(--astro-admin-border)] p-3">
          <NButton
            block
            secondary
            type="primary"
            size="small"
            @click="router.push('/')"
          >
            <template #icon>
              <Icon
                icon="mdi:arrow-left"
                width="16"
                height="16"
              />
            </template>
            <span v-if="!collapsed">{{ t('admin.backToBoard') }}</span>
          </NButton>
        </div>
      </div>
    </NLayoutSider>

    <NLayout class="flex h-full flex-col overflow-hidden">
      <NLayoutHeader
        bordered
        class="flex h-14 shrink-0 items-center justify-between gap-2 px-3 sm:px-5"
      >
        <div class="flex min-w-0 items-center gap-2 sm:gap-3">
          <h1 class="min-w-0 truncate whitespace-nowrap text-sm font-semibold tracking-tight text-[color:var(--astro-text-primary)] sm:text-base">
            {{ currentTitle }}
          </h1>
          <NTag
            size="small"
            round
            :bordered="false"
            class="hidden shrink-0 sm:inline-flex"
            :type="sseStatus === 'open' ? 'success' : sseStatus === 'connecting' ? 'warning' : 'error'"
          >
            <template #icon>
              <span
                class="ml-0.5 inline-block h-1.5 w-1.5 rounded-full"
                :class="
                  sseStatus === 'open'
                    ? 'bg-emerald-400'
                    : sseStatus === 'connecting'
                      ? 'bg-amber-400'
                      : 'bg-rose-400'
                "
              />
            </template>
            {{
              sseStatus === 'open'
                ? t('rpc.connected')
                : sseStatus === 'connecting'
                  ? t('rpc.connecting')
                  : t('rpc.disconnected')
            }}
          </NTag>
          <span
            class="h-2 w-2 shrink-0 rounded-full sm:hidden"
            :title="
              sseStatus === 'open'
                ? t('rpc.connected')
                : sseStatus === 'connecting'
                  ? t('rpc.connecting')
                  : t('rpc.disconnected')
            "
            :class="
              sseStatus === 'open'
                ? 'bg-emerald-400'
                : sseStatus === 'connecting'
                  ? 'bg-amber-400 animate-pulse'
                  : 'bg-rose-400'
            "
          />
        </div>

        <div class="flex shrink-0 items-center gap-1.5 sm:gap-2">
          <NDropdown
            trigger="click"
            :options="localeOptions"
            @select="onLocaleSelect"
          >
            <NButton
              size="small"
              quaternary
            >
              <template #icon>
                <Icon
                  icon="mdi:translate"
                  width="16"
                  height="16"
                />
              </template>
              <span class="hidden sm:inline">{{ locale === 'zh-CN' ? '中文' : 'EN' }}</span>
            </NButton>
          </NDropdown>

          <NTooltip
            trigger="hover"
            placement="bottom"
          >
            <template #trigger>
              <NButton
                size="small"
                type="primary"
                @click="router.push('/')"
              >
                <template #icon>
                  <Icon
                    icon="mdi:open-in-new"
                    width="15"
                    height="15"
                  />
                </template>
                <span class="hidden sm:inline">{{ t('admin.backToBoard') }}</span>
              </NButton>
            </template>
            {{ t('admin.backToBoard') }}
          </NTooltip>
        </div>
      </NLayoutHeader>

      <NLayoutContent
        :content-style="isCanvasRoute ? 'height: calc(100vh - 56px); padding: 0; overflow: hidden;' : 'padding: 20px 24px;'"
        :native-scrollbar="false"
      >
        <router-view />
      </NLayoutContent>
    </NLayout>
  </NLayout>
</template>

<script setup lang="ts">
import {
  NConfigProvider,
  NDialogProvider,
  NLoadingBarProvider,
  NMessageProvider,
  NNotificationProvider,
} from 'naive-ui';
import { onMounted, onUnmounted, watch } from 'vue';

import { mountLiquidSpecular } from '@/composables/useLiquidSpecular';
import { useNaiveTheme } from '@/composables/useNaiveTheme';
import { applyTheme } from '@/composables/useTheme';
import { useBoardStore } from '@/stores/board';
import { useDataSourceStore } from '@/stores/datasources';
import { useProbeStore } from '@/stores/probe';
import { useWidgetStore } from '@/stores/widgets';

const boardStore = useBoardStore();
const widgetStore = useWidgetStore();
const probeStore = useProbeStore();
const dsStore = useDataSourceStore();

const { naiveTheme, naiveLocale, naiveDateLocale, themeOverrides } = useNaiveTheme();

let disposers: Array<() => void> = [];

onMounted(() => {
  if (!document.documentElement.dataset.theme) {
    document.documentElement.dataset.theme = 'dark';
  }
  disposers = [
    widgetStore.subscribeEvents(),
    probeStore.subscribeEvents(),
    boardStore.subscribeEvents(),
    dsStore.subscribeEvents(),
    mountLiquidSpecular(),
  ];
});

onUnmounted(() => {
  for (const d of disposers) d();
  disposers = [];
});

watch(
  () =>
    [boardStore.board?.theme, boardStore.board?.theme_custom, boardStore.board?.wallpaper] as const,
  ([theme, custom, wallpaper]) => {
    if (!theme) return;
    applyTheme(theme, { customJSON: custom ?? '', wallpaper: wallpaper ?? '' });
  },
  { immediate: true },
);
</script>

<template>
  <NConfigProvider
    :theme="naiveTheme"
    :theme-overrides="themeOverrides"
    :locale="naiveLocale"
    :date-locale="naiveDateLocale"
  >
    <NLoadingBarProvider>
      <NDialogProvider>
        <NNotificationProvider placement="bottom-right">
          <NMessageProvider>
            <div class="relative z-[1] min-h-screen w-full">
              <router-view />
            </div>
          </NMessageProvider>
        </NNotificationProvider>
      </NDialogProvider>
    </NLoadingBarProvider>
  </NConfigProvider>
</template>

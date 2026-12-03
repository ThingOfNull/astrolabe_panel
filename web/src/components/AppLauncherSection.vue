<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { NButton, NDropdown, NEmpty, NInput, NTooltip, type DropdownOption } from 'naive-ui';
import { computed, h, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import {
  categoryMetaOf,
  groupAppEntries,
  type AppDensity,
  type AppEntry,
  type AppSortMode,
  type HomeViewMode,
} from '@/lib/appCatalog';

import AppLauncherCard from './AppLauncherCard.vue';

const props = defineProps<{
  apps: AppEntry[];
  sortMode: AppSortMode;
  density: AppDensity;
  viewMode: HomeViewMode;
  newlyAddedIds: Set<number>;
}>();

const emit = defineEmits<{
  (e: 'update:sortMode', v: AppSortMode): void;
  (e: 'update:density', v: AppDensity): void;
  (e: 'update:viewMode', v: HomeViewMode): void;
  (e: 'edit', app: AppEntry): void;
  (e: 'copy-url', app: AppEntry): void;
  (e: 'add-app'): void;
}>();

const { t, locale } = useI18n();

const activeCategory = ref<string>('all');
const filterQuery = ref('');
const collapsedGroups = ref<Record<string, boolean>>({});

const categoryTabs = computed(() => {
  const counts = new Map<string, number>();
  for (const a of props.apps) {
    counts.set(a.category, (counts.get(a.category) ?? 0) + 1);
  }
  const cats = [...counts.entries()]
    .map(([id, count]) => ({
      id,
      count,
      ...categoryMetaOf(id, locale.value),
    }))
    .sort((a, b) => a.priority - b.priority || a.label.localeCompare(b.label));

  return [
    {
      id: 'all',
      label: t('launcher.allCategories'),
      icon: 'mdi:apps',
      color: 'var(--astro-accent)',
      count: props.apps.length,
    },
    ...cats,
  ];
});

const filteredApps = computed(() => {
  const q = filterQuery.value.trim().toLowerCase();
  return props.apps.filter((a) => {
    if (activeCategory.value !== 'all' && a.category !== activeCategory.value) return false;
    if (!q) return true;
    return (
      a.title.toLowerCase().includes(q) ||
      a.url.toLowerCase().includes(q) ||
      a.description.toLowerCase().includes(q) ||
      a.category.toLowerCase().includes(q) ||
      a.tags.some((tg) => tg.toLowerCase().includes(q))
    );
  });
});

const groups = computed(() => {
  // When user picks a single category pill, show one clean flat grid without duplicate section header.
  if (activeCategory.value !== 'all') {
    const sorted = groupAppEntries(filteredApps.value, props.sortMode, locale.value, t('launcher.pinned'));
    const flat = sorted.flatMap((g) => g.items);
    return [
      {
        key: '__single__',
        title: '',
        icon: 'mdi:apps',
        color: 'var(--astro-accent)',
        items: flat,
        onlineCount: flat.filter((i) => i.status === 'ok').length,
        probedCount: flat.filter((i) => i.probeEnabled).length,
      },
    ];
  }
  return groupAppEntries(filteredApps.value, props.sortMode, locale.value, t('launcher.pinned'));
});

const sortOptions = computed<DropdownOption[]>(() => [
  {
    key: 'smart',
    label: t('launcher.sortSmart'),
    icon: () => h(Icon, { icon: 'mdi:auto-fix', width: 15, height: 15 }),
  },
  {
    key: 'category',
    label: t('launcher.sortCategory'),
    icon: () => h(Icon, { icon: 'mdi:shape-outline', width: 15, height: 15 }),
  },
  {
    key: 'ip',
    label: t('launcher.sortIp'),
    icon: () => h(Icon, { icon: 'mdi:ip-network-outline', width: 15, height: 15 }),
  },
  {
    key: 'status',
    label: t('launcher.sortStatus'),
    icon: () => h(Icon, { icon: 'mdi:heart-pulse', width: 15, height: 15 }),
  },
  {
    key: 'name',
    label: t('launcher.sortName'),
    icon: () => h(Icon, { icon: 'mdi:sort-alphabetical-ascending', width: 15, height: 15 }),
  },
  {
    key: 'manual',
    label: t('launcher.sortManual'),
    icon: () => h(Icon, { icon: 'mdi:drag-variant', width: 15, height: 15 }),
  },
]);

const currentSortLabel = computed(() => {
  const found = sortOptions.value.find((o) => o.key === props.sortMode);
  return String(found?.label ?? t('launcher.sortSmart'));
});

function toggleGroup(key: string): void {
  collapsedGroups.value = {
    ...collapsedGroups.value,
    [key]: !collapsedGroups.value[key],
  };
}

const gridClass = computed(() =>
  props.density === 'compact'
    ? 'grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 2xl:grid-cols-6'
    : 'grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4',
);
</script>

<template>
  <section class="w-full space-y-4">
    <!-- Launcher Control Strip: Category Pills + Filter + Sort + Density/Canvas Switch -->
    <div class="liquid-glass liquid-glass--pill flex flex-wrap items-center justify-between gap-1.5 rounded-3xl px-2.5 py-1.5">
      <!-- Category filter pills (clean wrap, zero scrollbar clutter) -->
      <div class="flex min-w-0 flex-1 flex-wrap items-center gap-1">
        <button
          v-for="cat in categoryTabs"
          :key="cat.id"
          type="button"
          class="inline-flex shrink-0 items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium transition"
          :class="
            activeCategory === cat.id
              ? 'launcher-cat-pill--active'
              : 'launcher-cat-pill'
          "
          @click="activeCategory = cat.id"
        >
          <Icon
            :icon="cat.icon"
            width="12.5"
            height="12.5"
          />
          <span>{{ cat.label }}</span>
          <span
            class="astro-mono-num rounded-full px-1 text-[10px]"
            :class="activeCategory === cat.id ? 'bg-black/20' : 'launcher-cat-count'"
          >
            {{ cat.count }}
          </span>
        </button>
      </div>

      <!-- Right controls: quick filter, sort, density, add -->
      <div class="flex shrink-0 flex-wrap items-center gap-1.5">
        <div class="w-28 2xl:w-36">
          <NInput
            v-model:value="filterQuery"
            size="tiny"
            round
            clearable
            :placeholder="t('launcher.filterPlaceholder')"
          >
            <template #prefix>
              <Icon
                icon="mdi:filter-variant"
                width="13"
                height="13"
                class="opacity-70"
              />
            </template>
          </NInput>
        </div>

        <NDropdown
          trigger="click"
          :options="sortOptions"
          placement="bottom-end"
          @select="(k) => emit('update:sortMode', String(k) as AppSortMode)"
        >
          <button
            type="button"
            class="launcher-btn inline-flex items-center gap-1 rounded-full px-2 py-1 text-[11.5px] font-medium"
          >
            <Icon
              icon="mdi:sort-variant"
              width="13.5"
              height="13.5"
            />
            <span>{{ currentSortLabel }}</span>
            <Icon
              icon="mdi:chevron-down"
              width="12.5"
              height="12.5"
              class="opacity-65"
            />
          </button>
        </NDropdown>

        <!-- Density & Canvas segmented switch -->
        <div class="launcher-segment inline-flex items-center rounded-full p-0.5">
          <NTooltip
            trigger="hover"
            placement="top"
          >
            <template #trigger>
              <button
                type="button"
                class="rounded-full px-1.5 py-1 text-xs transition"
                :class="
                  viewMode === 'bento' && density === 'comfortable'
                    ? 'launcher-segment__active'
                    : 'text-[color:var(--astro-text-secondary)] hover:text-[color:var(--astro-text-primary)]'
                "
                @click="
                  emit('update:viewMode', 'bento');
                  emit('update:density', 'comfortable');
                "
              >
                <Icon
                  icon="mdi:view-grid-outline"
                  width="14"
                  height="14"
                />
              </button>
            </template>
            {{ t('launcher.densityStandard') }}
          </NTooltip>

          <NTooltip
            trigger="hover"
            placement="top"
          >
            <template #trigger>
              <button
                type="button"
                class="rounded-full px-1.5 py-1 text-xs transition"
                :class="
                  viewMode === 'bento' && density === 'compact'
                    ? 'launcher-segment__active'
                    : 'text-[color:var(--astro-text-secondary)] hover:text-[color:var(--astro-text-primary)]'
                "
                @click="
                  emit('update:viewMode', 'bento');
                  emit('update:density', 'compact');
                "
              >
                <Icon
                  icon="mdi:view-comfy"
                  width="14"
                  height="14"
                />
              </button>
            </template>
            {{ t('launcher.densityCompact') }}
          </NTooltip>

          <NTooltip
            trigger="hover"
            placement="top"
          >
            <template #trigger>
              <button
                type="button"
                class="rounded-full px-1.5 py-1 text-xs transition"
                :class="
                  viewMode === 'canvas'
                    ? 'launcher-segment__active'
                    : 'text-[color:var(--astro-text-secondary)] hover:text-[color:var(--astro-text-primary)]'
                "
                @click="emit('update:viewMode', 'canvas')"
              >
                <Icon
                  icon="mdi:artboard"
                  width="14"
                  height="14"
                />
              </button>
            </template>
            {{ t('launcher.viewCanvas') }}
          </NTooltip>
        </div>

        <NTooltip
          trigger="hover"
          placement="top"
        >
          <template #trigger>
            <button
              type="button"
              class="launcher-btn inline-flex items-center gap-1 rounded-full px-2 py-1 text-[11.5px] font-medium"
              @click="emit('add-app')"
            >
              <Icon
                icon="mdi:plus"
                width="13.5"
                height="13.5"
              />
              <span class="hidden md:inline">{{ t('launcher.addApp') }}</span>
            </button>
          </template>
          {{ t('launcher.addApp') }}
        </NTooltip>
      </div>
    </div>

    <!-- Empty filter state -->
    <div
      v-if="filteredApps.length === 0"
      class="astro-glass rounded-2xl py-10 text-center"
    >
      <NEmpty :description="t('launcher.noMatch')">
        <template #extra>
          <NButton
            size="small"
            secondary
            @click="
              activeCategory = 'all';
              filterQuery = '';
            "
          >
            {{ t('launcher.resetFilter') }}
          </NButton>
        </template>
      </NEmpty>
    </div>

    <!-- Grouped or flat Elastic App Grid -->
    <div
      v-else
      class="space-y-5"
    >
      <div
        v-for="group in groups"
        :key="group.key"
        class="space-y-2.5"
      >
        <!-- Sleek collapsible section header (only when grouped) -->
        <button
          v-if="group.title"
          type="button"
          class="group/hdr flex w-full items-center gap-2.5 px-1 text-left"
          @click="toggleGroup(group.key)"
        >
          <span
            class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg"
            :style="{
              backgroundColor: `color-mix(in srgb, ${group.color} 18%, transparent)`,
              color: group.color,
            }"
          >
            <Icon
              :icon="group.icon"
              width="14"
              height="14"
            />
          </span>
          <span class="text-xs font-semibold tracking-wide text-[color:var(--astro-text-primary)] drop-shadow-sm">
            {{ group.title }}
          </span>
          <span
            v-if="group.subtitle"
            class="astro-mono-num hidden text-[11px] text-[color:var(--astro-text-secondary)] opacity-75 sm:inline"
          >
            {{ group.subtitle }}
          </span>
          <span class="launcher-count-pill astro-mono-num rounded-full px-2 py-0.5 text-[10px]">
            {{ group.items.length }}
          </span>
          <span
            v-if="group.probedCount > 0"
            class="launcher-online-pill astro-mono-num hidden items-center gap-1 rounded-full px-2 py-0.5 text-[10px] sm:inline-flex"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
            {{ group.onlineCount }}/{{ group.probedCount }}
          </span>
          <span class="launcher-divider h-px flex-1" />
          <Icon
            :icon="collapsedGroups[group.key] ? 'mdi:chevron-right' : 'mdi:chevron-down'"
            width="16"
            height="16"
            class="text-[color:var(--astro-text-secondary)] opacity-70 transition group-hover/hdr:opacity-100"
          />
        </button>

        <!-- Responsive cards grid -->
        <div
          v-show="!collapsedGroups[group.key]"
          :class="gridClass"
        >
          <AppLauncherCard
            v-for="app in group.items"
            :key="app.id"
            :app="app"
            :density="density"
            :is-new="newlyAddedIds.has(app.id)"
            :hide-category="activeCategory !== 'all' || ((sortMode === 'smart' || sortMode === 'category') && group.key !== '__pinned__')"
            @edit="emit('edit', $event)"
            @copy-url="emit('copy-url', $event)"
          />
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.launcher-btn {
  background: rgba(255, 255, 255, 0.07);
  border: 1px solid rgba(255, 255, 255, 0.11);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.1);
  color: var(--astro-text-primary);
  transition: background-color 150ms ease, border-color 150ms ease;
}

.launcher-btn:hover {
  background: rgba(255, 255, 255, 0.14);
  border-color: rgba(255, 255, 255, 0.2);
}

:root[data-theme='light'] .launcher-btn {
  background: rgba(255, 255, 255, 0.62);
  border-color: rgba(255, 255, 255, 0.85);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.96),
    0 2px 6px -2px rgba(15, 23, 42, 0.08);
}

.launcher-segment {
  border: 1px solid rgba(255, 255, 255, 0.18);
  background: rgba(0, 0, 0, 0.18);
}

.launcher-segment__active {
  background: rgba(255, 255, 255, 0.24);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.38);
  color: var(--astro-text-primary);
}

.launcher-cat-pill--active {
  background: linear-gradient(
    135deg,
    color-mix(in srgb, var(--astro-accent) 96%, #ffffff),
    color-mix(in srgb, var(--astro-accent) 82%, #0284c7)
  );
  color: var(--astro-on-accent-text);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.52),
    0 4px 12px -4px color-mix(in srgb, var(--astro-accent) 55%, rgba(0, 0, 0, 0.4));
  text-shadow: none;
}

.launcher-count-pill {
  background: rgba(255, 255, 255, 0.14);
  border: 1px solid rgba(255, 255, 255, 0.16);
  backdrop-filter: blur(8px);
  color: var(--astro-text-primary);
}

.launcher-online-pill {
  background: rgba(16, 185, 129, 0.18);
  border: 1px solid rgba(52, 211, 153, 0.28);
  backdrop-filter: blur(8px);
  color: #a7f3d0;
}

.launcher-divider {
  background: linear-gradient(90deg, rgba(255, 255, 255, 0.24), transparent);
}

:root[data-theme='light'] .launcher-segment {
  border-color: rgba(15, 23, 42, 0.1);
  background: rgba(15, 23, 42, 0.05);
}

:root[data-theme='light'] .launcher-segment__active {
  background: rgba(255, 255, 255, 0.96);
  color: var(--astro-text-primary);
  box-shadow: 0 2px 5px rgba(15, 23, 42, 0.12);
}

:root[data-theme='light'] .launcher-count-pill {
  background: rgba(255, 255, 255, 0.65);
  border-color: rgba(255, 255, 255, 0.85);
  color: var(--astro-text-secondary);
}

:root[data-theme='light'] .launcher-online-pill {
  background: rgba(5, 150, 105, 0.12);
  border-color: rgba(5, 150, 105, 0.2);
  color: #047857;
}

.launcher-cat-pill {
  color: var(--astro-text-secondary);
}

.launcher-cat-pill:hover {
  background: rgba(255, 255, 255, 0.14);
  color: var(--astro-text-primary);
}

.launcher-cat-count {
  background: rgba(255, 255, 255, 0.12);
  opacity: 0.9;
}

:root[data-theme='light'] .launcher-cat-pill:hover {
  background: rgba(15, 23, 42, 0.06);
}

:root[data-theme='light'] .launcher-cat-count {
  background: rgba(15, 23, 42, 0.08);
}

:root[data-theme='light'] .launcher-divider {
  background: linear-gradient(90deg, rgba(15, 23, 42, 0.16), transparent);
}
</style>

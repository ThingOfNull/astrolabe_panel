<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { NButton, NInput } from 'naive-ui';
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import { categoryOfWidget, type WidgetCategory } from '@/widgets/defaults';
import { palette, type PaletteEntry } from '@/widgets/registry';

const emit = defineEmits<{
  (e: 'quickAdd', entry: PaletteEntry): void;
}>();

const { t } = useI18n();
const keyword = ref('');

const groups = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  const buckets: Record<WidgetCategory, PaletteEntry[]> = {
    nav: [],
    data: [],
    util: [],
  };
  for (const item of palette) {
    const label = t(item.labelKey).toLowerCase();
    const desc = t(item.descriptionKey).toLowerCase();
    if (q && !label.includes(q) && !desc.includes(q) && !item.type.includes(q)) continue;
    buckets[categoryOfWidget(item.type)].push(item);
  }
  return (
    [
      { id: 'nav', title: t('admin.canvas.catNav'), items: buckets.nav },
      { id: 'data', title: t('admin.canvas.catData'), items: buckets.data },
      { id: 'util', title: t('admin.canvas.catUtil'), items: buckets.util },
    ] as const
  ).filter((g) => g.items.length > 0);
});

function onDragStart(e: DragEvent, entry: PaletteEntry): void {
  if (!e.dataTransfer) return;
  const payload = JSON.stringify({
    type: entry.type,
    w: entry.defaultW,
    h: entry.defaultH,
  });
  e.dataTransfer.setData('application/x-astrolabe-widget', payload);
  e.dataTransfer.effectAllowed = 'copy';
}
</script>

<template>
  <div class="space-y-3">
    <NInput
      v-model:value="keyword"
      size="small"
      clearable
      :placeholder="t('admin.widgets.searchPlaceholder')"
    >
      <template #prefix>
        <Icon
          icon="mdi:magnify"
          width="15"
          height="15"
        />
      </template>
    </NInput>

    <p class="text-[11px] text-[color:var(--astro-text-secondary)]">
      {{ t('admin.canvas.clickOrDragHint') }}
    </p>

    <div
      v-for="group in groups"
      :key="group.id"
      class="space-y-1.5"
    >
      <div class="pt-1 text-[11px] font-semibold uppercase tracking-wider text-[color:var(--astro-text-secondary)]">
        {{ group.title }}
      </div>
      <div class="space-y-1.5">
        <div
          v-for="entry in group.items"
          :key="entry.type"
          draggable="true"
          class="group flex w-full cursor-grab items-center gap-2.5 rounded-xl border border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-card)] px-3 py-2.5 transition hover:border-sky-400/45 hover:bg-[color:var(--astro-admin-card-hover)] active:cursor-grabbing"
          @dragstart="onDragStart($event, entry)"
        >
          <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-sky-500/12 text-sky-400">
            <Icon
              :icon="entry.icon"
              width="18"
              height="18"
            />
          </div>
          <div class="min-w-0 flex-1">
            <div class="truncate text-xs font-semibold text-[color:var(--astro-text-primary)]">
              {{ t(entry.labelKey) }}
            </div>
            <div class="truncate text-[11px] text-[color:var(--astro-text-secondary)]">
              {{ t(entry.descriptionKey) }}
            </div>
          </div>
          <NButton
            size="tiny"
            quaternary
            circle
            :title="t('admin.widgets.quickAddWidget')"
            @click.stop="emit('quickAdd', entry)"
          >
            <template #icon>
              <Icon
                icon="mdi:plus"
                width="15"
                height="15"
              />
            </template>
          </NButton>
        </div>
      </div>
    </div>
  </div>
</template>

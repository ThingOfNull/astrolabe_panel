<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { NButton, NColorPicker, NInputNumber } from 'naive-ui';
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Threshold } from '@/widgets/thresholds';

const props = defineProps<{
  modelValue?: Threshold[];
}>();
const emit = defineEmits<{
  'update:modelValue': [value: Threshold[]];
}>();

const { t: i18n } = useI18n();

const items = computed<Threshold[]>(() => props.modelValue ?? []);

function update(idx: number, patch: Partial<Threshold>): void {
  const next = [...items.value];
  next[idx] = { ...next[idx], ...patch };
  emit('update:modelValue', next);
}

function add(): void {
  const last = items.value[items.value.length - 1];
  const nextValue = last ? last.value + 10 : 80;
  emit('update:modelValue', [...items.value, { value: nextValue, color: '#fb7185' }]);
}

function remove(idx: number): void {
  emit(
    'update:modelValue',
    items.value.filter((_, i) => i !== idx),
  );
}
</script>

<template>
  <div class="space-y-2 rounded-xl border border-[color:var(--astro-admin-border)] p-3">
    <div class="flex items-center justify-between">
      <span class="text-xs font-medium text-[color:var(--astro-text-secondary)]">
        {{ i18n('thresholds.legend') }}
      </span>
      <NButton
        size="tiny"
        secondary
        @click="add"
      >
        {{ i18n('thresholds.add') }}
      </NButton>
    </div>

    <div
      v-for="(t, idx) in items"
      :key="idx"
      class="flex items-center gap-2"
    >
      <span class="astro-mono-num text-xs text-[color:var(--astro-text-secondary)]">≥</span>
      <NInputNumber
        :value="t.value"
        size="small"
        class="w-28"
        @update:value="(v) => update(idx, { value: Number(v ?? 0) })"
      />
      <NColorPicker
        :value="t.color"
        size="small"
        class="flex-1"
        :show-alpha="false"
        :modes="['hex']"
        @update:value="(v) => update(idx, { color: v })"
      />
      <NButton
        size="small"
        quaternary
        type="error"
        @click="remove(idx)"
      >
        <template #icon>
          <Icon
            icon="mdi:trash-can-outline"
            width="15"
            height="15"
          />
        </template>
      </NButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import { NColorPicker, NFormItem, NRadioButton, NRadioGroup, NSlider } from 'naive-ui';
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import type { WidgetAppearance } from '@/widgets/types';

const { t } = useI18n();

const props = defineProps<{
  modelValue: WidgetAppearance;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: WidgetAppearance): void;
}>();

function setVariant(variant: WidgetAppearance['variant']): void {
  const base: WidgetAppearance = { variant };
  if (variant === 'glass') {
    base.blur_px =
      props.modelValue.blur_px != null && props.modelValue.blur_px > 0
        ? Math.min(props.modelValue.blur_px, 64)
        : 18;
  }
  if (variant === 'solid') {
    base.solid_color =
      props.modelValue.solid_color && props.modelValue.solid_color.trim() !== ''
        ? props.modelValue.solid_color
        : 'rgba(15, 23, 42, 0.85)';
  }
  emit('update:modelValue', base);
}

const blurPx = computed({
  get: () => props.modelValue.blur_px ?? 18,
  set: (n: number) => {
    emit('update:modelValue', {
      ...props.modelValue,
      variant: 'glass',
      blur_px: Number.isFinite(n) ? Math.min(Math.max(n, 1), 64) : 18,
    });
  },
});

const solidColor = computed({
  get: () => props.modelValue.solid_color || 'rgba(15, 23, 42, 0.85)',
  set: (s: string) => {
    emit('update:modelValue', {
      ...props.modelValue,
      variant: 'solid',
      solid_color: s,
    });
  },
});
</script>

<template>
  <div class="space-y-3 rounded-xl border border-[color:var(--astro-admin-border)] p-4">
    <div class="text-xs font-semibold uppercase tracking-wider text-[color:var(--astro-text-secondary)]">
      {{ t('appearance.legend') }}
    </div>

    <NFormItem
      :label="t('appearance.skin')"
      :show-feedback="false"
    >
      <NRadioGroup
        :value="modelValue.variant"
        @update:value="(v) => setVariant(v as WidgetAppearance['variant'])"
      >
        <NRadioButton value="glass">
          {{ t('appearance.glass') }}
        </NRadioButton>
        <NRadioButton value="solid">
          {{ t('appearance.solid') }}
        </NRadioButton>
      </NRadioGroup>
    </NFormItem>

    <NFormItem
      v-if="modelValue.variant === 'glass'"
      :label="`${t('appearance.blurPx')} (${blurPx}px)`"
      :show-feedback="false"
    >
      <NSlider
        v-model:value="blurPx"
        :min="1"
        :max="64"
        :step="1"
      />
    </NFormItem>

    <NFormItem
      v-if="modelValue.variant === 'solid'"
      :label="t('appearance.solidColor')"
      :show-feedback="false"
    >
      <NColorPicker
        v-model:value="solidColor"
        :show-alpha="true"
        :modes="['hex', 'rgb']"
      />
    </NFormItem>
  </div>
</template>

<script setup lang="ts">
/**
 * WidgetTile: high-craft frosted glass tile used on the view-only dashboard.
 * Skips interact.js completely for snappy mount performance and clean hover depth.
 */

import { computed } from 'vue';

import { parseWidgetAppearance } from '@/widgets/widgetAppearance';

import type { Widget } from './types';

const props = withDefaults(
  defineProps<{
    widget: Widget;
    basePx: number;
    layout?: 'floating' | 'flow';
  }>(),
  { layout: 'floating' },
);

const appearance = computed(() => parseWidgetAppearance(props.widget.config));
const isInteractiveLink = computed(() => props.widget.type === 'link');
const isSearch = computed(() => props.widget.type === 'search');
const isDivider = computed(() => props.widget.type === 'divider');
const isSolid = computed(
  () =>
    !isDivider.value &&
    appearance.value.variant === 'solid' &&
    Boolean(appearance.value.solid_color && appearance.value.solid_color.trim() !== ''),
);

const chromeStyle = computed((): Record<string, string> => {
  if (isDivider.value) {
    return {
      background: 'transparent',
      border: '1px solid transparent',
      borderRadius: 'var(--radius-md)',
      boxShadow: 'none',
    };
  }
  const radius = isSearch.value ? '9999px' : '22px';
  if (isSolid.value) {
    return {
      background: appearance.value.solid_color!,
      border: '1px solid var(--astro-glass-border)',
      borderRadius: radius,
      boxShadow: 'var(--elev-1)',
    };
  }
  return {
    borderRadius: radius,
  };
});

const positionStyle = computed((): Record<string, string> => {
  if (props.layout === 'flow') {
    return { position: 'relative', width: '100%', height: '100%' };
  }
  return {
    position: 'absolute',
    left: `${props.widget.x * props.basePx}px`,
    top: `${props.widget.y * props.basePx}px`,
    width: `${props.widget.w * props.basePx}px`,
    height: `${props.widget.h * props.basePx}px`,
    zIndex: String(props.widget.z_index ?? 0),
  };
});
</script>

<template>
  <div
    class="widget-tile"
    :class="{
      'liquid-glass': !isDivider && !isSolid,
      'liquid-glass--pill': isSearch && !isSolid,
      'liquid-glass--interactive': isInteractiveLink && !isSolid,
      'widget-tile--divider': isDivider,
    }"
    :style="{ ...positionStyle, ...chromeStyle }"
    :data-widget-id="widget.id"
  >
    <div class="relative z-[2] h-full w-full overflow-hidden rounded-[inherit]">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.widget-tile {
  isolation: isolate;
}
</style>

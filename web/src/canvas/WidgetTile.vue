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
const isDivider = computed(() => props.widget.type === 'divider');

const chromeStyle = computed((): Record<string, string> => {
  if (isDivider.value) {
    return {
      background: 'transparent',
      border: '1px solid transparent',
      borderRadius: 'var(--radius-md)',
      boxShadow: 'none',
    };
  }
  const ap = appearance.value;
  if (ap.variant === 'solid' && ap.solid_color && ap.solid_color.trim() !== '') {
    return {
      background: ap.solid_color,
      border: '1px solid var(--astro-glass-border)',
      borderRadius: 'var(--radius-md)',
      boxShadow: 'var(--elev-1)',
    };
  }
  // Keep a clean frosted floor (min 12px) so legacy blur_px: 2 tiles still read crisply over photos.
  const blurPx = Math.max(12, Math.min(64, ap.blur_px ?? 18));
  return {
    background: 'var(--astro-surface-1, var(--astro-glass-bg))',
    backdropFilter: `blur(${blurPx}px) saturate(175%)`,
    WebkitBackdropFilter: `blur(${blurPx}px) saturate(175%)`,
    border: '1px solid var(--astro-glass-border)',
    borderRadius: 'var(--radius-md)',
    boxShadow: 'var(--elev-1), var(--astro-glass-glow)',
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
      'widget-tile--interactive': isInteractiveLink,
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
  transition:
    transform 0.22s cubic-bezier(0.22, 1, 0.36, 1),
    box-shadow 0.22s ease,
    border-color 0.22s ease;
}

.widget-tile:not(.widget-tile--divider)::before {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  z-index: 1;
  background: linear-gradient(
    155deg,
    rgba(255, 255, 255, 0.08) 0%,
    rgba(255, 255, 255, 0.01) 38%,
    transparent 65%
  );
  border-top: 1px solid var(--astro-glass-highlight);
}

.widget-tile--interactive:hover {
  transform: translateY(-2px);
  border-color: rgba(255, 255, 255, 0.24) !important;
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.22),
    0 12px 28px -10px rgba(0, 0, 0, 0.56),
    0 0 0 1px color-mix(in srgb, var(--astro-accent) 26%, transparent) !important;
}

@media (prefers-reduced-motion: reduce) {
  .widget-tile {
    transition: none;
  }
  .widget-tile--interactive:hover {
    transform: none;
  }
}
</style>

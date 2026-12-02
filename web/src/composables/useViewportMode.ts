// Viewport tiers:
// - <768 compact: responsive grid/feed
// - >=768 scale: fit 192×108 design canvas smoothly inside viewport width & height

import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

import { DESIGN_GRID_HEIGHT, DESIGN_GRID_WIDTH } from '@/canvas/types';

export type ViewportMode = 'full' | 'scale' | 'compact';

export function useViewportMode(basePx: () => number) {
  const width = ref<number>(typeof window !== 'undefined' ? window.innerWidth : 1280);
  const height = ref<number>(typeof window !== 'undefined' ? window.innerHeight : 800);

  function update(): void {
    if (typeof window !== 'undefined') {
      width.value = window.innerWidth;
      height.value = window.innerHeight;
    }
  }

  onMounted(() => {
    update();
    window.addEventListener('resize', update);
  });
  onBeforeUnmount(() => {
    window.removeEventListener('resize', update);
  });

  const mode = computed<ViewportMode>(() => {
    if (width.value < 768) return 'compact';
    return 'scale';
  });

  // Fit inside BOTH viewport width (minus horizontal padding) AND height (minus top header + footer)
  // so common 1280×800 / 1440×900 / 1920×1080 displays show the entire board cleanly without scrollbars.
  const scale = computed<number>(() => {
    if (mode.value !== 'scale') return 1;
    const designW = DESIGN_GRID_WIDTH * basePx();
    const designH = DESIGN_GRID_HEIGHT * basePx();
    const availW = Math.max(320, width.value - 48);
    const availH = Math.max(320, height.value - 112);
    const fitW = availW / designW;
    const fitH = availH / designH;
    return Math.max(0.42, Math.min(1, fitW, fitH));
  });

  return { width, height, mode, scale };
}

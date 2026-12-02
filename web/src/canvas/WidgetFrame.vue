<script setup lang="ts">
// WidgetFrame: edit-mode canvas frame with interact.js drag/resize,
// scale-accurate resize math, double-click to edit, and crisp floating action bar.

import { Icon } from '@iconify/vue';
import interact from 'interactjs';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import type { WidgetAppearance } from '@/widgets/types';
import { parseWidgetAppearance } from '@/widgets/widgetAppearance';

import { clampToCanvas, hasCollision, snap } from './geometry';
import type { Rect, Widget } from './types';
import { DESIGN_GRID_HEIGHT, DESIGN_GRID_WIDTH } from './types';

const { t } = useI18n();

const props = withDefaults(
  defineProps<{
    widget: Widget;
    basePx: number;
    mode: 'view' | 'edit';
    selected: boolean;
    others: Rect[];
    scale?: number;
    multiSelected?: boolean;
    appearance?: WidgetAppearance | null;
  }>(),
  { scale: 1, multiSelected: false, appearance: null },
);

const emit = defineEmits<{
  (
    e: 'select',
    id: number,
    modifiers: { ctrl: boolean; shift: boolean; meta: boolean },
  ): void;
  (e: 'update', id: number, rect: Rect, opts: { commit: boolean }): void;
  (e: 'edit', id: number): void;
  (e: 'duplicate', id: number): void;
  (e: 'delete', id: number): void;
  (e: 'multi-move', id: number, deltaPx: { dx: number; dy: number }): void;
  (e: 'multi-commit', id: number): void;
}>();

const resolvedAppearance = computed<WidgetAppearance>(() => {
  if (props.appearance && props.appearance.variant) {
    return props.appearance;
  }
  return parseWidgetAppearance(props.widget.config);
});

const invScale = computed(() => {
  const s = props.scale && props.scale > 0 ? props.scale : 1;
  return Math.min(3.2, Math.max(1, 1 / s));
});

const chromeStyle = computed((): Record<string, string> => {
  const ap = resolvedAppearance.value;
  if (ap.variant === 'solid' && ap.solid_color && ap.solid_color.trim() !== '') {
    return {
      background: ap.solid_color,
      border: '1px solid var(--astro-glass-border)',
    } as Record<string, string>;
  }
  if (ap.variant === 'glass') {
    const blur = Math.max(12, Math.min(64, ap.blur_px ?? 18));
    return {
      background: 'var(--astro-surface-1, var(--astro-glass-bg))',
      backdropFilter: `blur(${blur}px) saturate(175%)`,
      WebkitBackdropFilter: `blur(${blur}px) saturate(175%)`,
      border: '1px solid var(--astro-glass-border)',
    } as Record<string, string>;
  }
  return {};
});

const root = ref<HTMLElement | null>(null);
const dragX = ref(0);
const dragY = ref(0);
const liveSize = ref<{ w: number; h: number } | null>(null);
let interactable: ReturnType<typeof interact> | null = null;

let lastBroadcastDx = 0;
let lastBroadcastDy = 0;

let suppressNextSelectClickAfterGroupDrag = false;
let suppressSelectClickTimer: ReturnType<typeof setTimeout> | null = null;

function applyTransform(): void {
  if (!root.value) return;
  root.value.style.transform = `translate(${dragX.value}px, ${dragY.value}px)`;
}

function setupInteract(): void {
  if (!root.value) return;
  if (interactable) {
    interactable.unset();
    interactable = null;
  }
  if (props.mode !== 'edit') return;

  interactable = interact(root.value);
  interactable
    .draggable({
      inertia: false,
      autoScroll: false,
      listeners: {
        start() {
          if (!(props.selected && props.multiSelected)) {
            emit('select', props.widget.id, { ctrl: false, shift: false, meta: false });
          }
          dragX.value = 0;
          dragY.value = 0;
          lastBroadcastDx = 0;
          lastBroadcastDy = 0;
          applyTransform();
        },
        move(event) {
          const s = props.scale > 0 ? props.scale : 1;
          dragX.value += event.dx / s;
          dragY.value += event.dy / s;
          const snappedDx = snap(dragX.value, props.basePx);
          const snappedDy = snap(dragY.value, props.basePx);
          if (root.value) {
            root.value.style.transform = `translate(${snappedDx}px, ${snappedDy}px)`;
          }
          if (props.multiSelected) {
            const stepDx = snappedDx - lastBroadcastDx;
            const stepDy = snappedDy - lastBroadcastDy;
            if (stepDx !== 0 || stepDy !== 0) {
              lastBroadcastDx = snappedDx;
              lastBroadcastDy = snappedDy;
              emit('multi-move', props.widget.id, { dx: stepDx, dy: stepDy });
            }
          }
        },
        end() {
          if (props.multiSelected) {
            suppressNextSelectClickAfterGroupDrag = true;
            if (suppressSelectClickTimer !== null) {
              clearTimeout(suppressSelectClickTimer);
            }
            suppressSelectClickTimer = setTimeout(() => {
              suppressNextSelectClickAfterGroupDrag = false;
              suppressSelectClickTimer = null;
            }, 500);
            emit('multi-commit', props.widget.id);
            dragX.value = 0;
            dragY.value = 0;
            lastBroadcastDx = 0;
            lastBroadcastDy = 0;
            if (root.value) root.value.style.transform = '';
          } else {
            commitDrag();
          }
        },
      },
    })
    .resizable({
      edges: { left: true, right: true, top: true, bottom: true },
      margin: 8,
      inertia: false,
      listeners: {
        start() {
          dragX.value = 0;
          dragY.value = 0;
          liveSize.value = { w: props.widget.w, h: props.widget.h };
        },
        move(event) {
          if (!root.value) return;
          const s = props.scale > 0 ? props.scale : 1;
          // FIX: interactjs event.rect is in viewport (scaled) pixels; divide by canvas scale!
          const unscaledW = event.rect.width / s;
          const unscaledH = event.rect.height / s;
          const w = snap(Math.max(props.basePx * 2, unscaledW), props.basePx);
          const h = snap(Math.max(props.basePx * 2, unscaledH), props.basePx);
          const deltaL = event.deltaRect.left / s;
          const deltaT = event.deltaRect.top / s;
          root.value.style.width = `${w}px`;
          root.value.style.height = `${h}px`;
          dragX.value += deltaL;
          dragY.value += deltaT;
          const snappedDx = snap(dragX.value, props.basePx);
          const snappedDy = snap(dragY.value, props.basePx);
          root.value.style.transform = `translate(${snappedDx}px, ${snappedDy}px)`;
          liveSize.value = {
            w: Math.round(w / props.basePx),
            h: Math.round(h / props.basePx),
          };
        },
        end() {
          liveSize.value = null;
          commitResize();
        },
      },
    });
}

function commitDrag(): void {
  if (!root.value) return;
  const baseX = props.widget.x * props.basePx;
  const baseY = props.widget.y * props.basePx;
  const snappedX = snap(baseX + dragX.value, props.basePx);
  const snappedY = snap(baseY + dragY.value, props.basePx);
  const desired: Rect = {
    x: snappedX / props.basePx,
    y: snappedY / props.basePx,
    w: props.widget.w,
    h: props.widget.h,
  };
  finalizeRect(desired);
}

function commitResize(): void {
  if (!root.value) return;
  const baseX = props.widget.x * props.basePx;
  const baseY = props.widget.y * props.basePx;
  // offsetWidth / offsetHeight are unscaled CSS box dimensions.
  const w = Math.max(props.basePx * 2, root.value.offsetWidth);
  const h = Math.max(props.basePx * 2, root.value.offsetHeight);
  const snappedX = snap(baseX + dragX.value, props.basePx);
  const snappedY = snap(baseY + dragY.value, props.basePx);
  const snappedW = Math.max(props.basePx * 2, snap(w, props.basePx));
  const snappedH = Math.max(props.basePx * 2, snap(h, props.basePx));
  const desired: Rect = {
    x: snappedX / props.basePx,
    y: snappedY / props.basePx,
    w: snappedW / props.basePx,
    h: snappedH / props.basePx,
  };
  finalizeRect(desired);
}

function finalizeRect(desired: Rect): void {
  const clamped = clampToCanvas(desired, DESIGN_GRID_WIDTH, DESIGN_GRID_HEIGHT);
  let next = clamped;
  if (hasCollision(clamped, props.others)) {
    next = {
      x: props.widget.x,
      y: props.widget.y,
      w: props.widget.w,
      h: props.widget.h,
    };
  }
  dragX.value = 0;
  dragY.value = 0;
  if (root.value) {
    root.value.style.transform = '';
    root.value.style.width = '';
    root.value.style.height = '';
  }
  if (
    next.x === props.widget.x &&
    next.y === props.widget.y &&
    next.w === props.widget.w &&
    next.h === props.widget.h
  ) {
    return;
  }
  emit('update', props.widget.id, next, { commit: true });
}

onMounted(() => {
  setupInteract();
});

onBeforeUnmount(() => {
  if (suppressSelectClickTimer !== null) {
    clearTimeout(suppressSelectClickTimer);
    suppressSelectClickTimer = null;
  }
  if (interactable) {
    interactable.unset();
    interactable = null;
  }
});

watch(() => [props.mode, props.scale, props.basePx], () => setupInteract());

function onClick(e: MouseEvent): void {
  if (props.mode !== 'edit') return;
  if (suppressNextSelectClickAfterGroupDrag) {
    suppressNextSelectClickAfterGroupDrag = false;
    if (suppressSelectClickTimer !== null) {
      clearTimeout(suppressSelectClickTimer);
      suppressSelectClickTimer = null;
    }
    return;
  }
  emit('select', props.widget.id, { ctrl: e.ctrlKey, shift: e.shiftKey, meta: e.metaKey });
}

function onDblClick(): void {
  if (props.mode !== 'edit') return;
  emit('edit', props.widget.id);
}
</script>

<template>
  <div
    ref="root"
    :class="[
      'widget-frame',
      'absolute',
      { 'cursor-move': mode === 'edit', 'wf-selected': selected },
    ]"
    :style="{
      left: `${widget.x * basePx}px`,
      top: `${widget.y * basePx}px`,
      width: `${widget.w * basePx}px`,
      height: `${widget.h * basePx}px`,
      zIndex: selected ? Math.max(20, widget.z_index + 10) : widget.z_index,
      transform: 'translate(var(--wf-dx, 0px), var(--wf-dy, 0px))',
      '--wf-inv-scale': String(invScale),
      ...chromeStyle,
    }"
    :data-widget-id="widget.id"
    @click="onClick"
    @dblclick.stop="onDblClick"
  >
    <div
      class="relative z-10 h-full min-h-0 min-w-0 overflow-hidden rounded-[inherit]"
      :class="mode === 'edit' ? 'pointer-events-none' : ''"
    >
      <slot />
    </div>

    <!-- Counter-scaled floating studio action pill (stays crisp at any zoom level) -->
    <div
      v-if="mode === 'edit' && selected"
      class="pointer-events-auto absolute right-0 z-30 flex items-center gap-1 whitespace-nowrap rounded-lg border border-white/15 bg-slate-900/95 px-1.5 py-1 shadow-xl backdrop-blur-md"
      :style="{
        bottom: `calc(100% + ${Math.round(8 * invScale)}px)`,
        transform: `scale(${invScale})`,
        transformOrigin: 'bottom right',
      }"
    >
      <span class="astro-mono-num mr-1 px-1 text-[10px] text-slate-400">
        {{ liveSize ? `${liveSize.w}×${liveSize.h}` : `${widget.w}×${widget.h}` }}
      </span>
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium text-slate-100 transition hover:bg-sky-500/20 hover:text-sky-300"
        :title="t('widget.edit')"
        @click.stop="emit('edit', widget.id)"
      >
        <Icon
          icon="mdi:pencil-outline"
          width="13"
          height="13"
        />
        <span>{{ t('widget.edit') }}</span>
      </button>
      <button
        type="button"
        class="inline-flex items-center justify-center rounded-md p-1 text-slate-300 transition hover:bg-white/10 hover:text-white"
        :title="t('admin.duplicate')"
        @click.stop="emit('duplicate', widget.id)"
      >
        <Icon
          icon="mdi:content-copy"
          width="13"
          height="13"
        />
      </button>
      <button
        type="button"
        class="inline-flex items-center justify-center rounded-md p-1 text-rose-300 transition hover:bg-rose-500/25 hover:text-rose-200"
        :title="t('widget.delete')"
        @click.stop="emit('delete', widget.id)"
      >
        <Icon
          icon="mdi:trash-can-outline"
          width="13"
          height="13"
        />
      </button>
    </div>

    <!-- Subtle corner resize handles when selected -->
    <template v-if="mode === 'edit' && selected">
      <span class="wf-handle wf-handle--tl" />
      <span class="wf-handle wf-handle--tr" />
      <span class="wf-handle wf-handle--bl" />
      <span class="wf-handle wf-handle--br" />
    </template>
  </div>
</template>

<style scoped>
.widget-frame {
  position: absolute;
  isolation: isolate;
  transition: box-shadow 180ms ease;
  box-shadow:
    var(--elev-1),
    var(--astro-glass-glow);
  will-change: transform;
  border-radius: var(--radius-md);
}

.widget-frame::before {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  z-index: 1;
  border-top: 1px solid var(--astro-glass-highlight);
}

.widget-frame.wf-selected {
  box-shadow:
    0 0 0 calc(2px * var(--wf-inv-scale, 1)) var(--astro-accent),
    0 12px 32px -12px rgba(0, 0, 0, 0.65);
}

.wf-handle {
  position: absolute;
  z-index: 25;
  width: calc(8px * var(--wf-inv-scale, 1));
  height: calc(8px * var(--wf-inv-scale, 1));
  border-radius: 9999px;
  background: var(--astro-accent);
  border: calc(1.5px * var(--wf-inv-scale, 1)) solid #0b1120;
  pointer-events: none;
}

.wf-handle--tl {
  top: 0;
  left: 0;
  transform: translate(-50%, -50%);
}

.wf-handle--tr {
  top: 0;
  right: 0;
  transform: translate(50%, -50%);
}

.wf-handle--bl {
  bottom: 0;
  left: 0;
  transform: translate(-50%, 50%);
}

.wf-handle--br {
  bottom: 0;
  right: 0;
  transform: translate(50%, 50%);
}
</style>

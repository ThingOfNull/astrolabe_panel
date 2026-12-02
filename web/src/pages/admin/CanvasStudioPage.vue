<script setup lang="ts">
/**
 * CanvasStudioPage: full-featured WYSIWYG visual layout editor.
 * Upgrades over legacy SettingsPage:
 * - Auto-fit zoom via ResizeObserver (entire 192×108 canvas fits cleanly on any screen)
 * - Undo / Redo history stack (Ctrl+Z / Ctrl+Shift+Z)
 * - Multi-select alignment & distribution tools
 * - Categorized searchable Palette with drag OR click-to-add
 * - Layers browser + Precision Inspector (X/Y/W/H/Z-index)
 * - Supports ALL 18 widget types cleanly!
 */
import { Icon } from '@iconify/vue';
import {
  NButton,
  NButtonGroup,
  NDivider,
  NInput,
  NInputNumber,
  NPopover,
  NSlider,
  NSwitch,
  NTabPane,
  NTabs,
  NTag,
  NTooltip,
  useMessage,
} from 'naive-ui';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Shape } from '@/api/types';
import Canvas from '@/canvas/Canvas.vue';
import { clampToCanvas, findFreeSpot } from '@/canvas/geometry';
import type { Rect, Widget } from '@/canvas/types';
import { DESIGN_GRID_HEIGHT, DESIGN_GRID_WIDTH } from '@/canvas/types';
import { useCanvasSelection } from '@/composables/useCanvasSelection';
import { useClipboard } from '@/composables/useClipboard';
import { useShortcuts } from '@/composables/useShortcuts';
import { formatRpcError } from '@/lib/rpcError';
import WidgetEditModal from '@/pages/settings/WidgetEditModal.vue';
import WidgetPalette from '@/pages/settings/WidgetPalette.vue';
import { useBoardStore } from '@/stores/board';
import { useDataSourceStore } from '@/stores/datasources';
import { useWidgetStore } from '@/stores/widgets';
import WidgetIcon from '@/widgets/WidgetIcon.vue';
import WidgetRenderer from '@/widgets/WidgetRenderer.vue';
import { defaultConfigForWidget, defaultIconForWidget } from '@/widgets/defaults';
import type { PaletteEntry, PaletteType } from '@/widgets/registry';
import { ACCEPTED_SHAPES } from '@/widgets/types';

const { t } = useI18n();
const message = useMessage();
const boardStore = useBoardStore();
const widgetStore = useWidgetStore();
const dsStore = useDataSourceStore();

const stageRef = ref<HTMLDivElement | null>(null);
const autoFit = ref(true);
const scale = ref(0.58);
const showGrid = ref(true);
const rightTab = ref<'palette' | 'layers' | 'inspector'>('palette');
const layerSearch = ref('');
const submitting = ref(false);
const editModalOpen = ref(false);
const editTarget = ref<Widget | null>(null);

const basePx = computed(() => boardStore.board?.grid_base_unit ?? 10);
const canvasWidthPx = computed(() => DESIGN_GRID_WIDTH * basePx.value);
const canvasHeightPx = computed(() => DESIGN_GRID_HEIGHT * basePx.value);

// Selection & clipboard
const selection = useCanvasSelection(() => widgetStore.widgets.map((w) => w.id));
const selectedIds = selection.selectedIds;
const lastAnchorId = selection.lastAnchorId;
const clip = useClipboard();

const selectedWidgets = computed(() => {
  const set = new Set(selectedIds.value);
  return widgetStore.widgets.filter((w) => set.has(w.id));
});

const singleSelected = computed<Widget | null>(() =>
  selectedWidgets.value.length === 1 ? selectedWidgets.value[0] : null,
);

// ---- Undo / Redo for geometry moves ----
interface GeometrySnapshot {
  before: { id: number; rect: Rect }[];
  after: { id: number; rect: Rect }[];
}
const undoStack = ref<GeometrySnapshot[]>([]);
const redoStack = ref<GeometrySnapshot[]>([]);

function recordGeometryMove(
  before: { id: number; rect: Rect }[],
  after: { id: number; rect: Rect }[],
): void {
  undoStack.value.push({ before, after });
  if (undoStack.value.length > 40) undoStack.value.shift();
  redoStack.value = [];
}

async function undo(): Promise<void> {
  const snap = undoStack.value.pop();
  if (!snap) return;
  try {
    await widgetStore.moveMany(snap.before);
    redoStack.value.push(snap);
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function redo(): Promise<void> {
  const snap = redoStack.value.pop();
  if (!snap) return;
  try {
    await widgetStore.moveMany(snap.after);
    undoStack.value.push(snap);
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

// ---- Auto-fit zoom calculation ----
let stageRO: ResizeObserver | null = null;

function computeFitScale(): void {
  if (!stageRef.value) return;
  const padX = 56;
  const padY = 56;
  const availW = Math.max(240, stageRef.value.clientWidth - padX);
  const availH = Math.max(200, stageRef.value.clientHeight - padY);
  const fit = Math.min(availW / canvasWidthPx.value, availH / canvasHeightPx.value, 1);
  scale.value = Math.max(0.3, Math.round(fit * 100) / 100);
}

function setManualScale(val: number): void {
  autoFit.value = false;
  scale.value = val;
}

function enableFit(): void {
  autoFit.value = true;
  computeFitScale();
}

onMounted(() => {
  if (stageRef.value) {
    computeFitScale();
    stageRO = new ResizeObserver(() => {
      if (autoFit.value) computeFitScale();
    });
    stageRO.observe(stageRef.value);
  }
});

onBeforeUnmount(() => {
  stageRO?.disconnect();
  stageRO = null;
});

// ---- Keyboard shortcuts ----
useShortcuts(() => ({
  escape: (e) => {
    if (editModalOpen.value) return;
    if (selectedIds.value.length > 0) {
      selection.clear();
      e.preventDefault();
    }
  },
  delete: (e) => {
    if (editModalOpen.value) return;
    if (selectedIds.value.length > 0) {
      e.preventDefault();
      void deleteSelected();
    }
  },
  'mod+c': (e) => {
    if (editModalOpen.value) return;
    if (selectedIds.value.length > 0) {
      e.preventDefault();
      clip.copy(selectedWidgets.value);
      message.info(`${t('settings.clipboard')}: ${selectedWidgets.value.length}`);
    }
  },
  'mod+v': (e) => {
    if (editModalOpen.value) return;
    if (clip.items.value.length > 0) {
      e.preventDefault();
      void pasteClipboard();
    }
  },
  'mod+a': (e) => {
    if (editModalOpen.value) return;
    if (widgetStore.widgets.length > 0) {
      e.preventDefault();
      selection.selectAll();
    }
  },
  'mod+z': (e) => {
    if (editModalOpen.value) return;
    e.preventDefault();
    void undo();
  },
  'mod+shift+z': (e) => {
    if (editModalOpen.value) return;
    e.preventDefault();
    void redo();
  },
  'mod+y': (e) => {
    if (editModalOpen.value) return;
    e.preventDefault();
    void redo();
  },
}));

// ---- Widget CRUD & Canvas ops ----
async function onWidgetUpdate(id: number, rect: Rect): Promise<void> {
  const existing = widgetStore.widgets.find((w) => w.id === id);
  const before = existing
    ? [{ id, rect: { x: existing.x, y: existing.y, w: existing.w, h: existing.h } }]
    : [];
  try {
    await widgetStore.move(id, rect);
    if (before.length > 0) {
      recordGeometryMove(before, [{ id, rect }]);
    }
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function onWidgetsUpdateMany(updates: { id: number; rect: Rect }[]): Promise<void> {
  if (updates.length === 0) return;
  const before = updates
    .map((u) => {
      const cur = widgetStore.widgets.find((w) => w.id === u.id);
      return cur ? { id: cur.id, rect: { x: cur.x, y: cur.y, w: cur.w, h: cur.h } } : null;
    })
    .filter((x): x is { id: number; rect: Rect } => x !== null);
  try {
    await widgetStore.moveMany(updates);
    if (before.length === updates.length) {
      recordGeometryMove(before, updates);
    }
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

// ---- Multi-select alignment & distribution ----
async function alignSelected(
  mode: 'left' | 'centerX' | 'right' | 'top' | 'centerY' | 'bottom' | 'distH' | 'distV',
): Promise<void> {
  const items = selectedWidgets.value;
  if (items.length < 2) return;
  let updates: { id: number; rect: Rect }[] = [];

  if (mode === 'left') {
    const minX = Math.min(...items.map((w) => w.x));
    updates = items.map((w) => ({ id: w.id, rect: { x: minX, y: w.y, w: w.w, h: w.h } }));
  } else if (mode === 'right') {
    const maxR = Math.max(...items.map((w) => w.x + w.w));
    updates = items.map((w) => ({ id: w.id, rect: { x: maxR - w.w, y: w.y, w: w.w, h: w.h } }));
  } else if (mode === 'centerX') {
    const minX = Math.min(...items.map((w) => w.x));
    const maxR = Math.max(...items.map((w) => w.x + w.w));
    const mid = (minX + maxR) / 2;
    updates = items.map((w) => ({
      id: w.id,
      rect: { x: Math.round(mid - w.w / 2), y: w.y, w: w.w, h: w.h },
    }));
  } else if (mode === 'top') {
    const minY = Math.min(...items.map((w) => w.y));
    updates = items.map((w) => ({ id: w.id, rect: { x: w.x, y: minY, w: w.w, h: w.h } }));
  } else if (mode === 'bottom') {
    const maxB = Math.max(...items.map((w) => w.y + w.h));
    updates = items.map((w) => ({ id: w.id, rect: { x: w.x, y: maxB - w.h, w: w.w, h: w.h } }));
  } else if (mode === 'centerY') {
    const minY = Math.min(...items.map((w) => w.y));
    const maxB = Math.max(...items.map((w) => w.y + w.h));
    const mid = (minY + maxB) / 2;
    updates = items.map((w) => ({
      id: w.id,
      rect: { x: w.x, y: Math.round(mid - w.h / 2), w: w.w, h: w.h },
    }));
  } else if (mode === 'distH' && items.length >= 3) {
    const sorted = [...items].sort((a, b) => a.x - b.x);
    const left = sorted[0].x;
    const right = sorted[sorted.length - 1].x + sorted[sorted.length - 1].w;
    const totalW = sorted.reduce((s, w) => s + w.w, 0);
    const gap = (right - left - totalW) / (sorted.length - 1);
    let cursor = left;
    updates = sorted.map((w) => {
      const r = { x: Math.round(cursor), y: w.y, w: w.w, h: w.h };
      cursor += w.w + gap;
      return { id: w.id, rect: r };
    });
  } else if (mode === 'distV' && items.length >= 3) {
    const sorted = [...items].sort((a, b) => a.y - b.y);
    const top = sorted[0].y;
    const bottom = sorted[sorted.length - 1].y + sorted[sorted.length - 1].h;
    const totalH = sorted.reduce((s, w) => s + w.h, 0);
    const gap = (bottom - top - totalH) / (sorted.length - 1);
    let cursor = top;
    updates = sorted.map((w) => {
      const r = { x: w.x, y: Math.round(cursor), w: w.w, h: w.h };
      cursor += w.h + gap;
      return { id: w.id, rect: r };
    });
  }

  if (updates.length > 0) {
    await onWidgetsUpdateMany(updates);
  }
}

async function createWidgetAt(rawType: string, rect: Rect): Promise<void> {
  submitting.value = true;
  try {
    const type = rawType as PaletteType;
    const expectedShape = ACCEPTED_SHAPES[type]?.[0];

    if (!expectedShape) {
      const created = await widgetStore.create({
        type,
        ...rect,
        icon_type: 'ICONIFY',
        icon_value: defaultIconForWidget(type),
        config: defaultConfigForWidget(type),
      } as Partial<Widget>);
      selectedIds.value = [created.id];
      lastAnchorId.value = created.id;
      return;
    }

    if (dsStore.items.length === 0) await dsStore.fetchAll();
    if (dsStore.items.length === 0) {
      message.warning(t('settings.datasourceRequired'));
      return;
    }
    let chosenDsId: number | null = null;
    let chosenLeafPath: string | null = null;
    for (const ds of dsStore.items) {
      try {
        const tree = await dsStore.discover(ds.id);
        const leaf = findFirstShape(tree.roots, expectedShape);
        if (leaf) {
          chosenDsId = ds.id;
          chosenLeafPath = leaf.path;
          break;
        }
      } catch {
        // skip failing datasource
      }
    }
    if (!chosenDsId || !chosenLeafPath) {
      message.warning(t('settings.shapeUnavailable', { expectedShape }));
      return;
    }

    const created = await widgetStore.create({
      type,
      ...rect,
      icon_type: 'ICONIFY',
      icon_value: defaultIconForWidget(type),
      data_source_id: chosenDsId,
      metric_query: {
        path: chosenLeafPath,
        shape: expectedShape,
        ...(expectedShape === 'TimeSeries' ? { window_sec: 1800 } : {}),
      },
      config: defaultConfigForWidget(type),
    } as Partial<Widget>);
    selectedIds.value = [created.id];
    lastAnchorId.value = created.id;
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    submitting.value = false;
  }
}

function findFirstShape(
  nodes: { leaf: boolean; shapes: string[]; path: string; children?: unknown[] }[],
  shape: Shape,
): { path: string } | null {
  for (const n of nodes) {
    if (n.leaf && n.shapes.includes(shape)) return { path: n.path };
    const r = findFirstShape((n.children ?? []) as typeof nodes, shape);
    if (r) return r;
  }
  return null;
}

function onQuickAddFromPalette(entry: PaletteEntry): void {
  const obstacles = widgetStore.widgets.map((w) => ({ x: w.x, y: w.y, w: w.w, h: w.h }));
  const free = findFreeSpot({ x: 8, y: 8, w: entry.defaultW, h: entry.defaultH }, obstacles);
  void createWidgetAt(entry.type, free);
}

async function onDuplicate(id: number): Promise<void> {
  const src = widgetStore.widgets.find((w) => w.id === id);
  if (!src) return;
  const obstacles = widgetStore.widgets.map((w) => ({ x: w.x, y: w.y, w: w.w, h: w.h }));
  const desired = clampToCanvas(
    { x: src.x + 4, y: src.y + 4, w: src.w, h: src.h },
    DESIGN_GRID_WIDTH,
    DESIGN_GRID_HEIGHT,
  );
  const free = findFreeSpot(desired, obstacles);
  try {
    const created = await widgetStore.create({
      type: src.type,
      ...free,
      z_index: src.z_index,
      icon_type: src.icon_type,
      icon_value: src.icon_value,
      data_source_id: src.data_source_id,
      metric_query: src.metric_query as unknown,
      config: src.config as unknown,
    } as Partial<Widget>);
    selectedIds.value = [created.id];
    lastAnchorId.value = created.id;
    message.success(t('admin.duplicate'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function pasteClipboard(): Promise<void> {
  if (clip.items.value.length === 0) return;
  submitting.value = true;
  const obstacles: Rect[] = widgetStore.widgets.map((w) => ({
    x: w.x,
    y: w.y,
    w: w.w,
    h: w.h,
  }));
  const newIds: number[] = [];
  try {
    for (const snap of clip.items.value) {
      const desired = clampToCanvas(
        { x: snap.x + 2, y: snap.y + 2, w: snap.w, h: snap.h },
        DESIGN_GRID_WIDTH,
        DESIGN_GRID_HEIGHT,
      );
      const free = findFreeSpot(desired, obstacles);
      const created = await widgetStore.create({
        type: snap.type,
        ...free,
        z_index: snap.z_index,
        icon_type: snap.icon_type,
        icon_value: snap.icon_value,
        data_source_id: snap.data_source_id,
        metric_query: snap.metric_query as unknown,
        config: snap.config as unknown,
      } as Partial<Widget>);
      newIds.push(created.id);
      obstacles.push(free);
    }
    selectedIds.value = newIds;
    lastAnchorId.value = newIds[newIds.length - 1] ?? null;
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    submitting.value = false;
  }
}

async function onWidgetDelete(id: number): Promise<void> {
  try {
    await widgetStore.remove(id);
    selectedIds.value = selectedIds.value.filter((x) => x !== id);
    if (lastAnchorId.value === id) lastAnchorId.value = null;
    message.success(t('admin.deleteSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function deleteSelected(): Promise<void> {
  if (selectedIds.value.length === 0) return;
  try {
    await widgetStore.batchRemove([...selectedIds.value]);
    selection.clear();
    message.success(t('admin.deleteSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

function onWidgetEditClick(id: number): void {
  const w = widgetStore.widgets.find((it) => it.id === id);
  if (!w) return;
  editTarget.value = w;
  editModalOpen.value = true;
}

async function onModalSubmit({ id, patch }: { id: number; patch: Partial<Widget> }): Promise<void> {
  try {
    await widgetStore.update(id, patch);
    editModalOpen.value = false;
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

// Inspector precision coordinate update
async function updateSingleGeom(patch: Partial<Rect> & { z_index?: number }): Promise<void> {
  const w = singleSelected.value;
  if (!w) return;
  try {
    await widgetStore.update(w.id, {
      x: patch.x ?? w.x,
      y: patch.y ?? w.y,
      w: patch.w ?? w.w,
      h: patch.h ?? w.h,
      z_index: patch.z_index ?? w.z_index,
    });
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

function widgetLabel(w: Widget): string {
  const cfg = (w.config ?? {}) as Record<string, unknown>;
  const title = typeof cfg.title === 'string' ? cfg.title.trim() : '';
  if (title) return title;
  if (w.type === 'weather' && typeof cfg.city_label === 'string' && cfg.city_label) {
    return cfg.city_label;
  }
  return t(`widget.palette.${w.type}.label`, w.type);
}

const filteredLayers = computed(() => {
  const q = layerSearch.value.trim().toLowerCase();
  const list = [...widgetStore.widgets].sort((a, b) => a.y - b.y || a.x - b.x);
  if (!q) return list;
  return list.filter(
    (w) =>
      widgetLabel(w).toLowerCase().includes(q) ||
      w.type.toLowerCase().includes(q) ||
      String(w.id).includes(q),
  );
});

const stageBackdropStyle = computed(() => {
  const b = boardStore.board;
  if (b?.theme === 'custom_image' && b.wallpaper) {
    const wp = b.wallpaper.startsWith('/') || b.wallpaper.startsWith('http') ? b.wallpaper : `/${b.wallpaper}`;
    return {
      backgroundImage: `linear-gradient(rgba(5,10,20,0.42), rgba(5,10,20,0.48)), url(${JSON.stringify(wp)})`,
      backgroundSize: 'cover',
      backgroundPosition: 'center',
    };
  }
  return {
    background: 'var(--astro-bg-base)',
  };
});
</script>

<template>
  <div class="flex h-full w-full overflow-hidden">
    <!-- Left Main Canvas Workspace -->
    <div class="flex min-w-0 flex-1 flex-col overflow-hidden">
      <!-- Studio Top Toolbar -->
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-sider)] px-4 py-2">
        <div class="flex items-center gap-2">
          <NButtonGroup size="small">
            <NTooltip trigger="hover">
              <template #trigger>
                <NButton
                  :disabled="undoStack.length === 0"
                  @click="undo"
                >
                  <template #icon>
                    <Icon
                      icon="mdi:undo"
                      width="16"
                      height="16"
                    />
                  </template>
                </NButton>
              </template>
              {{ t('admin.canvas.undo') }}
            </NTooltip>
            <NTooltip trigger="hover">
              <template #trigger>
                <NButton
                  :disabled="redoStack.length === 0"
                  @click="redo"
                >
                  <template #icon>
                    <Icon
                      icon="mdi:redo"
                      width="16"
                      height="16"
                    />
                  </template>
                </NButton>
              </template>
              {{ t('admin.canvas.redo') }}
            </NTooltip>
          </NButtonGroup>

          <NDivider vertical />

          <!-- Zoom Controls -->
          <NButton
            size="small"
            :type="autoFit ? 'primary' : 'default'"
            :secondary="autoFit"
            @click="enableFit"
          >
            {{ t('admin.canvas.fit') }}
          </NButton>
          <div class="flex w-28 items-center">
            <NSlider
              :value="Math.round(scale * 100)"
              :min="35"
              :max="100"
              :step="5"
              :tooltip="false"
              @update:value="(v) => setManualScale(v / 100)"
            />
          </div>
          <span class="astro-mono-num w-10 text-xs text-[color:var(--astro-text-secondary)]">
            {{ Math.round(scale * 100) }}%
          </span>

          <NDivider vertical />

          <div class="flex items-center gap-1.5 text-xs text-[color:var(--astro-text-secondary)]">
            <span>{{ t('admin.canvas.grid') }}</span>
            <NSwitch
              v-model:value="showGrid"
              size="small"
            />
          </div>
        </div>

        <!-- Contextual alignment & selection bar -->
        <div class="flex items-center gap-2">
          <template v-if="selectedIds.length >= 2">
            <NButtonGroup size="tiny">
              <NButton
                :title="t('admin.canvas.alignLeft')"
                @click="alignSelected('left')"
              >
                <Icon
                  icon="mdi:align-horizontal-left"
                  width="15"
                  height="15"
                />
              </NButton>
              <NButton
                :title="t('admin.canvas.alignCenterX')"
                @click="alignSelected('centerX')"
              >
                <Icon
                  icon="mdi:align-horizontal-center"
                  width="15"
                  height="15"
                />
              </NButton>
              <NButton
                :title="t('admin.canvas.alignRight')"
                @click="alignSelected('right')"
              >
                <Icon
                  icon="mdi:align-horizontal-right"
                  width="15"
                  height="15"
                />
              </NButton>
              <NButton
                :title="t('admin.canvas.alignTop')"
                @click="alignSelected('top')"
              >
                <Icon
                  icon="mdi:align-vertical-top"
                  width="15"
                  height="15"
                />
              </NButton>
              <NButton
                :title="t('admin.canvas.alignCenterY')"
                @click="alignSelected('centerY')"
              >
                <Icon
                  icon="mdi:align-vertical-center"
                  width="15"
                  height="15"
                />
              </NButton>
              <NButton
                :title="t('admin.canvas.alignBottom')"
                @click="alignSelected('bottom')"
              >
                <Icon
                  icon="mdi:align-vertical-bottom"
                  width="15"
                  height="15"
                />
              </NButton>
              <NButton
                v-if="selectedIds.length >= 3"
                :title="t('admin.canvas.distributeH')"
                @click="alignSelected('distH')"
              >
                <Icon
                  icon="mdi:distribute-horizontal-center"
                  width="15"
                  height="15"
                />
              </NButton>
              <NButton
                v-if="selectedIds.length >= 3"
                :title="t('admin.canvas.distributeV')"
                @click="alignSelected('distV')"
              >
                <Icon
                  icon="mdi:distribute-vertical-center"
                  width="15"
                  height="15"
                />
              </NButton>
            </NButtonGroup>
          </template>

          <NTag
            v-if="selectedIds.length > 0"
            size="small"
            type="info"
            round
            :bordered="false"
          >
            {{ t('settings.selected') }} {{ selectedIds.length }}
          </NTag>

          <NButton
            v-if="singleSelected"
            size="tiny"
            type="primary"
            secondary
            @click="onWidgetEditClick(singleSelected.id)"
          >
            <template #icon>
              <Icon
                icon="mdi:pencil-outline"
                width="14"
                height="14"
              />
            </template>
            {{ t('widget.edit') }}
          </NButton>

          <NButton
            v-if="singleSelected"
            size="tiny"
            secondary
            @click="onDuplicate(singleSelected.id)"
          >
            <template #icon>
              <Icon
                icon="mdi:content-copy"
                width="14"
                height="14"
              />
            </template>
            {{ t('admin.duplicate') }}
          </NButton>

          <NButton
            v-if="selectedIds.length > 0"
            size="tiny"
            type="error"
            secondary
            @click="deleteSelected"
          >
            <template #icon>
              <Icon
                icon="mdi:trash-can-outline"
                width="14"
                height="14"
              />
            </template>
            {{ t('widget.delete') }}
          </NButton>

          <NPopover
            trigger="click"
            placement="bottom-end"
          >
            <template #trigger>
              <NButton
                size="small"
                quaternary
                circle
              >
                <template #icon>
                  <Icon
                    icon="mdi:keyboard-outline"
                    width="17"
                    height="17"
                  />
                </template>
              </NButton>
            </template>
            <div class="max-w-xs text-xs leading-relaxed text-[color:var(--astro-text-secondary)]">
              {{ t('settings.shortcuts') }}
            </div>
          </NPopover>
        </div>
      </div>

      <!-- Canvas Stage -->
      <div
        ref="stageRef"
        class="relative flex flex-1 items-center justify-center overflow-auto bg-[color:var(--astro-admin-bg)] p-6 select-none"
      >
        <div
          class="relative shrink-0 overflow-visible rounded-2xl border border-sky-400/40 shadow-2xl"
          :style="{
            width: `${canvasWidthPx * scale}px`,
            height: `${canvasHeightPx * scale}px`,
            ...stageBackdropStyle,
          }"
        >
          <Canvas
            mode="edit"
            :widgets="widgetStore.widgets"
            :base-px="basePx"
            :scale="scale"
            :show-grid="showGrid"
            :selected-ids="selectedIds"
            @select="(id, mods) => selection.select(id, mods)"
            @marquee="(ids, mods) => selection.setFromMarquee(ids, mods)"
            @update="onWidgetUpdate"
            @update-many="onWidgetsUpdateMany"
            @edit="onWidgetEditClick"
            @duplicate="onDuplicate"
            @delete="onWidgetDelete"
            @drop="({ type, rect }) => createWidgetAt(type, rect)"
          >
            <template #widget="{ widget }">
              <WidgetRenderer
                :widget="widget"
                :interactive="false"
              />
            </template>
          </Canvas>
        </div>
      </div>
    </div>

    <!-- Right Studio Drawer: Palette / Layers / Inspector -->
    <aside class="flex w-[320px] shrink-0 flex-col border-l border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-sider)]">
      <div class="border-b border-[color:var(--astro-admin-border)] px-3 pt-2">
        <NTabs
          v-model:value="rightTab"
          type="segment"
          size="small"
        >
          <NTabPane
            name="palette"
            :tab="t('admin.canvas.tabPalette')"
          />
          <NTabPane
            name="layers"
            :tab="`${t('admin.canvas.tabLayers')} (${widgetStore.widgets.length})`"
          />
          <NTabPane
            name="inspector"
            :tab="t('admin.canvas.tabInspector')"
          />
        </NTabs>
      </div>

      <div class="flex-1 overflow-y-auto p-3">
        <!-- Palette tab -->
        <WidgetPalette
          v-if="rightTab === 'palette'"
          @quick-add="onQuickAddFromPalette"
        />

        <!-- Layers tab -->
        <div
          v-else-if="rightTab === 'layers'"
          class="space-y-2"
        >
          <NInput
            v-model:value="layerSearch"
            size="small"
            clearable
            :placeholder="t('admin.canvas.layerSearch')"
          />
          <div class="space-y-1">
            <div
              v-for="w in filteredLayers"
              :key="w.id"
              class="flex cursor-pointer items-center gap-2 rounded-lg border px-2.5 py-2 transition"
              :class="
                selectedIds.includes(w.id)
                  ? 'border-sky-400/60 bg-sky-500/12'
                  : 'border-transparent hover:bg-white/[0.04]'
              "
              @click="selection.select(w.id, { ctrl: $event.ctrlKey, shift: $event.shiftKey, meta: $event.metaKey })"
              @dblclick="onWidgetEditClick(w.id)"
            >
              <WidgetIcon
                :type="w.icon_type || 'ICONIFY'"
                :value="w.icon_value || defaultIconForWidget(w.type)"
                size="18px"
              />
              <div class="min-w-0 flex-1">
                <div class="truncate text-xs font-medium text-[color:var(--astro-text-primary)]">
                  {{ widgetLabel(w) }}
                </div>
                <div class="astro-mono-num text-[10px] text-[color:var(--astro-text-secondary)]">
                  #{{ w.id }} · {{ w.type }} · ({{ w.x }},{{ w.y }}) {{ w.w }}×{{ w.h }}
                </div>
              </div>
              <NButton
                size="tiny"
                quaternary
                circle
                @click.stop="onWidgetEditClick(w.id)"
              >
                <template #icon>
                  <Icon
                    icon="mdi:pencil-outline"
                    width="14"
                    height="14"
                  />
                </template>
              </NButton>
            </div>
          </div>
        </div>

        <!-- Precision Inspector tab -->
        <div
          v-else
          class="space-y-4"
        >
          <div
            v-if="!singleSelected"
            class="rounded-xl border border-dashed border-[color:var(--astro-admin-border)] p-5 text-center text-xs text-[color:var(--astro-text-secondary)]"
          >
            {{ t('admin.canvas.inspectorEmpty') }}
          </div>
          <template v-else>
            <div class="flex items-center gap-3 rounded-xl border border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-card)] p-3">
              <WidgetIcon
                :type="singleSelected.icon_type || 'ICONIFY'"
                :value="singleSelected.icon_value || defaultIconForWidget(singleSelected.type)"
                size="24px"
              />
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-semibold">
                  {{ widgetLabel(singleSelected) }}
                </div>
                <div class="astro-mono-num text-[11px] text-[color:var(--astro-text-secondary)]">
                  #{{ singleSelected.id }} · {{ singleSelected.type }}
                </div>
              </div>
            </div>

            <div class="space-y-2">
              <div class="text-xs font-semibold text-[color:var(--astro-text-secondary)]">
                {{ t('admin.canvas.position') }}
              </div>
              <div class="grid grid-cols-2 gap-2">
                <div>
                  <span class="mb-1 block text-[11px] text-[color:var(--astro-text-secondary)]">X</span>
                  <NInputNumber
                    :value="singleSelected.x"
                    size="small"
                    :min="0"
                    :max="DESIGN_GRID_WIDTH - 1"
                    @update:value="(v) => v != null && updateSingleGeom({ x: v })"
                  />
                </div>
                <div>
                  <span class="mb-1 block text-[11px] text-[color:var(--astro-text-secondary)]">Y</span>
                  <NInputNumber
                    :value="singleSelected.y"
                    size="small"
                    :min="0"
                    :max="DESIGN_GRID_HEIGHT - 1"
                    @update:value="(v) => v != null && updateSingleGeom({ y: v })"
                  />
                </div>
                <div>
                  <span class="mb-1 block text-[11px] text-[color:var(--astro-text-secondary)]">W</span>
                  <NInputNumber
                    :value="singleSelected.w"
                    size="small"
                    :min="2"
                    :max="DESIGN_GRID_WIDTH"
                    @update:value="(v) => v != null && updateSingleGeom({ w: v })"
                  />
                </div>
                <div>
                  <span class="mb-1 block text-[11px] text-[color:var(--astro-text-secondary)]">H</span>
                  <NInputNumber
                    :value="singleSelected.h"
                    size="small"
                    :min="2"
                    :max="DESIGN_GRID_HEIGHT"
                    @update:value="(v) => v != null && updateSingleGeom({ h: v })"
                  />
                </div>
              </div>
              <div class="pt-1">
                <span class="mb-1 block text-[11px] text-[color:var(--astro-text-secondary)]">
                  {{ t('admin.canvas.zIndex') }}
                </span>
                <NInputNumber
                  :value="singleSelected.z_index"
                  size="small"
                  :min="0"
                  :max="100"
                  @update:value="(v) => v != null && updateSingleGeom({ z_index: v })"
                />
              </div>
            </div>

            <div class="flex flex-col gap-2 pt-2">
              <NButton
                type="primary"
                block
                @click="onWidgetEditClick(singleSelected.id)"
              >
                <template #icon>
                  <Icon
                    icon="mdi:pencil-outline"
                    width="16"
                    height="16"
                  />
                </template>
                {{ t('admin.canvas.openEditor') }}
              </NButton>
              <div class="grid grid-cols-2 gap-2">
                <NButton
                  secondary
                  @click="onDuplicate(singleSelected.id)"
                >
                  {{ t('admin.duplicate') }}
                </NButton>
                <NButton
                  type="error"
                  secondary
                  @click="onWidgetDelete(singleSelected.id)"
                >
                  {{ t('widget.delete') }}
                </NButton>
              </div>
            </div>
          </template>
        </div>
      </div>
    </aside>

    <WidgetEditModal
      :widget="editTarget"
      :open="editModalOpen"
      @close="editModalOpen = false"
      @submit="onModalSubmit"
    />
  </div>
</template>

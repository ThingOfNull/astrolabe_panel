<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NButton,
  NCard,
  NDataTable,
  NForm,
  NFormItem,
  NInput,
  NModal,
  NPopconfirm,
  NRadioButton,
  NRadioGroup,
  NSelect,
  NSpace,
  NSwitch,
  NTag,
  NTooltip,
  useDialog,
  useMessage,
  type DataTableColumns,
} from 'naive-ui';
import { computed, h, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import { autoOrganizeApps } from '@/api/admin';
import { clampToCanvas, findFreeSpot } from '@/canvas/geometry';
import { DESIGN_GRID_HEIGHT, DESIGN_GRID_WIDTH, type Widget } from '@/canvas/types';
import { BUILTIN_CATEGORIES, inferAppCategory } from '@/lib/appCatalog';
import { formatRpcError } from '@/lib/rpcError';
import WidgetEditModal from '@/pages/settings/WidgetEditModal.vue';
import { useProbeStore } from '@/stores/probe';
import { useWidgetStore } from '@/stores/widgets';
import WidgetIcon from '@/widgets/WidgetIcon.vue';
import { categoryOfWidget, defaultIconForWidget } from '@/widgets/defaults';
import { defaultLinkConfig, type SmartLinkConfig } from '@/widgets/types';

const { t, locale } = useI18n();
const message = useMessage();
const dialog = useDialog();
const widgetStore = useWidgetStore();
const probeStore = useProbeStore();

const search = ref('');
const typeFilter = ref<'all' | 'link' | 'data' | 'util'>('all');
const statusFilter = ref<'all' | 'ok' | 'down' | 'disabled'>('all');
const checkedRowKeys = ref<number[]>([]);
const probingId = ref<number | null>(null);
const organizing = ref(false);

const editTarget = ref<Widget | null>(null);
const editOpen = ref(false);

const categoryOptions = computed(() =>
  BUILTIN_CATEGORIES.map((c) => ({
    label: locale.value === 'en-US' ? c.labelEn : c.labelZh,
    value: c.id,
  })),
);

// Quick Add Link Modal
const quickAddOpen = ref(false);
const quickForm = ref({
  title: '',
  url: 'http://192.168.10.',
  description: '',
  category: '',
  icon_value: 'mdi:server-network',
  probe_enabled: true,
});
const quickSubmitting = ref(false);

interface RowItem {
  id: number;
  widget: Widget;
  title: string;
  description: string;
  category: string;
  type: string;
  target: string;
  probeEnabled: boolean;
  status: 'ok' | 'down' | 'unknown' | 'disabled' | 'na';
  latencyMs: number;
  duplicateUrl: boolean;
}

const duplicateUrlSet = computed(() => {
  const counts = new Map<string, number>();
  for (const w of widgetStore.widgets) {
    if (w.type !== 'link') continue;
    const url = String(((w.config ?? {}) as Record<string, unknown>).url ?? '')
      .trim()
      .replace(/\/+$/, '');
    if (!url) continue;
    counts.set(url, (counts.get(url) ?? 0) + 1);
  }
  const dups = new Set<string>();
  for (const [k, v] of counts) {
    if (v > 1) dups.add(k);
  }
  return dups;
});

const rows = computed<RowItem[]>(() => {
  return widgetStore.widgets
    .map((w) => {
      const cfg = (w.config ?? {}) as Record<string, unknown>;
      const title =
        (typeof cfg.title === 'string' && cfg.title.trim()) ||
        (w.type === 'weather' && typeof cfg.city_label === 'string' && cfg.city_label) ||
        t(`widget.palette.${w.type}.label`, w.type);

      let target = '';
      if (w.type === 'link') {
        target = String(cfg.url ?? '').trim();
      } else if (w.metric_query && typeof w.metric_query === 'object' && 'path' in w.metric_query) {
        target = String((w.metric_query as { path?: string }).path ?? '');
      } else if (w.type === 'weather') {
        target = `city_id: ${cfg.city_id ?? ''}`;
      } else if (w.type === 'clock') {
        target = String(cfg.variant ?? 'digital');
      }

      const normUrl = target.replace(/\/+$/, '');
      const isLink = w.type === 'link';
      const probeCfg = (cfg.probe ?? {}) as { enabled?: boolean };
      const probeEnabled = isLink && probeCfg.enabled !== false;
      const ps = isLink ? probeStore.itemOf(w.id) : undefined;
      const status: RowItem['status'] = !isLink
        ? 'na'
        : !probeEnabled
          ? 'disabled'
          : (ps?.status ?? 'unknown');

      return {
        id: w.id,
        widget: w,
        title,
        description: String(cfg.description ?? '').trim(),
        category: isLink ? String(cfg.category ?? '').trim() || inferAppCategory(title, target) : '',
        type: w.type,
        target,
        probeEnabled,
        status,
        latencyMs: ps?.latency_ms ?? -1,
        duplicateUrl: isLink && normUrl !== '' && duplicateUrlSet.value.has(normUrl),
      };
    })
    .filter((r) => {
      if (typeFilter.value === 'link' && r.type !== 'link') return false;
      if (typeFilter.value === 'data' && categoryOfWidget(r.type) !== 'data') return false;
      if (typeFilter.value === 'util' && (r.type === 'link' || categoryOfWidget(r.type) === 'data')) {
        return false;
      }
      if (statusFilter.value !== 'all' && r.status !== statusFilter.value) return false;
      const q = search.value.trim().toLowerCase();
      if (!q) return true;
      return (
        r.title.toLowerCase().includes(q) ||
        r.description.toLowerCase().includes(q) ||
        r.category.toLowerCase().includes(q) ||
        r.target.toLowerCase().includes(q) ||
        r.type.toLowerCase().includes(q) ||
        String(r.id).includes(q)
      );
    });
});

async function probeOne(row: RowItem): Promise<void> {
  probingId.value = row.id;
  try {
    const res = await probeStore.checkWidget(row.id);
    if (res.item?.status === 'ok') {
      message.success(
        t('admin.widgets.probeTestOk', { title: row.title, ms: res.item.latency_ms }),
      );
    } else {
      message.warning(
        t('admin.widgets.probeTestFail', {
          title: row.title,
          detail: res.error || (res.status_code ? `HTTP ${res.status_code}` : 'timeout'),
        }),
      );
    }
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    probingId.value = null;
  }
}

async function probeAll(): Promise<void> {
  try {
    const items = await probeStore.checkAll();
    message.success(t('admin.overview.probeAllDone', { n: items.length }));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function onAutoOrganize(): Promise<void> {
  organizing.value = true;
  try {
    const res = await autoOrganizeApps('smart', true);
    await widgetStore.fetchAll();
    message.success(
      t('admin.widgets.autoOrganizeDone', {
        updated: res.updated_count,
        total: res.total_apps,
      }),
    );
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    organizing.value = false;
  }
}

async function duplicateWidget(w: Widget): Promise<void> {
  const obstacles = widgetStore.widgets.map((it) => ({ x: it.x, y: it.y, w: it.w, h: it.h }));
  const free = findFreeSpot(
    clampToCanvas({ x: w.x + 4, y: w.y + 4, w: w.w, h: w.h }, DESIGN_GRID_WIDTH, DESIGN_GRID_HEIGHT),
    obstacles,
  );
  try {
    await widgetStore.create({
      type: w.type,
      ...free,
      z_index: w.z_index,
      icon_type: w.icon_type,
      icon_value: w.icon_value,
      data_source_id: w.data_source_id,
      metric_query: w.metric_query as unknown,
      config: w.config as unknown,
    } as Partial<Widget>);
    message.success(t('admin.duplicate'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function deleteWidget(id: number): Promise<void> {
  try {
    await widgetStore.remove(id);
    checkedRowKeys.value = checkedRowKeys.value.filter((k) => k !== id);
    message.success(t('admin.deleteSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

function confirmBatchDelete(): void {
  const ids = [...checkedRowKeys.value];
  if (ids.length === 0) return;
  dialog.warning({
    title: t('admin.confirmDeleteTitle'),
    content: t('admin.confirmBatchDelete', { n: ids.length }),
    positiveText: t('widget.delete'),
    negativeText: t('widgetEdit.cancel'),
    onPositiveClick: async () => {
      try {
        await widgetStore.batchRemove(ids);
        checkedRowKeys.value = [];
        message.success(t('admin.deleteSuccess'));
      } catch (err) {
        message.error(formatRpcError(err, t));
      }
    },
  });
}

async function batchToggleProbe(enabled: boolean): Promise<void> {
  const ids = new Set(checkedRowKeys.value);
  const targets = widgetStore.widgets.filter((w) => ids.has(w.id) && w.type === 'link');
  if (targets.length === 0) return;
  try {
    for (const w of targets) {
      const cfg = JSON.parse(JSON.stringify(w.config ?? {})) as Partial<SmartLinkConfig>;
      cfg.probe = { ...(cfg.probe ?? { type: 'http', interval_sec: 30, timeout_sec: 4 }), enabled };
      await widgetStore.update(w.id, { config: cfg as unknown as Record<string, unknown> });
    }
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function submitQuickLink(): Promise<void> {
  if (!quickForm.value.title.trim() || !quickForm.value.url.trim()) {
    message.warning(t('widgetEdit.validationEmpty'));
    return;
  }
  quickSubmitting.value = true;
  try {
    const obstacles = widgetStore.widgets.map((w) => ({ x: w.x, y: w.y, w: w.w, h: w.h }));
    const free = findFreeSpot({ x: 15, y: 27, w: 36, h: 9 }, obstacles);
    const cfg = defaultLinkConfig();
    cfg.title = quickForm.value.title.trim();
    cfg.url = quickForm.value.url.trim();
    cfg.description = quickForm.value.description.trim();
    cfg.category = quickForm.value.category.trim() || inferAppCategory(cfg.title, cfg.url);
    cfg.probe = {
      enabled: quickForm.value.probe_enabled,
      type: 'http',
      interval_sec: 30,
      timeout_sec: 4,
    };
    await widgetStore.create({
      type: 'link',
      ...free,
      icon_type: 'ICONIFY',
      icon_value: quickForm.value.icon_value.trim() || 'mdi:server-network',
      config: cfg as unknown as Record<string, unknown>,
    } as Partial<Widget>);
    quickAddOpen.value = false;
    quickForm.value = {
      title: '',
      url: 'http://192.168.10.',
      description: '',
      category: '',
      icon_value: 'mdi:server-network',
      probe_enabled: true,
    };
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    quickSubmitting.value = false;
  }
}

async function onEditSubmit({ id, patch }: { id: number; patch: Partial<Widget> }): Promise<void> {
  try {
    await widgetStore.update(id, patch);
    editOpen.value = false;
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

const columns = computed<DataTableColumns<RowItem>>(() => [
  { type: 'selection', width: 38 },
  {
    title: t('admin.widgets.colName'),
    key: 'title',
    width: 176,
    sorter: (a, b) => a.title.localeCompare(b.title),
    render: (row) =>
      h('div', { class: 'flex items-center gap-2.5 min-w-0' }, [
        h(
          'div',
          {
            class:
              'flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-white/[0.12] border border-white/[0.14]',
          },
          [
            h(WidgetIcon, {
              type: row.widget.icon_type || 'ICONIFY',
              value: row.widget.icon_value || defaultIconForWidget(row.type),
              size: '18px',
            }),
          ],
        ),
        h('div', { class: 'min-w-0' }, [
          h('div', { class: 'truncate font-medium text-sm', title: row.description || row.title }, row.title),
          h(
            'div',
            { class: 'truncate text-[11px] text-[color:var(--astro-text-secondary)]' },
            row.category ? `#${row.id} · ${row.category}` : `#${row.id}`,
          ),
        ]),
      ]),
  },
  {
    title: t('admin.widgets.colType'),
    key: 'type',
    width: 96,
    sorter: (a, b) => a.type.localeCompare(b.type),
    render: (row) =>
      h(
        NTag,
        {
          size: 'small',
          round: true,
          bordered: false,
          type:
            row.type === 'link'
              ? 'info'
              : categoryOfWidget(row.type) === 'data'
                ? 'success'
                : 'default',
        },
        { default: () => t(`widget.palette.${row.type}.label`, row.type) },
      ),
  },
  {
    title: t('admin.widgets.colTarget'),
    key: 'target',
    minWidth: 210,
    render: (row) =>
      h('div', { class: 'flex items-center gap-2 min-w-0' }, [
        row.type === 'link' && row.target
          ? h(
              'a',
              {
                href: row.target,
                target: '_blank',
                rel: 'noopener noreferrer',
                title: row.target,
                class:
                  'astro-mono-num truncate text-xs text-[color:var(--astro-text-secondary)] hover:text-[color:var(--astro-accent)]',
              },
              row.target,
            )
          : h(
              'span',
              {
                title: row.target || undefined,
                class: 'astro-mono-num truncate text-xs text-[color:var(--astro-text-secondary)]',
              },
              row.target || '—',
            ),
        row.duplicateUrl
          ? h(
              NTooltip,
              {},
              {
                trigger: () =>
                  h(
                    NTag,
                    {
                      size: 'tiny',
                      type: 'warning',
                      round: true,
                      bordered: false,
                      class: 'shrink-0',
                    },
                    { default: () => 'Dup' },
                  ),
                default: () => t('admin.widgets.duplicateUrlWarn'),
              },
            )
          : null,
      ]),
  },
  {
    title: t('admin.widgets.colStatus'),
    key: 'status',
    width: 118,
    render: (row) => {
      if (row.status === 'na') {
        return h('span', { class: 'text-xs text-[color:var(--astro-text-secondary)]' }, '—');
      }
      if (row.status === 'disabled') {
        return h(
          NTag,
          { size: 'small', round: true, bordered: false },
          { default: () => t('admin.statusDisabled') },
        );
      }
      if (row.status === 'ok') {
        return h(
          NTag,
          { size: 'small', type: 'success', round: true, bordered: false },
          {
            default: () =>
              row.latencyMs >= 0
                ? `${t('admin.statusOnline')} · ${row.latencyMs}ms`
                : t('admin.statusOnline'),
          },
        );
      }
      if (row.status === 'down') {
        return h(
          NTag,
          { size: 'small', type: 'error', round: true, bordered: false },
          { default: () => t('admin.statusOffline') },
        );
      }
      return h(
        NTag,
        { size: 'small', round: true, bordered: false },
        { default: () => t('admin.statusUnknown') },
      );
    },
  },
  {
    title: t('admin.widgets.colGeometry'),
    key: 'geom',
    width: 132,
    render: (row) =>
      h(
        'span',
        { class: 'astro-mono-num whitespace-nowrap text-xs text-[color:var(--astro-text-secondary)]' },
        `(${row.widget.x},${row.widget.y}) ${row.widget.w}×${row.widget.h}`,
      ),
  },
  {
    title: t('admin.widgets.colActions'),
    key: 'actions',
    width: 128,
    render: (row) =>
      h(NSpace, { size: 4, wrap: false, align: 'center' }, () => [
        row.type === 'link'
          ? h(
              NTooltip,
              { trigger: 'hover' },
              {
                trigger: () =>
                  h(
                    NButton,
                    {
                      size: 'tiny',
                      quaternary: true,
                      circle: true,
                      type: 'info',
                      loading: probingId.value === row.id,
                      'aria-label': t('admin.widgets.testNow'),
                      onClick: () => void probeOne(row),
                    },
                    {
                      icon: () => h(Icon, { icon: 'mdi:radar', width: 15, height: 15 }),
                    },
                  ),
                default: () => t('admin.widgets.testNow'),
              },
            )
          : null,
        h(
          NTooltip,
          { trigger: 'hover' },
          {
            trigger: () =>
              h(
                NButton,
                {
                  size: 'tiny',
                  quaternary: true,
                  circle: true,
                  'aria-label': t('widget.edit'),
                  onClick: () => {
                    editTarget.value = row.widget;
                    editOpen.value = true;
                  },
                },
                {
                  icon: () => h(Icon, { icon: 'mdi:pencil-outline', width: 15, height: 15 }),
                },
              ),
            default: () => t('widget.edit'),
          },
        ),
        h(
          NTooltip,
          { trigger: 'hover' },
          {
            trigger: () =>
              h(
                NButton,
                {
                  size: 'tiny',
                  quaternary: true,
                  circle: true,
                  'aria-label': t('admin.duplicate'),
                  onClick: () => void duplicateWidget(row.widget),
                },
                {
                  icon: () => h(Icon, { icon: 'mdi:content-copy', width: 15, height: 15 }),
                },
              ),
            default: () => t('admin.duplicate'),
          },
        ),
        h(
          NPopconfirm,
          { onPositiveClick: () => void deleteWidget(row.id) },
          {
            trigger: () =>
              h(
                NButton,
                {
                  size: 'tiny',
                  quaternary: true,
                  circle: true,
                  type: 'error',
                  title: t('widget.delete'),
                  'aria-label': t('widget.delete'),
                },
                {
                  icon: () => h(Icon, { icon: 'mdi:trash-can-outline', width: 15, height: 15 }),
                },
              ),
            default: () => t('admin.confirmDeleteTitle'),
          },
        ),
      ]),
  },
]);
</script>

<template>
  <div class="mx-auto max-w-[1440px] space-y-4">
    <NCard size="small">
      <!-- Filter & Batch Toolbar -->
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <NInput
            v-model:value="search"
            size="small"
            clearable
            class="w-64"
            :placeholder="t('admin.widgets.searchPlaceholder')"
          >
            <template #prefix>
              <Icon
                icon="mdi:magnify"
                width="16"
                height="16"
              />
            </template>
          </NInput>

          <NRadioGroup
            v-model:value="typeFilter"
            size="small"
          >
            <NRadioButton value="all">
              {{ t('admin.widgets.filterAll') }}
            </NRadioButton>
            <NRadioButton value="link">
              {{ t('admin.widgets.filterLink') }}
            </NRadioButton>
            <NRadioButton value="data">
              {{ t('admin.widgets.filterData') }}
            </NRadioButton>
            <NRadioButton value="util">
              {{ t('admin.widgets.filterUtil') }}
            </NRadioButton>
          </NRadioGroup>

          <NSelect
            v-model:value="statusFilter"
            size="small"
            class="w-32"
            :options="[
              { label: t('admin.widgets.statusFilterAll'), value: 'all' },
              { label: t('admin.statusOnline'), value: 'ok' },
              { label: t('admin.statusOffline'), value: 'down' },
              { label: t('admin.statusDisabled'), value: 'disabled' },
            ]"
          />
        </div>

        <NSpace size="small">
          <template v-if="checkedRowKeys.length > 0">
            <NButton
              size="small"
              secondary
              @click="batchToggleProbe(true)"
            >
              {{ t('admin.widgets.batchProbeEnable') }}
            </NButton>
            <NButton
              size="small"
              secondary
              @click="batchToggleProbe(false)"
            >
              {{ t('admin.widgets.batchProbeDisable') }}
            </NButton>
            <NButton
              size="small"
              type="error"
              secondary
              @click="confirmBatchDelete"
            >
              {{ t('admin.widgets.batchDelete', { n: checkedRowKeys.length }) }}
            </NButton>
          </template>

          <NButton
            size="small"
            secondary
            :loading="organizing"
            @click="onAutoOrganize"
          >
            <template #icon>
              <Icon
                icon="mdi:auto-fix"
                width="15"
                height="15"
              />
            </template>
            {{ t('admin.widgets.autoOrganize') }}
          </NButton>

          <NButton
            size="small"
            secondary
            type="info"
            :loading="probeStore.checking"
            @click="probeAll"
          >
            <template #icon>
              <Icon
                icon="mdi:radar"
                width="15"
                height="15"
              />
            </template>
            {{ t('admin.overview.probeAll') }}
          </NButton>

          <NButton
            size="small"
            type="primary"
            @click="quickAddOpen = true"
          >
            <template #icon>
              <Icon
                icon="mdi:plus"
                width="16"
                height="16"
              />
            </template>
            {{ t('admin.widgets.quickAddLink') }}
          </NButton>
        </NSpace>
      </div>

      <NDataTable
        v-model:checked-row-keys="checkedRowKeys"
        :columns="columns"
        :data="rows"
        :row-key="(r: RowItem) => r.id"
        :pagination="{ pageSize: 20 }"
        :scroll-x="880"
        :bordered="false"
        size="small"
      />
    </NCard>

    <!-- Quick Add Service Link Modal -->
    <NModal
      v-model:show="quickAddOpen"
      preset="card"
      :title="t('admin.widgets.quickAddLink')"
      style="width: min(480px, 92vw)"
    >
      <NForm
        label-placement="top"
        size="small"
      >
        <NFormItem :label="t('widgetEdit.titleField')">
          <NInput
            v-model:value="quickForm.title"
            placeholder="Portainer / Jellyfin / Router"
          />
        </NFormItem>
        <NFormItem :label="t('widgetEdit.categoryField')">
          <NSelect
            v-model:value="quickForm.category"
            filterable
            tag
            clearable
            :options="categoryOptions"
            :placeholder="t('widgetEdit.categoryPlaceholder')"
          />
        </NFormItem>
        <NFormItem :label="t('widgetEdit.urlField')">
          <NInput
            v-model:value="quickForm.url"
            placeholder="http://192.168.10.101:8096"
          />
        </NFormItem>
        <NFormItem :label="t('widgetEdit.descriptionField')">
          <NInput
            v-model:value="quickForm.description"
            :placeholder="t('widgetEdit.descriptionPlaceholder')"
          />
        </NFormItem>
        <NFormItem :label="t('iconPicker.currentIcon')">
          <div class="flex w-full items-center gap-2">
            <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[color:var(--astro-admin-border)]">
              <WidgetIcon
                type="ICONIFY"
                :value="quickForm.icon_value"
                size="18px"
              />
            </div>
            <NInput
              v-model:value="quickForm.icon_value"
              placeholder="mdi:server-network"
            />
          </div>
        </NFormItem>
        <NFormItem
          :label="t('widgetEdit.probeEnable')"
          label-placement="left"
        >
          <NSwitch v-model:value="quickForm.probe_enabled" />
        </NFormItem>
      </NForm>
      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton @click="quickAddOpen = false">
            {{ t('widgetEdit.cancel') }}
          </NButton>
          <NButton
            type="primary"
            :loading="quickSubmitting"
            @click="submitQuickLink"
          >
            {{ t('widgetEdit.save') }}
          </NButton>
        </div>
      </template>
    </NModal>

    <WidgetEditModal
      :widget="editTarget"
      :open="editOpen"
      @close="editOpen = false"
      @submit="onEditSubmit"
    />
  </div>
</template>

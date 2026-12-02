<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NForm,
  NFormItem,
  NInput,
  NModal,
  NPopconfirm,
  NSelect,
  NSpace,
  NSpin,
  NTag,
  useMessage,
} from 'naive-ui';
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import { getRpc } from '@/api/jsonrpc';
import type { DataPayload, DataSourceView, MetricFetchResponse, MetricNode, Shape } from '@/api/types';
import { findFreeSpot } from '@/canvas/geometry';
import type { Widget } from '@/canvas/types';
import { formatRpcError } from '@/lib/rpcError';
import MetricTreeView from '@/pages/settings/MetricTreeView.vue';
import { useDataSourceStore } from '@/stores/datasources';
import { useWidgetStore } from '@/stores/widgets';
import { defaultConfigForWidget, defaultIconForWidget, defaultSizeForWidget } from '@/widgets/defaults';

const { t } = useI18n();
const message = useMessage();
const dsStore = useDataSourceStore();
const widgetStore = useWidgetStore();

const selectedDsId = ref<number | null>(null);
const treeLoading = ref(false);

// Selected leaf metric preview
const pickedMetric = ref<{ node: MetricNode; shape: Shape } | null>(null);
const previewLoading = ref(false);
const previewPayload = ref<DataPayload | null>(null);
const previewError = ref<string | null>(null);
const chosenWidgetType = ref<string>('gauge');

// Add/Edit DataSource Modal
const modalOpen = ref(false);
const editId = ref<number | null>(null);
const testing = ref(false);
const saving = ref(false);
const testResult = ref<{ ok: boolean; error?: string } | null>(null);
const form = ref({
  name: '',
  type: 'local',
  endpoint: '',
  auth: '',
  extra: '',
});

onMounted(async () => {
  await Promise.all([dsStore.fetchTypes(), dsStore.fetchAll()]);
  if (dsStore.items.length > 0 && selectedDsId.value == null) {
    void selectDatasource(dsStore.items[0].id);
  }
});

const selectedDs = computed(() =>
  dsStore.items.find((d) => d.id === selectedDsId.value) ?? null,
);

const typeOptions = computed(() =>
  (dsStore.types.length > 0 ? dsStore.types : ['local', 'docker', 'netdata']).map((ty) => ({
    label: ty,
    value: ty,
  })),
);

async function selectDatasource(id: number, force = false): Promise<void> {
  selectedDsId.value = id;
  pickedMetric.value = null;
  previewPayload.value = null;
  previewError.value = null;
  treeLoading.value = true;
  try {
    await dsStore.discover(id, force);
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    treeLoading.value = false;
  }
}

function openCreate(preset?: 'local' | 'docker' | 'netdata'): void {
  editId.value = null;
  testResult.value = null;
  if (preset === 'docker') {
    form.value = {
      name: 'Docker Engine',
      type: 'docker',
      endpoint: 'unix:///var/run/docker.sock',
      auth: '',
      extra: '',
    };
  } else if (preset === 'netdata') {
    form.value = {
      name: 'Netdata',
      type: 'netdata',
      endpoint: 'http://192.168.10.101:20489',
      auth: '',
      extra: '',
    };
  } else {
    form.value = {
      name: 'Local Host',
      type: 'local',
      endpoint: '',
      auth: '',
      extra: '',
    };
  }
  modalOpen.value = true;
}

function openEdit(d: DataSourceView): void {
  editId.value = d.id;
  testResult.value = null;
  form.value = {
    name: d.name,
    type: d.type,
    endpoint: d.endpoint ?? '',
    auth: d.auth ? (typeof d.auth === 'string' ? d.auth : JSON.stringify(d.auth, null, 2)) : '',
    extra: d.extra ? (typeof d.extra === 'string' ? d.extra : JSON.stringify(d.extra, null, 2)) : '',
  };
  modalOpen.value = true;
}

function parseOptionalJSON(s: string, fieldLabel: string): { ok: true; value: unknown } | { ok: false; error: string } {
  if (!s.trim()) return { ok: true, value: null };
  try {
    return { ok: true, value: JSON.parse(s) };
  } catch (err) {
    return { ok: false, error: `${fieldLabel} JSON 格式无效: ${err instanceof Error ? err.message : String(err)}` };
  }
}

function buildPayload(): Record<string, unknown> | null {
  const authParsed = parseOptionalJSON(form.value.auth, 'auth');
  if (!authParsed.ok) {
    message.warning(authParsed.error);
    return null;
  }
  const extraParsed = parseOptionalJSON(form.value.extra, 'extra');
  if (!extraParsed.ok) {
    message.warning(extraParsed.error);
    return null;
  }
  return {
    name: form.value.name.trim(),
    type: form.value.type,
    endpoint: form.value.endpoint.trim(),
    auth: authParsed.value,
    extra: extraParsed.value,
  };
}

async function onTestConnect(): Promise<void> {
  const payload = buildPayload();
  if (!payload) return;
  testing.value = true;
  testResult.value = null;
  try {
    if (editId.value) payload.id = editId.value;
    testResult.value = await dsStore.testConnect(payload);
  } catch (err) {
    testResult.value = { ok: false, error: formatRpcError(err, t) };
  } finally {
    testing.value = false;
  }
}

async function onSave(): Promise<void> {
  if (!form.value.name.trim()) {
    message.warning(t('datasource.fieldName'));
    return;
  }
  const payload = buildPayload();
  if (!payload) return;
  saving.value = true;
  try {
    let saved: DataSourceView;
    if (editId.value) {
      saved = await dsStore.update(editId.value, payload as Partial<DataSourceView>);
    } else {
      saved = await dsStore.create(payload as Partial<DataSourceView>);
    }
    modalOpen.value = false;
    message.success(t('admin.saveSuccess'));
    void selectDatasource(saved.id, true);
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    saving.value = false;
  }
}

async function onDelete(d: DataSourceView): Promise<void> {
  try {
    await dsStore.remove(d.id);
    if (selectedDsId.value === d.id) {
      selectedDsId.value = dsStore.items[0]?.id ?? null;
    }
    message.success(t('admin.deleteSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function testSavedDatasource(d: DataSourceView): Promise<void> {
  try {
    const res = await dsStore.testConnect({ id: d.id });
    if (res.ok) {
      message.success(`${d.name}: ${t('datasource.testOk')}`);
      await dsStore.fetchAll();
    } else {
      message.error(t('datasource.testFail', { error: res.error ?? '' }));
    }
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

const widgetChoicesForShape = computed(() => {
  const s = pickedMetric.value?.shape;
  if (s === 'Scalar') {
    return [
      { label: t('widget.palette.gauge.label'), value: 'gauge' },
      { label: t('widget.palette.bignumber.label'), value: 'bignumber' },
      { label: t('widget.palette.progress_ring.label'), value: 'progress_ring' },
      { label: t('widget.palette.liquid.label'), value: 'liquid' },
      { label: t('widget.palette.bullet.label'), value: 'bullet' },
    ];
  }
  if (s === 'TimeSeries') {
    return [
      { label: t('widget.palette.line.label'), value: 'line' },
      { label: t('widget.palette.sparkline.label'), value: 'sparkline' },
      { label: t('widget.palette.heatmap.label'), value: 'heatmap' },
    ];
  }
  if (s === 'Categorical') {
    return [{ label: t('widget.palette.bar.label'), value: 'bar' }];
  }
  if (s === 'EntityList') {
    return [
      { label: t('widget.palette.grid.label'), value: 'grid' },
      { label: t('widget.palette.timeline.label'), value: 'timeline' },
    ];
  }
  return [];
});

async function onPickMetric(payload: { node: MetricNode; shape: Shape }): Promise<void> {
  pickedMetric.value = payload;
  const firstChoice = widgetChoicesForShape.value[0]?.value;
  if (firstChoice) chosenWidgetType.value = firstChoice;
  await fetchPreview();
}

async function fetchPreview(): Promise<void> {
  if (!selectedDsId.value || !pickedMetric.value) return;
  previewLoading.value = true;
  previewError.value = null;
  previewPayload.value = null;
  try {
    const r = await getRpc().call<MetricFetchResponse>('metric.fetch', {
      data_source_id: selectedDsId.value,
      query: {
        path: pickedMetric.value.node.path,
        shape: pickedMetric.value.shape,
        ...(pickedMetric.value.shape === 'TimeSeries' ? { window_sec: 1800 } : {}),
      },
    });
    previewPayload.value = r.payload;
  } catch (err) {
    previewError.value = formatRpcError(err, t);
  } finally {
    previewLoading.value = false;
  }
}

async function createWidgetFromMetric(): Promise<void> {
  if (!selectedDsId.value || !pickedMetric.value) return;
  const type = chosenWidgetType.value;
  const size = defaultSizeForWidget(type);
  const obstacles = widgetStore.widgets.map((w) => ({ x: w.x, y: w.y, w: w.w, h: w.h }));
  const free = findFreeSpot({ x: 8, y: 8, w: size.w, h: size.h }, obstacles);
  const cfg = defaultConfigForWidget(type);
  cfg.title = pickedMetric.value.node.label || pickedMetric.value.node.path;
  if (pickedMetric.value.node.unit && 'unit' in cfg) {
    cfg.unit = pickedMetric.value.node.unit;
  }
  try {
    await widgetStore.create({
      type,
      ...free,
      icon_type: 'ICONIFY',
      icon_value: defaultIconForWidget(type),
      data_source_id: selectedDsId.value,
      metric_query: {
        path: pickedMetric.value.node.path,
        shape: pickedMetric.value.shape,
        ...(pickedMetric.value.shape === 'TimeSeries' ? { window_sec: 1800 } : {}),
      },
      config: cfg,
    } as Partial<Widget>);
    message.success(
      t('admin.datasources.widgetCreated', { path: pickedMetric.value.node.path }),
    );
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

function endpointHint(ty: string): string {
  if (ty === 'docker') return t('admin.datasources.endpointHintDocker');
  if (ty === 'netdata') return t('admin.datasources.endpointHintNetdata');
  return t('admin.datasources.endpointHintLocal');
}
</script>

<template>
  <div class="mx-auto grid max-w-[1440px] grid-cols-1 gap-5 lg:grid-cols-12">
    <!-- Left: Data Sources List -->
    <div class="space-y-4 lg:col-span-5">
      <NCard
        size="small"
        :title="t('admin.datasources.title')"
      >
        <template #header-extra>
          <NButton
            size="small"
            type="primary"
            @click="openCreate()"
          >
            <template #icon>
              <Icon
                icon="mdi:plus"
                width="16"
                height="16"
              />
            </template>
            {{ t('datasource.add') }}
          </NButton>
        </template>

        <!-- Quick preset chips -->
        <div class="mb-4 flex flex-wrap gap-2">
          <NButton
            size="tiny"
            secondary
            @click="openCreate('local')"
          >
            + {{ t('admin.datasources.presetLocal') }}
          </NButton>
          <NButton
            size="tiny"
            secondary
            @click="openCreate('docker')"
          >
            + {{ t('admin.datasources.presetDocker') }}
          </NButton>
          <NButton
            size="tiny"
            secondary
            @click="openCreate('netdata')"
          >
            + {{ t('admin.datasources.presetNetdata') }}
          </NButton>
        </div>

        <div
          v-if="dsStore.items.length > 0"
          class="space-y-2.5"
        >
          <div
            v-for="d in dsStore.items"
            :key="d.id"
            class="cursor-pointer rounded-xl border p-3.5 transition"
            :class="
              selectedDsId === d.id
                ? 'border-sky-400/60 bg-sky-500/10'
                : 'border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-card)] hover:border-sky-400/35'
            "
            @click="selectDatasource(d.id)"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <span
                    class="inline-block h-2 w-2 shrink-0 rounded-full"
                    :class="
                      d.last_health === 'ok'
                        ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]'
                        : d.last_health === 'error'
                          ? 'bg-rose-400'
                          : 'bg-slate-400'
                    "
                  />
                  <span class="truncate text-sm font-semibold">{{ d.name }}</span>
                  <NTag
                    size="tiny"
                    round
                    :bordered="false"
                    type="info"
                  >
                    {{ d.type }}
                  </NTag>
                </div>
                <div class="astro-mono-num mt-1 truncate text-xs text-[color:var(--astro-text-secondary)]">
                  {{ d.endpoint || (d.type === 'local' ? 'localhost / gopsutil' : 'default') }}
                </div>
              </div>
              <NSpace
                size="small"
                @click.stop
              >
                <NButton
                  size="tiny"
                  quaternary
                  type="info"
                  @click="testSavedDatasource(d)"
                >
                  {{ t('datasource.testConnect') }}
                </NButton>
                <NButton
                  size="tiny"
                  quaternary
                  @click="openEdit(d)"
                >
                  {{ t('datasource.edit') }}
                </NButton>
                <NPopconfirm @positive-click="onDelete(d)">
                  <template #trigger>
                    <NButton
                      size="tiny"
                      quaternary
                      type="error"
                    >
                      {{ t('datasource.delete') }}
                    </NButton>
                  </template>
                  {{ t('datasource.confirmDelete', { name: d.name }) }}
                </NPopconfirm>
              </NSpace>
            </div>
          </div>
        </div>
        <NEmpty
          v-else
          :description="t('datasource.empty')"
        />
      </NCard>
    </div>

    <!-- Right: Interactive Metric Tree & Live Preview -->
    <div class="space-y-4 lg:col-span-7">
      <NCard
        size="small"
        :title="selectedDs ? `${selectedDs.name} · ${t('admin.datasources.explorerTitle')}` : t('admin.datasources.explorerTitle')"
      >
        <template #header-extra>
          <NButton
            v-if="selectedDs"
            size="small"
            quaternary
            :loading="treeLoading"
            @click="selectDatasource(selectedDs.id, true)"
          >
            <template #icon>
              <Icon
                icon="mdi:refresh"
                width="16"
                height="16"
              />
            </template>
            {{ t('admin.datasources.refreshTree') }}
          </NButton>
        </template>

        <NEmpty
          v-if="!selectedDs"
          :description="t('admin.datasources.explorerHint')"
        />
        <NSpin
          v-else
          :show="treeLoading"
        >
          <MetricTreeView
            v-if="dsStore.trees[selectedDs.id]"
            :nodes="dsStore.trees[selectedDs.id].roots"
            :selected-path="pickedMetric?.node.path"
            @select="onPickMetric"
          />
          <NEmpty
            v-else-if="!treeLoading"
            :description="t('datasource.loadingTree')"
          />
        </NSpin>
      </NCard>

      <!-- Live Metric Preview & Quick Widget Creation -->
      <NCard
        v-if="pickedMetric"
        size="small"
        :title="t('admin.datasources.livePreview')"
      >
        <template #header-extra>
          <NSpace size="small">
            <NSelect
              v-model:value="chosenWidgetType"
              size="small"
              class="w-36"
              :options="widgetChoicesForShape"
            />
            <NButton
              size="small"
              type="primary"
              @click="createWidgetFromMetric"
            >
              <template #icon>
                <Icon
                  icon="mdi:plus"
                  width="15"
                  height="15"
                />
              </template>
              {{ t('admin.datasources.createWidget') }}
            </NButton>
            <NButton
              size="small"
              secondary
              :loading="previewLoading"
              @click="fetchPreview"
            >
              {{ t('admin.datasources.fetchNow') }}
            </NButton>
          </NSpace>
        </template>

        <div class="mb-3 flex flex-wrap items-center gap-2 text-xs">
          <code class="astro-mono-num rounded bg-white/[0.06] px-2 py-0.5 font-semibold text-sky-300">
            {{ pickedMetric.node.path }}
          </code>
          <NTag
            size="tiny"
            type="info"
            round
          >
            {{ pickedMetric.shape }}
          </NTag>
          <span
            v-if="pickedMetric.node.unit"
            class="text-[color:var(--astro-text-secondary)]"
          >
            unit: {{ pickedMetric.node.unit }}
          </span>
        </div>

        <NAlert
          v-if="previewError"
          type="error"
          size="small"
        >
          {{ previewError }}
        </NAlert>
        <NSpin
          v-else
          :show="previewLoading"
        >
          <div
            v-if="previewPayload?.shape === 'Scalar' && previewPayload.scalar"
            class="flex items-baseline gap-2 rounded-xl border border-[color:var(--astro-admin-border)] p-4"
          >
            <span class="astro-mono-num text-3xl font-semibold text-sky-400">
              {{ previewPayload.scalar.value.toFixed(2) }}
            </span>
            <span class="text-sm text-[color:var(--astro-text-secondary)]">
              {{ previewPayload.scalar.unit }}
            </span>
          </div>
          <pre
            v-else-if="previewPayload"
            class="astro-mono-num max-h-60 overflow-auto rounded-xl border border-[color:var(--astro-admin-border)] bg-black/25 p-3 text-xs text-slate-300"
          >{{ JSON.stringify(previewPayload, null, 2) }}</pre>
        </NSpin>
      </NCard>
    </div>

    <!-- Add/Edit DataSource Modal -->
    <NModal
      v-model:show="modalOpen"
      preset="card"
      :title="editId ? t('admin.datasources.editTitle') : t('admin.datasources.addTitle')"
      style="width: min(520px, 92vw)"
    >
      <NForm
        label-placement="top"
        size="small"
      >
        <NFormItem :label="t('datasource.fieldName')">
          <NInput
            v-model:value="form.name"
            placeholder="TrueNAS Local / Docker / Netdata"
          />
        </NFormItem>
        <NFormItem :label="t('datasource.fieldType')">
          <NSelect
            v-model:value="form.type"
            :options="typeOptions"
          />
        </NFormItem>
        <NFormItem :label="t('datasource.fieldEndpoint')">
          <NInput
            v-model:value="form.endpoint"
            :placeholder="endpointHint(form.type)"
          />
        </NFormItem>
        <NFormItem label="auth (JSON)">
          <NInput
            v-model:value="form.auth"
            type="textarea"
            :rows="2"
            placeholder="{}"
          />
        </NFormItem>
        <NFormItem label="extra (JSON)">
          <NInput
            v-model:value="form.extra"
            type="textarea"
            :rows="2"
            placeholder="{}"
          />
        </NFormItem>
      </NForm>

      <NAlert
        v-if="testResult"
        :type="testResult.ok ? 'success' : 'error'"
        size="small"
        class="mt-2"
      >
        {{
          testResult.ok
            ? t('datasource.testOk')
            : t('datasource.testFail', { error: testResult.error ?? '' })
        }}
      </NAlert>

      <template #footer>
        <div class="flex justify-between">
          <NButton
            secondary
            type="info"
            :loading="testing"
            @click="onTestConnect"
          >
            {{ t('datasource.testConnect') }}
          </NButton>
          <NSpace>
            <NButton @click="modalOpen = false">
              {{ t('widgetEdit.cancel') }}
            </NButton>
            <NButton
              type="primary"
              :loading="saving"
              @click="onSave"
            >
              {{ t('datasource.save') }}
            </NButton>
          </NSpace>
        </div>
      </template>
    </NModal>
  </div>
</template>

<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NAlert,
  NButton,
  NColorPicker,
  NDynamicTags,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NModal,
  NRadioButton,
  NRadioGroup,
  NSelect,
  NSpace,
  NSwitch,
  NTabPane,
  NTabs,
  NTag,
  useMessage,
} from 'naive-ui';
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import type { MetricNode, MetricQuery, Shape } from '@/api/types';
import type { Widget } from '@/canvas/types';
import { BUILTIN_CATEGORIES } from '@/lib/appCatalog';
import { useDataSourceStore } from '@/stores/datasources';
import { useProbeStore } from '@/stores/probe';
import { defaultIconForWidget } from '@/widgets/defaults';
import {
  ACCEPTED_SHAPES,
  DEFAULT_SEARCH_ENGINES,
  defaultAppearance,
  defaultBarConfig,
  defaultBigNumberConfig,
  defaultClockWidgetConfig,
  defaultDividerWidgetConfig,
  defaultGaugeConfig,
  defaultLineConfig,
  defaultLinkConfig,
  defaultSearchConfig,
  defaultStatusGridConfig,
  defaultTextWidgetConfig,
  defaultWeatherWidgetConfig,
  type AggregatedSearchConfig,
  type BarConfig,
  type BigNumberConfig,
  type ClockWidgetConfig,
  type DividerWidgetConfig,
  type GaugeConfig,
  type LineConfig,
  type SearchEngine,
  type SmartLinkConfig,
  type StatusGridConfig,
  type TextWidgetConfig,
  type WeatherWidgetConfig,
  type WidgetAppearance,
} from '@/widgets/types';
import { parseWidgetAppearance } from '@/widgets/widgetAppearance';

import AppearanceForm from './AppearanceForm.vue';
import CityPicker from './CityPicker.vue';
import IconPicker from './IconPicker.vue';
import MetricTreeView from './MetricTreeView.vue';
import ThresholdsEditor from './ThresholdsEditor.vue';

const props = defineProps<{
  widget: Widget | null;
  open: boolean;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'submit', payload: { id: number; patch: Partial<Widget> }): void;
}>();

const { t, locale } = useI18n();
const message = useMessage();
const dsStore = useDataSourceStore();
const probeStore = useProbeStore();

const categoryOptions = computed(() =>
  BUILTIN_CATEGORIES.map((c) => ({
    label: locale.value === 'en-US' ? c.labelEn : c.labelZh,
    value: c.id,
  })),
);

type Tab = 'basic' | 'data' | 'style';
const tab = ref<Tab>('basic');

const linkForm = ref<SmartLinkConfig>(defaultLinkConfig());
const appearanceForm = ref<WidgetAppearance>(defaultAppearance());
const searchForm = ref<AggregatedSearchConfig>(defaultSearchConfig());
const gaugeForm = ref<GaugeConfig>(defaultGaugeConfig());
const bignumberForm = ref<BigNumberConfig>(defaultBigNumberConfig());
const lineForm = ref<LineConfig>(defaultLineConfig());
const barForm = ref<BarConfig>(defaultBarConfig());
const gridForm = ref<StatusGridConfig>(defaultStatusGridConfig());
const textForm = ref<TextWidgetConfig>(defaultTextWidgetConfig());
const dividerForm = ref<DividerWidgetConfig>(defaultDividerWidgetConfig());
const weatherForm = ref<WeatherWidgetConfig>(defaultWeatherWidgetConfig());
const clockForm = ref<ClockWidgetConfig>(defaultClockWidgetConfig());

// Extra 7 BI widget configs (previously uneditable!)
const liquidForm = ref<{
  title: string;
  min: number;
  max: number;
  unit: string;
  raw_ratio: boolean;
}>({ title: '', min: 0, max: 100, unit: '%', raw_ratio: false });
const sparklineForm = ref<{ title: string; show_value: boolean; area_fill: boolean }>({
  title: '',
  show_value: true,
  area_fill: true,
});
const bulletForm = ref<{
  title: string;
  min: number;
  max: number;
  target?: number;
  unit: string;
  thresholds: { value: number; color: string }[];
}>({ title: '', min: 0, max: 100, target: 75, unit: '%', thresholds: [] });
const ringForm = ref<{
  title: string;
  min: number;
  max: number;
  unit: string;
  thickness: number;
}>({ title: '', min: 0, max: 100, unit: '%', thickness: 0.18 });
const heatmapForm = ref<{ title: string; mode: 'sum' | 'avg'; range_days: number }>({
  title: '',
  mode: 'sum',
  range_days: 90,
});
const timelineForm = ref<{ title: string; label_max_chars: number }>({
  title: '',
  label_max_chars: 16,
});
const radial3dForm = ref<{ title: string; min: number; max: number; unit: string }>({
  title: '',
  min: 0,
  max: 100,
  unit: '%',
});

const iconType = ref<'ICONIFY' | 'REMOTE' | 'INTERNAL'>('ICONIFY');
const iconValue = ref<string>('mdi:link-variant');
const iconModel = computed({
  get: () => ({ icon_type: iconType.value, icon_value: iconValue.value }),
  set: (v) => {
    iconType.value = v.icon_type;
    iconValue.value = v.icon_value;
  },
});

const dataDsId = ref<number | null>(null);
const dataMetricQuery = ref<MetricQuery | null>(null);
const testingProbe = ref(false);
const probeTestResult = ref<{ ok: boolean; text: string } | null>(null);

const wType = computed(() => props.widget?.type ?? '');
const isDataWidget = computed(() => Boolean(ACCEPTED_SHAPES[wType.value]));
const acceptedShape = computed<Shape | undefined>(() => ACCEPTED_SHAPES[wType.value]?.[0]);

const dsOptions = computed(() =>
  dsStore.items.map((d) => ({
    label: `${d.name} (${d.type})`,
    value: d.id,
  })),
);

onMounted(async () => {
  if (dsStore.items.length === 0) {
    await dsStore.fetchAll();
  }
});

watch(
  () => [props.widget?.id, props.open] as const,
  () => {
    if (!props.widget || !props.open) return;
    tab.value = 'basic';
    probeTestResult.value = null;
    appearanceForm.value = parseWidgetAppearance(props.widget.config);
    iconType.value =
      props.widget.icon_type === 'REMOTE'
        ? 'REMOTE'
        : props.widget.icon_type === 'INTERNAL'
          ? 'INTERNAL'
          : 'ICONIFY';
    iconValue.value = props.widget.icon_value || defaultIconForWidget(props.widget.type);
    const raw = (props.widget.config ?? {}) as Record<string, unknown>;

    switch (props.widget.type) {
      case 'link': {
        const cfg = raw as Partial<SmartLinkConfig>;
        const base = defaultLinkConfig();
        linkForm.value = {
          ...base,
          ...cfg,
          description: cfg.description ?? '',
          category: cfg.category ?? '',
          tags: Array.isArray(cfg.tags) ? [...cfg.tags] : [],
          accent_color: cfg.accent_color ?? '',
          pinned: Boolean(cfg.pinned),
          sort_order: typeof cfg.sort_order === 'number' ? cfg.sort_order : 0,
          probe: { ...base.probe, ...(cfg.probe ?? {}) },
          title_style: { ...base.title_style, ...(cfg.title_style ?? {}) },
          url_style: { ...base.url_style, ...(cfg.url_style ?? {}) },
        };
        break;
      }
      case 'search': {
        const cfg = raw as Partial<AggregatedSearchConfig>;
        searchForm.value = {
          engines:
            cfg.engines && cfg.engines.length > 0
              ? JSON.parse(JSON.stringify(cfg.engines))
              : JSON.parse(JSON.stringify(DEFAULT_SEARCH_ENGINES)),
          default_engine_id: cfg.default_engine_id ?? 'google',
        };
        break;
      }
      case 'gauge':
        gaugeForm.value = { ...defaultGaugeConfig(), ...(raw as Partial<GaugeConfig>) };
        break;
      case 'bignumber':
        bignumberForm.value = { ...defaultBigNumberConfig(), ...(raw as Partial<BigNumberConfig>) };
        break;
      case 'line':
        lineForm.value = { ...defaultLineConfig(), ...(raw as Partial<LineConfig>) };
        break;
      case 'bar':
        barForm.value = { ...defaultBarConfig(), ...(raw as Partial<BarConfig>) };
        break;
      case 'grid':
        gridForm.value = { ...defaultStatusGridConfig(), ...(raw as Partial<StatusGridConfig>) };
        break;
      case 'text':
        textForm.value = { ...defaultTextWidgetConfig(), ...(raw as Partial<TextWidgetConfig>) };
        break;
      case 'divider': {
        const base = defaultDividerWidgetConfig();
        const c = raw as Partial<DividerWidgetConfig>;
        dividerForm.value = {
          ...base,
          ...c,
          orientation: c.orientation === 'vertical' ? 'vertical' : 'horizontal',
        };
        break;
      }
      case 'weather': {
        const base = defaultWeatherWidgetConfig();
        const c = raw as Partial<WeatherWidgetConfig>;
        weatherForm.value = {
          ...base,
          ...c,
          city_id: typeof c.city_id === 'number' && c.city_id > 0 ? c.city_id : base.city_id,
        };
        break;
      }
      case 'clock': {
        const base = defaultClockWidgetConfig();
        const c = raw as Partial<ClockWidgetConfig>;
        clockForm.value = {
          ...base,
          ...c,
          variant: c.variant === 'flip' ? 'flip' : 'digital',
          show_seconds: c.show_seconds !== false,
          show_date: c.show_date !== false,
          use_24h: c.use_24h !== false,
          timezone: typeof c.timezone === 'string' ? c.timezone : '',
        };
        break;
      }
      case 'liquid':
        liquidForm.value = {
          title: String(raw.title ?? ''),
          min: Number(raw.min ?? 0),
          max: Number(raw.max ?? 100),
          unit: String(raw.unit ?? '%'),
          raw_ratio: Boolean(raw.raw_ratio ?? false),
        };
        break;
      case 'sparkline':
        sparklineForm.value = {
          title: String(raw.title ?? ''),
          show_value: raw.show_value !== false,
          area_fill: raw.area_fill !== false,
        };
        break;
      case 'bullet':
        bulletForm.value = {
          title: String(raw.title ?? ''),
          min: Number(raw.min ?? 0),
          max: Number(raw.max ?? 100),
          target: raw.target != null ? Number(raw.target) : 75,
          unit: String(raw.unit ?? '%'),
          thresholds: Array.isArray(raw.thresholds)
            ? (raw.thresholds as { value: number; color: string }[])
            : [],
        };
        break;
      case 'progress_ring':
        ringForm.value = {
          title: String(raw.title ?? ''),
          min: Number(raw.min ?? 0),
          max: Number(raw.max ?? 100),
          unit: String(raw.unit ?? '%'),
          thickness: Number(raw.thickness ?? 0.18),
        };
        break;
      case 'heatmap':
        heatmapForm.value = {
          title: String(raw.title ?? ''),
          mode: raw.mode === 'avg' ? 'avg' : 'sum',
          range_days: Number(raw.range_days ?? 90),
        };
        break;
      case 'timeline':
        timelineForm.value = {
          title: String(raw.title ?? ''),
          label_max_chars: Number(raw.label_max_chars ?? 16),
        };
        break;
      case 'radial3d':
        radial3dForm.value = {
          title: String(raw.title ?? ''),
          min: Number(raw.min ?? 0),
          max: Number(raw.max ?? 100),
          unit: String(raw.unit ?? '%'),
        };
        break;
    }

    dataDsId.value = props.widget.data_source_id ?? null;
    dataMetricQuery.value = (props.widget.metric_query as MetricQuery | null) ?? null;
    if (isDataWidget.value && dataDsId.value) {
      void dsStore.discover(dataDsId.value).catch(() => undefined);
    }
  },
  { immediate: true },
);

async function testLinkProbeNow(): Promise<void> {
  testingProbe.value = true;
  probeTestResult.value = null;
  try {
    const p = linkForm.value.probe;
    const res = await probeStore.testAdHoc({
      type: p?.type ?? 'http',
      url: linkForm.value.url,
      host: p?.host,
      timeout_sec: p?.timeout_sec ?? 4,
    });
    if (res.status === 'ok') {
      probeTestResult.value = {
        ok: true,
        text: `${t('admin.statusOnline')} · ${res.latency_ms} ms${res.status_code ? ` (HTTP ${res.status_code})` : ''}`,
      };
    } else {
      probeTestResult.value = {
        ok: false,
        text: `${t('admin.statusOffline')} · ${res.error || `${res.latency_ms} ms`}`,
      };
    }
  } catch (err) {
    probeTestResult.value = { ok: false, text: String(err) };
  } finally {
    testingProbe.value = false;
  }
}

function attachAppearanceCfg<T extends Record<string, unknown>>(cfg: T): T {
  const ap = appearanceForm.value;
  const trimmed: Partial<WidgetAppearance> = { variant: ap.variant };
  if (ap.variant === 'glass' && ap.blur_px != null && ap.blur_px > 0) {
    trimmed.blur_px = Math.min(ap.blur_px, 64);
  }
  if (ap.variant === 'solid') {
    trimmed.solid_color = ap.solid_color?.trim() || 'rgba(15, 23, 42, 0.85)';
  }
  return { ...cfg, appearance: trimmed };
}

function submit(): void {
  if (!props.widget) return;
  if (wType.value === 'link') {
    const cfg = linkForm.value;
    if (cfg.display_mode === 'title_only' && !cfg.title?.trim()) {
      message.warning(t('widgetEdit.validationEmpty'));
      return;
    }
    if (cfg.display_mode === 'url_only' && !cfg.url?.trim()) {
      message.warning(t('widgetEdit.validationEmpty'));
      return;
    }
  }

  const patch: Partial<Widget> = {
    icon_type: iconType.value,
    icon_value: iconValue.value,
  };

  const configByType: Record<string, unknown> = {
    link: linkForm.value,
    search: searchForm.value,
    gauge: gaugeForm.value,
    bignumber: bignumberForm.value,
    line: lineForm.value,
    bar: barForm.value,
    grid: gridForm.value,
    text: textForm.value,
    divider: dividerForm.value,
    weather: weatherForm.value,
    clock: {
      variant: clockForm.value.variant ?? 'digital',
      show_seconds: clockForm.value.show_seconds !== false,
      show_date: clockForm.value.show_date !== false,
      use_24h: clockForm.value.use_24h !== false,
      timezone: clockForm.value.timezone?.trim() ?? '',
    },
    liquid: liquidForm.value,
    sparkline: sparklineForm.value,
    bullet: bulletForm.value,
    progress_ring: ringForm.value,
    heatmap: heatmapForm.value,
    timeline: timelineForm.value,
    radial3d: radial3dForm.value,
  };

  const cfgObj = configByType[wType.value];
  if (cfgObj) {
    patch.config = attachAppearanceCfg(
      JSON.parse(JSON.stringify(cfgObj)) as Record<string, unknown>,
    );
  }
  if (isDataWidget.value) {
    patch.data_source_id = dataDsId.value;
    patch.metric_query = dataMetricQuery.value;
  }
  emit('submit', { id: props.widget.id, patch });
}

async function onDataSourceChange(id: number | null): Promise<void> {
  dataDsId.value = id;
  if (id && id > 0) {
    try {
      await dsStore.discover(id);
    } catch {
      // handled in store
    }
  }
}

function onMetricSelect(payload: { node: MetricNode; shape: Shape }): void {
  dataMetricQuery.value = {
    path: payload.node.path,
    shape: payload.shape,
    window_sec: payload.shape === 'TimeSeries' ? 1800 : undefined,
  };
}

function addEngine(): void {
  searchForm.value.engines.push({
    id: `engine-${Date.now()}`,
    label: t('widgetEdit.engineLabelNew'),
    url: 'https://example.com/?q={q}',
    icon: { type: 'ICONIFY', value: 'mdi:magnify' },
  });
}

function removeEngine(id: string): void {
  searchForm.value.engines = searchForm.value.engines.filter((e: SearchEngine) => e.id !== id);
}
</script>

<template>
  <NModal
    :show="open && Boolean(widget)"
    preset="card"
    :title="widget ? t('widgetEdit.title', { id: widget.id, type: widget.type }) : ''"
    style="width: min(680px, 94vw); max-height: 88vh"
    :segmented="{ content: 'soft', footer: 'soft' }"
    content-style="overflow-y: auto; max-height: 68vh"
    @update:show="(v) => { if (!v) emit('close'); }"
  >
    <NTabs
      v-model:value="tab"
      type="line"
      animated
    >
      <!-- BASIC TAB -->
      <NTabPane
        name="basic"
        :tab="t('widgetEdit.tabBasic')"
      >
        <NForm
          label-placement="top"
          size="small"
          class="pt-2"
        >
          <!-- Smart Link -->
          <template v-if="wType === 'link'">
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <NFormItem :label="t('widgetEdit.titleField')">
                <NInput v-model:value="linkForm.title" />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.categoryField')">
                <NSelect
                  v-model:value="linkForm.category"
                  filterable
                  tag
                  clearable
                  :options="categoryOptions"
                  :placeholder="t('widgetEdit.categoryPlaceholder')"
                />
              </NFormItem>
            </div>
            <NFormItem :label="t('widgetEdit.urlField')">
              <NInput
                v-model:value="linkForm.url"
                placeholder="https://192.168.10.101:8080"
              />
            </NFormItem>
            <NFormItem :label="t('widgetEdit.descriptionField')">
              <NInput
                v-model:value="linkForm.description"
                :placeholder="t('widgetEdit.descriptionPlaceholder')"
              />
            </NFormItem>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <NFormItem :label="t('widgetEdit.accentColorField')">
                <NColorPicker
                  :value="linkForm.accent_color || ''"
                  :show-alpha="false"
                  :actions="['clear']"
                  size="small"
                  @update:value="(v) => (linkForm.accent_color = v || '')"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.sortOrderField')">
                <NInputNumber
                  v-model:value="linkForm.sort_order"
                  size="small"
                  class="w-full"
                />
              </NFormItem>
            </div>
            <div class="mb-3 flex flex-wrap items-center gap-6">
              <NFormItem
                :label="t('widgetEdit.pinnedField')"
                label-placement="left"
                :show-feedback="false"
              >
                <NSwitch v-model:value="linkForm.pinned" />
              </NFormItem>
              <NFormItem
                :label="t('widgetEdit.openNewTab')"
                label-placement="left"
                :show-feedback="false"
              >
                <NSwitch v-model:value="linkForm.open_in_new_tab" />
              </NFormItem>
            </div>
            <NFormItem :label="t('widgetEdit.tagsField')">
              <NDynamicTags v-model:value="linkForm.tags" />
            </NFormItem>

            <div class="space-y-3 rounded-xl border border-[color:var(--astro-admin-border)] p-4">
              <div class="flex items-center justify-between">
                <span class="text-xs font-semibold uppercase tracking-wider text-[color:var(--astro-text-secondary)]">
                  {{ t('widgetEdit.probe') }}
                </span>
                <NSpace align="center">
                  <NSwitch v-model:value="linkForm.probe!.enabled" />
                  <NButton
                    size="tiny"
                    secondary
                    type="info"
                    :loading="testingProbe"
                    @click="testLinkProbeNow"
                  >
                    <template #icon>
                      <Icon
                        icon="mdi:radar"
                        width="14"
                        height="14"
                      />
                    </template>
                    {{ t('widgetEdit.probeTest') }}
                  </NButton>
                </NSpace>
              </div>

              <NAlert
                v-if="probeTestResult"
                :type="probeTestResult.ok ? 'success' : 'error'"
                size="small"
              >
                {{ probeTestResult.text }}
              </NAlert>

              <div
                v-if="linkForm.probe!.enabled !== false"
                class="grid grid-cols-1 gap-3 sm:grid-cols-3"
              >
                <NFormItem
                  :label="t('widgetEdit.probeType')"
                  :show-feedback="false"
                >
                  <NSelect
                    v-model:value="linkForm.probe!.type"
                    :options="[
                      { label: 'HTTP / HTTPS', value: 'http' },
                      { label: 'TCP Connect', value: 'tcp' },
                    ]"
                  />
                </NFormItem>
                <NFormItem
                  :label="t('widgetEdit.probeInterval')"
                  :show-feedback="false"
                >
                  <NInputNumber
                    v-model:value="linkForm.probe!.interval_sec"
                    :min="5"
                    class="w-full"
                  />
                </NFormItem>
                <NFormItem
                  :label="t('widgetEdit.probeTimeout')"
                  :show-feedback="false"
                >
                  <NInputNumber
                    v-model:value="linkForm.probe!.timeout_sec"
                    :min="1"
                    :max="30"
                    class="w-full"
                  />
                </NFormItem>
                <NFormItem
                  v-if="linkForm.probe!.type === 'tcp'"
                  label="host:port"
                  class="sm:col-span-3"
                  :show-feedback="false"
                >
                  <NInput
                    v-model:value="linkForm.probe!.host"
                    placeholder="192.168.10.101:5000"
                  />
                </NFormItem>
              </div>
            </div>
          </template>

          <!-- Search -->
          <template v-else-if="wType === 'search'">
            <p class="mb-3 text-xs text-[color:var(--astro-text-secondary)]">
              <i18n-t
                keypath="widgetEdit.engineIntro"
                tag="span"
              >
                <template #placeholder>
                  <code>{q}</code>
                </template>
              </i18n-t>
            </p>
            <div class="mb-3 space-y-2">
              <div
                v-for="engine in searchForm.engines"
                :key="engine.id"
                class="grid grid-cols-12 items-center gap-2 rounded-lg border border-[color:var(--astro-admin-border)] p-2"
              >
                <NInput
                  v-model:value="engine.label"
                  size="small"
                  class="col-span-3"
                />
                <NInput
                  v-model:value="engine.url"
                  size="small"
                  class="col-span-7"
                />
                <NButton
                  size="small"
                  type="error"
                  secondary
                  class="col-span-2"
                  @click="removeEngine(engine.id)"
                >
                  {{ t('widgetEdit.engineDelete') }}
                </NButton>
              </div>
            </div>
            <div class="flex items-end gap-3">
              <NFormItem
                :label="t('widgetEdit.engineDefault')"
                class="flex-1"
                :show-feedback="false"
              >
                <NSelect
                  v-model:value="searchForm.default_engine_id"
                  :options="searchForm.engines.map((e) => ({ label: e.label, value: e.id }))"
                />
              </NFormItem>
              <NButton
                secondary
                @click="addEngine"
              >
                {{ t('widgetEdit.engineAdd') }}
              </NButton>
            </div>
          </template>

          <!-- Gauge -->
          <template v-else-if="wType === 'gauge'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="gaugeForm.title" />
            </NFormItem>
            <div class="grid grid-cols-3 gap-3">
              <NFormItem :label="t('widgetEdit.gaugeMin')">
                <NInputNumber
                  v-model:value="gaugeForm.min"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.gaugeMax')">
                <NInputNumber
                  v-model:value="gaugeForm.max"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.unit')">
                <NInput v-model:value="gaugeForm.unit" />
              </NFormItem>
            </div>
            <ThresholdsEditor v-model="gaugeForm.thresholds" />
          </template>

          <!-- BigNumber -->
          <template v-else-if="wType === 'bignumber'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="bignumberForm.title" />
            </NFormItem>
            <div class="grid grid-cols-2 gap-3">
              <NFormItem :label="t('widgetEdit.unit')">
                <NInput v-model:value="bignumberForm.unit" />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.decimals')">
                <NInputNumber
                  v-model:value="bignumberForm.precision"
                  :min="0"
                  :max="6"
                  class="w-full"
                />
              </NFormItem>
            </div>
            <ThresholdsEditor v-model="bignumberForm.thresholds" />
          </template>

          <!-- Line -->
          <template v-else-if="wType === 'line'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="lineForm.title" />
            </NFormItem>
            <NSpace class="mb-3">
              <NFormItem
                :label="t('widgetEdit.smooth')"
                label-placement="left"
              >
                <NSwitch v-model:value="lineForm.smooth" />
              </NFormItem>
              <NFormItem
                :label="t('widgetEdit.areaFill')"
                label-placement="left"
              >
                <NSwitch v-model:value="lineForm.area_fill" />
              </NFormItem>
            </NSpace>
            <ThresholdsEditor v-model="lineForm.thresholds" />
          </template>

          <!-- Bar -->
          <template v-else-if="wType === 'bar'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="barForm.title" />
            </NFormItem>
            <div class="grid grid-cols-2 gap-3">
              <NFormItem :label="t('widgetEdit.topN')">
                <NInputNumber
                  v-model:value="barForm.top_n"
                  :min="1"
                  :max="50"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.horizontal')">
                <NSwitch v-model:value="barForm.horizontal" />
              </NFormItem>
            </div>
            <ThresholdsEditor v-model="barForm.thresholds" />
          </template>

          <!-- Status Grid -->
          <template v-else-if="wType === 'grid'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="gridForm.title" />
            </NFormItem>
            <NFormItem :label="t('widgetEdit.cellMinPx')">
              <NInputNumber
                v-model:value="gridForm.cell_min_px"
                :min="40"
                :max="220"
                class="w-40"
              />
            </NFormItem>
          </template>

          <!-- LiquidFill -->
          <template v-else-if="wType === 'liquid'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="liquidForm.title" />
            </NFormItem>
            <div class="grid grid-cols-3 gap-3">
              <NFormItem :label="t('widgetEdit.gaugeMin')">
                <NInputNumber
                  v-model:value="liquidForm.min"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.gaugeMax')">
                <NInputNumber
                  v-model:value="liquidForm.max"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.unit')">
                <NInput v-model:value="liquidForm.unit" />
              </NFormItem>
            </div>
            <NFormItem
              :label="t('widgetEdit.rawRatio')"
              label-placement="left"
            >
              <NSwitch v-model:value="liquidForm.raw_ratio" />
            </NFormItem>
          </template>

          <!-- Sparkline -->
          <template v-else-if="wType === 'sparkline'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="sparklineForm.title" />
            </NFormItem>
            <NSpace>
              <NFormItem
                :label="t('widgetEdit.showValue')"
                label-placement="left"
              >
                <NSwitch v-model:value="sparklineForm.show_value" />
              </NFormItem>
              <NFormItem
                :label="t('widgetEdit.areaFill')"
                label-placement="left"
              >
                <NSwitch v-model:value="sparklineForm.area_fill" />
              </NFormItem>
            </NSpace>
          </template>

          <!-- Bullet -->
          <template v-else-if="wType === 'bullet'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="bulletForm.title" />
            </NFormItem>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
              <NFormItem :label="t('widgetEdit.gaugeMin')">
                <NInputNumber
                  v-model:value="bulletForm.min"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.gaugeMax')">
                <NInputNumber
                  v-model:value="bulletForm.max"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.target')">
                <NInputNumber
                  v-model:value="bulletForm.target"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.unit')">
                <NInput v-model:value="bulletForm.unit" />
              </NFormItem>
            </div>
            <ThresholdsEditor v-model="bulletForm.thresholds" />
          </template>

          <!-- Progress Ring -->
          <template v-else-if="wType === 'progress_ring'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="ringForm.title" />
            </NFormItem>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
              <NFormItem :label="t('widgetEdit.gaugeMin')">
                <NInputNumber
                  v-model:value="ringForm.min"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.gaugeMax')">
                <NInputNumber
                  v-model:value="ringForm.max"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.unit')">
                <NInput v-model:value="ringForm.unit" />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.thickness')">
                <NInputNumber
                  v-model:value="ringForm.thickness"
                  :min="0.05"
                  :max="0.45"
                  :step="0.02"
                  class="w-full"
                />
              </NFormItem>
            </div>
          </template>

          <!-- Heatmap -->
          <template v-else-if="wType === 'heatmap'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="heatmapForm.title" />
            </NFormItem>
            <div class="grid grid-cols-2 gap-3">
              <NFormItem :label="t('widgetEdit.heatmapMode')">
                <NSelect
                  v-model:value="heatmapForm.mode"
                  :options="[
                    { label: 'Sum', value: 'sum' },
                    { label: 'Average', value: 'avg' },
                  ]"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.heatmapDays')">
                <NInputNumber
                  v-model:value="heatmapForm.range_days"
                  :min="7"
                  :max="365"
                  class="w-full"
                />
              </NFormItem>
            </div>
          </template>

          <!-- Timeline -->
          <template v-else-if="wType === 'timeline'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="timelineForm.title" />
            </NFormItem>
            <NFormItem :label="t('widgetEdit.labelMaxChars')">
              <NInputNumber
                v-model:value="timelineForm.label_max_chars"
                :min="6"
                :max="64"
                class="w-40"
              />
            </NFormItem>
          </template>

          <!-- Radial 3D -->
          <template v-else-if="wType === 'radial3d'">
            <NFormItem :label="t('widgetEdit.titleField')">
              <NInput v-model:value="radial3dForm.title" />
            </NFormItem>
            <div class="grid grid-cols-3 gap-3">
              <NFormItem :label="t('widgetEdit.gaugeMin')">
                <NInputNumber
                  v-model:value="radial3dForm.min"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.gaugeMax')">
                <NInputNumber
                  v-model:value="radial3dForm.max"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.unit')">
                <NInput v-model:value="radial3dForm.unit" />
              </NFormItem>
            </div>
          </template>

          <!-- Weather -->
          <template v-else-if="wType === 'weather'">
            <NFormItem :label="t('widgetEdit.weatherCity')">
              <CityPicker
                :model-value="weatherForm.city_id > 0 ? weatherForm.city_id : null"
                class="w-full"
                @update:model-value="(id) => {
                  weatherForm.city_id = id ?? defaultWeatherWidgetConfig().city_id;
                }"
                @pick-label="(label) => { weatherForm.city_label = label; }"
              />
            </NFormItem>
            <p class="text-xs text-[color:var(--astro-text-secondary)]">
              {{ t('widgetEdit.weatherFooter') }}
            </p>
          </template>

          <!-- Clock -->
          <template v-else-if="wType === 'clock'">
            <NFormItem :label="t('widgetEdit.clockVariant')">
              <NRadioGroup v-model:value="clockForm.variant">
                <NRadioButton value="digital">
                  {{ t('widgetEdit.clockDigital') }}
                </NRadioButton>
                <NRadioButton value="flip">
                  {{ t('widgetEdit.clockFlip') }}
                </NRadioButton>
              </NRadioGroup>
            </NFormItem>
            <NSpace class="mb-3">
              <NFormItem
                :label="t('widgetEdit.clockShowSec')"
                label-placement="left"
              >
                <NSwitch v-model:value="clockForm.show_seconds" />
              </NFormItem>
              <NFormItem
                :label="t('widgetEdit.clockShowDate')"
                label-placement="left"
              >
                <NSwitch v-model:value="clockForm.show_date" />
              </NFormItem>
              <NFormItem
                :label="t('widgetEdit.clock24h')"
                label-placement="left"
              >
                <NSwitch v-model:value="clockForm.use_24h" />
              </NFormItem>
            </NSpace>
            <NFormItem :label="t('widgetEdit.clockTimezone')">
              <NInput
                v-model:value="clockForm.timezone"
                :placeholder="t('widgetEdit.clockTimezonePlaceholder')"
              />
            </NFormItem>
          </template>

          <!-- Text -->
          <template v-else-if="wType === 'text'">
            <NFormItem :label="t('widgetEdit.textContent')">
              <NInput
                v-model:value="textForm.content"
                type="textarea"
                :rows="4"
              />
            </NFormItem>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
              <NFormItem :label="t('widgetEdit.textFontSize')">
                <NInput
                  v-model:value="textForm.font_size"
                  placeholder="14px"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.textFontWeight')">
                <NInput
                  v-model:value="textForm.font_weight"
                  placeholder="500"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.textAlign')">
                <NSelect
                  v-model:value="textForm.text_align"
                  :options="[
                    { label: t('widgetEdit.alignLeft'), value: 'left' },
                    { label: t('widgetEdit.alignCenter'), value: 'center' },
                    { label: t('widgetEdit.alignRight'), value: 'right' },
                  ]"
                />
              </NFormItem>
            </div>
            <div class="grid grid-cols-2 gap-3">
              <NFormItem :label="t('widgetEdit.textOrientation')">
                <NRadioGroup v-model:value="textForm.orientation">
                  <NRadioButton value="horizontal">
                    {{ t('widgetEdit.orientHoriz') }}
                  </NRadioButton>
                  <NRadioButton value="vertical">
                    {{ t('widgetEdit.orientVert') }}
                  </NRadioButton>
                </NRadioGroup>
              </NFormItem>
              <NFormItem :label="t('widgetEdit.textColor')">
                <NColorPicker
                  :value="textForm.color || ''"
                  :show-alpha="true"
                  @update:value="(v) => { textForm.color = v; }"
                />
              </NFormItem>
            </div>
          </template>

          <!-- Divider -->
          <template v-else-if="wType === 'divider'">
            <div class="grid grid-cols-2 gap-3">
              <NFormItem :label="t('widgetEdit.dividerOrientation')">
                <NRadioGroup v-model:value="dividerForm.orientation">
                  <NRadioButton value="horizontal">
                    {{ t('widgetEdit.dividerH') }}
                  </NRadioButton>
                  <NRadioButton value="vertical">
                    {{ t('widgetEdit.dividerV') }}
                  </NRadioButton>
                </NRadioGroup>
              </NFormItem>
              <NFormItem :label="t('widgetEdit.dividerStyle')">
                <NSelect
                  v-model:value="dividerForm.line_style"
                  :options="[
                    { label: t('widgetEdit.lineSolid'), value: 'solid' },
                    { label: t('widgetEdit.lineDashed'), value: 'dashed' },
                    { label: t('widgetEdit.lineDotted'), value: 'dotted' },
                  ]"
                />
              </NFormItem>
            </div>
            <div class="grid grid-cols-2 gap-3">
              <NFormItem :label="t('widgetEdit.dividerThickness')">
                <NInputNumber
                  v-model:value="dividerForm.thickness"
                  :min="1"
                  :max="12"
                  class="w-full"
                />
              </NFormItem>
              <NFormItem :label="t('widgetEdit.dividerColor')">
                <NColorPicker
                  :value="dividerForm.color || ''"
                  :show-alpha="true"
                  @update:value="(v) => { dividerForm.color = v; }"
                />
              </NFormItem>
            </div>
          </template>
        </NForm>
      </NTabPane>

      <!-- DATA TAB (ALL 12 data widgets) -->
      <NTabPane
        v-if="isDataWidget"
        name="data"
        :tab="t('widgetEdit.tabData')"
      >
        <div class="space-y-4 pt-2">
          <NAlert
            v-if="dsStore.items.length === 0"
            type="warning"
          >
            {{ t('widgetEdit.dataNoSource') }}
          </NAlert>
          <template v-else>
            <NFormItem
              :label="t('widgetEdit.dataSource')"
              label-placement="top"
              :show-feedback="false"
            >
              <NSelect
                :value="dataDsId"
                :options="dsOptions"
                :placeholder="t('widgetEdit.dataSourcePlaceholder')"
                @update:value="onDataSourceChange"
              />
            </NFormItem>

            <div class="flex items-center gap-2 text-xs text-[color:var(--astro-text-secondary)]">
              <span>{{ t('widgetEdit.dataShapeNote') }}</span>
              <NTag
                size="tiny"
                type="info"
                round
              >
                {{ acceptedShape }}
              </NTag>
            </div>

            <MetricTreeView
              v-if="dataDsId && dsStore.trees[dataDsId]"
              :nodes="dsStore.trees[dataDsId].roots"
              :filter-shape="acceptedShape"
              :selected-path="dataMetricQuery?.path"
              @select="onMetricSelect"
            />

            <div
              v-if="dataMetricQuery?.path"
              class="flex items-center justify-between rounded-lg border border-sky-400/25 bg-sky-500/10 px-3 py-2 text-xs"
            >
              <span class="text-[color:var(--astro-text-secondary)]">
                {{ t('widgetEdit.dataSelected') }}
                <code class="astro-mono-num ml-1 font-semibold text-sky-300">{{ dataMetricQuery.path }}</code>
              </span>
              <NTag
                size="tiny"
                type="info"
                :bordered="false"
              >
                {{ dataMetricQuery.shape }}
              </NTag>
            </div>
          </template>
        </div>
      </NTabPane>

      <!-- STYLE TAB -->
      <NTabPane
        name="style"
        :tab="t('widgetEdit.tabStyle')"
      >
        <div class="space-y-4 pt-2">
          <AppearanceForm v-model="appearanceForm" />

          <template v-if="wType === 'link'">
            <IconPicker v-model="iconModel" />

            <div class="space-y-3 rounded-xl border border-[color:var(--astro-admin-border)] p-4">
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <NFormItem
                  :label="t('widgetEdit.linkLayout')"
                  :show-feedback="false"
                >
                  <NRadioGroup v-model:value="linkForm.layout">
                    <NRadioButton value="horizontal">
                      {{ t('widgetEdit.linkLayoutHoriz') }}
                    </NRadioButton>
                    <NRadioButton value="vertical">
                      {{ t('widgetEdit.linkLayoutVert') }}
                    </NRadioButton>
                  </NRadioGroup>
                </NFormItem>
                <NFormItem
                  :label="t('widgetEdit.linkDisplayMode')"
                  :show-feedback="false"
                >
                  <NSelect
                    v-model:value="linkForm.display_mode"
                    :options="[
                      { label: t('widgetEdit.linkDisplayMode_title_url'), value: 'title_url' },
                      { label: t('widgetEdit.linkDisplayMode_title_only'), value: 'title_only' },
                      { label: t('widgetEdit.linkDisplayMode_url_only'), value: 'url_only' },
                      { label: t('widgetEdit.linkDisplayMode_icon_only'), value: 'icon_only' },
                    ]"
                  />
                </NFormItem>
              </div>
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <NFormItem
                  :label="t('widgetEdit.linkTitleLegend') + ' · ' + t('widgetEdit.fontSize')"
                  :show-feedback="false"
                >
                  <NInput
                    v-model:value="linkForm.title_style.font_size"
                    size="small"
                    :placeholder="t('widgetEdit.fontSizePlaceholder')"
                  />
                </NFormItem>
                <NFormItem
                  :label="t('widgetEdit.linkUrlLegend') + ' · ' + t('widgetEdit.fontSize')"
                  :show-feedback="false"
                >
                  <NInput
                    v-model:value="linkForm.url_style.font_size"
                    size="small"
                    placeholder="12px"
                  />
                </NFormItem>
              </div>
            </div>
          </template>
        </div>
      </NTabPane>
    </NTabs>

    <template #footer>
      <div class="flex justify-end gap-2">
        <NButton @click="emit('close')">
          {{ t('widgetEdit.cancel') }}
        </NButton>
        <NButton
          type="primary"
          @click="submit"
        >
          {{ t('widgetEdit.save') }}
        </NButton>
      </div>
    </template>
  </NModal>
</template>

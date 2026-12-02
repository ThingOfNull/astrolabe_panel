<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NAlert,
  NButton,
  NCard,
  NDescriptions,
  NDescriptionsItem,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NSelect,
  NSpace,
  NSpin,
  NTag,
  useDialog,
  useMessage,
} from 'naive-ui';
import { onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';

import {
  fetchSystemConfig,
  fetchSystemInfo,
  updateSystemConfig,
  type SystemConfigPayload,
  type SystemInfo,
} from '@/api/admin';
import {
  downloadConfigBundleFile,
  httpImportConfigFile,
  type ConfigImportSummary,
} from '@/api/httpConfig';
import { setLocale, type SupportedLocale } from '@/i18n';
import { formatRpcError } from '@/lib/rpcError';
import { useBoardStore } from '@/stores/board';
import { useDataSourceStore } from '@/stores/datasources';
import { useWidgetStore } from '@/stores/widgets';

const { t, locale } = useI18n();
const router = useRouter();
const message = useMessage();
const dialog = useDialog();

const boardStore = useBoardStore();
const widgetStore = useWidgetStore();
const dsStore = useDataSourceStore();

const loading = ref(false);
const saving = ref(false);
const exportBusy = ref(false);
const importSummary = ref<ConfigImportSummary | null>(null);
const importInputRef = ref<HTMLInputElement | null>(null);

const sysInfo = ref<SystemInfo | null>(null);
const sysCfg = ref<SystemConfigPayload | null>(null);

const draft = ref({
  default_locale: 'zh-CN',
  iconify_mirror: '',
  log_level: 'info',
  metric_retention_minutes: 30,
  metric_cleanup_interval_minutes: 5,
  probe_default_interval_sec: 30,
  probe_default_timeout_sec: 4,
});

async function loadAll(): Promise<void> {
  loading.value = true;
  try {
    const [info, cfg] = await Promise.all([fetchSystemInfo(), fetchSystemConfig()]);
    sysInfo.value = info;
    sysCfg.value = cfg;
    draft.value = {
      default_locale: cfg.i18n.default_locale || 'zh-CN',
      iconify_mirror: cfg.iconify.mirror || '',
      log_level: cfg.log.level || 'info',
      metric_retention_minutes: cfg.metric.retention_minutes || 30,
      metric_cleanup_interval_minutes: cfg.metric.cleanup_interval_minutes || 5,
      probe_default_interval_sec: cfg.probe.default_interval_sec || 30,
      probe_default_timeout_sec: cfg.probe.default_timeout_sec || 4,
    };
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadAll());

async function onSaveRuntime(): Promise<void> {
  saving.value = true;
  try {
    const updated = await updateSystemConfig({ ...draft.value });
    sysCfg.value = updated;
    if (draft.value.default_locale === 'zh-CN' || draft.value.default_locale === 'en-US') {
      setLocale(draft.value.default_locale as SupportedLocale);
    }
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    saving.value = false;
  }
}

function onLocaleSwitch(v: string): void {
  if (v === 'zh-CN' || v === 'en-US') {
    setLocale(v as SupportedLocale);
    draft.value.default_locale = v;
  }
}

async function onExport(): Promise<void> {
  exportBusy.value = true;
  try {
    await downloadConfigBundleFile();
    message.success(t('settings.exportBtn'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    exportBusy.value = false;
  }
}

function onImportFilePick(ev: Event): void {
  const input = ev.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  dialog.warning({
    title: t('settings.importTitle'),
    content: t('settings.importConfirm'),
    positiveText: t('widgetEdit.save'),
    negativeText: t('widgetEdit.cancel'),
    onPositiveClick: async () => {
      try {
        importSummary.value = await httpImportConfigFile(file);
        await Promise.all([boardStore.fetchBoard(), widgetStore.fetchAll(), dsStore.fetchAll()]);
        message.success(t('admin.saveSuccess'));
      } catch (err) {
        message.error(formatRpcError(err, t));
      } finally {
        input.value = '';
      }
    },
    onNegativeClick: () => {
      input.value = '';
    },
  });
}
</script>

<template>
  <div class="mx-auto max-w-[1100px] space-y-5">
    <!-- Runtime Config -->
    <NCard
      size="small"
      :title="t('admin.system.runtimeTitle')"
    >
      <NAlert
        type="info"
        size="small"
        class="mb-4"
      >
        {{ t('admin.system.runtimeHint') }}
      </NAlert>

      <NSpin :show="loading && !sysCfg">
        <NForm
          label-placement="top"
          size="small"
        >
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <NFormItem :label="t('settings.locale')">
              <NSelect
                :value="locale"
                :options="[
                  { label: '简体中文 (zh-CN)', value: 'zh-CN' },
                  { label: 'English (en-US)', value: 'en-US' },
                ]"
                @update:value="onLocaleSwitch"
              />
            </NFormItem>

            <NFormItem :label="t('admin.system.logLevel')">
              <NSelect
                v-model:value="draft.log_level"
                :options="[
                  { label: 'debug', value: 'debug' },
                  { label: 'info', value: 'info' },
                  { label: 'warn', value: 'warn' },
                  { label: 'error', value: 'error' },
                ]"
              />
            </NFormItem>

            <NFormItem
              :label="t('admin.system.iconifyMirror')"
              class="sm:col-span-2"
            >
              <NInput
                v-model:value="draft.iconify_mirror"
                clearable
                :placeholder="t('admin.system.iconifyMirrorPlaceholder')"
              />
            </NFormItem>

            <NFormItem :label="t('admin.system.probeDefaultInterval')">
              <NInputNumber
                v-model:value="draft.probe_default_interval_sec"
                :min="5"
                :max="3600"
                class="w-full"
              />
            </NFormItem>

            <NFormItem :label="t('admin.system.probeDefaultTimeout')">
              <NInputNumber
                v-model:value="draft.probe_default_timeout_sec"
                :min="1"
                :max="30"
                class="w-full"
              />
            </NFormItem>

            <NFormItem :label="t('admin.system.metricRetention')">
              <NSelect
                v-model:value="draft.metric_retention_minutes"
                :options="[
                  { label: '30 min', value: 30 },
                  { label: '1 hour (60 min)', value: 60 },
                  { label: '6 hours (360 min)', value: 360 },
                  { label: '24 hours (1440 min)', value: 1440 },
                ]"
              />
            </NFormItem>

            <NFormItem :label="t('admin.system.metricCleanup')">
              <NInputNumber
                v-model:value="draft.metric_cleanup_interval_minutes"
                :min="1"
                :max="1440"
                class="w-full"
              />
            </NFormItem>
          </div>
        </NForm>

        <div class="mt-2 flex justify-end">
          <NButton
            type="primary"
            :loading="saving"
            @click="onSaveRuntime"
          >
            <template #icon>
              <Icon
                icon="mdi:content-save-outline"
                width="16"
                height="16"
              />
            </template>
            {{ t('admin.system.saveRuntime') }}
          </NButton>
        </div>
      </NSpin>
    </NCard>

    <!-- Backup & Restore -->
    <NCard
      size="small"
      :title="t('admin.system.backupTitle')"
    >
      <div class="grid grid-cols-1 gap-5 md:grid-cols-2">
        <div class="space-y-3 rounded-xl border border-[color:var(--astro-admin-border)] p-4">
          <div class="text-sm font-semibold">
            {{ t('settings.exportTitle') }}
          </div>
          <p class="text-xs text-[color:var(--astro-text-secondary)]">
            {{ t('settings.exportDesc') }}
          </p>
          <NButton
            type="primary"
            secondary
            :loading="exportBusy"
            @click="onExport"
          >
            <template #icon>
              <Icon
                icon="mdi:download"
                width="16"
                height="16"
              />
            </template>
            {{ exportBusy ? t('settings.exportBusy') : t('settings.exportBtn') }}
          </NButton>
        </div>

        <div class="space-y-3 rounded-xl border border-[color:var(--astro-admin-border)] p-4">
          <div class="text-sm font-semibold">
            {{ t('settings.importTitle') }}
          </div>
          <p class="text-xs text-amber-400">
            {{ t('settings.importWarn') }}
          </p>
          <NSpace align="center">
            <NButton
              type="warning"
              secondary
              @click="importInputRef?.click()"
            >
              <template #icon>
                <Icon
                  icon="mdi:upload"
                  width="16"
                  height="16"
                />
              </template>
              {{ t('settings.importPick') }}
            </NButton>
            <input
              ref="importInputRef"
              type="file"
              class="hidden"
              accept="application/json,.json"
              @change="onImportFilePick"
            >
          </NSpace>
          <NAlert
            v-if="importSummary"
            type="success"
            size="small"
          >
            {{
              t('settings.importDone', {
                ds: importSummary.data_sources_added,
                widgets: importSummary.widgets_added,
              })
            }}
          </NAlert>
        </div>
      </div>
    </NCard>

    <!-- Diagnostics -->
    <NCard
      v-if="sysCfg && sysInfo"
      size="small"
      :title="t('admin.system.diagTitle')"
    >
      <NDescriptions
        label-placement="left"
        bordered
        size="small"
        :column="2"
      >
        <NDescriptionsItem label="Listen">
          <span class="astro-mono-num">{{ sysCfg.server.listen_host }}:{{ sysCfg.server.listen_port }}</span>
        </NDescriptionsItem>
        <NDescriptionsItem :label="t('admin.overview.version')">
          <span class="astro-mono-num">{{ sysInfo.version }} ({{ sysInfo.commit }})</span>
        </NDescriptionsItem>
        <NDescriptionsItem :label="t('admin.overview.configPath')">
          <span class="astro-mono-num text-xs">{{ sysInfo.config_path }}</span>
        </NDescriptionsItem>
        <NDescriptionsItem :label="t('admin.overview.dbPath')">
          <span class="astro-mono-num text-xs">{{ sysInfo.db_path }}</span>
        </NDescriptionsItem>
        <NDescriptionsItem label="Upload Dir">
          <span class="astro-mono-num text-xs">{{ sysInfo.upload_dir }}</span>
        </NDescriptionsItem>
        <NDescriptionsItem label="Log Dir">
          <span class="astro-mono-num text-xs">{{ sysCfg.paths.log_dir }}</span>
        </NDescriptionsItem>
        <NDescriptionsItem label="MCP Server">
          <div class="flex flex-wrap items-center gap-2">
            <NTag
              size="tiny"
              round
              :bordered="false"
              :type="sysInfo.mcp_enabled !== false ? 'success' : 'warning'"
            >
              {{ sysInfo.mcp_enabled !== false ? t('admin.mcp.statusOn') : t('admin.mcp.statusOff') }}
              (/mcp)
            </NTag>
            <NButton
              size="tiny"
              quaternary
              type="primary"
              @click="router.push('/admin/mcp')"
            >
              {{ t('admin.navMcp') }}
            </NButton>
          </div>
        </NDescriptionsItem>
        <NDescriptionsItem label="SSE Clients">
          <span class="astro-mono-num text-xs">{{ sysInfo.sse_clients }}</span>
        </NDescriptionsItem>
      </NDescriptions>
    </NCard>
  </div>
</template>

<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NButton,
  NCard,
  NDescriptions,
  NDescriptionsItem,
  NEmpty,
  NProgress,
  NSpace,
  NSpin,
  NStatistic,
  NTag,
  useMessage,
} from 'naive-ui';
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';

import { fetchSystemInfo, type SystemInfo } from '@/api/admin';
import type { Widget } from '@/canvas/types';
import { formatRpcError } from '@/lib/rpcError';
import WidgetEditModal from '@/pages/settings/WidgetEditModal.vue';
import { useDataSourceStore } from '@/stores/datasources';
import { useProbeStore } from '@/stores/probe';
import { useWidgetStore } from '@/stores/widgets';
import WidgetIcon from '@/widgets/WidgetIcon.vue';
import { categoryOfWidget } from '@/widgets/defaults';
import type { SmartLinkConfig } from '@/widgets/types';

const { t } = useI18n();
const router = useRouter();
const message = useMessage();

const widgetStore = useWidgetStore();
const probeStore = useProbeStore();
const dsStore = useDataSourceStore();

const sysInfo = ref<SystemInfo | null>(null);
const loading = ref(false);
const probingId = ref<number | null>(null);
const editTarget = ref<Widget | null>(null);
const editOpen = ref(false);

async function loadOverview(): Promise<void> {
  loading.value = true;
  try {
    sysInfo.value = await fetchSystemInfo();
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void loadOverview();
});

const linkWidgets = computed(() =>
  widgetStore.widgets
    .filter((w) => w.type === 'link')
    .map((w) => {
      const cfg = (w.config ?? {}) as Partial<SmartLinkConfig>;
      const probeEnabled = cfg.probe?.enabled !== false;
      const ps = probeStore.itemOf(w.id);
      return {
        widget: w,
        title: (cfg.title ?? '').trim() || t('smartlink.defaultTitle'),
        url: (cfg.url ?? '').trim(),
        probeEnabled,
        status: probeEnabled ? (ps?.status ?? 'unknown') : ('disabled' as const),
        latencyMs: ps?.latency_ms ?? -1,
      };
    }),
);

const probedCount = computed(() => linkWidgets.value.filter((l) => l.probeEnabled).length);
const onlineCount = computed(() => linkWidgets.value.filter((l) => l.status === 'ok').length);
const healthPercent = computed(() =>
  probedCount.value > 0 ? Math.round((onlineCount.value / probedCount.value) * 100) : 100,
);

const widgetBreakdown = computed(() => {
  let links = 0;
  let charts = 0;
  let other = 0;
  for (const w of widgetStore.widgets) {
    const c = categoryOfWidget(w.type);
    if (w.type === 'link') links++;
    else if (c === 'data') charts++;
    else other++;
  }
  return { links, charts, other };
});

function formatBytes(bytes: number | undefined): string {
  if (!bytes || bytes <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB'];
  let v = bytes;
  let idx = 0;
  while (v >= 1024 && idx < units.length - 1) {
    v /= 1024;
    idx++;
  }
  return `${v.toFixed(idx === 0 ? 0 : 1)} ${units[idx]}`;
}

function formatUptime(sec: number | undefined): string {
  if (!sec || sec < 0) return '0s';
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (d > 0) return `${d}d ${h}h ${m}m`;
  if (h > 0) return `${h}h ${m}m`;
  return `${m}m ${sec % 60}s`;
}

async function onProbeAll(): Promise<void> {
  try {
    const items = await probeStore.checkAll();
    message.success(t('admin.overview.probeAllDone', { n: items.length }));
    await loadOverview();
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function onProbeOne(id: number, title: string): Promise<void> {
  probingId.value = id;
  try {
    const res = await probeStore.checkWidget(id);
    if (res.item?.status === 'ok') {
      message.success(t('admin.widgets.probeTestOk', { title, ms: res.item.latency_ms }));
    } else {
      message.warning(
        t('admin.widgets.probeTestFail', {
          title,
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

function openEdit(w: Widget): void {
  editTarget.value = w;
  editOpen.value = true;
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
</script>

<template>
  <div class="mx-auto max-w-[1440px] space-y-5">
    <!-- Top 4 KPI Stat Cards -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <NCard
        size="small"
        :bordered="true"
      >
        <div class="flex items-start justify-between">
          <NStatistic
            :label="t('admin.overview.serviceHealth')"
            :value="`${onlineCount} / ${probedCount}`"
          />
          <span class="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-400">
            <Icon
              icon="mdi:heart-pulse"
              width="20"
              height="20"
            />
          </span>
        </div>
        <NProgress
          type="line"
          :percentage="healthPercent"
          :show-indicator="false"
          :height="5"
          :status="healthPercent >= 75 ? 'success' : healthPercent >= 40 ? 'warning' : 'error'"
          class="mt-3"
        />
        <div class="mt-2 text-xs text-[color:var(--astro-text-secondary)]">
          <template v-if="sysInfo && (sysInfo.probe_summary.ok + sysInfo.probe_summary.down) > 0">
            {{
              t('admin.overview.healthBreakdown', {
                ok: sysInfo.probe_summary.ok,
                down: sysInfo.probe_summary.down,
              })
            }}
          </template>
          <template v-else>
            {{ t('admin.overview.noProbed') }}
          </template>
        </div>
      </NCard>

      <NCard
        size="small"
        :bordered="true"
      >
        <div class="flex items-start justify-between">
          <NStatistic
            :label="t('admin.overview.totalWidgets')"
            :value="widgetStore.widgets.length"
          />
          <span class="flex h-9 w-9 items-center justify-center rounded-xl bg-sky-500/15 text-sky-400">
            <Icon
              icon="mdi:widgets-outline"
              width="20"
              height="20"
            />
          </span>
        </div>
        <div class="mt-4 text-xs text-[color:var(--astro-text-secondary)]">
          {{ t('admin.overview.widgetBreakdown', widgetBreakdown) }}
        </div>
      </NCard>

      <NCard
        size="small"
        :bordered="true"
      >
        <div class="flex items-start justify-between">
          <NStatistic
            :label="t('admin.overview.datasources')"
            :value="dsStore.items.length"
          />
          <span class="flex h-9 w-9 items-center justify-center rounded-xl bg-teal-500/15 text-teal-400">
            <Icon
              icon="mdi:database-check-outline"
              width="20"
              height="20"
            />
          </span>
        </div>
        <div class="mt-4 text-xs text-[color:var(--astro-text-secondary)]">
          {{ t('admin.overview.adaptersCount', { n: sysInfo?.adapters?.length ?? dsStore.types.length }) }}
          <span
            v-if="sysInfo?.adapters?.length"
            class="astro-mono-num ml-1 opacity-75"
          >({{ sysInfo.adapters.join(', ') }})</span>
        </div>
      </NCard>

      <NCard
        size="small"
        :bordered="true"
      >
        <div class="flex items-start justify-between">
          <NStatistic
            :label="t('admin.overview.systemRuntime')"
            :value="formatBytes(sysInfo?.db_size_bytes)"
          />
          <span class="flex h-9 w-9 items-center justify-center rounded-xl bg-amber-500/15 text-amber-400">
            <Icon
              icon="mdi:server-outline"
              width="20"
              height="20"
            />
          </span>
        </div>
        <div class="mt-4 flex items-center justify-between text-xs text-[color:var(--astro-text-secondary)]">
          <span>{{ t('admin.overview.uptime', { time: formatUptime(sysInfo?.uptime_sec) }) }}</span>
          <span class="astro-mono-num">SSE: {{ sysInfo?.sse_clients ?? 0 }}</span>
        </div>
      </NCard>
    </div>

    <!-- Quick actions strip -->
    <NCard
      size="small"
      :title="t('admin.overview.quickActions')"
    >
      <NSpace wrap>
        <NButton
          type="primary"
          @click="router.push('/admin/canvas')"
        >
          <template #icon>
            <Icon
              icon="mdi:view-grid-plus-outline"
              width="16"
              height="16"
            />
          </template>
          {{ t('admin.navCanvas') }}
        </NButton>
        <NButton
          secondary
          type="info"
          @click="router.push('/admin/widgets')"
        >
          <template #icon>
            <Icon
              icon="mdi:link-plus"
              width="16"
              height="16"
            />
          </template>
          {{ t('admin.navWidgets') }}
        </NButton>
        <NButton
          secondary
          @click="router.push('/admin/datasources')"
        >
          <template #icon>
            <Icon
              icon="mdi:database-plus-outline"
              width="16"
              height="16"
            />
          </template>
          {{ t('admin.navDatasources') }}
        </NButton>
        <NButton
          secondary
          @click="router.push('/admin/appearance')"
        >
          <template #icon>
            <Icon
              icon="mdi:palette-outline"
              width="16"
              height="16"
            />
          </template>
          {{ t('admin.navAppearance') }}
        </NButton>
        <NButton
          secondary
          @click="router.push('/admin/mcp')"
        >
          <template #icon>
            <Icon
              icon="mdi:robot-outline"
              width="16"
              height="16"
            />
          </template>
          {{ t('admin.navMcp') }}
        </NButton>
        <NButton
          secondary
          @click="router.push('/admin/system')"
        >
          <template #icon>
            <Icon
              icon="mdi:backup-restore"
              width="16"
              height="16"
            />
          </template>
          {{ t('admin.navSystem') }}
        </NButton>
      </NSpace>
    </NCard>

    <!-- Service Reachability Grid -->
    <NCard
      size="small"
      :title="t('admin.overview.serviceMonitorTitle')"
    >
      <template #header-extra>
        <NSpace size="small">
          <NButton
            size="small"
            type="primary"
            secondary
            :loading="probeStore.checking"
            @click="onProbeAll"
          >
            <template #icon>
              <Icon
                icon="mdi:radar"
                width="16"
                height="16"
              />
            </template>
            {{ probeStore.checking ? t('admin.overview.probing') : t('admin.overview.probeAll') }}
          </NButton>
          <NButton
            size="small"
            quaternary
            :loading="loading"
            @click="loadOverview"
          >
            <template #icon>
              <Icon
                icon="mdi:refresh"
                width="16"
                height="16"
              />
            </template>
            {{ t('admin.refresh') }}
          </NButton>
        </NSpace>
      </template>

      <div
        v-if="linkWidgets.length > 0"
        class="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-3"
      >
        <div
          v-for="item in linkWidgets"
          :key="item.widget.id"
          class="flex items-center gap-3 rounded-xl border border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-card)] p-3 transition hover:border-sky-400/35"
        >
          <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-white/15 bg-white/[0.12]">
            <WidgetIcon
              :type="item.widget.icon_type"
              :value="item.widget.icon_value"
              size="22px"
              fallback="mdi:web"
            />
          </div>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <a
                :href="item.url"
                target="_blank"
                rel="noopener noreferrer"
                class="truncate text-sm font-semibold text-[color:var(--astro-text-primary)] no-underline hover:text-[color:var(--astro-accent)]"
              >
                {{ item.title }}
              </a>
              <NTag
                size="tiny"
                round
                :bordered="false"
                :type="
                  item.status === 'ok'
                    ? 'success'
                    : item.status === 'down'
                      ? 'error'
                      : 'default'
                "
              >
                <template v-if="item.status === 'ok'">
                  {{ t('admin.statusOnline') }}
                </template>
                <template v-else-if="item.status === 'down'">
                  {{ t('admin.statusOffline') }}
                </template>
                <template v-else-if="item.status === 'disabled'">
                  {{ t('admin.statusDisabled') }}
                </template>
                <template v-else>
                  {{ t('admin.statusUnknown') }}
                </template>
              </NTag>
            </div>
            <div class="astro-mono-num truncate text-[11px] text-[color:var(--astro-text-secondary)]">
              {{ item.url }}
            </div>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <NButton
              size="tiny"
              quaternary
              circle
              :loading="probingId === item.widget.id"
              :title="t('admin.widgets.testNow')"
              @click="onProbeOne(item.widget.id, item.title)"
            >
              <template #icon>
                <Icon
                  icon="mdi:radar"
                  width="15"
                  height="15"
                />
              </template>
            </NButton>
            <NButton
              size="tiny"
              quaternary
              circle
              :title="t('widget.edit')"
              @click="openEdit(item.widget)"
            >
              <template #icon>
                <Icon
                  icon="mdi:pencil-outline"
                  width="15"
                  height="15"
                />
              </template>
            </NButton>
          </div>
        </div>
      </div>
      <NEmpty
        v-else
        :description="t('home.empty')"
      />
    </NCard>

    <!-- System Runtime Diagnostics -->
    <NCard
      size="small"
      :title="t('admin.overview.diagnostics')"
    >
      <NSpin :show="loading && !sysInfo">
        <NDescriptions
          v-if="sysInfo"
          label-placement="left"
          bordered
          size="small"
          :column="2"
        >
          <NDescriptionsItem :label="t('admin.overview.version')">
            <span class="astro-mono-num">{{ sysInfo.version }} ({{ sysInfo.commit?.slice(0, 7) }})</span>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('admin.overview.goVersion')">
            <span class="astro-mono-num">{{ sysInfo.go_version }} · {{ sysInfo.os }}/{{ sysInfo.arch }}</span>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('admin.overview.dbSize')">
            <span class="astro-mono-num">{{ formatBytes(sysInfo.db_size_bytes) }}</span>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('admin.overview.uploadStorage')">
            <span class="astro-mono-num">{{ sysInfo.upload_count }} files · {{ formatBytes(sysInfo.upload_bytes) }}</span>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('admin.overview.metricSamples')">
            <span class="astro-mono-num">{{ sysInfo.metric_sample_count.toLocaleString() }}</span>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('admin.overview.memAlloc')">
            <span class="astro-mono-num">{{ formatBytes(sysInfo.mem_alloc_bytes) }} · {{ sysInfo.goroutines }} goroutines</span>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('admin.overview.configPath')">
            <span class="astro-mono-num text-xs">{{ sysInfo.config_path }}</span>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('admin.overview.dbPath')">
            <span class="astro-mono-num text-xs">{{ sysInfo.db_path }}</span>
          </NDescriptionsItem>
        </NDescriptions>
      </NSpin>
    </NCard>

    <WidgetEditModal
      :widget="editTarget"
      :open="editOpen"
      @close="editOpen = false"
      @submit="onEditSubmit"
    />
  </div>
</template>

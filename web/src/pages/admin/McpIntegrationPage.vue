<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NAlert,
  NButton,
  NCard,
  NForm,
  NFormItem,
  NInput,
  NSpace,
  NSpin,
  NSwitch,
  NTabPane,
  NTabs,
  NTag,
  useMessage,
} from 'naive-ui';
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import {
  fetchMCPInfo,
  testMCPTool,
  updateSystemConfig,
  type MCPInfoPayload,
} from '@/api/admin';
import { formatRpcError } from '@/lib/rpcError';

const { t } = useI18n();
const message = useMessage();

const loading = ref(false);
const saving = ref(false);
const info = ref<MCPInfoPayload | null>(null);
const enabled = ref(true);
const apiKey = ref('');

const testingTool = ref<string | null>(null);
const testOutput = ref<string>('');
const iconSearchQuery = ref('docker');

const origin = computed(() =>
  typeof window !== 'undefined' && window.location?.origin
    ? window.location.origin
    : 'http://192.168.10.101:8080',
);

const streamableUrl = computed(() => `${origin.value}${info.value?.streamable_path || '/mcp'}`);
const sseUrl = computed(() => `${origin.value}${info.value?.sse_path || '/mcp/sse'}`);

const hasKey = computed(() => apiKey.value.trim().length > 0);

const cursorJsonSnippet = computed(() => {
  const headers = hasKey.value
    ? { Authorization: `Bearer ${apiKey.value.trim()}` }
    : undefined;
  return JSON.stringify(
    {
      mcpServers: {
        astrolabe: {
          url: streamableUrl.value,
          ...(headers ? { headers } : {}),
        },
      },
    },
    null,
    2,
  );
});

const claudeCodeSnippet = computed(() => {
  if (hasKey.value) {
    return `claude mcp add --transport http astrolabe "${streamableUrl.value}" \\\n  --header "Authorization: Bearer ${apiKey.value.trim()}"`;
  }
  return `claude mcp add --transport http astrolabe "${streamableUrl.value}"`;
});

const sseSnippet = computed(() => {
  const headers = hasKey.value
    ? { Authorization: `Bearer ${apiKey.value.trim()}` }
    : undefined;
  return JSON.stringify(
    {
      mcpServers: {
        astrolabe: {
          type: 'sse',
          url: sseUrl.value,
          ...(headers ? { headers } : {}),
        },
      },
    },
    null,
    2,
  );
});

const curlSnippet = computed(() => {
  const auth = hasKey.value ? ` \\\n  -H "Authorization: Bearer ${apiKey.value.trim()}"` : '';
  return `curl -sS -X POST "${streamableUrl.value}" \\\n  -H "Content-Type: application/json"${auth} \\\n  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_network_inventory","arguments":{}}}'`;
});

async function loadInfo(): Promise<void> {
  loading.value = true;
  try {
    const res = await fetchMCPInfo();
    info.value = res;
    enabled.value = res.enabled;
    apiKey.value = res.api_key ?? '';
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadInfo());

async function saveMCPSettings(): Promise<void> {
  saving.value = true;
  try {
    await updateSystemConfig({
      mcp_enabled: enabled.value,
      mcp_api_key: apiKey.value.trim(),
    });
    await loadInfo();
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    saving.value = false;
  }
}

function generateRandomKey(): void {
  const bytes = new Uint8Array(18);
  if (typeof crypto !== 'undefined' && crypto.getRandomValues) {
    crypto.getRandomValues(bytes);
  } else {
    for (let i = 0; i < bytes.length; i++) bytes[i] = Math.floor(Math.random() * 256);
  }
  apiKey.value = `astro_${Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')}`;
}

async function copyText(text: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text);
    message.success(t('admin.copySuccess'));
  } catch {
    message.info(text);
  }
}

async function runToolPreview(name: string, args: Record<string, unknown> = {}): Promise<void> {
  testingTool.value = name;
  try {
    const res = await testMCPTool(name, args);
    testOutput.value = JSON.stringify(res, null, 2);
  } catch (err) {
    testOutput.value = `Error: ${formatRpcError(err, t)}`;
  } finally {
    testingTool.value = null;
  }
}
</script>

<template>
  <div class="mx-auto max-w-[1200px] space-y-5">
    <!-- Status & Endpoint Config -->
    <NCard
      size="small"
      :title="t('admin.mcp.title')"
    >
      <template #header-extra>
        <NSpace size="small">
          <NTag
            size="small"
            round
            :bordered="false"
            :type="enabled ? 'success' : 'warning'"
          >
            {{ enabled ? t('admin.mcp.statusOn') : t('admin.mcp.statusOff') }}
          </NTag>
          <NTag
            v-if="info"
            size="small"
            round
            :bordered="false"
            type="info"
          >
            MCP {{ info.protocol_version }}
          </NTag>
        </NSpace>
      </template>

      <NSpin :show="loading && !info">
        <NAlert
          type="info"
          size="small"
          class="mb-4"
        >
          {{ t('admin.mcp.intro') }}
        </NAlert>

        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <!-- Endpoints -->
          <div class="space-y-3 rounded-xl border border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-card)] p-4">
            <div class="text-xs font-semibold uppercase tracking-wider text-[color:var(--astro-text-secondary)]">
              {{ t('admin.mcp.endpointsTitle') }}
            </div>

            <div class="space-y-1">
              <div class="flex items-center justify-between text-xs text-[color:var(--astro-text-secondary)]">
                <span>Streamable HTTP ({{ t('admin.mcp.recommended') }})</span>
                <NButton
                  size="tiny"
                  quaternary
                  type="primary"
                  @click="copyText(streamableUrl)"
                >
                  {{ t('admin.assets.copyUrl') }}
                </NButton>
              </div>
              <div class="mcp-endpoint-box astro-mono-num rounded-lg px-3 py-2 text-xs text-sky-300">
                {{ streamableUrl }}
              </div>
            </div>

            <div class="space-y-1">
              <div class="flex items-center justify-between text-xs text-[color:var(--astro-text-secondary)]">
                <span>Legacy HTTP + SSE</span>
                <NButton
                  size="tiny"
                  quaternary
                  type="primary"
                  @click="copyText(sseUrl)"
                >
                  {{ t('admin.assets.copyUrl') }}
                </NButton>
              </div>
              <div class="mcp-endpoint-box astro-mono-num rounded-lg px-3 py-2 text-xs text-slate-200">
                {{ sseUrl }}
              </div>
            </div>
          </div>

          <!-- Access Control -->
          <div class="rounded-xl border border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-card)] p-4">
            <NForm
              label-placement="top"
              size="small"
            >
              <NFormItem
                :label="t('admin.mcp.enableSwitch')"
                label-placement="left"
              >
                <NSwitch v-model:value="enabled" />
              </NFormItem>

              <NFormItem :label="t('admin.mcp.apiKeyLabel')">
                <div class="flex w-full items-center gap-2">
                  <NInput
                    v-model:value="apiKey"
                    type="password"
                    show-password-on="click"
                    clearable
                    :placeholder="t('admin.mcp.apiKeyPlaceholder')"
                  />
                  <NButton
                    size="small"
                    secondary
                    @click="generateRandomKey"
                  >
                    {{ t('admin.mcp.generateKey') }}
                  </NButton>
                </div>
              </NFormItem>

              <div class="flex justify-end">
                <NButton
                  type="primary"
                  size="small"
                  :loading="saving"
                  @click="saveMCPSettings"
                >
                  <template #icon>
                    <Icon
                      icon="mdi:content-save-outline"
                      width="15"
                      height="15"
                    />
                  </template>
                  {{ t('widgetEdit.save') }}
                </NButton>
              </div>
            </NForm>
          </div>
        </div>
      </NSpin>
    </NCard>

    <!-- Client Config Snippets -->
    <NCard
      size="small"
      :title="t('admin.mcp.snippetsTitle')"
    >
      <NTabs
        type="line"
        size="small"
      >
        <NTabPane
          name="cursor"
          tab="Antigravity / Cursor / Windsurf"
        >
          <div class="mcp-code-box relative rounded-xl p-3">
            <NButton
              size="tiny"
              secondary
              class="!absolute right-3 top-3"
              @click="copyText(cursorJsonSnippet)"
            >
              {{ t('admin.mcp.copySnippet') }}
            </NButton>
            <pre class="astro-mono-num overflow-x-auto pr-20 text-xs leading-relaxed text-slate-100"><code>{{ cursorJsonSnippet }}</code></pre>
          </div>
        </NTabPane>

        <NTabPane
          name="claude"
          tab="Claude Code CLI"
        >
          <div class="mcp-code-box relative rounded-xl p-3">
            <NButton
              size="tiny"
              secondary
              class="!absolute right-3 top-3"
              @click="copyText(claudeCodeSnippet)"
            >
              {{ t('admin.mcp.copySnippet') }}
            </NButton>
            <pre class="astro-mono-num overflow-x-auto pr-20 text-xs leading-relaxed text-slate-100"><code>{{ claudeCodeSnippet }}</code></pre>
          </div>
        </NTabPane>

        <NTabPane
          name="sse"
          tab="Legacy SSE"
        >
          <div class="mcp-code-box relative rounded-xl p-3">
            <NButton
              size="tiny"
              secondary
              class="!absolute right-3 top-3"
              @click="copyText(sseSnippet)"
            >
              {{ t('admin.mcp.copySnippet') }}
            </NButton>
            <pre class="astro-mono-num overflow-x-auto pr-20 text-xs leading-relaxed text-slate-100"><code>{{ sseSnippet }}</code></pre>
          </div>
        </NTabPane>

        <NTabPane
          name="curl"
          tab="curl"
        >
          <div class="mcp-code-box relative rounded-xl p-3">
            <NButton
              size="tiny"
              secondary
              class="!absolute right-3 top-3"
              @click="copyText(curlSnippet)"
            >
              {{ t('admin.mcp.copySnippet') }}
            </NButton>
            <pre class="astro-mono-num overflow-x-auto pr-20 text-xs leading-relaxed text-slate-100"><code>{{ curlSnippet }}</code></pre>
          </div>
        </NTabPane>
      </NTabs>
    </NCard>

    <!-- Built-in Live Tester -->
    <NCard
      size="small"
      :title="t('admin.mcp.testerTitle')"
    >
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <NButton
          size="small"
          type="primary"
          secondary
          :loading="testingTool === 'get_network_inventory'"
          @click="runToolPreview('get_network_inventory')"
        >
          get_network_inventory
        </NButton>
        <NButton
          size="small"
          secondary
          :loading="testingTool === 'list_apps'"
          @click="runToolPreview('list_apps')"
        >
          list_apps
        </NButton>
        <NButton
          size="small"
          secondary
          :loading="testingTool === 'get_dashboard_layout'"
          @click="runToolPreview('get_dashboard_layout')"
        >
          get_dashboard_layout
        </NButton>
        <div class="flex items-center gap-1.5">
          <NInput
            v-model:value="iconSearchQuery"
            size="small"
            class="w-32"
            placeholder="docker"
          />
          <NButton
            size="small"
            secondary
            :loading="testingTool === 'search_icons'"
            @click="runToolPreview('search_icons', { query: iconSearchQuery, limit: 12 })"
          >
            search_icons
          </NButton>
        </div>
      </div>

      <div
        v-if="testOutput"
        class="mcp-code-box max-h-80 overflow-auto rounded-xl p-3"
      >
        <pre class="astro-mono-num whitespace-pre-wrap text-[11px] leading-relaxed text-slate-100">{{ testOutput }}</pre>
      </div>
      <div
        v-else
        class="rounded-xl border border-dashed border-[color:var(--astro-admin-border)] py-6 text-center text-xs text-[color:var(--astro-text-secondary)]"
      >
        {{ t('admin.mcp.testerHint') }}
      </div>
    </NCard>

    <!-- Registered Tools & Resources Reference -->
    <NCard
      v-if="info"
      size="small"
      :title="t('admin.mcp.toolsTitle', { n: info.tools.length })"
    >
      <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
        <div
          v-for="tool in info.tools"
          :key="tool.name"
          class="rounded-xl border border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-card)] p-3.5"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="mcp-tool-name astro-mono-num text-xs font-semibold">
              {{ tool.name }}
            </span>
            <NTag
              size="tiny"
              round
              :bordered="false"
            >
              Tool
            </NTag>
          </div>
          <p class="mt-1.5 text-xs leading-relaxed text-[color:var(--astro-text-secondary)]">
            {{ tool.description }}
          </p>
        </div>
      </div>

      <div
        v-if="info.resources.length > 0"
        class="mt-4 space-y-2 border-t border-[color:var(--astro-admin-border)] pt-4"
      >
        <div class="text-xs font-semibold text-[color:var(--astro-text-secondary)]">
          MCP Resources ({{ info.resources.length }})
        </div>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-3">
          <div
            v-for="res in info.resources"
            :key="res.uri"
            class="mcp-resource-card rounded-lg border border-[color:var(--astro-admin-border)] p-2.5"
          >
            <div class="mcp-resource-uri astro-mono-num truncate text-xs font-medium">
              {{ res.uri }}
            </div>
            <div class="mt-1 text-[11px] text-[color:var(--astro-text-secondary)]">
              {{ res.description }}
            </div>
          </div>
        </div>
      </div>
    </NCard>
  </div>
</template>

<style scoped>
.mcp-endpoint-box,
.mcp-code-box {
  background: rgba(10, 15, 28, 0.86);
  border: 1px solid rgba(148, 163, 184, 0.2);
}

.mcp-tool-name {
  color: var(--astro-accent);
}

.mcp-resource-card {
  background: rgba(255, 255, 255, 0.03);
}

.mcp-resource-uri {
  color: #34d399;
}

:root[data-theme='light'] .mcp-resource-card {
  background: rgba(15, 23, 42, 0.03);
}

:root[data-theme='light'] .mcp-resource-uri {
  color: #047857;
}
</style>

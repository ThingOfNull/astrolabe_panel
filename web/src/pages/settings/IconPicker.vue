<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { NButton, NEmpty, NInput, NPopconfirm, NSpin, NTabPane, NTabs, useMessage } from 'naive-ui';
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { httpDeleteUpload, httpListUploads, httpUpload, type UploadedFileRef } from '@/api/httpUpload';
import { getRpc } from '@/api/jsonrpc';
import { formatRpcError } from '@/lib/rpcError';
import WidgetIcon from '@/widgets/WidgetIcon.vue';

const { t } = useI18n();
const message = useMessage();

interface Props {
  modelValue: { icon_type: 'ICONIFY' | 'REMOTE' | 'INTERNAL'; icon_value: string };
}
const props = defineProps<Props>();
const emit = defineEmits<{
  'update:modelValue': [value: Props['modelValue']];
}>();

const tab = computed({
  get: () => props.modelValue.icon_type,
  set: (v) =>
    emit('update:modelValue', { icon_type: v, icon_value: props.modelValue.icon_value }),
});

const value = computed({
  get: () => props.modelValue.icon_value,
  set: (v) =>
    emit('update:modelValue', { icon_type: props.modelValue.icon_type, icon_value: v }),
});

// ---- ICONIFY search ----
const query = ref('');
const searching = ref(false);
const searchResults = ref<string[]>([]);
let searchTimer: ReturnType<typeof setTimeout> | null = null;

const POPULAR_ICONS = [
  'mdi:nas',
  'mdi:server-network',
  'mdi:router-wireless',
  'mdi:docker',
  'mdi:home-assistant',
  'mdi:harddisk',
  'mdi:cloud-outline',
  'mdi:shield-lock-outline',
  'simple-icons:qbittorrent',
  'simple-icons:transmission',
  'simple-icons:jellyfin',
  'simple-icons:portainer',
  'simple-icons:syncthing',
  'simple-icons:truenas',
  'simple-icons:netdata',
  'simple-icons:grafana',
  'simple-icons:prometheus',
  'simple-icons:nextcloud',
];

async function runSearch(): Promise<void> {
  if (query.value.trim().length < 2) {
    searchResults.value = [];
    return;
  }
  searching.value = true;
  try {
    const r = await getRpc().call<{ icons: string[]; total: number }>('iconify.search', {
      query: query.value.trim(),
      limit: 60,
    });
    searchResults.value = r.icons ?? [];
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    searching.value = false;
  }
}

watch(query, () => {
  if (searchTimer) clearTimeout(searchTimer);
  searchTimer = setTimeout(() => void runSearch(), 280);
});

onBeforeUnmount(() => {
  if (searchTimer) {
    clearTimeout(searchTimer);
    searchTimer = null;
  }
});

const visibleIcons = computed(() =>
  query.value.trim().length >= 2 ? searchResults.value : POPULAR_ICONS,
);

// ---- INTERNAL uploads ----
const uploads = ref<UploadedFileRef[]>([]);
const uploading = ref(false);
const fileInputRef = ref<HTMLInputElement | null>(null);

async function refreshUploads(): Promise<void> {
  try {
    const r = await httpListUploads();
    uploads.value = r.items ?? [];
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function onUploadFile(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  uploading.value = true;
  try {
    if (file.size > 1 << 20) {
      throw new Error(t('iconPicker.tooLarge'));
    }
    const r = await httpUpload('icon', file);
    await refreshUploads();
    value.value = r.name;
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    uploading.value = false;
    input.value = '';
  }
}

async function onDeleteUpload(name: string): Promise<void> {
  try {
    await httpDeleteUpload(name);
    await refreshUploads();
    if (value.value === name || value.value.endsWith('/' + name)) {
      value.value = '';
    }
    message.success(t('admin.deleteSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

watch(
  () => tab.value,
  (tVal) => {
    if (tVal === 'INTERNAL' && uploads.value.length === 0) {
      void refreshUploads();
    }
  },
  { immediate: true },
);
</script>

<template>
  <div class="space-y-3 rounded-xl border border-[color:var(--astro-admin-border)] p-4">
    <!-- Live icon preview + direct value input -->
    <div class="flex items-center gap-3">
      <div class="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl border border-[color:var(--astro-admin-border)] bg-white/[0.1]">
        <WidgetIcon
          :type="tab"
          :value="value"
          size="28px"
        />
      </div>
      <div class="min-w-0 flex-1">
        <div class="mb-1 text-xs text-[color:var(--astro-text-secondary)]">
          {{ t('iconPicker.currentIcon') }}
        </div>
        <NInput
          v-model:value="value"
          size="small"
          :placeholder="
            tab === 'ICONIFY'
              ? t('iconPicker.placeholderIconify')
              : tab === 'INTERNAL'
                ? t('iconPicker.placeholderInternal')
                : t('iconPicker.placeholderRemote')
          "
        />
      </div>
    </div>

    <NTabs
      v-model:value="tab"
      type="segment"
      size="small"
    >
      <NTabPane
        name="ICONIFY"
        :tab="t('iconPicker.tabIconify')"
      >
        <div class="space-y-2.5 pt-2">
          <NInput
            v-model:value="query"
            size="small"
            clearable
            :placeholder="t('iconPicker.searchPlaceholder')"
          >
            <template #prefix>
              <Icon
                icon="mdi:magnify"
                width="15"
                height="15"
              />
            </template>
          </NInput>

          <NSpin :show="searching">
            <div
              v-if="visibleIcons.length > 0"
              class="grid max-h-52 grid-cols-6 gap-1.5 overflow-y-auto rounded-lg border border-[color:var(--astro-admin-border)] p-2"
            >
              <button
                v-for="ic in visibleIcons"
                :key="ic"
                type="button"
                class="flex h-14 flex-col items-center justify-center gap-1 rounded-lg border px-1 transition hover:border-sky-400/50 hover:bg-sky-500/10"
                :class="
                  value === ic
                    ? 'border-sky-400 bg-sky-500/15 text-sky-300'
                    : 'border-transparent text-[color:var(--astro-text-primary)]'
                "
                :title="ic"
                @click="value = ic"
              >
                <Icon
                  :icon="ic"
                  width="22"
                  height="22"
                />
                <span class="max-w-full truncate text-[10px] text-[color:var(--astro-text-secondary)]">
                  {{ ic.split(':')[1] || ic }}
                </span>
              </button>
            </div>
            <NEmpty
              v-else
              size="small"
              :description="t('home.commandEmpty')"
              class="py-4"
            />
          </NSpin>
        </div>
      </NTabPane>

      <NTabPane
        name="INTERNAL"
        :tab="t('iconPicker.tabInternal')"
      >
        <div class="space-y-2.5 pt-2">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs text-[color:var(--astro-text-secondary)]">
              {{ t('iconPicker.uploadHint') }}
            </span>
            <NButton
              size="small"
              type="primary"
              secondary
              :loading="uploading"
              @click="fileInputRef?.click()"
            >
              <template #icon>
                <Icon
                  icon="mdi:upload"
                  width="15"
                  height="15"
                />
              </template>
              {{ t('iconPicker.pickUpload') }}
            </NButton>
            <input
              ref="fileInputRef"
              type="file"
              class="hidden"
              accept="image/svg+xml,image/png,image/jpeg,image/webp,image/gif"
              @change="onUploadFile"
            >
          </div>

          <div
            v-if="uploads.length > 0"
            class="grid max-h-52 grid-cols-5 gap-2 overflow-y-auto rounded-lg border border-[color:var(--astro-admin-border)] p-2"
          >
            <div
              v-for="item in uploads"
              :key="item.name"
              class="group relative flex h-16 flex-col items-center justify-center rounded-lg border p-1 transition"
              :class="
                value === item.name || value === item.url
                  ? 'border-sky-400 bg-sky-500/15'
                  : 'border-transparent hover:border-[color:var(--astro-admin-border)] hover:bg-white/[0.04]'
              "
            >
              <button
                type="button"
                class="flex h-full w-full flex-col items-center justify-center gap-1"
                :title="item.name"
                @click="value = item.name"
              >
                <img
                  :src="item.url"
                  class="h-7 w-7 object-contain"
                  :alt="item.name"
                >
                <span class="astro-mono-num max-w-full truncate text-[10px] text-[color:var(--astro-text-secondary)]">
                  {{ item.name.slice(0, 8) }}
                </span>
              </button>
              <NPopconfirm @positive-click="onDeleteUpload(item.name)">
                <template #trigger>
                  <button
                    type="button"
                    class="absolute right-0.5 top-0.5 hidden rounded bg-rose-600/90 p-0.5 text-white group-hover:block"
                    :title="t('iconPicker.delete')"
                  >
                    <Icon
                      icon="mdi:close"
                      width="11"
                      height="11"
                    />
                  </button>
                </template>
                {{ t('admin.assets.deleteUnusedConfirm') }}
              </NPopconfirm>
            </div>
          </div>
          <NEmpty
            v-else
            size="small"
            :description="t('admin.assets.empty')"
            class="py-4"
          />
        </div>
      </NTabPane>

      <NTabPane
        name="REMOTE"
        :tab="t('iconPicker.tabRemote')"
      >
        <div class="pt-2 text-xs text-[color:var(--astro-text-secondary)]">
          {{ t('iconPicker.placeholderRemote') }}
        </div>
      </NTabPane>
    </NTabs>
  </div>
</template>

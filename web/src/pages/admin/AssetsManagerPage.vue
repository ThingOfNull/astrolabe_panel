<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NButton,
  NCard,
  NEmpty,
  NImage,
  NInput,
  NPopconfirm,
  NRadioButton,
  NRadioGroup,
  NSpace,
  NSpin,
  NTag,
  useMessage,
} from 'naive-ui';
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import {
  httpDeleteUpload,
  httpListUploads,
  httpUpload,
  type UploadedFileRef,
} from '@/api/httpUpload';
import { formatRpcError } from '@/lib/rpcError';
import { useBoardStore } from '@/stores/board';

const { t } = useI18n();
const message = useMessage();
const boardStore = useBoardStore();

const items = ref<UploadedFileRef[]>([]);
const loading = ref(false);
const uploading = ref(false);
const filterMode = ref<'all' | 'in_use' | 'unused'>('all');
const search = ref('');
const iconInputRef = ref<HTMLInputElement | null>(null);
const wpInputRef = ref<HTMLInputElement | null>(null);

async function loadAssets(): Promise<void> {
  loading.value = true;
  try {
    const res = await httpListUploads();
    items.value = res.items ?? [];
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    loading.value = false;
  }
}

onMounted(() => void loadAssets());

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase();
  return items.value.filter((it) => {
    if (filterMode.value === 'in_use' && !it.in_use) return false;
    if (filterMode.value === 'unused' && it.in_use) return false;
    if (q && !it.name.toLowerCase().includes(q)) return false;
    return true;
  });
});

function formatBytes(n: number | undefined): string {
  if (!n || n <= 0) return '—';
  const units = ['B', 'KB', 'MB', 'GB'];
  let v = n;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

async function onUpload(kind: 'icon' | 'wallpaper', ev: Event): Promise<void> {
  const input = ev.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  uploading.value = true;
  try {
    await httpUpload(kind, file);
    message.success(t('admin.saveSuccess'));
    await loadAssets();
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    uploading.value = false;
    input.value = '';
  }
}

async function onDelete(name: string): Promise<void> {
  try {
    await httpDeleteUpload(name);
    message.success(t('admin.deleteSuccess'));
    await loadAssets();
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function setAsWallpaper(url: string): Promise<void> {
  try {
    await boardStore.update({
      theme: 'custom_image',
      wallpaper: url,
    });
    message.success(t('admin.saveSuccess'));
    await loadAssets();
  } catch (err) {
    message.error(formatRpcError(err, t));
  }
}

async function copyUrl(url: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(url);
    message.success(t('admin.copySuccess'));
  } catch {
    message.info(url);
  }
}
</script>

<template>
  <div class="mx-auto max-w-[1440px] space-y-4">
    <NCard
      size="small"
      :title="t('admin.assets.title')"
    >
      <template #header-extra>
        <NSpace size="small">
          <NButton
            size="small"
            secondary
            :loading="uploading"
            @click="iconInputRef?.click()"
          >
            <template #icon>
              <Icon
                icon="mdi:emoticon-outline"
                width="15"
                height="15"
              />
            </template>
            {{ t('admin.assets.uploadIcon') }}
          </NButton>
          <NButton
            size="small"
            type="primary"
            :loading="uploading"
            @click="wpInputRef?.click()"
          >
            <template #icon>
              <Icon
                icon="mdi:image-plus"
                width="15"
                height="15"
              />
            </template>
            {{ t('admin.assets.uploadWallpaper') }}
          </NButton>
          <input
            ref="iconInputRef"
            type="file"
            class="hidden"
            accept="image/svg+xml,image/png,image/jpeg,image/webp,image/gif"
            @change="onUpload('icon', $event)"
          >
          <input
            ref="wpInputRef"
            type="file"
            class="hidden"
            accept="image/jpeg,image/png,image/webp,image/gif"
            @change="onUpload('wallpaper', $event)"
          >
        </NSpace>
      </template>

      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <NSpace>
          <NInput
            v-model:value="search"
            size="small"
            clearable
            class="w-60"
            :placeholder="t('admin.assets.searchPlaceholder')"
          />
          <NRadioGroup
            v-model:value="filterMode"
            size="small"
          >
            <NRadioButton value="all">
              {{ t('admin.assets.filterAll') }} ({{ items.length }})
            </NRadioButton>
            <NRadioButton value="in_use">
              {{ t('admin.assets.filterInUse') }}
            </NRadioButton>
            <NRadioButton value="unused">
              {{ t('admin.assets.filterUnused') }}
            </NRadioButton>
          </NRadioGroup>
        </NSpace>
        <NButton
          size="small"
          quaternary
          :loading="loading"
          @click="loadAssets"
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
      </div>

      <NSpin :show="loading">
        <div
          v-if="filtered.length > 0"
          class="grid grid-cols-1 gap-4 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4"
        >
          <div
            v-for="item in filtered"
            :key="item.name"
            class="overflow-hidden rounded-xl border border-[color:var(--astro-admin-border)] bg-[color:var(--astro-admin-card)]"
          >
            <div class="flex h-36 items-center justify-center bg-white/[0.06] p-2">
              <NImage
                :src="item.url"
                :alt="item.name"
                object-fit="contain"
                height="120"
              />
            </div>
            <div class="space-y-2 p-3">
              <div class="flex items-center justify-between gap-2">
                <span
                  class="astro-mono-num truncate text-xs font-medium"
                  :title="item.name"
                >
                  {{ item.name }}
                </span>
                <NTag
                  size="tiny"
                  round
                  :bordered="false"
                  :type="item.in_use ? 'success' : 'default'"
                >
                  {{ item.in_use ? t('admin.assets.inUse') : t('admin.assets.unused') }}
                </NTag>
              </div>
              <div class="flex items-center justify-between text-[11px] text-[color:var(--astro-text-secondary)]">
                <span class="astro-mono-num">{{ formatBytes(item.size) }}</span>
                <span
                  v-if="item.used_by?.length"
                  class="truncate"
                  :title="item.used_by.join(', ')"
                >
                  {{ item.used_by.join(', ') }}
                </span>
              </div>
              <div class="flex items-center justify-between gap-1 pt-1">
                <NButton
                  size="tiny"
                  secondary
                  @click="setAsWallpaper(item.url)"
                >
                  {{ t('admin.assets.setWallpaper') }}
                </NButton>
                <NSpace size="small">
                  <NButton
                    size="tiny"
                    quaternary
                    @click="copyUrl(item.url)"
                  >
                    {{ t('admin.assets.copyUrl') }}
                  </NButton>
                  <NPopconfirm @positive-click="onDelete(item.name)">
                    <template #trigger>
                      <NButton
                        size="tiny"
                        quaternary
                        type="error"
                      >
                        {{ t('widget.delete') }}
                      </NButton>
                    </template>
                    {{
                      item.in_use
                        ? t('admin.assets.deleteInUseWarn', { refs: item.used_by?.join(', ') ?? '' })
                        : t('admin.assets.deleteUnusedConfirm')
                    }}
                  </NPopconfirm>
                </NSpace>
              </div>
            </div>
          </div>
        </div>
        <NEmpty
          v-else
          :description="t('admin.assets.empty')"
        />
      </NSpin>
    </NCard>
  </div>
</template>

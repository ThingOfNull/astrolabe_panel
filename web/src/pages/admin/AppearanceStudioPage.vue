<script setup lang="ts">
import { Icon } from '@iconify/vue';
import {
  NButton,
  NCard,
  NColorPicker,
  NForm,
  NFormItem,
  NInput,
  NRadioButton,
  NRadioGroup,
  NSelect,
  NSlider,
  NTag,
  useMessage,
} from 'naive-ui';
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { httpListUploads, httpUpload, type UploadedFileRef } from '@/api/httpUpload';
import {
  THEME_PRESETS,
  defaultCustomVars,
  parseHexColor,
  type CustomThemeVars,
  type GlassTintMode,
  type ThemePreset,
} from '@/composables/useTheme';
import { formatRpcError } from '@/lib/rpcError';
import { useBoardStore, type Board } from '@/stores/board';

const { t, locale } = useI18n();
const message = useMessage();
const boardStore = useBoardStore();

type BoardThemeDraft = 'dark' | 'light' | 'custom' | 'custom_image';

const draftName = ref('');
const draftGrid = ref(10);
const draftTheme = ref<BoardThemeDraft>('dark');
const draftWallpaper = ref('');
const draftCustom = ref<CustomThemeVars>(defaultCustomVars());

const saving = ref(false);
const uploading = ref(false);
const uploadedAssets = ref<UploadedFileRef[]>([]);
const fileInputRef = ref<HTMLInputElement | null>(null);

const WALLPAPER_UPLOAD_MAX_BYTES = 32 * 1024 * 1024;

function normalizeTheme(s: string | undefined): BoardThemeDraft {
  if (s === 'light' || s === 'custom' || s === 'custom_image') return s;
  return 'dark';
}

function hydrateFromBoard(): void {
  const b = boardStore.board;
  if (!b) return;
  draftName.value = b.name;
  draftGrid.value = b.grid_base_unit || 10;
  draftTheme.value = normalizeTheme(b.theme);
  draftWallpaper.value = b.wallpaper ?? '';
  if (b.theme_custom) {
    try {
      draftCustom.value = {
        ...defaultCustomVars(),
        ...(JSON.parse(b.theme_custom) as CustomThemeVars),
      };
    } catch {
      draftCustom.value = defaultCustomVars();
    }
  } else {
    draftCustom.value = defaultCustomVars();
  }
}

watch(
  () => boardStore.board,
  () => hydrateFromBoard(),
  { immediate: true },
);

onMounted(async () => {
  try {
    const r = await httpListUploads();
    uploadedAssets.value = r.items ?? [];
  } catch {
    // non-fatal
  }
});

const glassTintMode = computed<GlassTintMode>({
  get: () => (draftCustom.value.glass_tint_mode === 'manual' ? 'manual' : 'auto'),
  set: (v) => {
    draftCustom.value = { ...draftCustom.value, glass_tint_mode: v };
  },
});

const scrimPct = computed({
  get: () => Math.round((draftCustom.value.wallpaper_scrim ?? 0.36) * 100),
  set: (v: number) => {
    draftCustom.value = { ...draftCustom.value, wallpaper_scrim: Math.round(v) / 100 };
  },
});

const glassOpacityPct = computed({
  get: () => Math.round((draftCustom.value.glass_opacity ?? 0.62) * 100),
  set: (v: number) => {
    draftCustom.value = { ...draftCustom.value, glass_opacity: Math.round(v) / 100 };
  },
});

const CUSTOM_COLOR_KEYS = [
  'bg_base',
  'glass_bg',
  'glass_border',
  'text_primary',
  'text_secondary',
  'status_ok',
  'status_err',
  'status_unknown',
  'accent',
] as const;

function applyPreset(preset: ThemePreset): void {
  draftTheme.value = preset.kind;
  if (preset.vars) {
    draftCustom.value = {
      ...defaultCustomVars(),
      ...preset.vars,
    };
  }
  message.info(t('admin.appearance.applyPresetHint'));
}

async function onWallpaperFile(ev: Event): Promise<void> {
  const input = ev.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  if (file.size > WALLPAPER_UPLOAD_MAX_BYTES) {
    message.error(t('settings.wallpaperTooLarge', { mb: 32 }));
    input.value = '';
    return;
  }
  uploading.value = true;
  try {
    const res = await httpUpload('wallpaper', file);
    draftWallpaper.value = res.url;
    draftTheme.value = 'custom_image';
    if (res.tint) {
      draftCustom.value = {
        ...draftCustom.value,
        glass_tint_precomputed: {
          glassBg: res.tint.glass_bg,
          border: res.tint.border,
          glow: res.tint.glow,
          highlight: res.tint.highlight,
        },
      };
    }
    const list = await httpListUploads();
    uploadedAssets.value = list.items ?? [];
    message.success(t('settings.wallpaperUploadOk'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    uploading.value = false;
    input.value = '';
  }
}

async function onSave(): Promise<void> {
  if (!boardStore.board) return;
  if (draftTheme.value === 'custom_image' && draftWallpaper.value.trim() === '') {
    message.warning(t('settings.wallpaperThemeRequiresImage'));
    return;
  }
  saving.value = true;
  try {
    const patch: Partial<Board> = {
      name: draftName.value.trim() || 'Astrolabe',
      grid_base_unit: draftGrid.value,
      theme: draftTheme.value,
      // Always preserve theme_custom so switching to light/dark temporarily never wipes custom palette/tint tuning.
      theme_custom: JSON.stringify(draftCustom.value),
    };
    if (draftTheme.value === 'custom_image') {
      patch.wallpaper = draftWallpaper.value.trim();
    }
    await boardStore.update(patch);
    message.success(t('admin.saveSuccess'));
  } catch (err) {
    message.error(formatRpcError(err, t));
  } finally {
    saving.value = false;
  }
}

// Live preview card styles
const previewStageStyle = computed(() => {
  if (draftTheme.value === 'custom_image' && draftWallpaper.value.trim()) {
    const wp = draftWallpaper.value.trim();
    const scrim = draftCustom.value.wallpaper_scrim ?? 0.36;
    return {
      backgroundImage: `linear-gradient(180deg, rgba(5,10,20,${scrim + 0.14}), rgba(5,10,20,${scrim + 0.18})), url(${JSON.stringify(wp)})`,
      backgroundSize: 'cover',
      backgroundPosition: 'center',
      color: '#f1f5f9',
    };
  }
  if (draftTheme.value === 'light') {
    return {
      background: 'linear-gradient(135deg, #f4f6fa 0%, #e2e8f0 100%)',
      color: '#0f172a',
    };
  }
  if (draftTheme.value === 'custom') {
    return {
      background: draftCustom.value.bg_base || '#080c14',
      color: draftCustom.value.text_primary || '#f1f5f9',
    };
  }
  return {
    background: 'radial-gradient(circle at 20% 0%, rgba(56,189,248,0.18), transparent 60%), #080c14',
    color: '#f1f5f9',
  };
});

const previewCardStyle = computed(() => {
  const rawOp = draftCustom.value.glass_opacity ?? 0.62;
  const clamped = Math.max(0.35, Math.min(0.88, rawOp));
  const op = Number((0.16 + ((clamped - 0.35) / (0.88 - 0.35)) * 0.28).toFixed(3));
  if (draftTheme.value === 'light') {
    return {
      background:
        'linear-gradient(162deg, rgba(255, 255, 255, 0.78) 0%, rgba(241, 247, 255, 0.44) 100%)',
      borderColor: 'rgba(255, 255, 255, 0.86)',
      boxShadow:
        'inset 0 1.5px 1px rgba(255,255,255,0.98), 0 8px 20px -8px rgba(15,23,42,0.16)',
    };
  }
  const liquidSheen =
    'linear-gradient(162deg, rgba(255, 255, 255, 0.16) 0%, rgba(255, 255, 255, 0.04) 32%, rgba(4, 10, 20, 0.22) 100%)';
  const liquidShadow =
    'inset 0 1.5px 1px rgba(255,255,255,0.44), inset 0 -1px 0 rgba(125,211,252,0.2), 0 10px 24px -10px rgba(0,0,0,0.5)';
  if (draftTheme.value === 'custom') {
    return {
      background: `${liquidSheen}, ${draftCustom.value.glass_bg || 'rgba(13, 19, 31, 0.32)'}`,
      borderColor: 'rgba(255, 255, 255, 0.24)',
      boxShadow: liquidShadow,
    };
  }
  if (draftTheme.value === 'custom_image' && glassTintMode.value === 'manual' && draftCustom.value.glass_tint) {
    const rgb = parseHexColor(draftCustom.value.glass_tint);
    if (rgb) {
      return {
        background: `${liquidSheen}, rgba(${Math.round(rgb.r * 0.45 + 10 * 0.55)}, ${Math.round(rgb.g * 0.45 + 18 * 0.55)}, ${Math.round(rgb.b * 0.45 + 30 * 0.55)}, ${op})`,
        borderColor: 'rgba(255, 255, 255, 0.28)',
        boxShadow: liquidShadow,
      };
    }
  }
  return {
    background: `${liquidSheen}, rgba(12, 22, 34, ${op})`,
    borderColor: 'rgba(255, 255, 255, 0.26)',
    boxShadow: liquidShadow,
  };
});

const previewAccent = computed(() => {
  if (draftTheme.value === 'light') return '#0284c7';
  if (draftTheme.value === 'custom' || draftTheme.value === 'custom_image') {
    return draftCustom.value.accent || '#38bdf8';
  }
  return '#38bdf8';
});
</script>

<template>
  <div class="mx-auto grid max-w-[1440px] grid-cols-1 gap-5 xl:grid-cols-12">
    <!-- Left Settings Column -->
    <div class="space-y-5 xl:col-span-7">
      <!-- Curated Theme Presets -->
      <NCard
        size="small"
        :title="t('admin.appearance.presetsTitle')"
      >
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
          <button
            v-for="p in THEME_PRESETS"
            :key="p.id"
            type="button"
            class="group overflow-hidden rounded-xl border border-[color:var(--astro-admin-border)] text-left transition hover:border-sky-400/60"
            @click="applyPreset(p)"
          >
            <div
              class="flex h-16 items-end justify-between p-2.5"
              :style="{ background: p.previewBg }"
            >
              <div
                class="h-6 w-16 rounded-md border border-white/15"
                :style="{ background: p.previewCard }"
              />
              <span
                class="h-3.5 w-3.5 rounded-full shadow"
                :style="{ background: p.previewAccent }"
              />
            </div>
            <div class="bg-[color:var(--astro-admin-card)] p-2.5">
              <div class="text-xs font-semibold text-[color:var(--astro-text-primary)]">
                {{ locale === 'zh-CN' ? p.nameZh : p.nameEn }}
              </div>
              <div class="mt-0.5 line-clamp-1 text-[11px] text-[color:var(--astro-text-secondary)]">
                {{ locale === 'zh-CN' ? p.descZh : p.descEn }}
              </div>
            </div>
          </button>
        </div>
      </NCard>

      <!-- Site & Grid -->
      <NCard
        size="small"
        :title="t('admin.appearance.basicTitle')"
      >
        <NForm
          label-placement="top"
          size="small"
        >
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <NFormItem
              :label="t('settings.siteTitle')"
              class="sm:col-span-2"
            >
              <NInput v-model:value="draftName" />
            </NFormItem>
            <NFormItem :label="t('settings.gridPx')">
              <NSelect
                v-model:value="draftGrid"
                :options="[5, 10, 16, 20, 24].map((n) => ({ label: `${n} px`, value: n }))"
              />
            </NFormItem>
          </div>
          <NFormItem :label="t('settings.boardTheme')">
            <NRadioGroup v-model:value="draftTheme">
              <NRadioButton value="dark">
                {{ t('settings.themeDark') }}
              </NRadioButton>
              <NRadioButton value="light">
                {{ t('settings.themeLight') }}
              </NRadioButton>
              <NRadioButton value="custom">
                {{ t('settings.themeCustom') }}
              </NRadioButton>
              <NRadioButton value="custom_image">
                {{ t('settings.themeCustomImage') }}
              </NRadioButton>
            </NRadioGroup>
          </NFormItem>
        </NForm>
      </NCard>

      <!-- Wallpaper & Glass Tuning -->
      <NCard
        v-if="draftTheme === 'custom_image'"
        size="small"
        :title="t('admin.appearance.wallpaperTitle')"
      >
        <NForm
          label-placement="top"
          size="small"
        >
          <div class="mb-4 flex flex-wrap items-center gap-3">
            <NButton
              type="primary"
              secondary
              :loading="uploading"
              @click="fileInputRef?.click()"
            >
              <template #icon>
                <Icon
                  icon="mdi:image-plus"
                  width="16"
                  height="16"
                />
              </template>
              {{ t('admin.appearance.uploadWallpaper') }}
            </NButton>
            <input
              ref="fileInputRef"
              type="file"
              class="hidden"
              accept="image/jpeg,image/png,image/webp,image/gif"
              @change="onWallpaperFile"
            >
          </div>

          <NFormItem :label="t('settings.wallpaperUrl')">
            <NInput
              v-model:value="draftWallpaper"
              placeholder="/uploads/..."
            />
          </NFormItem>

          <div
            v-if="uploadedAssets.length > 0"
            class="mb-4"
          >
            <div class="mb-2 text-xs text-[color:var(--astro-text-secondary)]">
              {{ t('admin.appearance.pickFromAssets') }}
            </div>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="asset in uploadedAssets"
                :key="asset.name"
                type="button"
                class="h-12 w-20 overflow-hidden rounded-lg border-2 transition"
                :class="
                  draftWallpaper === asset.url
                    ? 'border-sky-400'
                    : 'border-transparent opacity-75 hover:opacity-100'
                "
                :title="asset.name"
                @click="draftWallpaper = asset.url"
              >
                <img
                  :src="asset.url"
                  :alt="asset.name"
                  class="h-full w-full object-cover"
                >
              </button>
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <NFormItem :label="`${t('admin.appearance.wallpaperScrim')} (${scrimPct}%)`">
              <NSlider
                v-model:value="scrimPct"
                :min="0"
                :max="75"
                :step="2"
              />
            </NFormItem>
            <NFormItem :label="`${t('admin.appearance.glassOpacity')} (${glassOpacityPct}%)`">
              <NSlider
                v-model:value="glassOpacityPct"
                :min="35"
                :max="88"
                :step="2"
              />
            </NFormItem>
          </div>

          <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <NFormItem :label="t('settings.glassTintMode')">
              <NSelect
                v-model:value="glassTintMode"
                :options="[
                  { label: t('settings.glassTintMode_auto'), value: 'auto' },
                  { label: t('settings.glassTintMode_manual'), value: 'manual' },
                ]"
              />
            </NFormItem>
            <NFormItem
              v-if="glassTintMode === 'manual'"
              :label="t('settings.glassTint')"
            >
              <NColorPicker
                :value="draftCustom.glass_tint || '#1e293b'"
                :show-alpha="false"
                :modes="['hex']"
                @update:value="(v) => { draftCustom.glass_tint = v; }"
              />
            </NFormItem>
            <NFormItem :label="t('themeFields.accent')">
              <NColorPicker
                :value="draftCustom.accent || '#38bdf8'"
                :show-alpha="false"
                :modes="['hex']"
                @update:value="(v) => { draftCustom.accent = v; }"
              />
            </NFormItem>
          </div>
        </NForm>
      </NCard>

      <!-- Custom CSS Variables -->
      <NCard
        v-if="draftTheme === 'custom'"
        size="small"
        :title="t('admin.appearance.customVarsTitle')"
      >
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div
            v-for="k in CUSTOM_COLOR_KEYS"
            :key="k"
          >
            <div class="mb-1 text-xs text-[color:var(--astro-text-secondary)]">
              {{ t(`themeFields.${k}`) }}
            </div>
            <NColorPicker
              :value="draftCustom[k] || ''"
              size="small"
              :show-alpha="true"
              @update:value="(v) => { draftCustom[k] = v; }"
            />
          </div>
        </div>
      </NCard>

      <div class="flex justify-end">
        <NButton
          type="primary"
          size="medium"
          :loading="saving"
          @click="onSave"
        >
          <template #icon>
            <Icon
              icon="mdi:content-save-outline"
              width="17"
              height="17"
            />
          </template>
          {{ t('admin.appearance.saveAppearance') }}
        </NButton>
      </div>
    </div>

    <!-- Right Sticky Live Preview -->
    <div class="xl:col-span-5">
      <div class="sticky top-5">
        <NCard
          size="small"
          :title="t('admin.appearance.livePreviewTitle')"
        >
          <div
            class="overflow-hidden rounded-2xl border border-white/10 p-5 shadow-inner transition-all duration-300"
            :style="previewStageStyle"
          >
            <!-- Mock Top Bar -->
            <div class="mb-5 flex items-center justify-between">
              <div
                class="flex items-center gap-2 rounded-full border px-3 py-1 backdrop-blur-md"
                :style="previewCardStyle"
              >
                <Icon
                  icon="mdi:compass-rose"
                  width="16"
                  height="16"
                  :style="{ color: previewAccent }"
                />
                <span class="text-xs font-semibold">{{ draftName || 'Astrolabe' }}</span>
                <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" />
              </div>
              <NTag
                size="tiny"
                round
                :bordered="false"
                type="info"
              >
                {{ draftTheme }}
              </NTag>
            </div>

            <!-- Mock Search -->
            <div
              class="mb-4 flex items-center justify-between rounded-xl border px-3 py-2 backdrop-blur-xl"
              :style="previewCardStyle"
            >
              <div class="flex items-center gap-2 text-xs opacity-75">
                <Icon
                  icon="logos:google-icon"
                  width="14"
                  height="14"
                />
                <span>{{ t('search.focusPlaceholder') }}</span>
              </div>
              <span
                class="rounded-lg px-2.5 py-1 text-[11px] font-semibold text-slate-950"
                :style="{ background: previewAccent }"
              >
                {{ t('search.button') }}
              </span>
            </div>

            <!-- Mock Link Cards + Gauge -->
            <div class="grid grid-cols-2 gap-3">
              <div
                class="flex items-center gap-2.5 rounded-xl border p-3 backdrop-blur-xl"
                :style="previewCardStyle"
              >
                <span class="flex h-9 w-9 items-center justify-center rounded-lg bg-white/10">
                  <Icon
                    icon="mdi:nas"
                    width="20"
                    height="20"
                  />
                </span>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-xs font-semibold">
                    TrueNAS
                  </div>
                  <div class="astro-mono-num truncate text-[10px] opacity-70">
                    192.168.10.101
                  </div>
                </div>
                <span class="h-2 w-2 rounded-full bg-emerald-400 shadow-[0_0_8px_#34d399]" />
              </div>

              <div
                class="flex items-center gap-2.5 rounded-xl border p-3 backdrop-blur-xl"
                :style="previewCardStyle"
              >
                <span class="flex h-9 w-9 items-center justify-center rounded-lg bg-white/10">
                  <Icon
                    icon="simple-icons:jellyfin"
                    width="20"
                    height="20"
                  />
                </span>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-xs font-semibold">
                    Jellyfin
                  </div>
                  <div class="astro-mono-num truncate text-[10px] opacity-70">
                    192.168.10.101:8096
                  </div>
                </div>
                <span class="h-2 w-2 rounded-full bg-emerald-400 shadow-[0_0_8px_#34d399]" />
              </div>

              <div
                class="col-span-2 flex items-center justify-between rounded-xl border px-4 py-3 backdrop-blur-xl"
                :style="previewCardStyle"
              >
                <div>
                  <div class="text-[11px] uppercase tracking-wider opacity-70">
                    CPU USAGE
                  </div>
                  <div class="astro-mono-num mt-0.5 text-2xl font-semibold">
                    24.8<span
                      class="ml-0.5 text-sm"
                      :style="{ color: previewAccent }"
                    >%</span>
                  </div>
                </div>
                <div class="h-2.5 w-36 overflow-hidden rounded-full bg-white/10">
                  <div
                    class="h-full w-1/4 rounded-full"
                    :style="{ background: previewAccent }"
                  />
                </div>
              </div>
            </div>
          </div>
        </NCard>
      </div>
    </div>
  </div>
</template>

// Theme helper: project board.theme + board.theme_custom + board.wallpaper onto :root,
// and expose reactive state so Naive UI NConfigProvider & ECharts stay synchronized.

import { readonly, ref } from 'vue';

import { notifyThemeChanged } from './useEChartsTheme';

export type ThemeKind = 'dark' | 'light' | 'custom' | 'custom_image';
export type GlassTintMode = 'auto' | 'manual';

export interface ExtractedTint {
  glassBg: string;
  border: string;
  glow: string;
  highlight: string;
}

export interface CustomThemeVars {
  bg_base?: string;
  glass_bg?: string;
  glass_border?: string;
  glass_glow?: string;
  glass_highlight?: string;
  glass_shadow?: string;
  text_primary?: string;
  text_secondary?: string;
  status_ok?: string;
  status_err?: string;
  status_unknown?: string;
  accent?: string;
  glass_tint_mode?: GlassTintMode;
  glass_tint?: string;
  /** Wallpaper darkening scrim strength (0..0.75, default 0.36). */
  wallpaper_scrim?: number;
  /** Glass opacity multiplier for custom_image (0.35..0.88, default 0.62). */
  glass_opacity?: number;
  glass_tint_precomputed?: ExtractedTint;
}

export interface ThemePreset {
  id: string;
  nameZh: string;
  nameEn: string;
  descZh: string;
  descEn: string;
  kind: ThemeKind;
  previewBg: string;
  previewCard: string;
  previewAccent: string;
  vars?: Partial<CustomThemeVars>;
}

export const THEME_PRESETS: ThemePreset[] = [
  {
    id: 'obsidian',
    nameZh: '深邃曜石',
    nameEn: 'Obsidian Glass',
    descZh: '现代深色极客风，清透天青强调色',
    descEn: 'Modern dark slate with crisp sky-cyan accent',
    kind: 'dark',
    previewBg: 'linear-gradient(135deg, #080c14 0%, #0f172a 100%)',
    previewCard: 'rgba(15, 23, 42, 0.78)',
    previewAccent: '#38bdf8',
  },
  {
    id: 'glacier_teal',
    nameZh: '冰川青岚',
    nameEn: 'Glacier Teal',
    descZh: '深海岩青基底，清透湖青强调色',
    descEn: 'Deep alpine slate with crisp glacier teal accent',
    kind: 'custom',
    previewBg: 'linear-gradient(135deg, #09131a 0%, #102430 100%)',
    previewCard: 'rgba(14, 26, 36, 0.62)',
    previewAccent: '#2dd4bf',
    vars: {
      bg_base: '#09131a',
      glass_bg: 'rgba(14, 26, 36, 0.62)',
      glass_border: 'rgba(153, 246, 228, 0.12)',
      glass_highlight: 'rgba(255, 255, 255, 0.14)',
      text_primary: '#f0fdfa',
      text_secondary: '#94b3be',
      status_ok: '#34d399',
      status_err: '#fb7185',
      status_unknown: '#94a3b8',
      accent: '#2dd4bf',
    },
  },
  {
    id: 'emerald_ops',
    nameZh: '石墨森青',
    nameEn: 'Graphite Emerald',
    descZh: '极简石墨炭黑底色，清透翠绿状态强调',
    descEn: 'Minimal graphite obsidian with crisp emerald accent',
    kind: 'custom',
    previewBg: 'linear-gradient(135deg, #090e0e 0%, #101a19 100%)',
    previewCard: 'rgba(15, 22, 22, 0.64)',
    previewAccent: '#10b981',
    vars: {
      bg_base: '#090e0e',
      glass_bg: 'rgba(15, 22, 22, 0.64)',
      glass_border: 'rgba(52, 211, 153, 0.12)',
      glass_highlight: 'rgba(255, 255, 255, 0.14)',
      text_primary: '#f0fdf9',
      text_secondary: '#8da8a0',
      status_ok: '#34d399',
      status_err: '#f87171',
      status_unknown: '#94a3b8',
      accent: '#10b981',
    },
  },
  {
    id: 'daylight',
    nameZh: '霜白晨光',
    nameEn: 'Crystal Daylight',
    descZh: '明亮清爽浅色液态玻璃，日间阅读舒适',
    descEn: 'Clean airy liquid glass for daylight clarity',
    kind: 'light',
    previewBg: 'linear-gradient(135deg, #eef4fa 0%, #dbeafe 100%)',
    previewCard: 'rgba(255, 255, 255, 0.72)',
    previewAccent: '#0284c7',
  },
  {
    id: 'nordic_slate',
    nameZh: '北欧冰岩',
    nameEn: 'Nordic Midnight',
    descZh: '柔和蓝灰冷色调，沉稳低疲劳耐看配色',
    descEn: 'Refined Nordic slate midnight palette',
    kind: 'custom',
    previewBg: 'linear-gradient(135deg, #111620 0%, #1b2434 100%)',
    previewCard: 'rgba(24, 32, 46, 0.62)',
    previewAccent: '#7dd3fc',
    vars: {
      bg_base: '#111620',
      glass_bg: 'rgba(24, 32, 46, 0.62)',
      glass_border: 'rgba(216, 222, 233, 0.12)',
      glass_highlight: 'rgba(255, 255, 255, 0.14)',
      text_primary: '#f1f5f9',
      text_secondary: '#9aa8be',
      status_ok: '#4ade80',
      status_err: '#fb7185',
      status_unknown: '#81a1c1',
      accent: '#7dd3fc',
    },
  },
];

type ThemeCSSKey = Exclude<
  keyof CustomThemeVars,
  | 'glass_tint_mode'
  | 'glass_tint'
  | 'glass_tint_precomputed'
  | 'wallpaper_scrim'
  | 'glass_opacity'
>;

const VAR_MAP: Record<ThemeCSSKey, string> = {
  bg_base: '--astro-bg-base',
  glass_bg: '--astro-glass-bg',
  glass_border: '--astro-glass-border',
  glass_glow: '--astro-glass-glow',
  glass_highlight: '--astro-glass-highlight',
  glass_shadow: '--astro-glass-shadow',
  text_primary: '--astro-text-primary',
  text_secondary: '--astro-text-secondary',
  status_ok: '--astro-status-ok',
  status_err: '--astro-status-err',
  status_unknown: '--astro-status-unknown',
  accent: '--astro-accent',
};

interface RGB {
  r: number;
  g: number;
  b: number;
}

const tintCache = new Map<string, ExtractedTint | null>();
let themeApplySeq = 0;

// Reactive state observed by Naive UI NConfigProvider in App.vue.
const _isDark = ref(true);
const _accentColor = ref('#38bdf8');
export const isDarkTheme = readonly(_isDark);
export const activeAccentColor = readonly(_accentColor);

export function applyTheme(
  kind: string,
  options: { customJSON?: string | null; wallpaper?: string | null } = {},
): void {
  const seq = ++themeApplySeq;
  const root = document.documentElement;
  root.removeAttribute('data-wallpaper');
  root.style.backgroundImage = '';
  root.style.backgroundSize = '';
  root.style.backgroundPosition = '';
  root.style.backgroundRepeat = '';
  root.style.backgroundAttachment = '';
  root.style.removeProperty('--astro-surface-1');
  root.style.removeProperty('--astro-liquid-tint');
  root.style.removeProperty('--astro-liquid-pill-tint');
  root.style.removeProperty('--astro-wallpaper-scrim');

  for (const cssVar of Object.values(VAR_MAP)) {
    root.style.removeProperty(cssVar);
  }

  const parsed = parseCustomJSON(options.customJSON);

  if (kind === 'custom_image') {
    root.setAttribute('data-theme', 'dark');
    _isDark.value = true;
    const wp = (options.wallpaper ?? '').trim();
    const resolvedURL = resolveWallpaperURL(wp);
    if (wp !== '') {
      root.setAttribute('data-wallpaper', '1');
      root.style.backgroundImage = `url(${JSON.stringify(resolvedURL)})`;
      root.style.backgroundSize = 'cover';
      root.style.backgroundPosition = 'center';
      root.style.backgroundRepeat = 'no-repeat';
      root.style.backgroundAttachment = 'fixed';
    }
    const rawScrim =
      typeof parsed.wallpaper_scrim === 'number' && Number.isFinite(parsed.wallpaper_scrim)
        ? Math.max(0, Math.min(0.75, parsed.wallpaper_scrim))
        : 0.34;
    // Keep wallpaper vivid under Liquid Glass by softening heavy legacy frosted scrim values.
    const scrim = Math.max(0.12, Math.min(0.5, rawScrim * 0.68));
    root.style.setProperty('--astro-wallpaper-scrim', String(scrim));

    applyCustomVariables(root, parsed);
    applyCustomImageGlass(root, parsed, resolvedURL, seq);
    syncReactiveAccent(root);
    notifyThemeChanged();
    return;
  }

  const safeKind: ThemeKind = kind === 'light' || kind === 'custom' ? kind : 'dark';
  if (safeKind === 'custom') {
    const dark = isColorDark(parsed.bg_base ?? '#080c14');
    root.setAttribute('data-theme', dark ? 'dark' : 'light');
    _isDark.value = dark;
    applyCustomVariables(root, parsed);
    // Refined dark smoked Liquid Glass: keep deep neutral clarity on solid dark themes.
    if (parsed.glass_bg) {
      const liquidBg = colorWithAlpha(parsed.glass_bg, dark ? 0.56 : 0.52);
      root.style.setProperty('--astro-surface-1', liquidBg);
      root.style.setProperty('--astro-liquid-tint', liquidBg);
      root.style.setProperty('--astro-liquid-pill-tint', colorWithAlpha(parsed.glass_bg, dark ? 0.64 : 0.62));
    }
  } else {
    root.setAttribute('data-theme', safeKind);
    _isDark.value = safeKind !== 'light';
  }

  syncReactiveAccent(root);
  notifyThemeChanged();
}

function syncReactiveAccent(root: HTMLElement): void {
  const accent = getComputedStyle(root).getPropertyValue('--astro-accent').trim();
  if (accent) {
    _accentColor.value = accent;
  }
}

/**
 * Format a glow setting into a valid CSS box-shadow value.
 * Previously a bare hex/rgba color was injected into --astro-glass-glow,
 * which invalidated the entire box-shadow declaration on .astro-glass!
 */
function toGlowBoxShadow(raw: string): string {
  const s = raw.trim();
  if (!s) return '0 0 0 0 transparent';
  // Already looks like a full box-shadow (contains offset numbers)
  if (/^-?\d/.test(s)) return s;
  return `0 0 28px -4px ${colorWithAlpha(s, 0.28)}`;
}

function applyCustomVariables(root: HTMLElement, parsed: CustomThemeVars): void {
  for (const key of Object.keys(VAR_MAP) as ThemeCSSKey[]) {
    const v = parsed[key];
    if (typeof v === 'string' && v.trim() !== '') {
      if (key === 'glass_glow') {
        root.style.setProperty(VAR_MAP[key], toGlowBoxShadow(v));
      } else {
        root.style.setProperty(VAR_MAP[key], v);
      }
    }
  }
}

function applyCustomImageGlass(
  root: HTMLElement,
  parsed: CustomThemeVars,
  wallpaperURL: string,
  seq: number,
): void {
  const mode = parsed.glass_tint_mode === 'manual' ? 'manual' : 'auto';
  const manualTint = typeof parsed.glass_tint === 'string' ? parsed.glass_tint.trim() : '';
  const manualGlow = typeof parsed.glass_glow === 'string' ? parsed.glass_glow.trim() : '';
  const opacity =
    typeof parsed.glass_opacity === 'number' && Number.isFinite(parsed.glass_opacity)
      ? Math.max(0.35, Math.min(0.88, parsed.glass_opacity))
      : 0.62;

  if (mode === 'manual' && manualTint !== '') {
    setGlassTint(root, tintFromColor(manualTint, manualGlow, opacity));
    return;
  }
  if (wallpaperURL === '') {
    return;
  }

  const pre = parsed.glass_tint_precomputed;
  if (pre && pre.glassBg) {
    setGlassTint(root, normalizeTint(pre, manualGlow, opacity));
    return;
  }

  const cached = readCachedTint(wallpaperURL);
  if (cached) {
    setGlassTint(root, normalizeTint(cached, manualGlow, opacity));
    return;
  }

  void extractWallpaperTint(wallpaperURL, opacity).then((tint) => {
    if (seq !== themeApplySeq || tint === null) return;
    writeCachedTint(wallpaperURL, tint);
    setGlassTint(root, normalizeTint(tint, manualGlow, opacity));
  });
}

function normalizeTint(tint: ExtractedTint, manualGlow: string, opacity: number): ExtractedTint {
  const glowColor = manualGlow !== '' ? manualGlow : tint.glow;
  return {
    glassBg: colorWithAlpha(tint.glassBg, toLiquidAlpha(opacity)),
    border: tint.border || 'rgba(255, 255, 255, 0.24)',
    glow: toGlowBoxShadow(glowColor),
    highlight: tint.highlight || 'rgba(255, 255, 255, 0.42)',
  };
}

const TINT_CACHE_PREFIX = 'astrolabe.tint.v2.';

function readCachedTint(url: string): ExtractedTint | null {
  if (typeof window === 'undefined') return null;
  try {
    const raw = window.localStorage.getItem(TINT_CACHE_PREFIX + url);
    if (!raw) return null;
    const v = JSON.parse(raw) as ExtractedTint;
    if (v && typeof v.glassBg === 'string' && v.glassBg !== '') return v;
  } catch {
    // ignore corrupt cache
  }
  return null;
}

function writeCachedTint(url: string, tint: ExtractedTint): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(TINT_CACHE_PREFIX + url, JSON.stringify(tint));
  } catch {
    // ignore quota errors
  }
}

function toLiquidAlpha(legacyOpacity: number): number {
  // Map 0.35..0.88 slider range into refined dark smoked glass alpha (0.34..0.68; 0.62 -> ~0.51).
  const clamped = Math.max(0.35, Math.min(0.88, legacyOpacity));
  return Number((0.34 + ((clamped - 0.35) / (0.88 - 0.35)) * 0.34).toFixed(3));
}

function setGlassTint(root: HTMLElement, tint: ExtractedTint): void {
  root.style.setProperty('--astro-glass-bg', tint.glassBg);
  root.style.setProperty('--astro-surface-1', tint.glassBg);
  root.style.setProperty('--astro-liquid-tint', tint.glassBg);
  root.style.setProperty('--astro-liquid-pill-tint', colorWithAlpha(tint.glassBg, 0.6));
  root.style.setProperty('--astro-glass-border', tint.border);
  root.style.setProperty('--astro-glass-glow', toGlowBoxShadow(tint.glow));
  root.style.setProperty('--astro-glass-highlight', tint.highlight);
  notifyThemeChanged();
}

function tintFromColor(color: string, glowColor: string, opacity = 0.62): ExtractedTint {
  const rgb = parseHexColor(color);
  const liquidAlpha = toLiquidAlpha(opacity);
  // Keep tint subtle and neutral-weighted so smoked glass never muddies bright wallpaper colors.
  const baseBg = rgb
    ? `rgba(${Math.round(rgb.r * 0.24 + 12 * 0.76)}, ${Math.round(rgb.g * 0.24 + 16 * 0.76)}, ${Math.round(rgb.b * 0.24 + 24 * 0.76)}, ${liquidAlpha})`
    : colorWithAlpha(color, liquidAlpha);
  const border = rgb
    ? `rgba(${Math.min(255, rgb.r + 100)}, ${Math.min(255, rgb.g + 100)}, ${Math.min(255, rgb.b + 100)}, 0.14)`
    : 'rgba(255, 255, 255, 0.12)';
  return {
    glassBg: baseBg,
    border,
    glow: glowColor.trim() ? toGlowBoxShadow(glowColor.trim()) : '0 0 0 0 transparent',
    highlight: 'rgba(255, 255, 255, 0.14)',
  };
}

async function extractWallpaperTint(url: string, opacity = 0.62): Promise<ExtractedTint | null> {
  if (tintCache.has(url)) {
    return tintCache.get(url) ?? null;
  }
  try {
    const img = await loadImage(url);
    const size = 56;
    const canvas = document.createElement('canvas');
    canvas.width = size;
    canvas.height = size;
    const ctx = canvas.getContext('2d', { willReadFrequently: true });
    if (!ctx) {
      tintCache.set(url, null);
      return null;
    }
    ctx.drawImage(img, 0, 0, size, size);
    const data = ctx.getImageData(0, 0, size, size).data;
    const rgb = averageWallpaperColor(data);
    if (!rgb) {
      tintCache.set(url, null);
      return null;
    }
    const softened = softenForObsidianGlass(rgb);
    const liquidAlpha = toLiquidAlpha(opacity);
    const tint: ExtractedTint = {
      glassBg: `rgba(${softened.r}, ${softened.g}, ${softened.b}, ${liquidAlpha})`,
      border: `rgba(${Math.min(255, softened.r + 140)}, ${Math.min(255, softened.g + 140)}, ${Math.min(255, softened.b + 140)}, 0.24)`,
      glow: `0 0 28px -4px rgba(${softened.r}, ${softened.g}, ${softened.b}, 0.24)`,
      highlight: 'rgba(255, 255, 255, 0.42)',
    };
    tintCache.set(url, tint);
    return tint;
  } catch {
    tintCache.set(url, null);
    return null;
  }
}

function loadImage(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image();
    img.crossOrigin = 'anonymous';
    img.onload = () => resolve(img);
    img.onerror = () => reject(new Error('image load failed'));
    img.src = url;
  });
}

function averageWallpaperColor(data: Uint8ClampedArray): RGB | null {
  let r = 0;
  let g = 0;
  let b = 0;
  let weightSum = 0;
  for (let i = 0; i < data.length; i += 4) {
    const a = data[i + 3] / 255;
    if (a < 0.4) continue;
    const cr = data[i];
    const cg = data[i + 1];
    const cb = data[i + 2];
    const luma = (0.2126 * cr + 0.7152 * cg + 0.0722 * cb) / 255;
    if (luma < 0.08 || luma > 0.94) continue;
    const saturationWeight = 0.75 + colorSpread(cr, cg, cb) / 255;
    const weight = a * saturationWeight;
    r += cr * weight;
    g += cg * weight;
    b += cb * weight;
    weightSum += weight;
  }
  if (weightSum <= 0) return null;
  return {
    r: Math.round(r / weightSum),
    g: Math.round(g / weightSum),
    b: Math.round(b / weightSum),
  };
}

function softenForObsidianGlass(rgb: RGB): RGB {
  // Blend wallpaper hue into rich obsidian slate so widgets remain crisp and modern.
  const target = { r: 14, g: 20, b: 32 };
  return {
    r: Math.round(rgb.r * 0.28 + target.r * 0.72),
    g: Math.round(rgb.g * 0.28 + target.g * 0.72),
    b: Math.round(rgb.b * 0.28 + target.b * 0.72),
  };
}

function colorSpread(r: number, g: number, b: number): number {
  return Math.max(r, g, b) - Math.min(r, g, b);
}

function isColorDark(color: string): boolean {
  const rgb = parseHexColor(color);
  if (!rgb) return true;
  const luma = (0.2126 * rgb.r + 0.7152 * rgb.g + 0.0722 * rgb.b) / 255;
  return luma < 0.55;
}

export function colorWithAlpha(color: string, alpha: number): string {
  const hex = parseHexColor(color);
  if (hex) {
    return `rgba(${hex.r}, ${hex.g}, ${hex.b}, ${alpha})`;
  }
  const rgbaMatch = /^rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)/i.exec(color.trim());
  if (rgbaMatch) {
    return `rgba(${rgbaMatch[1]}, ${rgbaMatch[2]}, ${rgbaMatch[3]}, ${alpha})`;
  }
  return `rgba(56, 189, 248, ${alpha})`;
}

export function parseHexColor(color: string): RGB | null {
  const s = color.trim();
  const short = /^#([0-9a-f]{3})$/i.exec(s);
  if (short) {
    const [r, g, b] = short[1].split('').map((ch) => parseInt(ch + ch, 16));
    return { r, g, b };
  }
  const full = /^#([0-9a-f]{6})$/i.exec(s);
  if (!full) return null;
  const raw = full[1];
  return {
    r: parseInt(raw.slice(0, 2), 16),
    g: parseInt(raw.slice(2, 4), 16),
    b: parseInt(raw.slice(4, 6), 16),
  };
}

function parseCustomJSON(customJSON?: string | null): CustomThemeVars {
  if (!customJSON) return {};
  try {
    return JSON.parse(customJSON) as CustomThemeVars;
  } catch {
    return {};
  }
}

function resolveWallpaperURL(wp: string): string {
  if (wp === '') return '';
  return wp.startsWith('http://') ||
    wp.startsWith('https://') ||
    wp.startsWith('/') ||
    wp.startsWith('data:')
    ? wp
    : `/${wp}`;
}

export function defaultCustomVars(): CustomThemeVars {
  return {
    bg_base: '#080c14',
    glass_bg: 'rgba(13, 19, 31, 0.66)',
    glass_border: 'rgba(255, 255, 255, 0.11)',
    glass_glow: '',
    glass_highlight: 'rgba(255, 255, 255, 0.15)',
    glass_shadow: '',
    text_primary: '#f1f5f9',
    text_secondary: '#94a3b8',
    status_ok: '#34d399',
    status_err: '#fb7185',
    status_unknown: '#94a3b8',
    accent: '#38bdf8',
    glass_tint_mode: 'auto',
    glass_tint: '',
    wallpaper_scrim: 0.36,
    glass_opacity: 0.62,
  };
}

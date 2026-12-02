/**
 * useEChartsTheme
 *
 * Reads the active theme's CSS variables into Canvas-2D-safe RGBA/hex colors
 * (never emits `color-mix()` because ECharts CanvasRenderer cannot parse it
 * reliably across engines).
 */

import { onBeforeUnmount, readonly, ref } from 'vue';

export interface EChartsThemeColors {
  textPrimary: string;
  textSecondary: string;
  splitLine: string;
  trackBg: string;
  areaFill: string;
  accentBrand: string;
  accentInteractive: string;
  statusOk: string;
  statusErr: string;
  statusUnknown: string;
  surface: string;
  border: string;
}

export const THEME_CHANGED_EVENT = 'astro:theme-changed';

export function toCanvasRGBA(color: string, alpha: number): string {
  const s = color.trim();
  const short = /^#([0-9a-f]{3})$/i.exec(s);
  if (short) {
    const [r, g, b] = short[1].split('').map((c) => parseInt(c + c, 16));
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
  }
  const full = /^#([0-9a-f]{6})$/i.exec(s);
  if (full) {
    const raw = full[1];
    const r = parseInt(raw.slice(0, 2), 16);
    const g = parseInt(raw.slice(2, 4), 16);
    const b = parseInt(raw.slice(4, 6), 16);
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
  }
  const rgb = /^rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)/i.exec(s);
  if (rgb) {
    return `rgba(${rgb[1]}, ${rgb[2]}, ${rgb[3]}, ${alpha})`;
  }
  return `rgba(148, 163, 184, ${alpha})`;
}

function readTheme(): EChartsThemeColors {
  if (typeof window === 'undefined') {
    return fallback();
  }
  const style = getComputedStyle(document.documentElement);
  const v = (name: string, fb: string): string => {
    const raw = style.getPropertyValue(name).trim();
    return raw || fb;
  };
  const textSecondary = v('--astro-text-secondary', '#94a3b8');
  const accent = v('--astro-accent', '#38bdf8');
  const isLight = document.documentElement.dataset.theme === 'light';
  return {
    textPrimary: v('--astro-text-primary', '#f1f5f9'),
    textSecondary,
    splitLine: toCanvasRGBA(textSecondary, isLight ? 0.2 : 0.16),
    trackBg: isLight ? 'rgba(15, 23, 42, 0.08)' : 'rgba(255, 255, 255, 0.09)',
    areaFill: toCanvasRGBA(accent, 0.22),
    accentBrand: accent,
    accentInteractive: accent,
    statusOk: v('--astro-status-ok', '#34d399'),
    statusErr: v('--astro-status-err', '#fb7185'),
    statusUnknown: v('--astro-status-unknown', '#94a3b8'),
    surface: isLight ? 'rgba(255, 255, 255, 0.94)' : 'rgba(15, 23, 38, 0.92)',
    border: v('--astro-glass-border', 'rgba(255, 255, 255, 0.12)'),
  };
}

function fallback(): EChartsThemeColors {
  return {
    textPrimary: '#f1f5f9',
    textSecondary: '#94a3b8',
    splitLine: 'rgba(148, 163, 184, 0.16)',
    trackBg: 'rgba(255, 255, 255, 0.09)',
    areaFill: 'rgba(56, 189, 248, 0.22)',
    accentBrand: '#38bdf8',
    accentInteractive: '#38bdf8',
    statusOk: '#34d399',
    statusErr: '#fb7185',
    statusUnknown: '#94a3b8',
    surface: 'rgba(15, 23, 38, 0.92)',
    border: 'rgba(255, 255, 255, 0.12)',
  };
}

const current = ref<EChartsThemeColors>(typeof window !== 'undefined' ? readTheme() : fallback());

function onThemeChanged(): void {
  current.value = readTheme();
}

if (typeof window !== 'undefined') {
  window.addEventListener(THEME_CHANGED_EVENT, onThemeChanged);
}

export function useEChartsTheme() {
  onBeforeUnmount(() => {
    /* singleton listener stays alive */
  });
  return readonly(current);
}

export function notifyThemeChanged(): void {
  if (typeof window === 'undefined') return;
  window.dispatchEvent(new CustomEvent(THEME_CHANGED_EVENT));
}

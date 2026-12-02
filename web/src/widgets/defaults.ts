import type { PaletteType } from './registry';
import { palette } from './registry';
import {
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
} from './types';

export function defaultIconForWidget(type: string): string {
  const found = palette.find((p) => p.type === type);
  return found?.icon ?? 'mdi:widgets-outline';
}

export function defaultSizeForWidget(type: string): { w: number; h: number } {
  const found = palette.find((p) => p.type === type);
  return { w: found?.defaultW ?? 16, h: found?.defaultH ?? 10 };
}

export function defaultConfigForWidget(type: PaletteType | string): Record<string, unknown> {
  switch (type) {
    case 'link':
      return defaultLinkConfig() as unknown as Record<string, unknown>;
    case 'search':
      return defaultSearchConfig() as unknown as Record<string, unknown>;
    case 'gauge':
      return defaultGaugeConfig() as unknown as Record<string, unknown>;
    case 'bignumber':
      return defaultBigNumberConfig() as unknown as Record<string, unknown>;
    case 'line':
      return defaultLineConfig() as unknown as Record<string, unknown>;
    case 'bar':
      return defaultBarConfig() as unknown as Record<string, unknown>;
    case 'grid':
      return defaultStatusGridConfig() as unknown as Record<string, unknown>;
    case 'text':
      return defaultTextWidgetConfig() as unknown as Record<string, unknown>;
    case 'divider':
      return defaultDividerWidgetConfig() as unknown as Record<string, unknown>;
    case 'weather':
      return defaultWeatherWidgetConfig() as unknown as Record<string, unknown>;
    case 'clock':
      return defaultClockWidgetConfig() as unknown as Record<string, unknown>;
    case 'liquid':
      return { title: '', min: 0, max: 100, unit: '%', raw_ratio: false };
    case 'sparkline':
      return { title: '', show_value: true, area_fill: true };
    case 'bullet':
      return { title: '', min: 0, max: 100, target: 75, unit: '%', thresholds: [] };
    case 'progress_ring':
      return { title: '', min: 0, max: 100, unit: '%', thickness: 0.18 };
    case 'heatmap':
      return { title: '', mode: 'sum', range_days: 90 };
    case 'timeline':
      return { title: '', label_max_chars: 16 };
    case 'radial3d':
      return { title: '', min: 0, max: 100, unit: '%' };
    default:
      return {};
  }
}

export type WidgetCategory = 'nav' | 'data' | 'util';

export function categoryOfWidget(type: string): WidgetCategory {
  if (type === 'link' || type === 'search') return 'nav';
  if (type === 'text' || type === 'divider' || type === 'weather' || type === 'clock') return 'util';
  return 'data';
}

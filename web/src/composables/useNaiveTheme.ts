import { computed } from 'vue';
import { darkTheme, dateEnUS, dateZhCN, enUS, zhCN, type GlobalThemeOverrides } from 'naive-ui';
import { useI18n } from 'vue-i18n';

import { activeAccentColor, colorWithAlpha, isDarkTheme } from './useTheme';

function normalizeHex(color: string, fallback: string): string {
  const s = color.trim();
  if (/^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(s)) return s;
  return fallback;
}

export function useNaiveTheme() {
  const { locale } = useI18n();

  const naiveTheme = computed(() => (isDarkTheme.value ? darkTheme : null));
  const naiveLocale = computed(() => (locale.value === 'en-US' ? enUS : zhCN));
  const naiveDateLocale = computed(() => (locale.value === 'en-US' ? dateEnUS : dateZhCN));

  const themeOverrides = computed<GlobalThemeOverrides>(() => {
    const dark = isDarkTheme.value;
    const primary = normalizeHex(activeAccentColor.value, dark ? '#38bdf8' : '#0284c7');

    if (dark) {
      return {
        common: {
          primaryColor: primary,
          primaryColorHover: primary,
          primaryColorPressed: primary,
          primaryColorSuppl: primary,
          fontFamily:
            "'Inter', system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'PingFang SC', 'Microsoft YaHei', sans-serif",
          fontFamilyMono: "'JetBrains Mono', ui-monospace, monospace",
          borderRadius: '10px',
          borderRadiusSmall: '8px',
          bodyColor: '#080c14',
          cardColor: '#111827',
          modalColor: '#111827',
          popoverColor: '#131c2e',
          tableColor: '#111827',
          inputColor: 'rgba(15, 23, 42, 0.72)',
          borderColor: 'rgba(148, 163, 184, 0.16)',
          dividerColor: 'rgba(148, 163, 184, 0.12)',
          textColorBase: '#f1f5f9',
          textColor1: '#f1f5f9',
          textColor2: '#cbd5e1',
          textColor3: '#94a3b8',
          hoverColor: 'rgba(255, 255, 255, 0.06)',
          successColor: '#34d399',
          errorColor: '#fb7185',
          warningColor: '#fbbf24',
          infoColor: '#38bdf8',
        },
        Card: {
          borderRadius: '14px',
          borderColor: 'rgba(148, 163, 184, 0.14)',
          color: '#111827',
          colorModal: '#111827',
        },
        Modal: {
          color: '#111827',
        },
        Drawer: {
          color: '#0e1525',
        },
        Layout: {
          color: '#080c14',
          siderColor: '#0c1220',
          headerColor: '#0c1220',
          siderBorderColor: 'rgba(148, 163, 184, 0.12)',
          headerBorderColor: 'rgba(148, 163, 184, 0.12)',
        },
        Menu: {
          borderRadius: '10px',
          itemColorActive: colorWithAlpha(primary, 0.14),
          itemColorActiveHover: colorWithAlpha(primary, 0.2),
          itemColorHover: 'rgba(255, 255, 255, 0.05)',
        },
        DataTable: {
          thColor: '#0e1525',
          tdColor: '#111827',
          tdColorHover: '#172033',
          borderColor: 'rgba(148, 163, 184, 0.12)',
          borderRadius: '12px',
        },
        Dropdown: {
          color: 'rgba(15, 23, 38, 0.94)',
          borderRadius: '12px',
          optionColorHover: 'rgba(255, 255, 255, 0.08)',
        },
      };
    }

    return {
      common: {
        primaryColor: primary,
        primaryColorHover: primary,
        primaryColorPressed: primary,
        primaryColorSuppl: primary,
        fontFamily:
          "'Inter', system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'PingFang SC', 'Microsoft YaHei', sans-serif",
        fontFamilyMono: "'JetBrains Mono', ui-monospace, monospace",
        borderRadius: '10px',
        borderRadiusSmall: '8px',
        bodyColor: '#f4f6fa',
        cardColor: '#ffffff',
        modalColor: '#ffffff',
        popoverColor: '#ffffff',
        tableColor: '#ffffff',
        borderColor: 'rgba(15, 23, 42, 0.1)',
        dividerColor: 'rgba(15, 23, 42, 0.08)',
        successColor: '#059669',
        errorColor: '#e11d48',
        warningColor: '#d97706',
        infoColor: '#0284c7',
      },
      Card: {
        borderRadius: '14px',
        borderColor: 'rgba(15, 23, 42, 0.08)',
      },
      Layout: {
        color: '#f4f6fa',
        siderColor: '#ffffff',
        headerColor: '#ffffff',
      },
      Menu: {
        borderRadius: '10px',
        itemColorActive: colorWithAlpha(primary, 0.11),
        itemColorActiveHover: colorWithAlpha(primary, 0.16),
      },
      DataTable: {
        borderRadius: '12px',
      },
      Dropdown: {
        borderRadius: '12px',
      },
    };
  });

  return {
    naiveTheme,
    naiveLocale,
    naiveDateLocale,
    themeOverrides,
  };
}

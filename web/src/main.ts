import { addAPIProvider } from '@iconify/vue';
import { createPinia } from 'pinia';
import { createApp } from 'vue';

import { getRpc } from './api/jsonrpc';
import { loadWidgetSchema } from './api/schema';
import App from './App.vue';
import { i18n } from './i18n';
import { router } from './router';
import './styles/main.css';

// Bundled Inter + JetBrains Mono for offline / LAN (stable digit width).
import '@fontsource/inter/400.css';
import '@fontsource/inter/500.css';
import '@fontsource/inter/600.css';
import '@fontsource/jetbrains-mono/400.css';
import '@fontsource/jetbrains-mono/500.css';

// Route Iconify API fetches through the NAS backend proxy (disk-cached + mirror-aware),
// avoiding redundant direct requests to api.iconify.design on cold cache misses.
if (typeof window !== 'undefined' && window.location?.origin) {
  addAPIProvider('', {
    resources: [`${window.location.origin}/api/iconify`],
    index: 0,
    timeout: 10000,
    rotate: 10000,
  });
}

void loadWidgetSchema();

const app = createApp(App);
app.use(createPinia());
app.use(router);
app.use(i18n);
app.mount('#app');

// Playwright test hook
(window as unknown as { __ASTROLABE_TEST_RPC?: typeof getRpc }).__ASTROLABE_TEST_RPC = ((
  method: string,
  params?: unknown,
) => getRpc().call(method, params as Record<string, unknown> | undefined)) as never;

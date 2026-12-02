import type { RouteRecordRaw } from 'vue-router';
import { createRouter, createWebHistory } from 'vue-router';

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/pages/HomePage.vue'),
  },
  {
    path: '/admin',
    component: () => import('@/pages/admin/AdminLayout.vue'),
    children: [
      {
        path: '',
        name: 'admin-overview',
        component: () => import('@/pages/admin/OverviewPage.vue'),
      },
      {
        path: 'canvas',
        name: 'admin-canvas',
        component: () => import('@/pages/admin/CanvasStudioPage.vue'),
      },
      {
        path: 'widgets',
        name: 'admin-widgets',
        component: () => import('@/pages/admin/WidgetsManagerPage.vue'),
      },
      {
        path: 'datasources',
        name: 'admin-datasources',
        component: () => import('@/pages/admin/DataSourcesPage.vue'),
      },
      {
        path: 'appearance',
        name: 'admin-appearance',
        component: () => import('@/pages/admin/AppearanceStudioPage.vue'),
      },
      {
        path: 'assets',
        name: 'admin-assets',
        component: () => import('@/pages/admin/AssetsManagerPage.vue'),
      },
      {
        path: 'mcp',
        name: 'admin-mcp',
        component: () => import('@/pages/admin/McpIntegrationPage.vue'),
      },
      {
        path: 'system',
        name: 'admin-system',
        component: () => import('@/pages/admin/SystemSettingsPage.vue'),
      },
    ],
  },
  {
    path: '/settings',
    name: 'settings',
    redirect: { name: 'admin-canvas' },
  },
];

export const router = createRouter({
  history: createWebHistory(),
  routes,
});

import type { RouteRecordRaw } from 'vue-router';

const routes: RouteRecordRaw[] = [
  {
    name: 'Example',
    path: '/example',
    component: () => import('#/views/example/index.vue'),
    meta: {
      icon: 'mdi:view-list',
      order: 10,
      title: '示例管理',
    },
  },
];

export default routes;

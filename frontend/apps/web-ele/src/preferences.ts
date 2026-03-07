import { defineOverridesPreferences } from '@vben/preferences';

export const overridesPreferences = defineOverridesPreferences({
  app: {
    name: import.meta.env.VITE_APP_TITLE,
    accessMode: 'frontend',
    defaultHomePath: '/example',
  },
  tabbar: {
    enable: false,
  },
  widget: {
    languageToggle: false,
    notification: false,
  },
});

<script lang="ts" setup>
import { computed, watch } from 'vue';

import { useWatermark } from '@vben/hooks';
import { BasicLayout, LockScreen } from '@vben/layouts';
import { preferences } from '@vben/preferences';

const userName = '访客';
const { destroyWatermark, updateWatermark } = useWatermark();

const avatar = computed(() => preferences.app.defaultAvatar);
watch(
  () => preferences.app.watermark,
  async (enable) => {
    if (enable) {
      await updateWatermark({ content: userName });
    } else {
      destroyWatermark();
    }
  },
  { immediate: true },
);
</script>

<template>
  <BasicLayout>
    <template #lock-screen>
      <LockScreen :avatar />
    </template>
  </BasicLayout>
</template>

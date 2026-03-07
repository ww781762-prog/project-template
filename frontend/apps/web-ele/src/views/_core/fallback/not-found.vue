<script lang="ts" setup>
import { useRouter } from 'vue-router';

import { ElButton, ElResult } from 'element-plus';

const router = useRouter();

function goHome() {
  router.replace('/');
}
</script>

<template>
  <div
    style="
      display: flex;
      align-items: center;
      justify-content: center;
      height: 100%;
    "
  >
    <ElResult icon="warning" sub-title="抱歉，您访问的页面不存在" title="404">
      <template #extra>
        <ElButton type="primary" @click="goHome">返回首页</ElButton>
      </template>
    </ElResult>
  </div>
</template>

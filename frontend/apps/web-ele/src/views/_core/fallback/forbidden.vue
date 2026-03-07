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
    <ElResult icon="error" sub-title="抱歉，您没有权限访问此页面" title="403">
      <template #extra>
        <ElButton type="primary" @click="goHome">返回首页</ElButton>
      </template>
    </ElResult>
  </div>
</template>

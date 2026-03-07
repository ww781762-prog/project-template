<script lang="ts" setup>
import { onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';

import {
  ElButton,
  ElCard,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
  ElMessageBox,
  ElOption,
  ElPagination,
  ElSelect,
  ElSpace,
  ElTable,
  ElTableColumn,
  ElTag,
} from 'element-plus';

import type { ExampleRecord } from '#/api/example';

import { ExampleApi } from '#/api/example';
import { formatDateTime } from '#/utils/formatTime';

const tableData = ref<ExampleRecord[]>([]);
const total = ref(0);
const loading = ref(false);

const filters = reactive({
  keyword: '',
  status: '',
  page: 1,
  limit: 10,
});

const dialogVisible = ref(false);
const dialogTitle = ref('');
const editingId = ref<null | number>(null);
const form = reactive({
  name: '',
  description: '',
  status: 'active',
});

async function loadData() {
  loading.value = true;
  try {
    const result = await ExampleApi.list(filters);
    tableData.value = result.items || [];
    total.value = result.total || 0;
  } catch {
    ElMessage.error('加载数据失败');
  } finally {
    loading.value = false;
  }
}

function handleSearch() {
  filters.page = 1;
  loadData();
}

function handlePageChange(page: number) {
  filters.page = page;
  loadData();
}

function openCreateDialog() {
  dialogTitle.value = '新建';
  editingId.value = null;
  form.name = '';
  form.description = '';
  form.status = 'active';
  dialogVisible.value = true;
}

function openEditDialog(row: ExampleRecord) {
  dialogTitle.value = '编辑';
  editingId.value = row.id;
  form.name = row.name;
  form.description = row.description;
  form.status = row.status;
  dialogVisible.value = true;
}

async function handleSubmit() {
  try {
    if (editingId.value) {
      await ExampleApi.update(editingId.value, { ...form });
      ElMessage.success('更新成功');
    } else {
      await ExampleApi.create({ ...form });
      ElMessage.success('创建成功');
    }
    dialogVisible.value = false;
    loadData();
  } catch {
    ElMessage.error('操作失败');
  }
}

async function handleDelete(row: ExampleRecord) {
  try {
    await ElMessageBox.confirm(`确认删除「${row.name}」？`, '提示', {
      type: 'warning',
    });
    await ExampleApi.remove(row.id);
    ElMessage.success('删除成功');
    loadData();
  } catch {
    // cancelled
  }
}

onMounted(() => {
  loadData();
});
</script>

<template>
  <Page description="基础 CRUD 示例页面" title="示例管理">
    <ElCard>
      <ElForm inline @submit.prevent="handleSearch">
        <ElFormItem label="关键词">
          <ElInput
            v-model="filters.keyword"
            clearable
            placeholder="搜索名称"
            @clear="handleSearch"
          />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSelect
            v-model="filters.status"
            clearable
            placeholder="全部"
            @change="handleSearch"
          >
            <ElOption label="启用" value="active" />
            <ElOption label="停用" value="inactive" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem>
          <ElSpace>
            <ElButton type="primary" @click="handleSearch">查询</ElButton>
            <ElButton type="primary" @click="openCreateDialog">新建</ElButton>
          </ElSpace>
        </ElFormItem>
      </ElForm>

      <ElTable v-loading="loading" :data="tableData" stripe>
        <ElTableColumn label="ID" prop="id" width="80" />
        <ElTableColumn label="名称" min-width="160" prop="name" />
        <ElTableColumn label="描述" min-width="200" prop="description" />
        <ElTableColumn label="状态" width="100">
          <template #default="{ row }">
            <ElTag :type="row.status === 'active' ? 'success' : 'info'">
              {{ row.status === 'active' ? '启用' : '停用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.createdAt) }}
          </template>
        </ElTableColumn>
        <ElTableColumn fixed="right" label="操作" width="160">
          <template #default="{ row }">
            <ElButton link type="primary" @click="openEditDialog(row)">
              编辑
            </ElButton>
            <ElButton link type="danger" @click="handleDelete(row)">
              删除
            </ElButton>
          </template>
        </ElTableColumn>
      </ElTable>

      <div style="margin-top: 16px; display: flex; justify-content: flex-end">
        <ElPagination
          v-model:current-page="filters.page"
          :page-size="filters.limit"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="handlePageChange"
        />
      </div>
    </ElCard>

    <ElDialog v-model="dialogVisible" :title="dialogTitle" width="500">
      <ElForm label-width="80px">
        <ElFormItem label="名称" required>
          <ElInput v-model="form.name" placeholder="请输入名称" />
        </ElFormItem>
        <ElFormItem label="描述">
          <ElInput
            v-model="form.description"
            :rows="3"
            placeholder="请输入描述"
            type="textarea"
          />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSelect v-model="form.status">
            <ElOption label="启用" value="active" />
            <ElOption label="停用" value="inactive" />
          </ElSelect>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton type="primary" @click="handleSubmit">确认</ElButton>
      </template>
    </ElDialog>
  </Page>
</template>

# 前端模板

基于 [Vben Admin 5.x](https://github.com/vbenjs/vue-vben-admin) + Element Plus 的后台管理前端模板。

## 搭建步骤

### 1. 获取 Vben Admin 脚手架

```bash
git clone https://github.com/vbenjs/vue-vben-admin.git .
git checkout main
```

### 2. 覆盖应用文件

将本目录下 `apps/web-ele/` 的内容复制到克隆后的仓库对应位置：

```bash
cp -r apps/web-ele/src/* <vben-admin-root>/apps/web-ele/src/
cp apps/web-ele/.env* <vben-admin-root>/apps/web-ele/
cp apps/web-ele/vite.config.mts <vben-admin-root>/apps/web-ele/
```

### 3. 安装依赖并启动

```bash
cd <vben-admin-root>
pnpm install
pnpm dev:ele
```

## 定制文件说明

| 文件 | 说明 |
|------|------|
| `.env` / `.env.development` / `.env.production` | 环境变量（应用标题、API 地址等） |
| `src/preferences.ts` | Vben Admin 偏好覆盖（首页路径、标签页开关等） |
| `src/api/request.ts` | HTTP 请求客户端（拦截器、API 签名、错误处理） |
| `src/api/example.ts` | 示例 API 模块 |
| `src/utils/apiAuth.ts` | HMAC-SHA256 API 签名生成 |
| `src/utils/formatTime.ts` | UTC 时间格式化工具 |
| `src/router/routes/modules/*.ts` | 业务路由模块 |
| `src/views/example/index.vue` | 示例 CRUD 页面 |
| `src/adapter/` | Element Plus 组件适配（Vben Form 等） |
| `src/locales/index.ts` | 国际化配置（Element Plus + dayjs） |
| `src/layouts/` | 布局组件 |

## 新增页面流程

1. 在 `src/api/` 下创建 API 文件（参考 `example.ts`）
2. 在 `src/views/` 下创建页面目录和 `index.vue`
3. 在 `src/router/routes/modules/` 下创建路由文件
4. 路由的 `meta.icon` 使用 [Iconify](https://icon-sets.iconify.design/) 图标名称

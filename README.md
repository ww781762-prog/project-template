# project-template

前后端分离项目模板，包含：

- `backend`：Go + Gin + Gorm + Redis 的后端骨架
- `frontend`：Vue 3 + TypeScript + Vben Admin（Ant Design Vue）的前端骨架

适合作为中后台项目的快速起步模板，在此基础上扩展业务模块。

## 技术栈

### 后端（`backend`）

- Go `1.25+`
- Gin
- Gorm（MySQL）
- Redis
- Zap（结构化日志）
- Viper（配置加载与环境变量替换）

### 前端（`frontend`）

- Node `>=20.19.0`
- pnpm `>=10`
- Vue 3 + TypeScript
- Vite
- Pinia + Vue Router
- Ant Design Vue + Vben 生态包

## 目录结构

```text
project-template/
├── backend/
│   ├── cmd/app_server/         # 后端入口
│   ├── configs/                # config.yaml / dev / prod
│   ├── internal/               # 业务代码（api/biz/data/middleware/pkg/server）
│   ├── .env.example            # 环境变量示例
│   └── Makefile
├── frontend/
│   ├── apps/web-antd/          # 主前端应用
│   ├── packages/               # 共享包
│   └── package.json
└── .cursor/rules/              # AI 协作规则
```

## 环境准备

1. 必须使用 Docker / Docker Compose 运行后端依赖与服务（MySQL、Redis、backend）。
2. 进入 `backend` 后先准备环境变量文件（基于 `.env.example`）：

```bash
cd backend
cp .env.example .env
# 按需修改 .env 中的 DB_PASSWORD / REDIS_PASSWORD / JWT_SECRET
```

> 说明：`docker-compose.yml` 会读取 `backend/.env` 中的变量注入到容器。

## 快速启动

### 1) 启动后端

```bash
cd backend
docker compose up -d --build
```

默认监听地址可在 `backend/configs/config*.yaml` 中配置（默认 `0.0.0.0:8080`）。

### 2) 启动前端

```bash
cd frontend
pnpm install
pnpm dev:antd
```

前端开发默认端口来自 `frontend/apps/web-antd/.env.development`（当前为 `5666`）。

## 常用命令

### 后端

```bash
cd backend
docker compose up -d --build    # 构建并启动（部署/开发）
docker compose ps               # 查看容器状态
docker compose logs -f app      # 查看后端服务日志
docker compose restart app      # 重启后端服务
docker compose down             # 停止并移除容器
```

### 前端

```bash
cd frontend
pnpm dev:antd          # 启动主应用
pnpm lint              # lint
pnpm check:type        # 类型检查
pnpm test:unit         # 单元测试（vitest）
pnpm test:e2e          # E2E 测试（playwright）
pnpm build:app         # 构建 web-antd
```

## 开发规范（已落地）

- 后端规则：`.cursor/rules/backend-rules.mdc`
- 前端规则：`.cursor/rules/frontend-rules.mdc`

建议在开发前先阅读对应规则，确保架构、错误处理、测试与代码风格一致。

# 项目模板

基于 Go + Gin + GORM 后端 和 Vue 3 + Vben Admin + Element Plus 前端的全栈项目模板。

## 技术栈

### 后端

| 技术 | 用途 |
|------|------|
| Go + Gin | Web 框架 |
| GORM + MySQL | ORM 与数据库 |
| Viper + godotenv | 配置管理 |
| Zap | 结构化日志 |
| HMAC-SHA256 | API 签名认证 |

### 前端

| 技术 | 用途 |
|------|------|
| Vue 3 + TypeScript | 前端框架 |
| Vben Admin 5.x | 后台管理脚手架 |
| Element Plus | UI 组件库 |
| Vite | 构建工具 |
| Pinia | 状态管理 |
| Vue Router | 路由 |

## 目录结构

```
project-template/
├── backend/                    # Go 后端
│   ├── main.go                 # 入口：初始化 DB、启动服务
│   ├── config.go               # Viper 配置加载
│   ├── config.yaml             # 默认配置文件
│   ├── router.go               # 路由注册（Repository → Service → Handler）
│   ├── go.mod
│   ├── logger/                 # Zap 日志封装
│   ├── middleware/             # CORS / API Key 认证 / 限流
│   ├── handlers/               # HTTP 控制器 + 统一响应
│   ├── dto/                    # 请求/响应数据传输对象
│   ├── models/                 # GORM 数据模型
│   ├── repository/             # 数据访问层（接口 + 实现）
│   └── service/                # 业务逻辑层（接口 + 实现）
│
└── frontend/                   # Vue 前端（Vben Admin monorepo）
    └── apps/web-ele/           # Element Plus 版本应用
        ├── vite.config.mts     # Vite 配置（proxy 到后端）
        ├── .env*               # 环境变量
        └── src/
            ├── main.ts         # 应用入口
            ├── bootstrap.ts    # Vue 应用启动
            ├── app.vue         # 根组件
            ├── preferences.ts  # Vben 偏好覆盖
            ├── api/            # API 请求层
            ├── router/         # 路由配置
            ├── views/          # 页面组件
            ├── adapter/        # Vben 表单组件适配
            ├── layouts/        # 布局
            ├── locales/        # 国际化
            ├── store/          # Pinia Store
            └── utils/          # 工具函数
```

## 快速开始

### 后端

```bash
cd backend

# 复制环境变量
cp .env.example .env
# 编辑 .env 填入实际的 MySQL 连接信息

# 下载依赖
go mod tidy

# 启动服务（默认监听 :8080）
go run .
```

### 前端

前端基于 [Vben Admin 5.x](https://github.com/vbenjs/vue-vben-admin) monorepo。

```bash
# 1. 克隆 Vben Admin 脚手架
git clone https://github.com/vbenjs/vue-vben-admin.git frontend
cd frontend

# 2. 用模板文件覆盖 apps/web-ele 目录
#    将 project-template/frontend/apps/web-ele 下的文件复制到对应位置

# 3. 安装依赖
pnpm install

# 4. 启动开发服务器
pnpm dev:ele
```

开发服务器启动后访问 http://localhost:5777，Vite 会自动将 `/api` 请求代理到后端 `http://127.0.0.1:8080`。

## 核心模式说明

### 后端分层架构

```
请求 → middleware → handler → service → repository → DB
                       ↕          ↕
                      dto       models
```

- **Handler**：接收请求、参数绑定校验、调用 Service、返回统一响应
- **Service**：业务逻辑，接收/返回 DTO
- **Repository**：数据访问，接口 + 实现解耦

### 新增业务模块

1. `models/` 下新增 GORM 模型
2. `dto/` 下新增请求/响应结构体
3. `repository/` 下新增仓储接口和实现
4. `service/` 下新增业务逻辑
5. `handlers/` 下新增控制器
6. `router.go` 中注册路由
7. `main.go` 的 `AutoMigrate` 中添加新模型

### 前端新增页面

1. `src/api/` 下新增 API 文件
2. `src/views/` 下新增页面组件
3. `src/router/routes/modules/` 下新增路由模块

### API 认证

前后端通过 HMAC-SHA256 签名认证：
- 前端：`utils/apiAuth.ts` 生成 `X-API-Key` / `X-Timestamp` / `X-Signature` 请求头
- 后端：`middleware/auth.go` 验证签名

**重要**：使用前请修改 `API_KEY` 和 `API_SECRET`，前后端保持一致。

## 使用须知

- 后端 `config.yaml` 中的敏感信息（数据库密码、密钥等）应通过 `.env` 环境变量覆盖
- 前端 `utils/apiAuth.ts` 中的密钥需要与后端 `config.yaml` / `.env` 保持一致
- 生产环境建议使用 Nginx 反向代理前端静态文件，并将 `/api` 转发到后端服务

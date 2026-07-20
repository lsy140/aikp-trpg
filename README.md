# AI-KP TRPG Platform

TRPG AI 守秘人（KP）平台。Go + Gin 后端，Vue 3 + Vite 前端，提供用户邮箱注册登录、JWT 认证。

## 项目结构

```
├── go.mod
├── server/                         # Go 后端
│   ├── main.go                     # 入口：连接 DB → 启动服务
│   ├── enter.go                    # 依赖注入组合入口（Router → API → Service → Model）
│   ├── config/
│   │   ├── config.go               # 环境变量配置
│   │   └── db.go                   # 自动建库（EnsureDatabase / OpenWithEnsure）
│   ├── model/
│   │   ├── common.go               # 统一响应 { code, data, msg }
│   │   └── user.go                 # 用户模型 + 请求/响应 DTO
│   ├── service/
│   │   ├── auth_service.go         # 认证业务逻辑（注册/登录/JWT）
│   │   └── auth_service_test.go    # Service 层单元测试（7 用例）
│   ├── api/v1/
│   │   ├── auth.go                 # 认证 API 处理
│   │   └── auth_test.go            # API 层测试（6 用例）
│   ├── router/
│   │   └── router.go               # 路由注册
│   └── middleware/
│       ├── auth_middleware.go       # JWT Bearer Token 中间件
│       └── auth_middleware_test.go  # Middleware 测试（5 用例）
└── frontend/                       # Vue 3 前端
    ├── vite.config.js              # Vite 配置（含 /api 代理）
    └── src/
        ├── main.js                 # 入口：挂载 Pinia + Router
        ├── App.vue                 # 应用壳（导航栏 + 路由出口 + 登录态切换）
        ├── utils/
        │   └── api.js              # Axios 实例 + JWT 拦截器 + API 函数
        ├── stores/
        │   └── auth.js             # Pinia 认证 Store（token/用户状态）
        ├── router/
        │   └── index.js            # Vue Router + 路由守卫
        └── views/
            ├── LoginView.vue       # 登录页
            ├── RegisterView.vue    # 注册页
            ├── HomeView.vue        # 首页（登录后）
            └── ProfileView.vue     # 个人中心
```

## 环境要求

- Go >= 1.25
- Node.js >= 20
- MySQL >= 8.0

## 快速开始

### 1. 创建 MySQL 用户（仅首次）

数据库和表由程序启动时自动创建，只需确保 MySQL 用户存在：

```sql
CREATE USER IF NOT EXISTS 'trpg'@'localhost' IDENTIFIED BY 'trpg';
GRANT ALL PRIVILEGES ON trpg_backend.* TO 'trpg'@'localhost';
GRANT ALL PRIVILEGES ON trpg_backend_test.* TO 'trpg'@'localhost';
FLUSH PRIVILEGES;
```

### 2. 配置环境变量

所有配置项均有默认值，无需 `.env` 文件即可运行。

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `DB_DSN` | `trpg:trpg@tcp(127.0.0.1:3306)/trpg_backend?charset=utf8mb4&parseTime=True&loc=Local` | MySQL 连接串 |
| `JWT_SECRET` | `change-me` | JWT 签名密钥，生产环境务必修改 |
| `SERVER_PORT` | `8080` | 后端端口 |

### 3. 安装依赖

```bash
# Go 后端（国内网络使用代理）
GOPROXY=https://goproxy.cn,direct go mod tidy

# 前端
cd frontend && npm install
```

### 4. 启动

**后端：**
```bash
go run server/main.go server/enter.go
# 输出: 数据库连接成功 → 服务启动于 http://localhost:8080
```

**前端（另一个终端）：**
```bash
cd frontend && npm run dev
# 输出: http://localhost:5173/
```

前端 Vite dev server 自动将 `/api/*` 请求代理到后端 `http://127.0.0.1:8080`。

### 5. 验证

```bash
# 后端健康检查
curl http://localhost:8080/api/health

# 前端页面（浏览器打开）
http://localhost:5173/
```

## 前端页面

| 路径 | 说明 | 认证 |
|------|------|------|
| `/login` | 登录页 | 仅未登录 |
| `/register` | 注册页 | 仅未登录 |
| `/` | 首页（游戏入口） | 需登录 |
| `/profile` | 个人中心 | 需登录 |

路由守卫：未登录自动跳转 `/login`，已登录访问 guest 页面自动跳转 `/`。

## API 文档

统一响应格式：`{ "code": 0, "data": ..., "msg": "..." }`，`code=0` 表示成功。

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/health` | 健康检查 | — |
| POST | `/api/auth/register` | 注册 | — |
| POST | `/api/auth/login` | 登录 | — |
| GET | `/api/auth/me` | 获取当前用户信息 | Bearer Token |

### POST /api/auth/register

```json
// 请求
{ "email": "player@example.com", "password": "123456", "nickname": "调查员" }

// 成功 201
{ "code": 0, "data": { "id": 1, "email": "player@example.com", "nickname": "调查员", ... }, "msg": "注册成功" }

// 重复 409
{ "code": 409, "data": null, "msg": "该邮箱已被注册" }
```

### POST /api/auth/login

```json
// 请求
{ "email": "player@example.com", "password": "123456" }

// 成功 200
{ "code": 0, "data": { "token": "eyJ...", "user": { ... } }, "msg": "登录成功" }

// 错误 401
{ "code": 401, "data": null, "msg": "邮箱或密码错误" }
```

### GET /api/auth/me

```http
Authorization: Bearer <token>
```

```json
// 成功 200
{ "code": 0, "data": { "id": 1, "email": "player@example.com", "nickname": "调查员", ... }, "msg": "ok" }
```

## 运行测试

测试库由程序自动创建，直接运行即可：

```bash
go test -v ./server/service/ ./server/api/v1/ ./server/middleware/
```

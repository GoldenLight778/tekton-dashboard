# Tekton Dashboard 开发与流程规范文档

> 本文档描述 Tekton Dashboard（Go + Gin + SQLite/MySQL/Postgres 后端，React 18 + Carbon Design 前端，支持单二进制、Docker 单容器及 Kubernetes 部署）的工程架构、开发约定与日常发布流程。

---

## 1. 核心技术选型

| 分层 | 技术选型 | 说明 |
|:---|:---|:---|
| **后端框架** | **Gin (Go 1.22+, 验证 1.27.x)** | 高性能 REST API、中间件流水线、SSE 实时日志流推送 |
| **数据库** | **SQLite / MySQL / PostgreSQL** | 默认采用纯 Go SQLite (`modernc.org/sqlite`，无须 CGO)；支持切换外部 MySQL/Postgres |
| **数据访问** | **`database/sql` + Repository 模式** | 数据仓储接口隔离，业务 Service 零数据库方言感知，便于单测 Fake 注入 |
| **数据库初始化** | **原生 SQL (`init.sql`)** | 初始化脚本位于 `backend/db/init/{sqlite3,mysql,postgres}/init.sql`，支持手动导入及启动自动幂等执行 |
| **认证与加密** | **JWT (golang-jwt/jwt/v5) + bcrypt + AES-256-GCM** | 内置管理员与多角色 RBAC；凭据敏感信息高强度加密存储并脱敏展示 |
| **Kubernetes 适配** | **client-go + Dynamic Client** | 优先使用 `in-cluster` 模式连接集群，集群外本地运行自动回退 `kubeconfig` |
| **结构化日志** | **Go 标准库 `slog` + `klog` 接管** | 控制台与按天归档文件 (`logs/server_YYYY-M-D.log`) 统一输出结构化 JSON 日志（3 位毫秒时间戳） |
| **前端体系** | **React 18 + Carbon Design + Vite + Vitest** | 支持 `npm run dev` 代理联调与 `npm run dev:mock` 纯 Mock 独立开发 |

---

## 2. 统一代码仓库目录结构

```text
tekton-dashboard/
├── backend/                        # 后端 Go 服务根目录
│   ├── cmd/
│   │   └── dashboard/              # 主服务入口 main.go
│   ├── configs/                    # 内嵌配置文件 (embed.FS)
│   │   ├── main.yaml               # 默认生产/容器配置 (引用环境变量)
│   │   └── dev.yaml                # 开发环境配置 (-tags dev)
│   ├── db/
│   │   └── init/                   # sqlite3 / mysql / postgres 原生初始化 SQL (init.sql)
│   ├── internal/                   # 后端内部包
│   │   ├── api/                    # HTTP Handler 接口层：请求参数校验、标准化响应
│   │   ├── compiler/               # 流水线 DSL 编译器：DSL → Tekton CRD 转换
│   │   ├── config/                 # 统一配置加载层：Env / Yaml 优先级合并
│   │   ├── crypto/                 # JWT 令牌签发、密码散列与 AES 凭据加解密
│   │   ├── executor/               # 流水线执行引擎
│   │   ├── k8s/                    # Kubernetes 客户端 Bundle 构建与代理初始化
│   │   ├── repository/             # 仓储接口与 SQLite/MySQL/PG 跨方言实现
│   │   ├── server/                 # Gin 路由注册、中间件装配、静态资源与 SPA 托管
│   │   ├── service/                # 核心业务逻辑层 (事务、审计、生命周期流转)
│   │   └── webhook/                # GitHub / GitLab / 通用 Webhook 事件解析适配
│   ├── pkg/                        # 跨模块通用工具库 (Logging、Proxy 等)
│   └── go.mod / go.sum             # Go 依赖配置
├── frontend/                       # 前端 React 18 模块根目录
│   ├── .env                        # VITE_API_BASE_URL 与 VITE_PROXY_TARGET 配置
│   ├── src/                        # 前端主应用源码
│   ├── packages/                   # 独立共享 npm 包 (components, utils, graph)
│   ├── vite.config.js              # Vite 配置文件 (代理规则、构建规则)
│   └── package.json                # 前端依赖与构建脚本
├── conf/                           # Nginx 与 Supervisord 容器配置
├── docs/                           # 官方文档库
├── Dockerfile                      # 多阶段容器镜像构建文件
├── release.yaml                    # Kubernetes 部署清单
├── build.ps1                       # Windows 专属构建脚本
└── DEVELOPMENT.md                  # 根目录快速上手指南
```

---

## 3. 架构分层依赖原则

后端代码严格遵守**单向依赖**原则：

$$\text{api (HTTP Handler)} \longrightarrow \text{service (业务逻辑)} \longrightarrow \text{repository / executor / compiler (数据访问与外部抽象)}$$

- **Handler 层 (`internal/api`)**：仅负责解析 HTTP 请求参数、调用 Service 层方法、输出统一的 JSON 包装响应，**严禁直接访问数据库连接或 K8s 客户端**。
- **Service 层 (`internal/service`)**：封装具体业务规则、编排事务与审计日志。Service 仅依赖仓储的 **Interface 接口**，绝不依赖具体 SQL 实现，确保单元测试时可注入 Mock。
- **Repository 层 (`internal/repository`)**：实现 SQL 增删改查。使用 `Rebind()` 自动适配 SQLite/MySQL（`?` 占位符）与 PostgreSQL（`$1, $2` 占位符）。
- **Executor 层 (`internal/executor`)**：封装对流水线执行生命周期的抽象，对接 Kubernetes Tekton CRD。

---

## 4. 本地日常开发模式

### 4.1 模式一：纯前端 Mock 独立开发（无须启动后端）
```bash
cd frontend && npm run dev:mock
```

### 4.2 模式二：前后端联合联调开发
```bash
# 终端 1：启动后端服务 (监听 8080 端口，自动初始化 SQLite 数据库)
cd backend && go run -tags dev ./cmd/dashboard

# 终端 2：启动前端联调模式 (Vite 将 /api 代理至 .env 中的 VITE_PROXY_TARGET)
cd frontend && npm run dev
```
默认管理员账号密码为：`admin` / `admin123`。

---

## 5. 编译命令总览

### 5.1 使用原生 `npm` 与 `go` 命令
完整细节请参阅：👉 **[docs/dev/native-build.md](../dev/native-build.md)**。

```bash
# 前端构建
cd frontend && npm ci && npm run build

# 后端构建（默认使用 configs/main.yaml）
cd backend && CGO_ENABLED=0 go build -ldflags "-s -w" -o bin/dashboard ./cmd/dashboard
```

### 5.2 使用 Windows PowerShell `build.ps1`
```powershell
# 编译全套（前端 + 后端 Windows 版）
.\build.ps1 -Frontend -Target windows

# 交叉编译 Linux 版后端
.\build.ps1 -Target linux

# 运行测试并编译全平台产物
.\build.ps1 -Test -Target all
```

---

## 6. 数据库设计与初始化管理

1. **幂等初始化机制**：
   `backend/db/init/{sqlite3,mysql,postgres}/init.sql` 采用全量幂等写法（`CREATE TABLE IF NOT EXISTS`、内联索引及幂等 `INSERT`），既可以直接使用 `sqlite3` / `mysql` / `psql` 手动导入，也会在后端服务启动时自动执行。
2. **连接池与锁控制**：
   - SQLite 默认开启 WAL 日志模式（`PRAGMA journal_mode=WAL;`）并设置 `busy_timeout=5000`，有效避免并发写争用。
   - 生产环境建议根据 QPS 配置连接池大小（`max_open_conns` 与 `max_idle_conns`）。

---

## 7. 质量保障与测试规范

| 测试层级 | 测试目标 | 执行命令 | 说明 |
|:---|:---|:---|:---|
| **后端单测** | Repository、Config、Server API 流程 | `cd backend && go test -v ./...` | 使用内存 SQLite 或临时文件运行真实事务与接口断言 |
| **前端单测** | 组件渲染、工具函数、状态流转 | `cd frontend && npx vitest run` | 基于 Vitest 与 Testing Library 进行断言 |
| **代码规范** | Go 语法与依赖健康 | `cd backend && go vet ./...` | 遵循标准 Go 编码格式 |
| **代码格式** | 前端 ESLint & Prettier | `cd frontend && npm run lint` | 统一团队样式与代码规范 |

---

## 8. 容器与生产发布流程

1. **Nginx + Go 双进程单容器架构**：
   `Dockerfile` 将前端构建产物放入 `/usr/share/nginx/html`，Nginx 监听 `8081` 端口提供静态资源与 `/api/` 反向代理（含 WebSocket 升级支持），后端 Go 二进制监听 `127.0.0.1:8080`（或 `:8080`），由 `supervisord` 统一托管并以非 root 用户 `10001:10001` 运行。
2. **纯静态可执行文件**：
   通过 `CGO_ENABLED=0 go build -ldflags "-s -w"` 编译出的后端二进制文件不依赖任何系统动态链接库，可直接运行在 Alpine Linux 等极简基础镜像中。
3. **版本号与健康检查**：
   可通过 `GET /api/platform/v1/version` 获取服务版本并作为 Kubernetes `livenessProbe` / `readinessProbe` 探针端点。

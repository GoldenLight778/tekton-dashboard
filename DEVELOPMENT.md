# Tekton Dashboard 开发指南 (Development Guide)

欢迎参与 **Tekton Dashboard** 的开发！本项目基于 **Go + Gin + SQLite/MySQL/PostgreSQL** 后端与 **React 18 + IBM Carbon Design + Vite** 前端构建，深度集成原生 Tekton Pipelines 与 Tekton Triggers。

---

## 1. 架构总览与工程布局

```text
tekton-dashboard/
├── frontend/                   # 前端工程 (React 18, Vite, Carbon, Vitest)
│   ├── .env                    # 前端接口地址与开发代理配置
│   ├── src/                    # 平台与 Tekton 仪表盘业务源码
│   ├── packages/               # 共享组件库与工具包
│   └── dist/                   # 生产编译输出目录
├── backend/                    # 后端工程 (Go 1.22+, Gin, SQLite/MySQL/Postgres)
│   ├── cmd/dashboard/          # 后端主服务入口 (main.go)
│   ├── configs/                # 内嵌配置 (main.yaml 默认配置, dev.yaml 开发配置)
│   ├── internal/               # 业务逻辑、DSL编译器、K8s适配器、数据仓储
│   └── bin/                    # 编译二进制产物目录
├── conf/                       # Nginx 与 Supervisord 容器运行配置
├── Dockerfile                  # 多阶段镜像构建文件
├── release.yaml                # Kubernetes 部署清单
├── build.ps1                   # Windows PowerShell 构建脚本
└── docs/                       # 完整设计文档与 API 规范
```

---

## 2. 快速开始 (Quick Start)

### 2.1 依赖工具
- **Go**：≥ 1.22（推荐 1.24+ 或 1.27.x）
- **Node.js**：≥ 18（推荐 20.x 或 24.x）+ **npm**

### 2.2 启动本地开发

#### 方式一：原生 `npm` 与 `go` 命令（推荐）
详见专项文档：👉 **[原生编译与运行指南 (docs/dev/native-build.md)](./docs/dev/native-build.md)**

```bash
# 前端：
cd frontend
npm ci
npm run dev        # 联调模式，将 /api 代理至 VITE_PROXY_TARGET (默认 http://127.0.0.1:8080)
# 或
npm run dev:mock   # 纯前端 Mock 模式

# 后端：
cd backend
go run -tags dev ./cmd/dashboard
```

#### 方式二：Windows PowerShell `build.ps1`

```powershell
# 编译前端并编译 Windows 版后端
.\build.ps1 -Frontend -Target windows

# 运行后端
.\backend\bin\dashboard.exe
```

---

## 3. 配置体系与环境变量

### 3.1 后端配置 (`backend/configs/`)

后端目前精简为两套内嵌配置（通过 Go build tag 切换默认值，无需在 `release.yaml` 中额外设置 `APP_ENV`）：

| 构建方式 | 默认配置 | 说明 |
|:---|:---|:---|
| **默认编译 (`go build ./cmd/dashboard`)** | `configs/main.yaml` | 用于容器与 Kubernetes 部署，字段默认引用系统环境变量 |
| **开发构建 (`go run -tags dev ./cmd/dashboard`)** | `configs/dev.yaml` | 本地开发模式，开启 `debug` 日志并默认使用 `./data/platform-dev.db` |

### 3.2 后端常用环境变量

配置优先级：**环境变量 > 配置文件默认值**。

- `APP_ADDR`：HTTP 服务监听地址，默认 `:8080`。
- `LOG_LEVEL`：日志级别（`debug` / `info` / `warn` / `error`），`main.yaml` 默认 `info`。
- `DB_DRIVER`：数据库驱动（`sqlite` / `mysql` / `postgres`），默认 `sqlite`。
- `DB_DATASOURCE`：数据库连接串或 SQLite 文件路径，默认 `/data/tekton-dashboard.db`（`dev.yaml` 为 `./data/platform-dev.db`）。
- `JWT_SECRET`：JWT 签名密钥（生产环境务必覆盖）。
- `SECRET_KEY`：用于凭据对称加密的 32 字节 AES-GCM 密钥（生产环境务必覆盖）。
- `ADMIN_USERNAME`：首次启动初始化管理员账号的用户名，默认 `admin`。
- `ADMIN_PASSWORD`：首次启动初始化管理员账号的默认密码，默认 `admin123`。
- `INSTALLED_NAMESPACE`：Tekton Dashboard 所在命名空间，默认 `tekton-pipelines`。

> Kubernetes 客户端固定优先尝试 `in-cluster` 模式；若在集群外本地运行，会自动回退至本地 `kubeconfig`（或测试 Mock 兜底），无需额外配置 `kubernetes:` YAML 段。

### 3.3 前端配置 (`frontend/.env`)

- `VITE_API_BASE_URL`：前端请求后端的 Base URL。同域容器部署（Nginx 将 `/api/` 反向代理至后端）保持为空即可；前后端分离部署时可填写完整后端地址。
- `VITE_PROXY_TARGET`：Vite 本地开发服务器 `/api` 反向代理目标，默认 `http://127.0.0.1:8080`。

---

## 4. 测试与代码质量

### 4.1 后端测试
```bash
cd backend
go test -v ./...
```

### 4.2 前端测试与 Lint
```bash
cd frontend
npx vitest run
npm run lint
```

---

## 5. 核心文档导航

- 📘 **[后端接口规范文档 (docs/dev/api.md)](./docs/dev/api.md)**：包含全部 RESTful API、统一错误码、SSE 实时日志流、K8s 反向代理与 Webhook 规范。
- 🛠️ **[npm & go 原生编译指南 (docs/dev/native-build.md)](./docs/dev/native-build.md)**：前端 Vite 原生打包、后端交叉编译与静态资源托管步骤。
- 🏛️ **[平台开发规范与架构设计 (docs/platform/DEVELOPMENT.md)](./docs/platform/DEVELOPMENT.md)**：分层依赖原则（API → Service → Repository）、数据库迁移流程与设计标准。
- 🚀 **[平台部署与安装手册 (docs/install.md)](./docs/install.md)**：单体二进制部署、容器化部署与 Kubernetes 安装指南。
- 👥 **[贡献者指南 (CONTRIBUTING.md)](./CONTRIBUTING.md)**：提交规范、分支管理与 PR 验收标准。

# Tekton Dashboard

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.22%2B%20(1.27.x)-00ADD8?logo=go)](./backend/go.mod)
[![Node Version](https://img.shields.io/badge/Node.js-18%2B%20(24.x)-339933?logo=node.js)](./frontend/package.json)
[![Frontend](https://img.shields.io/badge/Frontend-React%2018%20%2B%20Carbon-61DAFB?logo=react)](./frontend)

**Tekton Dashboard** 是一套基于原生 [Tekton Pipelines](https://github.com/tektoncd/pipeline) 与 [Tekton Triggers](https://github.com/tektoncd/triggers) 的现代化云原生 CI/CD 控制台与多租户 DevOps 平台。项目采用 **Go + Gin + SQLite/MySQL/PostgreSQL** 后端与 **React 18 + Vite + IBM Carbon Design** 前端构建，提供任务库/流水线在线编辑、历史运行追踪、快速切换运行实例、多租户项目管理、凭据加密托管、SSE 实时日志流与 Kubernetes 原生 API 代理能力。

---

## ✨ 核心特性

- 🧭 **原生 Tekton 资源全生命周期管理**：完整支持 `Task`、`TaskRun`、`Pipeline`、`PipelineRun`、`EventListener`、`TriggerTemplate`、`TriggerBinding` 等原生 CRD 查看、创建与在线 YAML 编辑。
- 🔄 **任务库 / 流水线联动体验**：
  - 任务库（Tasks / ClusterTasks）与流水线（Pipelines）详情页内置**历史任务 / 历史运行**标签页，可直接跳转对应运行详情；
  - TaskRun / PipelineRun 详情页顶部提供**运行实例切换器（RunSwitcher）**，支持按名称与状态实时筛选并一键切换。
- 🏢 **多租户项目空间与凭据托管**：按项目划分流水线空间；对 Git Token、SSH 私钥、Kubeconfig 等敏感凭据采用 **AES-256-GCM** 加密存储并默认脱敏返回。
- 📡 **实时日志流与结构化服务端日志**：
  - 前端支持步骤级垂直日志展示、ANSI 着色、日志级别过滤与分组折叠；
  - 后端基于 Go 标准库 `slog` 输出统一 JSON 结构化日志（同时接管 `klog` 输出），支持按天轮转归档至 `logs/server_YYYY-M-D.log`。
- 🔒 **Kubernetes 生产级安全合规**：单容器集成 Nginx（监听 `8081`）+ 后端服务（监听 `8080`）+ Supervisord，满足 Kubernetes `PodSecurity restricted:latest`（非 root 用户 `10001:10001`、只读根文件系统兼容与最小权限集）。

---

## 🏗️ 代码库架构与目录布局

```text
tekton-dashboard/
├── frontend/                   # 前端工程 (React 18, Vite, Carbon Design, Vitest)
│   ├── .env                    # 前端环境变量配置 (VITE_API_BASE_URL, VITE_PROXY_TARGET)
│   ├── src/                    # 平台与 Tekton 控制台业务源码
│   ├── packages/               # 共享基础组件库 (components, utils, graph)
│   ├── mock/                   # 纯前端本地独立运行 Mock 数据集
│   └── dist/                   # 前端生产构建输出目录 (assets/{fonts,images,css,js})
├── backend/                    # 后端服务 (Go 1.22+, Gin, SQLite/MySQL/PG)
│   ├── cmd/dashboard/          # 后端主程序入口 (main.go)
│   ├── configs/                # 内嵌配置文件 (main.yaml 默认生产配置, dev.yaml 开发配置)
│   ├── db/init/                # 数据库初始化 SQL (sqlite3/mysql/postgres/init.sql)
│   ├── internal/               # 核心业务包 (api, compiler, config, executor, k8s, repository, server, service)
│   └── pkg/                    # 公共基础包 (logging, proxy, middleware 等)
├── conf/                       # 容器运行时配置 (nginx.conf, tekton-dashboard.conf, supervisord.conf)
├── deploy/                     # 部署与测试辅助资源
├── docs/                       # 项目技术与部署文档
├── Dockerfile                  # 多阶段容器镜像构建文件 (Node + Go + Alpine Nginx + Supervisord)
├── release.yaml                # Kubernetes 完整部署清单 (Deployment, Service, RBAC, ConfigMap)
├── build.ps1                   # Windows PowerShell 编译脚本
├── DEVELOPMENT.md              # 本地开发流程说明
└── LICENSE                     # 开源许可协议 (Apache 2.0)
```

---

## 🚀 快速启动

### 运行环境准备
- **Go**：≥ 1.22（推荐 1.24+ 或 1.27.x）
- **Node.js**：≥ 18（推荐 20.x 或 24.x）与 **npm**

### 方式一：原生 `npm` 与 `go` 命令（推荐）

详见专项文档：👉 **[原生编译与运行指南 (docs/dev/native-build.md)](./docs/dev/native-build.md)**

```bash
# 1. 启动前端开发服务器（代理 /api 至后端 8080）
cd frontend
npm ci
npm run dev
# 或纯前端 Mock 模式：npm run dev:mock

# 2. 启动后端开发服务（使用 -tags dev 加载 configs/dev.yaml）
cd backend
go run -tags dev ./cmd/dashboard
```

### 方式二：使用 Windows PowerShell `build.ps1`

```powershell
# 编译前端静态资源并生成 Windows 版后端二进制
.\build.ps1 -Frontend -Target windows

# 运行服务
.\backend\bin\dashboard.exe
```

### 方式三：容器构建与 Kubernetes 部署

```bash
# 构建容器镜像
docker build -t tekton-dashboard:latest .

# 部署至 Kubernetes 集群（需提前安装 Tekton Pipelines）
kubectl apply -f release.yaml
```

---

## 🔑 默认登录认证信息

当后端服务首次启动时，系统会自动在数据库中初始化默认超级管理员账号：
- **管理员账号**：`admin`（可通过环境变量 `ADMIN_USERNAME` 或配置文件 `app.admin_username` 自定义）
- **默认初始密码**：`admin123`（可通过环境变量 `ADMIN_PASSWORD` 或配置文件 `app.admin_password` 自定义）
- **角色**：`admin`

---

## 📚 文档索引

| 文档分类 | 推荐文档 | 说明 |
|:---|:---|:---|
| **API 文档** | 📘 **[后端接口规范文档](./docs/dev/api.md)** | 全量 RESTful API、统一错误码、SSE 实时流与 K8s 代理规范 |
| **原生编译** | 🛠️ **[npm & go 原生编译指南](./docs/dev/native-build.md)** | 前后端原生构建、交叉编译与静态托管步骤 |
| **开发指南** | 💻 **[开发者快速入门](./DEVELOPMENT.md)** | 本地环境搭建、前后端联调及配置说明 |
| **架构规范** | 🏛️ **[平台开发规范与架构设计](./docs/platform/DEVELOPMENT.md)** | 分层依赖模型、数据库自动迁移规范及测试策略 |
| **环境配置** | ⚙️ **[开发环境与构建指南](./docs/dev/README.md)** | 单测执行 (Vitest/Go test)、代码检查 (ESLint) 及 i18n 多语言 |
| **安装部署** | 🚀 **[平台部署与安装手册](./docs/install.md)** | 单二进制运行、Docker 单容器打包与 Kubernetes 集群部署 |
| **贡献代码** | 👥 **[贡献者规范](./CONTRIBUTING.md)** | 分支管理、代码风格规范与 Pull Request 流程 |

---

## 📄 开源许可

本项目依据 [Apache License 2.0](./LICENSE) 协议开源。文档内容依据 [Creative Commons Attribution 4.0 License](https://creativecommons.org/licenses/by/4.0/) 授权。

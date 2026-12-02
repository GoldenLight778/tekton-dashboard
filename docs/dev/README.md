# Tekton Dashboard 开发与构建环境指南 (Dev Docs)

本文档面向 Tekton Dashboard 的日常开发人员，提供本地构建、联调、测试、代码规范及国际化（i18n）的详细操作指南。

---

## 目录
- [1. 开发环境要求](#1-开发环境要求)
- [2. 代码库工程结构](#2-代码库工程结构)
- [3. 本地构建与快速启动](#3-本地构建与快速启动)
  - [3.1 前端构建与运行](#31-前端构建与运行)
  - [3.2 后端构建与运行](#32-后端构建与运行)
- [4. 测试执行规范](#4-测试执行规范)
  - [4.1 后端单元测试](#41-后端单元测试)
  - [4.2 前端单元测试 (Vitest)](#42-前端单元测试-vitest)
  - [4.3 E2E 端到端测试 (Cypress)](#43-e2e-端到端测试-cypress)
- [5. 代码风格与规范检查 (Linter)](#5-代码风格与规范检查-linter)
- [6. 国际化多语言支持 (i18n)](#6-国际化多语言支持-i18n)
- [7. 组件库独立预览 (Storybook)](#7-组件库独立预览-storybook)
- [8. 相关文档索引](#8-相关文档索引)

---

## 1. 开发环境要求

1. **Go 语言环境**：Go ≥ 1.22（推荐 Go 1.24+ 或 1.27.x），确认 `go version` 可用。
2. **Node.js & npm**：Node.js ≥ 18（推荐 20.x 或 24.x），npm ≥ 9，确认 `node -v` 与 `npm -v` 可用。
3. **Git**：用于版本管理。

---

## 2. 代码库工程结构

- **`frontend/`**：React 18 前端应用、Carbon UI 组件、TanStack Query 以及共享组件包，构建产物输出至 `frontend/dist`。
- **`backend/`**：基于 Gin 框架构建的后端核心服务、DSL 编译器、K8s 客户端适配器与多方言数据库访问层，入口位于 `backend/cmd/dashboard`。
- **`conf/`**：容器运行时的 Nginx 与 Supervisord 配置文件。
- **`build.ps1`**：Windows PowerShell 编译辅助脚本。
- **`docs/`**：技术文档与 API 规范。

---

## 3. 本地构建与快速启动

### 3.1 前端构建与运行

```bash
cd frontend

# 安装依赖
npm ci

# 启动开发服务器（将 /api 代理至 .env 中的 VITE_PROXY_TARGET，默认 http://127.0.0.1:8080）
npm run dev

# 启动纯前端 Mock 开发模式（无须启动后端）
npm run dev:mock

# 生产环境打包构建 (产物输出至 frontend/dist)
npm run build
```

### 3.2 后端构建与运行

```bash
cd backend

# 下载依赖
go mod download

# 启动开发环境服务 (通过 -tags dev 加载 configs/dev.yaml，监听 8080 端口)
go run -tags dev ./cmd/dashboard

# 编译 Windows 平台二进制文件（默认使用 configs/main.yaml）
set CGO_ENABLED=0&& set GOOS=windows&& set GOARCH=amd64&& go build -ldflags "-s -w" -o bin/dashboard.exe ./cmd/dashboard

# 交叉编译 Linux 静态无依赖二进制文件
set CGO_ENABLED=0&& set GOOS=linux&& set GOARCH=amd64&& go build -ldflags "-s -w" -o bin/dashboard-linux-amd64 ./cmd/dashboard
```

> **静态资源托管说明**：执行 `npm run build` 生成 `frontend/dist` 后，直接运行后端二进制程序也会托管静态页面（容器环境下由 Nginx 在 `8081` 端口统一托管静态资源并将 `/api/` 转发至后端 `8080`）。

---

## 4. 测试执行规范

### 4.1 后端单元测试

```bash
cd backend
go test -v ./...
```

### 4.2 前端单元测试 (Vitest)

```bash
cd frontend

# 交互式监听模式
npm test

# 单次运行所有测试 (适用于 CI)
npx vitest run
```

### 4.3 E2E 端到端测试 (Cypress)

```bash
cd frontend

# 首次运行前安装 Cypress 依赖
npm run e2e:install

# 启动 Cypress 测试控制台
npm run e2e
```

---

## 5. 代码风格与规范检查 (Linter)

```bash
# 前端 ESLint 格式校验
cd frontend
npm run lint

# 自动修复前端格式问题
npm run lint:fix

# 后端静态检查
cd backend
go vet ./...
```

---

## 6. 国际化多语言支持 (i18n)

项目使用 `@formatjs/intl` (`react-intl`) 负责前端界面国际化：

- **语言包目录**：`frontend/src/nls/`
- **主要语言**：英文 (`messages_en.json`) 与简体中文 (`messages_zh-Hans.json`)。
- **提取代码中的新词条**：
  ```bash
  cd frontend
  npm run i18n:extract
  ```
- **启动多语言调试模式**：
  ```bash
  cd frontend
  npm run i18n:start
  ```

---

## 7. 组件库独立预览 (Storybook)

```bash
cd frontend

# 启动 Storybook 独立开发服务器 (默认端口 5000)
npm run storybook

# 构建静态 Storybook 文档包
npm run storybook:build
```

---

## 8. 相关文档索引

- 📘 **[后端接口规范文档 (api.md)](./api.md)**：REST API 参数、JSON 样例与 SSE 日志流定义。
- 🛠️ **[原生编译与运行指南 (native-build.md)](./native-build.md)**：纯原生 `npm` 与 `go` 交叉构建指南。
- 🏛️ **[平台开发规范与架构设计 (../platform/DEVELOPMENT.md)](../platform/DEVELOPMENT.md)**：后端依赖分层模型、数据库迁移原则。
- 🚀 **[平台部署与安装手册 (../install.md)](../install.md)**：单体安装、容器打包及 K8s 部署。

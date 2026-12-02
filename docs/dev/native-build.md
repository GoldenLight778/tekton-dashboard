# Tekton Dashboard 原生编译与运行指南 (npm & go)

本文档面向需要在**无 `make` 环境**（如 Windows PowerShell / CMD、CI 构建镜像或独立开发机）下直接使用原生工具链（`npm` 和 `go`）进行编译、测试、跨平台构建及本地联调的开发者与运维工程师。

---

## 1. 编译体系与目录结构总览

Tekton Dashboard 采用前后端工程解耦架构：
- **前端工程**：位于 `frontend/`，基于 **Node.js + React 18 + Vite + Carbon Design**。
- **后端工程**：位于 `backend/`，基于 **Go 1.22+ (验证 1.27.x) + Gin + SQLite/MySQL/Postgres**，集成轻量级 DSL 编译器与 Tekton K8s 调度适配器。
- **构建产物联动**：前端编译产物输出至 `frontend/dist`（资源按 `assets/fonts/`、`assets/images/`、`assets/css/`、`assets/js/` 分类归档）；容器镜像中由 Nginx（`8081`）托管前端静态产物并将 `/api/` 转发至后端（`8080`），单机运行后端时也可直接托管静态资源。

```text
tekton-dashboard/
├── frontend/               # 前端工程根目录 (npm/vite)
│   ├── .env                # 前端接口与代理配置 (VITE_API_BASE_URL, VITE_PROXY_TARGET)
│   ├── package.json        # 前端依赖与脚本定义
│   ├── vite.config.js      # Vite 构建与开发代理配置
│   ├── src/                # 平台与仪表盘 React 源码
│   └── dist/               # 前端编译输出目录
├── backend/                # 后端工程根目录 (go)
│   ├── go.mod / go.sum     # Go 模块依赖定义
│   ├── cmd/dashboard/      # 后端主启动入口 (main.go)
│   ├── configs/            # 内嵌配置文件 (main.yaml 默认配置, dev.yaml 开发配置)
│   ├── internal/           # 核心业务、API、数据仓储与 K8s 交互包
│   └── bin/                # 编译二进制输出目录
├── conf/                   # 容器运行配置 (nginx.conf, tekton-dashboard.conf, supervisord.conf)
├── build.ps1               # Windows PowerShell 编译脚本 (可选)
└── docs/                   # 项目完整技术与使用文档
```

---

## 2. 环境前置准备与检查

### 2.1 Go 编译环境
- **版本要求**：Go ≥ 1.22.0（推荐 1.24.x 或 1.27.x）。
- **验证命令**：`go version`
- **国内环境建议设置 Go Proxy 加速**：
  ```bash
  go env -w GOPROXY=https://goproxy.cn,direct
  ```

### 2.2 Node.js & npm 环境
- **版本要求**：Node.js ≥ 18.0.0（推荐 Node.js 20.x 或 24.x），npm ≥ 9。
- **验证命令**：`node -v && npm -v`
- **国内环境建议设置 npm 镜像加速**（可选）：
  ```bash
  npm config set registry https://registry.npmmirror.com
  ```

---

## 3. 前端原生编译指南 (`npm`)

所有前端操作均在 `frontend/` 目录下执行。

### 3.1 安装依赖
```bash
cd frontend
npm ci
```

### 3.2 本地开发服务器启动
- **前后端联调模式**（将 `/api` 代理至 `frontend/.env` 中 `VITE_PROXY_TARGET`，默认 `http://127.0.0.1:8080`）：
  ```bash
  npm run dev
  ```
- **纯前端 Mock 模式**（不依赖后端独立预览）：
  ```bash
  npm run dev:mock
  ```

### 3.3 生产静态资源打包
```bash
npm run build
```
打包产物生成在 `frontend/dist/`。

### 3.4 前端单元测试与 Lint
```bash
# 运行 Vitest 单元测试
npx vitest run

# ESLint 代码规范校验与自动修复
npm run lint
npm run lint:fix
```

---

## 4. 后端原生编译指南 (`go`)

所有后端操作均在 `backend/` 目录下执行。

### 4.1 依赖整理
```bash
cd backend
go mod download
```

### 4.2 本地开发运行
使用 `-tags dev` 启动，默认加载内嵌的 `configs/dev.yaml`（`debug` 日志，SQLite `./data/platform-dev.db`）：
```bash
go run -tags dev ./cmd/dashboard
```

### 4.3 生产静态编译（默认加载 `configs/main.yaml`）

不传 `-tags dev` 时默认编译为 `main` 环境，运行时通过环境变量（`APP_ADDR`、`LOG_LEVEL`、`DB_DRIVER`、`DB_DATASOURCE`、`JWT_SECRET`、`SECRET_KEY`、`INSTALLED_NAMESPACE`）注入配置：

- **Windows amd64**：
  ```powershell
  $env:CGO_ENABLED="0"; $env:GOOS="windows"; $env:GOARCH="amd64"
  go build -ldflags "-s -w" -o bin/dashboard.exe ./cmd/dashboard
  ```
- **Linux amd64（容器/服务器生产二进制，无 CGO 依赖）**：
  ```bash
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bin/dashboard-linux-amd64 ./cmd/dashboard
  ```

### 4.4 后端单元测试与静态检查
```bash
go test -v ./...
go vet ./...
```

---

## 5. 容器镜像一键构建

项目根目录 `Dockerfile` 已集成前端构建、后端编译与 Nginx + Supervisord 打包流程：
```bash
docker build -t tekton-dashboard:latest .
```

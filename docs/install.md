# Tekton Dashboard 安装与部署手册 (Installation & Deployment)

Tekton Dashboard 支持 **单二进制本地运行**、**Docker 单容器部署** 以及 **Kubernetes 集群生产级部署**。本文档详细介绍不同形态下的部署步骤与配置规范。

---

## 目录
- [1. 部署形态选型建议](#1-部署形态选型建议)
- [2. 核心运行环境变量](#2-核心运行环境变量)
- [3. 部署方式一：单可执行文件部署 (裸机 / VM)](#3-部署方式一单可执行文件部署-裸机--vm)
- [4. 部署方式二：Docker 单容器部署](#4-部署方式二docker-单容器部署)
- [5. 部署方式三：Kubernetes 集群部署](#5-部署方式三kubernetes-集群部署)
- [6. 服务验证与初始化配置](#6-服务验证与初始化配置)

---

## 1. 部署形态选型建议

| 部署形态 | 适用场景 | 架构特征 | 维护复杂度 |
|:---|:---|:---|:---|
| **单二进制运行** | 本地演示、开发测试、个人服务器 | 纯 Go 静态二进制 + 前端静态资源目录，内置 SQLite 数据库 | 极低 |
| **Docker 单容器** | 中小团队内部平台、轻量交付 | 单镜像集成 Nginx (`8081`) + Go 后端 (`8080`) + Supervisord，支持挂载数据卷或外接 MySQL/Postgres | 低 |
| **Kubernetes 集群** | 生产级云原生 CI/CD 环境 | 通过 `release.yaml` 部署，满足 `PodSecurity restricted:latest`，深度对接集群 Tekton Pipelines/Triggers | 中等 |

---

## 2. 核心运行环境变量

默认编译产物使用内嵌 `backend/configs/main.yaml` 配置（无需指定 `APP_ENV`），支持通过以下环境变量注入或覆盖：

| 环境变量 | 默认值 | 说明 | 生产建议 |
|:---|:---|:---|:---|
| `APP_ADDR` | `:8080` | 后端 HTTP 服务监听地址 | 容器内保持 `:8080`（由 Nginx `8081` 代理 `/api/`） |
| `LOG_LEVEL` | `info` | 日志输出级别 (`debug` / `info` / `warn` / `error`) | 生产环境推荐 `info` |
| `DB_DRIVER` | `sqlite` | 数据库驱动 (`sqlite` / `mysql` / `postgres`) | 可保持 `sqlite` 或切换为外部数据库 |
| `DB_DATASOURCE` | `/data/tekton-dashboard.db` | 数据库连接数据源（文件路径或连接串） | SQLite 必须指向持久化卷路径 |
| `JWT_SECRET` | 开发默认值 | JWT 登录凭据签名密钥 | **生产环境必须通过安全随机密钥覆盖** |
| `SECRET_KEY` | 开发默认值 | 凭据管理 AES-256-GCM 32 字节加密主密钥 | **生产环境必须显式注入独立保密密钥** |
| `ADMIN_USERNAME` | `admin` | 首次启动初始化管理员账号的用户名 | **建议在首次部署时通过环境变量自定义** |
| `ADMIN_PASSWORD` | `admin123` | 首次启动初始化管理员账号的密码 | **建议在首次部署时通过环境变量或 Secret 自定义** |
| `INSTALLED_NAMESPACE` | `tekton-pipelines` | Tekton Dashboard 所在命名空间 | 与实际部署命名空间保持一致 |

---

## 3. 部署方式一：单可执行文件部署 (裸机 / VM)

### 3.1 编译产物准备
在编译机上完成前后端构建（详见 [原生编译指南 (docs/dev/native-build.md)](./dev/native-build.md)）：
```bash
# 1. 编译前端
cd frontend && npm ci && npm run build && cd ..

# 2. 静态编译 Linux amd64 二进制 (CGO_ENABLED=0 无动态依赖)
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w -X main.version=0.1.0" -o bin/dashboard-linux-amd64 ./cmd/dashboard
cd ..
```

### 3.2 组织生产部署目录
将编译产物拷贝至目标服务器目录（例如 `/opt/tekton-dashboard`）：
```text
/opt/tekton-dashboard/
├── dashboard               # 后端二进制文件
├── dist/                   # 前端编译产物 (frontend/dist)
├── data/                   # 数据持久化目录 (自动生成 sqlite 数据库)
└── logs/                   # 结构化日志归档目录 (server_YYYY-M-D.log)
```

### 3.3 配置 Systemd 系统守护进程 (Linux)
创建服务文件 `/etc/systemd/system/tekton-dashboard.service`：

```ini
[Unit]
Description=Tekton Dashboard Service
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/tekton-dashboard
ExecStart=/opt/tekton-dashboard/dashboard
Restart=always
RestartSec=5
Environment=APP_ADDR=:8080
Environment=LOG_LEVEL=info
Environment=DB_DRIVER=sqlite
Environment=DB_DATASOURCE=/opt/tekton-dashboard/data/tekton-dashboard.db
Environment=JWT_SECRET=change-me-in-production
Environment=SECRET_KEY=0123456789abcdef0123456789abcdef

[Install]
WantedBy=multi-user.target
```

启动并设置开机自启：
```bash
systemctl daemon-reload
systemctl enable --now tekton-dashboard
systemctl status tekton-dashboard
```

---

## 4. 部署方式二：Docker 单容器部署

项目根目录的 `Dockerfile` 采用多阶段构建，内置 Nginx（监听 `8081` 并转发 `/api/` 至后端 `8080`）与 Go 后端服务，并以非 root 用户 `10001:10001` 运行。

### 4.1 构建 Docker 镜像
```bash
docker build -t tekton-dashboard:latest .
```

### 4.2 运行 Docker 容器
```bash
mkdir -p /opt/tekton-dashboard-data

docker run -d \
  --name tekton-dashboard \
  -p 8081:8081 \
  -v /opt/tekton-dashboard-data:/data \
  -e APP_ADDR=:8080 \
  -e LOG_LEVEL=info \
  -e DB_DRIVER=sqlite \
  -e DB_DATASOURCE=/data/tekton-dashboard.db \
  -e JWT_SECRET=your-random-jwt-secret-string \
  -e SECRET_KEY=your-32-byte-aes-encryption-key-00 \
  --restart always \
  tekton-dashboard:latest
```

---

## 5. 部署方式三：Kubernetes 集群部署

### 5.1 前置条件
- Kubernetes 集群 ≥ 1.24
- 集群已安装 Tekton Pipelines（以及可选的 Tekton Triggers）
- 目标命名空间（默认 `tekton-pipelines`）

### 5.2 应用部署清单
项目根目录已提供完整的 `release.yaml`（包含 ServiceAccount、ClusterRole/Role、ClusterRoleBinding/RoleBinding、Deployment、Service 与 PodSecurity `restricted:latest` 合规配置）：
```bash
kubectl apply -f release.yaml
```

### 5.3 暴露服务 (Ingress 或 Port-Forward)
- **临时端口转发体验**：
  ```bash
  kubectl port-forward svc/tekton-dashboard -n tekton-pipelines 8081:80
  ```
- **通过 Ingress 对外提供服务**：
  将 Ingress 后端指向 `tekton-dashboard` Service 的 `80` 端口（集群内部转发至容器 `8081` 端口）。

---

## 6. 服务验证与初始化配置

1. 打开浏览器访问服务地址：`http://<server-ip>:8081/`（单二进制模式为 `:8080`）。
2. 使用系统默认初始化管理员账号登录：
   - **用户名**：`admin`
   - **初始密码**：`admin123`
3. 登录成功后即可管理 Tekton Pipelines/Tasks/Triggers 资源，或创建团队项目空间与凭据。

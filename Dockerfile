# 前端构建
FROM node:26-alpine AS frontend-builder
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json ./
COPY frontend/packages/components/package.json ./packages/components/package.json
COPY frontend/packages/utils/package.json ./packages/utils/package.json
RUN npm install --registry=https://registry.npmmirror.com
COPY frontend/ ./
RUN npm run build

# 后端构建
FROM golang:1.27-alpine AS backend-builder
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/tekton-dashboard ./cmd/dashboard

# 最终镜像
FROM alpine:3.24
WORKDIR /tekton-dashboard
COPY --from=frontend-builder /app/dist /usr/share/nginx/html
COPY --from=backend-builder /app/bin/tekton-dashboard /app/bin/tekton-dashboard
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk update && \
    apk add --no-cache nginx supervisor
COPY conf/nginx.conf /etc/nginx/nginx.conf
COPY conf/tekton-dashboard.conf /etc/nginx/conf.d/tekton-dashboard.conf
COPY conf/supervisord.conf /etc/supervisord.conf
EXPOSE 80
CMD ["supervisord", "-c", "/etc/supervisord.conf"]
-- Tekton Dashboard Database Initialization Script (PostgreSQL)
-- Idempotent: safe for both manual import and automatic startup initialization.

CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(64) PRIMARY KEY,
    username VARCHAR(128) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT 'dev',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS projects (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL UNIQUE,
    description TEXT,
    created_by VARCHAR(64) NOT NULL REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS pipelines (
    id VARCHAR(64) PRIMARY KEY,
    project_id VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name VARCHAR(128) NOT NULL,
    dsl_content TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (project_id, name)
);

CREATE TABLE IF NOT EXISTS pipeline_runs (
    id VARCHAR(64) PRIMARY KEY,
    pipeline_id VARCHAR(64) NOT NULL REFERENCES pipelines(id) ON DELETE CASCADE,
    k8s_pipelinerun_name VARCHAR(255),
    namespace VARCHAR(128) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'Pending',
    triggered_by VARCHAR(64) NOT NULL,
    started_at TIMESTAMP WITH TIME ZONE,
    finished_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(64),
    action VARCHAR(64) NOT NULL,
    resource_type VARCHAR(64) NOT NULL,
    resource_id VARCHAR(64),
    detail TEXT,
    ip VARCHAR(64),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS credentials (
    id VARCHAR(64) PRIMARY KEY,
    project_id VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name VARCHAR(128) NOT NULL,
    type VARCHAR(32) NOT NULL,
    encrypted_data TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (project_id, name)
);

CREATE TABLE IF NOT EXISTS tasks (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    namespace VARCHAR(128) NOT NULL DEFAULT 'default',
    description TEXT NOT NULL DEFAULT '',
    image VARCHAR(255) NOT NULL DEFAULT 'alpine:latest',
    script TEXT NOT NULL DEFAULT '',
    spec_json TEXT NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (namespace, name)
);

CREATE TABLE IF NOT EXISTS k8s_namespaces (
    name VARCHAR(128) PRIMARY KEY,
    alias VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'Active',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS k8s_role_bindings (
    id VARCHAR(64) PRIMARY KEY,
    username VARCHAR(128) NOT NULL,
    namespace VARCHAR(128) NOT NULL DEFAULT '*',
    role_name VARCHAR(128) NOT NULL DEFAULT 'tekton-dashboard-editor',
    k8s_group VARCHAR(128) NOT NULL DEFAULT 'tekton-editors',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (username, namespace)
);

CREATE TABLE IF NOT EXISTS k8s_secrets (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    namespace VARCHAR(128) NOT NULL DEFAULT 'default',
    secret_type VARCHAR(128) NOT NULL DEFAULT 'kubernetes.io/basic-auth',
    annotation_type VARCHAR(128) NOT NULL DEFAULT 'tekton.dev/git-0',
    target_url VARCHAR(255) NOT NULL DEFAULT 'https://github.com',
    username VARCHAR(128) NOT NULL DEFAULT '',
    service_account VARCHAR(128) NOT NULL DEFAULT 'default',
    auto_bind_sa INTEGER NOT NULL DEFAULT 1,
    masked_value VARCHAR(128) NOT NULL DEFAULT '******',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (namespace, name)
);

CREATE TABLE IF NOT EXISTS k8s_labeled_roles (
    name VARCHAR(128) PRIMARY KEY,
    display_name VARCHAR(255) NOT NULL,
    role_type VARCHAR(32) NOT NULL DEFAULT 'worker',
    description TEXT NOT NULL DEFAULT '',
    label_key VARCHAR(128) NOT NULL DEFAULT 'tekton-devops-dashboard',
    label_value VARCHAR(64) NOT NULL DEFAULT 'true',
    permissions_json TEXT NOT NULL DEFAULT '{}',
    is_builtin INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS k8s_triggers_resources (
    id VARCHAR(64) PRIMARY KEY,
    kind VARCHAR(64) NOT NULL,
    api_version VARCHAR(64) NOT NULL DEFAULT 'triggers.tekton.dev/v1beta1',
    name VARCHAR(128) NOT NULL,
    namespace VARCHAR(128) NOT NULL DEFAULT 'default',
    spec_json TEXT NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (kind, namespace, name)
);

CREATE INDEX IF NOT EXISTS idx_pipelines_project ON pipelines(project_id);
CREATE INDEX IF NOT EXISTS idx_runs_pipeline ON pipeline_runs(pipeline_id);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_credentials_project ON credentials(project_id);
CREATE INDEX IF NOT EXISTS idx_tasks_namespace ON tasks(namespace);
CREATE INDEX IF NOT EXISTS idx_k8s_secrets_ns ON k8s_secrets(namespace);
CREATE INDEX IF NOT EXISTS idx_k8s_bindings_user ON k8s_role_bindings(username);
CREATE INDEX IF NOT EXISTS idx_triggers_kind_ns ON k8s_triggers_resources(kind, namespace);

INSERT INTO k8s_namespaces (name, alias, description, status)
VALUES
    ('default', '默认空间 (default)', 'Kubernetes 默认工作命名空间，存放日常构建任务与流水线', 'Active'),
    ('tekton-pipelines', 'Tekton 核心系统', 'Tekton Pipelines 控制器与系统级公共 Task 资源空间', 'Active')
ON CONFLICT (name) DO NOTHING;

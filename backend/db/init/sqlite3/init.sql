-- Tekton Dashboard Database Initialization Script (SQLite3)
-- Idempotent: safe for both manual import and automatic startup initialization.

CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'dev',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS projects (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_by TEXT NOT NULL REFERENCES users(id),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS pipelines (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    dsl_content TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(project_id, name)
);

CREATE TABLE IF NOT EXISTS pipeline_runs (
    id TEXT PRIMARY KEY,
    pipeline_id TEXT NOT NULL REFERENCES pipelines(id) ON DELETE CASCADE,
    k8s_pipelinerun_name TEXT,
    namespace TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'Pending',
    triggered_by TEXT NOT NULL,
    started_at DATETIME,
    finished_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id TEXT,
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT,
    detail TEXT,
    ip TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS credentials (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    encrypted_data TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(project_id, name)
);

CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    namespace TEXT NOT NULL DEFAULT 'default',
    description TEXT NOT NULL DEFAULT '',
    image TEXT NOT NULL DEFAULT 'alpine:latest',
    script TEXT NOT NULL DEFAULT '',
    spec_json TEXT NOT NULL DEFAULT '{}',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(namespace, name)
);

CREATE TABLE IF NOT EXISTS k8s_namespaces (
    name TEXT PRIMARY KEY,
    alias TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS k8s_role_bindings (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL,
    namespace TEXT NOT NULL DEFAULT '*',
    role_name TEXT NOT NULL DEFAULT 'tekton-dashboard-editor',
    k8s_group TEXT NOT NULL DEFAULT 'tekton-editors',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(username, namespace)
);

CREATE TABLE IF NOT EXISTS k8s_secrets (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    namespace TEXT NOT NULL DEFAULT 'default',
    secret_type TEXT NOT NULL DEFAULT 'kubernetes.io/basic-auth',
    annotation_type TEXT NOT NULL DEFAULT 'tekton.dev/git-0',
    target_url TEXT NOT NULL DEFAULT 'https://github.com',
    username TEXT NOT NULL DEFAULT '',
    service_account TEXT NOT NULL DEFAULT 'default',
    auto_bind_sa INTEGER NOT NULL DEFAULT 1,
    masked_value TEXT NOT NULL DEFAULT '******',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(namespace, name)
);

CREATE TABLE IF NOT EXISTS k8s_labeled_roles (
    name TEXT PRIMARY KEY,
    display_name TEXT NOT NULL,
    role_type TEXT NOT NULL DEFAULT 'worker',
    description TEXT NOT NULL DEFAULT '',
    label_key TEXT NOT NULL DEFAULT 'tekton-devops-dashboard',
    label_value TEXT NOT NULL DEFAULT 'true',
    permissions_json TEXT NOT NULL DEFAULT '{}',
    is_builtin INTEGER NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS k8s_triggers_resources (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    api_version TEXT NOT NULL DEFAULT 'triggers.tekton.dev/v1beta1',
    name TEXT NOT NULL,
    namespace TEXT NOT NULL DEFAULT 'default',
    spec_json TEXT NOT NULL DEFAULT '{}',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(kind, namespace, name)
);

CREATE INDEX IF NOT EXISTS idx_pipelines_project ON pipelines(project_id);
CREATE INDEX IF NOT EXISTS idx_runs_pipeline ON pipeline_runs(pipeline_id);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_credentials_project ON credentials(project_id);
CREATE INDEX IF NOT EXISTS idx_tasks_namespace ON tasks(namespace);
CREATE INDEX IF NOT EXISTS idx_k8s_secrets_ns ON k8s_secrets(namespace);
CREATE INDEX IF NOT EXISTS idx_k8s_bindings_user ON k8s_role_bindings(username);
CREATE INDEX IF NOT EXISTS idx_triggers_kind_ns ON k8s_triggers_resources(kind, namespace);

INSERT OR IGNORE INTO k8s_namespaces (name, alias, description, status)
VALUES
    ('default', '默认空间 (default)', 'Kubernetes 默认工作命名空间，存放日常构建任务与流水线', 'Active'),
    ('tekton-pipelines', 'Tekton 核心系统', 'Tekton Pipelines 控制器与系统级公共 Task 资源空间', 'Active');

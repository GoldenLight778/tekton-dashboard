package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestActiveEnv(t *testing.T) {
	// 1. By default, with no overrides, should match CompileEnv ("main")
	if env := ActiveEnv(); env != "main" {
		t.Fatalf("expected ActiveEnv() = main, got %s", env)
	}

	// 2. Explicit parameter override
	if env := ActiveEnv("dev"); env != "dev" {
		t.Fatalf("expected ActiveEnv('dev') = 'dev', got %s", env)
	}

	// 3. Environment variable override
	t.Setenv("APP_ENV", "dev")
	if env := ActiveEnv(); env != "dev" {
		t.Fatalf("expected ActiveEnv() = 'dev', got %s", env)
	}
}

func TestLoadEmbeddedMain(t *testing.T) {
	cfg, err := Load("main")
	if err != nil {
		t.Fatalf("failed to load main config: %v", err)
	}

	if cfg.App.Env != "main" {
		t.Errorf("expected App.Env 'main', got '%s'", cfg.App.Env)
	}
	if cfg.App.Addr != ":8080" {
		t.Errorf("expected App.Addr ':8080', got '%s'", cfg.App.Addr)
	}
	if cfg.Database.Driver != "sqlite" {
		t.Errorf("expected Database.Driver 'sqlite', got '%s'", cfg.Database.Driver)
	}
	if cfg.Database.Datasource != "/tekton-dashboard/data/tekton-dashboard.db" {
		t.Errorf("expected Database.Datasource '/tekton-dashboard/data/tekton-dashboard.db', got '%s'", cfg.Database.Datasource)
	}
	if cfg.Kubernetes.Mode != "in-cluster" {
		t.Errorf("expected default Kubernetes.Mode 'in-cluster', got '%s'", cfg.Kubernetes.Mode)
	}
}

func TestLoadEmbeddedDev(t *testing.T) {
	cfg, err := Load("dev")
	if err != nil {
		t.Fatalf("failed to load dev config: %v", err)
	}

	if cfg.App.Env != "dev" {
		t.Errorf("expected App.Env 'dev', got '%s'", cfg.App.Env)
	}
	if cfg.Database.Driver != "sqlite" {
		t.Errorf("expected Database.Driver 'sqlite', got '%s'", cfg.Database.Driver)
	}
	if cfg.Database.Datasource != "./data/platform-dev.db" {
		t.Errorf("expected Database.Datasource './data/platform-dev.db', got '%s'", cfg.Database.Datasource)
	}
	if cfg.Kubernetes.Mode != "in-cluster" {
		t.Errorf("expected default Kubernetes.Mode 'in-cluster', got '%s'", cfg.Kubernetes.Mode)
	}
}

func TestLoadCustomYAMLAndEnvOverrides(t *testing.T) {
	tmpDir := t.TempDir()
	customPath := filepath.Join(tmpDir, "custom.yaml")
	yamlContent := `
app:
  env: custom
  addr: ":9090"
  log_level: debug
database:
  driver: sqlite
  datasource: ${TEST_CUSTOM_DS:-./data/default.db}
`
	if err := os.WriteFile(customPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to write custom yaml: %v", err)
	}

	t.Setenv("TEST_CUSTOM_DS", "./data/expanded.db")
	t.Setenv("APP_ADDR", ":9999")
	t.Setenv("ADMIN_USERNAME", "superadmin")
	t.Setenv("ADMIN_PASSWORD", "MyCustomPass!123")

	cfg, err := LoadWithFile("main", customPath)
	if err != nil {
		t.Fatalf("LoadWithFile failed: %v", err)
	}

	if cfg.Database.Datasource != "./data/expanded.db" {
		t.Errorf("expected expanded Datasource './data/expanded.db', got '%s'", cfg.Database.Datasource)
	}
	if cfg.App.Addr != ":9999" {
		t.Errorf("expected overridden App.Addr ':9999', got '%s'", cfg.App.Addr)
	}
	if cfg.AdminUsername != "superadmin" {
		t.Errorf("expected overridden AdminUsername 'superadmin', got '%s'", cfg.AdminUsername)
	}
	if cfg.AdminPassword != "MyCustomPass!123" {
		t.Errorf("expected overridden AdminPassword 'MyCustomPass!123', got '%s'", cfg.AdminPassword)
	}
}

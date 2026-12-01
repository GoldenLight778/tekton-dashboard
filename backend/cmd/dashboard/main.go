package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"devops-platform/internal/config"
	"devops-platform/internal/logger"
	"devops-platform/internal/repository"
	"devops-platform/internal/server"
)

var version = "0.1.0-alpha"

func main() {
	envFlag := flag.String("env", config.ActiveEnv(), "Target environment (dev, test, prod)")
	configFlag := flag.String("config", "", "Path to custom YAML configuration file")
	portFlag := flag.String("port", "", "Override HTTP listen port (e.g. 8080 or :8080)")
	dbDriverFlag := flag.String("db-driver", "", "Override database driver (sqlite, mysql, postgres)")
	dbDatasourceFlag := flag.String("datasource", "", "Override database connection datasource")
	dbDSNFlag := flag.String("db-dsn", "", "Alias for -datasource")
	k8sModeFlag := flag.String("k8s-mode", "", "Override Kubernetes mode (minikube, kubeconfig, in-cluster, fake)")
	versionFlag := flag.Bool("version", false, "Print version information and exit")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("Tekton Dashboard v%s\n", version)
		fmt.Printf("Build Environment: %s\n", config.ActiveEnv(*envFlag))
		fmt.Printf("Compile Tag Env:   %s\n", config.CompileEnv)
		if config.GitCommit != "" {
			fmt.Printf("Git Commit:        %s\n", config.GitCommit)
		}
		if config.BuildTime != "" {
			fmt.Printf("Build Time:        %s\n", config.BuildTime)
		}
		return
	}

	// Initialize structured slog logger
	logLevel := "info"
	if *envFlag == "dev" {
		logLevel = "debug"
	}
	log := logger.New(logLevel, *envFlag)

	log.Info("starting tekton dashboard",
		slog.String("version", version),
		slog.String("active_env", config.ActiveEnv(*envFlag)),
		slog.String("compile_env", config.CompileEnv),
	)

	// Load configuration
	cfg, err := config.LoadWithFile(*envFlag, *configFlag)
	if err != nil {
		log.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	// Apply CLI overrides if present
	if *portFlag != "" {
		port := *portFlag
		if !strings.HasPrefix(port, ":") {
			port = ":" + port
		}
		cfg.App.Addr = port
		cfg.Addr = port
	}
	if *dbDriverFlag != "" {
		cfg.Database.Driver = *dbDriverFlag
	}
	if *dbDatasourceFlag != "" {
		cfg.Database.Datasource = *dbDatasourceFlag
		cfg.Database.DSN = *dbDatasourceFlag
		cfg.Datasource = *dbDatasourceFlag
		cfg.DBPath = *dbDatasourceFlag
	} else if *dbDSNFlag != "" {
		cfg.Database.Datasource = *dbDSNFlag
		cfg.Database.DSN = *dbDSNFlag
		cfg.Datasource = *dbDSNFlag
		cfg.DBPath = *dbDSNFlag
	}
	if *k8sModeFlag != "" {
		cfg.Kubernetes.Mode = *k8sModeFlag
	}

	// Re-initialize logger with loaded config log_level
	log = logger.New(cfg.LogLevel, cfg.App.Env)

	log.Info("configuration loaded",
		slog.String("env", cfg.App.Env),
		slog.String("addr", cfg.App.Addr),
		slog.String("db_driver", cfg.Database.Driver),
		slog.String("datasource", maskDatasource(cfg.Database.Datasource)),
		slog.String("k8s_mode", cfg.Kubernetes.Mode),
	)

	// Initialize database with dialect-aware migrations and pooling
	db, err := repository.InitDBFromConfig(cfg.ToDBConfig(), log)
	if err != nil {
		log.Error("failed to initialize database", slog.Any("error", err))
		os.Exit(1)
	}
	defer db.Close()

	// Initialize Gin server
	srv, err := server.New(cfg, log, db)
	if err != nil {
		log.Error("failed to initialize server", slog.Any("error", err))
		os.Exit(1)
	}

	// Start HTTP server
	if err := srv.Start(); err != nil {
		log.Error("failed to start server", slog.Any("error", err))
		os.Exit(1)
	}

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down tekton dashboard...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Stop(ctx); err != nil {
		log.Error("server forced shutdown error", slog.Any("error", err))
	}

	log.Info("tekton dashboard stopped cleanly")
}

func maskDatasource(dsn string) string {
	if strings.Contains(dsn, "@") {
		parts := strings.Split(dsn, "@")
		return "***@" + parts[len(parts)-1]
	}
	return dsn
}

package repository

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	_ "github.com/lib/pq"              // PostgreSQL driver
	_ "modernc.org/sqlite"             // pure Go SQLite driver

	platformdb "devops-platform/db"
)

// DBConfig holds database connection configuration
type DBConfig struct {
	Driver          string        // sqlite, mysql, postgres
	Datasource      string        // connection string or file path
	DSN             string        // alias for Datasource
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// InitDBFromConfig initializes the database (SQLite, MySQL, or PostgreSQL), configures connection pools,
// and executes the dialect-appropriate init.sql schema script.
func InitDBFromConfig(cfg DBConfig, logger *slog.Logger) (*sql.DB, error) {
	driver := strings.ToLower(cfg.Driver)
	if driver == "" || driver == "sqlite3" {
		driver = "sqlite"
	}

	dsn := cfg.Datasource
	if dsn == "" {
		dsn = cfg.DSN
	}

	var sqlDriver string
	var dialect string
	var initScriptPath string

	switch driver {
	case "sqlite":
		sqlDriver = "sqlite"
		dialect = "sqlite3"
		initScriptPath = "init/sqlite3/init.sql"
		if dsn != ":memory:" && dsn != "" {
			dir := filepath.Dir(dsn)
			if dir != "" && dir != "." {
				_ = os.MkdirAll(dir, 0755)
			}
		}
	case "mysql":
		sqlDriver = "mysql"
		dialect = "mysql"
		initScriptPath = "init/mysql/init.sql"
	case "postgres", "postgresql":
		sqlDriver = "postgres"
		dialect = "postgres"
		initScriptPath = "init/postgres/init.sql"
	default:
		return nil, fmt.Errorf("unsupported database driver: %s (supported: sqlite, mysql, postgres)", driver)
	}

	logger.Info("opening database",
		slog.String("driver", sqlDriver),
		slog.String("datasource", maskDSN(dsn)),
	)

	db, err := sql.Open(sqlDriver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database (%s): %w", sqlDriver, err)
	}

	// Configure connection pool
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	} else if driver == "sqlite" {
		db.SetMaxOpenConns(1) // Single writer for SQLite
	} else {
		db.SetMaxOpenConns(25)
	}

	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	} else {
		db.SetMaxIdleConns(5)
	}

	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	} else {
		db.SetConnMaxLifetime(30 * time.Minute)
	}

	// Ping to verify connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database (%s): %w", sqlDriver, err)
	}

	// Dialect-specific initial pragmas
	if driver == "sqlite" {
		pragmas := []string{
			"PRAGMA journal_mode = WAL;",
			"PRAGMA foreign_keys = ON;",
			"PRAGMA busy_timeout = 5000;",
			"PRAGMA synchronous = NORMAL;",
		}
		for _, pragma := range pragmas {
			if _, err := db.Exec(pragma); err != nil {
				logger.Warn("failed to set pragma", slog.String("pragma", pragma), slog.Any("error", err))
			}
		}
	}

	// Execute embedded init.sql schema script
	logger.Info("initializing database schema...", slog.String("dialect", dialect), slog.String("script", initScriptPath))
	rawSQL, err := platformdb.InitFS.ReadFile(initScriptPath)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to read embedded init script (%s): %w", initScriptPath, err)
	}
	if err := execSQLScript(db, string(rawSQL)); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to execute database init script (%s): %w", initScriptPath, err)
	}

	logger.Info("database schema initialized successfully", slog.String("dialect", dialect))
	return db, nil
}

// execSQLScript splits a SQL script into individual statements and executes them sequentially.
func execSQLScript(db *sql.DB, script string) error {
	var cleaned strings.Builder
	for _, line := range strings.Split(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		cleaned.WriteString(line)
		cleaned.WriteByte('\n')
	}
	for _, stmt := range strings.Split(cleaned.String(), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("statement failed (%s): %w", stmt, err)
		}
	}
	return nil
}

// InitDB preserves backwards compatibility, initializing SQLite
func InitDB(dbPath string, logger *slog.Logger) (*sql.DB, error) {
	return InitDBFromConfig(DBConfig{
		Driver:     "sqlite",
		Datasource: dbPath,
		DSN:        dbPath,
	}, logger)
}

func maskDSN(dsn string) string {
	if strings.Contains(dsn, "@") {
		parts := strings.Split(dsn, "@")
		return "***@" + parts[len(parts)-1]
	}
	return dsn
}

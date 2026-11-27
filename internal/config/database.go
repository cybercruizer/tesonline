package config

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB initializes a GORM database connection based on DB_DRIVER from config.
// Supports: sqlite, mysql, mariadb, postgres
func InitDB(cfg *Config) (*gorm.DB, error) {
	var dialector gorm.Dialector

	logLevel := logger.Warn
	if cfg.AppEnv == "development" {
		logLevel = logger.Info
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	}

	driver := strings.ToLower(strings.TrimSpace(cfg.DBDriver))
	slog.Info("Initializing database connection", "driver", driver)

	switch driver {
	case "sqlite", "sqlite3":
		dbPath := cfg.DBName
		if dbPath == "" {
			dbPath = "tesonline.db"
		}
		// Enable WAL mode & busy timeout for better concurrency in SQLite
		dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", dbPath)
		dialector = sqlite.Open(dsn)

	case "mysql", "mariadb":
		port := cfg.DBPort
		if port == "" {
			port = "3306"
		}
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.DBUser, cfg.DBPass, cfg.DBHost, port, cfg.DBName)
		dialector = mysql.Open(dsn)

	case "postgres", "postgresql", "pgsql":
		port := cfg.DBPort
		if port == "" {
			port = "5432"
		}
		sslMode := cfg.DBSSLMode
		if sslMode == "" {
			sslMode = "disable"
		}
		dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Jakarta",
			cfg.DBHost, port, cfg.DBUser, cfg.DBPass, cfg.DBName, sslMode)
		dialector = postgres.Open(dsn)

	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER: %s (supported: sqlite, mariadb, mysql, postgres)", cfg.DBDriver)
	}

	db, err := gorm.Open(dialector, gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database (%s): %w", driver, err)
	}

	// Configure connection pooling
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get generic sql.DB from gorm: %w", err)
	}

	if driver == "sqlite" || driver == "sqlite3" {
		// SQLite handles concurrency best with limited open connections and WAL mode
		sqlDB.SetMaxIdleConns(1)
		sqlDB.SetMaxOpenConns(1)
	} else {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}

	slog.Info("Database connected successfully", "driver", driver)
	return db, nil
}

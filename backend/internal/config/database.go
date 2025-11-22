package config

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDatabase initializes and returns a gorm.DB connection according to environment config.
// Supported DB types:
//   - "postgres": uses DATABASE_URL (Postgres DSN)
//   - "sqlite"  : uses SQLITE_DB_PATH, then DATABASE_URL, then default file "shopping_cart.db"
func InitDatabase() (*gorm.DB, error) {
	dbType := os.Getenv("DB_TYPE")
	if dbType == "" {
		dbType = "sqlite"
	}

	// Use a sane default logger level for development; reduce in production if needed.
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	var db *gorm.DB
	var err error

	switch dbType {
	case "postgres":
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			// Default local Postgres DSN if none provided.
			dsn = "postgres://postgres:postgres@localhost:5432/shopping_cart?sslmode=disable"
		}
		db, err = gorm.Open(postgres.Open(dsn), gormConfig)

	case "sqlite":
		fallthrough
	default:
		// Prefer an explicit SQLITE_DB_PATH for clarity; fall back to DATABASE_URL for backward compatibility.
		dbPath := os.Getenv("SQLITE_DB_PATH")
		if dbPath == "" {
			dbPath = os.Getenv("DATABASE_URL")
		}
		if dbPath == "" {
			dbPath = "shopping_cart.db"
		}

		db, err = gorm.Open(sqlite.Open(dbPath), gormConfig)
	}

	if err != nil {
		return nil, fmt.Errorf("could not open database (type=%s): %w", dbType, err)
	}

	return db, nil
}

// InitTestDatabase returns an in-memory SQLite DB configured for tests.
// It uses a quiet logger to keep test output clean.
func InitTestDatabase() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize test database: %w", err)
	}
	return db, nil
}

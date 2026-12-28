package database

import (
	"database/sql"
	"fmt"

	"buoyancy/backend/infrastructure/logger"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./test.db")
	if err != nil {
		logger.Error("open sqlite database", "error", err)
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		logger.Error("connect to sqlite database", "error", err)
		return nil, fmt.Errorf("connect to sqlite database: %w", err)
	}

	logger.Info("database connection established", "driver", "sqlite3", "path", "./test.db")
	return db, nil
}

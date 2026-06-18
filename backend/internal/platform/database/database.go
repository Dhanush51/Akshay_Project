// Package database owns the GORM connection lifecycle and schema migration.
// It supports Postgres (production) and a pure-Go SQLite driver (local dev/CI),
// selected via configuration so the same code path is exercised everywhere.
package database

import (
	"fmt"
	"time"

	"github.com/akshay/obe-backend/internal/domain"
	glsqlite "github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open connects using the given driver/DSN and runs migrations.
func Open(driver, dsn string, release bool) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch driver {
	case "postgres":
		dialector = postgres.Open(dsn)
	case "sqlite":
		dialector = glsqlite.Open(dsn)
	default:
		return nil, fmt.Errorf("%w: %s", domain.ErrUnsupportedDB, driver)
	}

	logLevel := logger.Warn
	if release {
		logLevel = logger.Error
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger:                 logger.Default.LogMode(logLevel),
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
	}

	if err := db.AutoMigrate(
		&domain.User{},
		&domain.Template{},
		&domain.QuestionPaper{},
		&domain.Question{},
	); err != nil {
		return nil, fmt.Errorf("migrate schema: %w", err)
	}
	return db, nil
}

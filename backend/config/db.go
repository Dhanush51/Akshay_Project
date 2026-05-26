package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/akshay/obe-backend/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	sslMode := os.Getenv("DB_SSLMODE")

	if host == "" {
		// defaults for local dev
		host = "localhost"
		user = "postgres"
		password = "123456"
		dbname = "obe_platform"
		port = "5432"
	}
	if sslMode == "" {
		sslMode = "disable"
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		host, user, password, dbname, port, sslMode,
	)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Database connection established")
	if sqlDB, err := database.DB(); err == nil {
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
	}

	// Migrate the schema
	err = database.AutoMigrate(
		&models.User{},
		&models.Template{},
		&models.QuestionPaper{},
		&models.Question{},
	)
	if err != nil {
		log.Println("Migration failed:", err)
	} else {
		log.Println("Database migration completed successfully.")
	}

	DB = database
}

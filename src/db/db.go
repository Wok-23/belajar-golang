package db

import (
	"fiber-gorm/src/config"
	"fiber-gorm/src/helpers"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectDB() *gorm.DB {
	// Load configuration
	cfg := config.LoadConfig()

	// Format DSN
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.DB.DB_Host, cfg.DB.DB_User, cfg.DB.DB_Password, cfg.DB.DB_Name, cfg.DB.DB_Port, cfg.DB.DB_SSLMode,
	)

	// Open connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	helpers.PanicIfError(err, "Database connection failed")

	// Konfigurasi koneksi database
	DB, err := db.DB()
	helpers.PanicIfError(err, "Database configure failed")

	DB.SetMaxOpenConns(100)                 // Maksimal koneksi terbuka
	DB.SetMaxIdleConns(10)                  // Maksimal koneksi idle
	DB.SetConnMaxLifetime(30 * time.Minute) // Maksimal waktu hidup koneksi
	DB.SetConnMaxIdleTime(5 * time.Minute)  // Maksimal waktu idle koneksi

	return db
}

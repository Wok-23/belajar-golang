package config

import (
	"fiber-gorm/src/helpers"

	"github.com/spf13/viper"
)

// Struct utama untuk menyimpan semua konfigurasi
type Config struct {
	App  APPConfig
	DB   DBConfig
	Mail MAILConfig
}

type APPConfig struct {
	APP_Name         string
	APP_Port         string
	Base_Url         string
	App_Mode         string
	APP_Url          string
	JWT_Secret       string
	JWT_SecretAccess string
}

type DBConfig struct {
	DB_Host     string
	DB_Port     int
	DB_User     string
	DB_Password string
	DB_Name     string
	DB_SSLMode  string
}

type MAILConfig struct {
	MAIL_Host     string
	MAIL_Port     int
	MAIL_From     string
	MAIL_Password string
}

// LoadConfig membaca file .env dan mengembalikan struct Config
func LoadConfig() *Config {
	viper.SetConfigFile(".env") // Menentukan file konfigurasi
	err := viper.ReadInConfig()
	helpers.PanicIfError(err, "Gagal membaca file konfigurasi")

	// Mengembalikan konfigurasi dalam satu struct
	return &Config{
		App: APPConfig{
			APP_Name:         viper.GetString("APP_NAME"),
			APP_Port:         viper.GetString("APP_PORT"),
			Base_Url:         viper.GetString("BASE_URL"),
			App_Mode:         viper.GetString("APP_MODE"),
			APP_Url:          viper.GetString("APP_URL"),
			JWT_Secret:       viper.GetString("JWT_SECRET"),
			JWT_SecretAccess: viper.GetString("JWT_SECRET_ACCESS"),
		},
		DB: DBConfig{
			DB_Host:     viper.GetString("DB_HOST"),
			DB_Port:     viper.GetInt("DB_PORT"),
			DB_User:     viper.GetString("DB_USER"),
			DB_Password: viper.GetString("DB_PASSWORD"),
			DB_Name:     viper.GetString("DB_NAME"),
			DB_SSLMode:  viper.GetString("DB_SSLMODE"),
		},
		Mail: MAILConfig{
			MAIL_Host:     viper.GetString("MAIL_HOST"),
			MAIL_Port:     viper.GetInt("MAIL_PORT"),
			MAIL_From:     viper.GetString("MAIL_FROM"), // diperbaiki dari "DB_FROM"
			MAIL_Password: viper.GetString("MAIL_PASSWORD"),
		},
	}
}

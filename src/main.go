package main

import (
	"fiber-gorm/src/config"
	"fiber-gorm/src/db"
	"fiber-gorm/src/helpers"
	"fiber-gorm/src/middlewares"
	"fiber-gorm/src/routes"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
)

func main() {
	helpers.InitLogger()

	allowedOrigins := []string{"http://localhost:8081"}
	allowedOriginsString := strings.Join(allowedOrigins, ",")

	cfg := config.LoadConfig()

	db.ConnectDB()

	app := fiber.New(fiber.Config{
		IdleTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
		Prefork:      true,
	})

	app.Use(middlewares.Logger())
	app.Use(middlewares.Helmet())
	app.Use(middlewares.CORS(allowedOriginsString))
	app.Use(middlewares.RateLimiter())
	app.Use(compress.New())
	routes.APIRoutes(app)
	app.Use(helpers.ErrorHandler())

	if fiber.IsChild() {
		fmt.Println(cfg.App.APP_Name, "child process "+cfg.App.APP_Port)
	} else {
		fmt.Println(cfg.App.APP_Name, "parent process "+cfg.App.APP_Port)
	}

	err := app.Listen("localhost:" + cfg.App.APP_Port)
	helpers.PanicIfError(err, "")
}

/*
  1. Konfigurasi Helmet : membantu mencegah serangan XSS dengan menetapkan header HTTP X-XSS-Protection dan mengatur nilai X-XSS-Protection: 1; mode=block.
  2. Konfigursi cors : Middleware cors digunakan di sini untuk mengizinkan akses lintas domain ke aplikasi Anda.
  3. Konfigurasi limiter: Middleware rateLimit digunakan di sini untuk membatasi jumlah permintaan yang dapat diterima dari satu alamat IP dalam jangka waktu tertentu.
  4. Konfigurasi Kompresi: Ini mengatur kompresi respons yang akan dikirimkan oleh server.
*/

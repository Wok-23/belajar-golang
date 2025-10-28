package routes

import (
	"fiber-gorm/src/helpers"

	"github.com/gofiber/fiber/v2"
)

// APIRoutes defines API routes
func APIRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	// Example endpoint
	api.Get("/example", func(c *fiber.Ctx) error {
		data := map[string]string{"name": "John Doe", "email": "john@example.com"}

		// Jika tidak ada error, response akan berisi data
		return c.Status(fiber.StatusOK).JSON(helpers.ReturnResponse("Data Fatched", nil, data))
	})
}

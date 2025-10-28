package helpers

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

// PanicIfError menangani error dengan Logrus
func PanicIfError(err error, message string) {
	if err != nil {
		if message == "" {
			Logger.WithError(err).Fatal("Unexpected error occurred")
		} else {
			Logger.WithError(err).Fatal(message)
		}
		panic(message + ": " + err.Error())
	}
}

func ErrorHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Catch the error and log it
		err := c.Next()

		if err != nil {
			// Log the error using logrus
			Logger.WithFields(logrus.Fields{
				"method":     c.Method(),
				"uri":        c.OriginalURL(),
				"status":     http.StatusInternalServerError,
				"error":      err.Error(),
				"user-agent": c.Get("User-Agent"),
			}).Error("Request Handler failed")

			// Return the error response
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": err.Error(),
			})
		}
		return nil
	}
}

func ErrorValidate(validate *validator.Validate) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Validate the request (assuming body is being validated)
		err := validate.Struct(c.Body())
		if err != nil {
			// Log the validation error
			Logger.WithFields(logrus.Fields{
				"method":     c.Method(),
				"uri":        c.OriginalURL(),
				"status":     http.StatusBadRequest,
				"error":      err.Error(),
				"user-agent": c.Get("User-Agent"),
			}).Error("Validation failed")

			// Return validation error response
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"status":  "error",
				"message": "Invalid Request",
				"errors":  err.Error(),
			})
		}
		return c.Next()
	}
}

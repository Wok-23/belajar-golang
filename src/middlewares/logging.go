package middlewares

import (
	"fiber-gorm/src/helpers"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()

		// Log every request after it's handled
		helpers.Logger.WithFields(logrus.Fields{
			"method":     c.Method(),
			"uri":        c.OriginalURL(),
			"status":     c.Response().StatusCode(),
			"latency":    time.Since(start),
			"user-agent": c.Get("User-Agent"),
		}).Info("HTTP request")

		// Skip logs for successful responses with status code < 399
		if c.Response().StatusCode() >= 399 {
			helpers.Logger.WithFields(logrus.Fields{
				"method":     c.Method(),
				"uri":        c.OriginalURL(),
				"status":     c.Response().StatusCode(),
				"latency":    time.Since(start),
				"user-agent": c.Get("User-Agent"),
			}).Error("Request failed")
		}

		return err
	}
}

package middlewares

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

func RateLimiter() fiber.Handler {
	store := memory.NewStore()
	rateLimiter := limiter.New(store, limiter.Rate{
		Limit:  100,         // 100 requests
		Period: time.Minute, // per minute
	})

	return func(c *fiber.Ctx) error {
		res, err := rateLimiter.Get(context.Background(), c.IP())
		if err != nil {
			return err
		}
		if res.Remaining == 0 {
			return c.Status(fiber.StatusTooManyRequests).SendString("Too many requests")
		}
		return c.Next()
	}
}

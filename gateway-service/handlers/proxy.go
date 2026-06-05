package handlers

import (
	"io"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

var serviceMap = map[string]string{
	"inventory": "http://inventory-service:8005",
	"shipping":  "http://shipping-service:8007",
	"reports":   "http://report-service:8015",
}

func Proxy(c fiber.Ctx) error {
	// Simple proxy to downstream services
	target := "http://localhost:8005" + c.Path()
	resp, err := http.Get(target)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "upstream_unavailable"})
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Set("Content-Type", resp.Header.Get("Content-Type"))
	return c.Status(resp.StatusCode).Send(body)
}

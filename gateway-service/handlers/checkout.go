package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
)

func callService(url string) string {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Sprintf("error: %v", err)
	}
	defer resp.Body.Close()
	return fmt.Sprintf("%d", resp.StatusCode)
}

func Checkout(c fiber.Ctx) error {
	results := make(map[string]string)

	services := map[string]string{
		"auth":         "http://auth-service:8004/docs",
		"user":         "http://user-service:8001/users",
		"cart":         "http://cart-service:8013/cart/1",
		"product":      "http://product-service:8002/products",
		"review":       "http://review-service:8010/api/reviews",
		"coupon":       "http://coupon-service:8014/api/coupons",
		"search":       "http://search-service:8011/health",
		"inventory":    "http://inventory-service:8005/inventory",
		"warehouse":    "http://warehouse-service:8008/health",
		"order":        "http://order-service:8003/api/orders",
		"payment":      "http://payment-service:8006/health",
		"shipping":     "http://shipping-service:8007/shipments",
		"notification": "http://notification-service:8009/",
		"analytics":    "http://analytics-service:8012/analytics/events",
		"report":       "http://report-service:8015/reports/daily",
	}

	for name, url := range services {
		results[name] = callService(url)
	}

	return c.JSON(fiber.Map{
		"status":   "checkout_complete",
		"services": results,
	})
}

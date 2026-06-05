package handlers

import (
	"encoding/json"
	"report-service/graphql"

	"github.com/gofiber/fiber/v3"
)

func DailyReport(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"report": "daily", "data": []string{}})
}

func SalesReport(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"report": "sales", "data": []string{}})
}

func GraphQLHandler(c fiber.Ctx) error {
	body := string(c.Body())
	result, err := graphql.HandleQuery(body)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	c.Set("Content-Type", "application/json")
	_ = json.Unmarshal(result, &struct{}{})
	return c.SendString(string(result))
}

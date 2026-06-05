package handlers

import (
	"gateway-service/graphql"

	"github.com/gofiber/fiber/v3"
)

func GraphQLHandler(c fiber.Ctx) error {
	body := string(c.Body())
	result, err := graphql.HandleQuery(body)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	c.Set("Content-Type", "application/json")
	return c.SendString(string(result))
}

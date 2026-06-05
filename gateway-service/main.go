package main

import (
	"log"

	"gateway-service/grpc_clients"
	"gateway-service/handlers"
	"gateway-service/logger"

	"github.com/gofiber/fiber/v3"
)

func main() {
	l := logger.New()
	defer l.Close()

	grpc_clients.Init()

	app := fiber.New()

	app.Use(func(c fiber.Ctx) error {
		l.Log(c.Method() + " " + c.Path())
		return c.Next()
	})

	app.Post("/api/checkout", handlers.Checkout)
	app.All("/api/*", handlers.Proxy)
	app.Post("/graphql", handlers.GraphQLHandler)

	log.Fatal(app.Listen(":8000"))
}

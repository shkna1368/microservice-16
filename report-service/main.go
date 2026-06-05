package main

import (
	"log"

	"report-service/handlers"
	"report-service/kafka"
	"report-service/logger"

	"github.com/gofiber/fiber/v3"
)

func main() {
	l := logger.New()
	defer l.Close()

	go kafka.StartConsumer(l)

	app := fiber.New()

	app.Use(func(c fiber.Ctx) error {
		l.Log(c.Method() + " " + c.Path())
		return c.Next()
	})

	app.Get("/reports/daily", handlers.DailyReport)
	app.Get("/reports/sales", handlers.SalesReport)
	app.Post("/graphql", handlers.GraphQLHandler)

	log.Fatal(app.Listen(":8015"))
}

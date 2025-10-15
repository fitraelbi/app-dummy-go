package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	response := os.Getenv("RESPONSE")
	if response == "" {
		response = "Hello, default!" 
	}

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString(response)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}

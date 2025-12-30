package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"rikolog.com/go-crud/internal/db"
	"rikolog.com/go-crud/internal/todos"
)

// @title	Todos example
// @version	1.0
// @description
func main() {
	pool, err := db.NewPool()
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	app := fiber.New()
	app.Use(recover.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	repo := todos.NewRepo(pool)
	h := todos.NewHandlers(repo)
	h.Register(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	log.Fatal(app.Listen(":" + port))
}
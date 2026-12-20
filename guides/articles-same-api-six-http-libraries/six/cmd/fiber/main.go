// The books API on Fiber v3.
package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"example.com/six/books"
	"example.com/six/mw"
)

func getBook(c fiber.Ctx) error {
	title := c.Params("title")
	b, ok := books.Find(title)
	if !ok {
		return fiber.NewError(fiber.StatusNotFound, "no book called '"+title+"'")
	}
	return c.JSON(books.Book{Title: b.Title, Author: b.Author})
}

func addBook(c fiber.Ctx) error {
	var in books.Book
	if err := c.Bind().Body(&in); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"saved": in.Title})
}

func main() {
	app := fiber.New()
	if os.Getenv("LOG") != "" {
		app.Use(adaptor.HTTPMiddleware(mw.Log))
	}
	if os.Getenv("RECOVER") != "" {
		app.Use(recover.New())
	}

	app.Get("/books/:title", getBook)
	app.Post("/books", addBook)

	log.Fatal(app.Listen(":8005", fiber.ListenConfig{DisableStartupMessage: true}))
}

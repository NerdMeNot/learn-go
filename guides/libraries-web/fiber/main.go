// The books API with Fiber v3. Fiber is built on fasthttp, not net/http: an app is
// not an http.Handler, so it serves on a listener of its own and the same demo
// client talks to it over real TCP.
package main

import (
	"errors"
	"net"

	"github.com/gofiber/fiber/v3"
)

func routes(s *store) *fiber.App {
	app := fiber.New()
	app.Get("/books/:id", func(c fiber.Ctx) error {
		b, err := s.get(c.Params("id"))
		switch {
		case errors.Is(err, errNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "no such book"})
		case err != nil:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(b)
	})
	app.Post("/books", func(c fiber.Ctx) error {
		var in struct {
			Title string `json:"title"`
		}
		if err := c.Bind().JSON(&in); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		b, err := s.add(in.Title)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusCreated).JSON(b)
	})
	return app
}

func main() {
	app := routes(newStore())
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true})
	defer app.Shutdown()
	demo("http://" + ln.Addr().String())
}

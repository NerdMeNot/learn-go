// Who has the library's one copy of Dune? A Fiber app with a bug in it.
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/gofiber/fiber/v3"
)

var borrower = "nobody"

func main() {
	app := fiber.New()
	app.Hooks().OnListen(func(fiber.ListenData) error {
		fmt.Println("listening on :3000")
		return nil
	})

	app.Post("/borrow/:name", func(c fiber.Ctx) error {
		borrower = strings.Clone(c.Params("name"))
		return c.SendString("Dune is yours, " + borrower + "\n")
	})
	app.Get("/who", func(c fiber.Ctx) error {
		return c.SendString("Dune is with " + borrower + "\n")
	})
	app.Get("/search/:words", func(c fiber.Ctx) error {
		return c.SendString("no books about " + c.Params("words") + "\n")
	})

	log.Fatal(app.Listen(":3000", fiber.ListenConfig{DisableStartupMessage: true}))
}

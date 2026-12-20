// Fiber's zero-allocation design: a string from fiber.Ctx points into a buffer
// that fasthttp reuses for the next request. Keeping it after the handler returns
// keeps a view of whatever that buffer holds later.
package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func serve(app *fiber.App, names ...string) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true})
	defer app.Shutdown()
	for _, n := range names {
		resp, err := http.Get("http://" + ln.Addr().String() + "/hello/" + n)
		if err != nil {
			panic(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
}

func main() {
	var kept, cloned []string
	app := fiber.New()
	app.Get("/hello/:name", func(c fiber.Ctx) error {
		name := c.Params("name")
		kept = append(kept, name)                    // keeps a view of fasthttp's buffer
		cloned = append(cloned, strings.Clone(name)) // keeps a copy
		return c.SendString("hello " + name)
	})
	serve(app, "alice", "bob", "carol")
	fmt.Println("kept:  ", kept)
	fmt.Println("cloned:", cloned)

	var safe []string
	app = fiber.New(fiber.Config{Immutable: true}) // every value copied, at a cost
	app.Get("/hello/:name", func(c fiber.Ctx) error {
		safe = append(safe, c.Params("name"))
		return c.SendString("hello")
	})
	serve(app, "alice", "bob", "carol")
	fmt.Println("Immutable: true:", safe)
}

// Echo matched "/books/1/" to "/books/:id" with id "1/". The RemoveTrailingSlash
// middleware, added with e.Pre so it runs before routing, strips the slash first.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func try(name string, e *echo.Echo) {
	e.GET("/books/:id", func(c *echo.Context) error {
		return c.String(http.StatusOK, fmt.Sprintf("id=%q", c.Param("id")))
	})
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/books/1/", nil))
	fmt.Printf("%-22s GET /books/1/  %d %s\n", name, w.Code, w.Body)
}

func main() {
	try("echo.New()", echo.New())

	e := echo.New()
	e.Pre(middleware.RemoveTrailingSlash())
	try("+ RemoveTrailingSlash", e)
}

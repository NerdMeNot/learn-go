// The books API with Echo v5: handlers take a *echo.Context and return an error,
// and one error handler turns returned errors into responses.
package main

import (
	"errors"
	"net/http"
	"net/http/httptest"

	"github.com/labstack/echo/v5"
)

func routes(s *store) http.Handler {
	e := echo.New()
	e.GET("/books/:id", func(c *echo.Context) error {
		b, err := s.get(c.Param("id"))
		switch {
		case errors.Is(err, errNotFound):
			return c.JSON(http.StatusNotFound, map[string]string{"error": "no such book"})
		case err != nil:
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, b)
	})
	e.POST("/books", func(c *echo.Context) error {
		var in struct {
			Title string `json:"title"`
		}
		if err := c.Bind(&in); err != nil {
			return err // Bind's error is already a 400 HTTPError
		}
		b, err := s.add(in.Title)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusCreated, b)
	})
	return e // *echo.Echo is an http.Handler
}

func main() {
	srv := httptest.NewServer(routes(newStore()))
	defer srv.Close()
	demo(srv.URL)
}

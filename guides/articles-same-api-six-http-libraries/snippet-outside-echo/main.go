// The books API on Echo v5.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"example.com/six/books"
	"example.com/six/mw"
)

func getBook(c *echo.Context) error {
	title := c.Param("title")
	b, ok := books.Find(title)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "no book called '"+title+"'")
	}
	return c.JSON(http.StatusOK, books.Book{Title: b.Title, Author: b.Author})
}

func addBook(c *echo.Context) error {
	var in books.Book
	if err := c.Bind(&in); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]string{"saved": in.Title})
}

func main() {
	e := echo.New()
	if os.Getenv("RECOVER") != "" {
		e.Use(middleware.Recover())
	}

	e.GET("/books/:title", getBook)
	e.POST("/books", addBook)

	var h http.Handler = e
	if os.Getenv("LOG") != "" {
		h = mw.Log(h) // around the outside of Echo
	}
	log.Fatal(http.ListenAndServe(":8004", h))
}

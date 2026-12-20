// The books API on Gin.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"example.com/six/books"
	"example.com/six/mw"
)

func getBook(c *gin.Context) {
	title := c.Param("title")
	b, ok := books.Find(title)
	if !ok {
		c.String(http.StatusNotFound, "no book called '"+title+"'")
		return
	}
	c.JSON(http.StatusOK, books.Book{Title: b.Title, Author: b.Author})
}

func addBook(c *gin.Context) {
	var in books.Book
	if err := c.ShouldBindJSON(&in); err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"saved": in.Title})
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	if os.Getenv("RECOVER") != "" {
		r.Use(gin.Recovery())
	}

	r.GET("/books/:title", getBook)
	r.POST("/books", addBook)

	var h http.Handler = r
	if os.Getenv("LOG") != "" {
		h = mw.Log(h) // around the outside of Gin
	}
	log.Fatal(http.ListenAndServe(":8003", h))
}

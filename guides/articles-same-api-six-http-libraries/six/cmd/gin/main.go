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

// wrap runs a net/http middleware as a Gin middleware.
func wrap(m func(http.Handler) http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c.Request = r
			c.Next()
		})
		m(next).ServeHTTP(c.Writer, c.Request)
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	if os.Getenv("LOG") != "" {
		r.Use(wrap(mw.Log))
	}
	if os.Getenv("RECOVER") != "" {
		r.Use(gin.Recovery())
	}

	r.GET("/books/:title", getBook)
	r.POST("/books", addBook)

	log.Fatal(r.Run(":8003"))
}

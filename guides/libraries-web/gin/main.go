// The books API with Gin: handlers take a *gin.Context, and c.JSON writes the response.
package main

import (
	"errors"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
)

func routes(s *store) http.Handler {
	gin.SetMode(gin.ReleaseMode) // without this, Gin prints [GIN-debug] lines for every route
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/books/:id", func(c *gin.Context) {
		b, err := s.get(c.Param("id"))
		switch {
		case errors.Is(err, errNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "no such book"})
		case err != nil:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusOK, b)
		}
	})
	r.POST("/books", func(c *gin.Context) {
		var in struct {
			Title string `json:"title"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		b, err := s.add(in.Title)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, b)
	})
	return r // *gin.Engine is an http.Handler
}

func main() {
	srv := httptest.NewServer(routes(newStore()))
	defer srv.Close()
	demo(srv.URL)
}

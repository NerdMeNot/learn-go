// gin.Default() in Gin's default (debug) mode: what it prints before serving anything.
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/books/:id", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"id": c.Param("id")}) })
	r.POST("/books", func(c *gin.Context) { c.Status(http.StatusCreated) })
}

package main

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

var notes = map[string]string{"1": "buy oat milk"}

func main() {
	// Default is New plus a middleware that recovers from panics.
	h := server.Default(server.WithHostPorts(":8080"))

	h.GET("/notes/:id", getNote)

	admin := h.Group("/admin", requireToken)
	admin.GET("/stats", stats)

	h.Spin() // serve until a signal, then shut down
}

func getNote(ctx context.Context, c *app.RequestContext) {
	text, ok := notes[c.Param("id")]
	if !ok {
		c.JSON(404, utils.H{"error": "no such note"})
		return
	}
	c.JSON(200, utils.H{"text": text})
}

func requireToken(ctx context.Context, c *app.RequestContext) {
	if string(c.GetHeader("Authorization")) != "Bearer letmein" {
		c.AbortWithStatusJSON(401, utils.H{"error": "token needed"})
	}
}

func stats(ctx context.Context, c *app.RequestContext) {
	c.JSON(200, utils.H{"notes": len(notes)})
}

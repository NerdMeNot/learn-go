// Gin's defaults for a wrong method (404) and a trailing slash (a redirect), and the
// two Engine fields that change them.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
)

func try(name string, r *gin.Engine) {
	r.GET("/books/:id", func(c *gin.Context) { c.String(http.StatusOK, "book "+c.Param("id")) })
	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodDelete, "/books/1", nil),
		httptest.NewRequest(http.MethodGet, "/books/1/", nil),
	} {
		path := req.URL.Path // before ServeHTTP: Gin's redirect rewrites req.URL.Path
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		fmt.Printf("%-28s %-6s %-9s %d  Allow: %q  Location: %q\n", name, req.Method, path, w.Code, w.Header().Get("Allow"), w.Header().Get("Location"))
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	try("defaults", gin.New())

	r := gin.New()
	r.HandleMethodNotAllowed = true // answer 405 with an Allow header
	r.RedirectTrailingSlash = false // answer 404 instead of redirecting
	try("HandleMethodNotAllowed etc.", r)
}

// The same web page, served from a different port. To a browser that's a different origin.
package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("serving web/ on localhost:3000")
	log.Fatal(http.ListenAndServe("localhost:3000", http.FileServer(http.Dir("web"))))
}

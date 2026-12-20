// Command app is a tiny word counter: a Go function, a web page that calls it,
// and Wails in between. Built with -tags server it serves the page over HTTP
// instead of opening a window, which is the only way to run it on a machine
// with no screen.
package main

import (
	"embed"
	"errors"
	"io/fs"
	"log"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed frontend
var frontend embed.FS

// Counts is what the page gets back. Wails turns it into JSON.
type Counts struct {
	Words int
	Lines int
}

// TextService is bound to the page: its exported methods can be called from JavaScript.
type TextService struct{}

// Count counts the words and lines in text.
func (*TextService) Count(text string) (Counts, error) {
	if strings.TrimSpace(text) == "" {
		return Counts{}, errors.New("nothing to count")
	}
	return Counts{
		Words: len(strings.Fields(text)),
		Lines: strings.Count(text, "\n") + 1,
	}, nil
}

func main() {
	assets, err := fs.Sub(frontend, "frontend")
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:     "wordshelf",
		Services: []application.Service{application.NewService(&TextService{})},
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Server:   application.ServerOptions{Host: "127.0.0.1", Port: 8080},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Word shelf", URL: "/"})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

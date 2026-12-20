// What happens to a misspelled option. Options on a request are a map[string]any,
// and the server turns that map into settings with api.Options.FromMap, the
// function called here. It sees the same map as the request carries, after JSON.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/ollama/ollama/api"
)

func apply(label, body string) {
	var options map[string]any
	if err := json.Unmarshal([]byte(body), &options); err != nil {
		log.Fatal(err)
	}

	opts := api.DefaultOptions()
	err := opts.FromMap(options)
	fmt.Printf("%-9s %s\n", label, body)
	fmt.Printf("          num_ctx=%d temperature=%.1f error=%v\n", opts.NumCtx, opts.Temperature, err)
}

func main() {
	// Print the warning the way a server log would, minus the timestamp.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})))

	apply("spelled", `{"num_ctx": 32768, "temperature": 0}`)
	apply("typo", `{"num_ctxt": 32768, "temperature": 0}`)
	apply("wrong", `{"num_ctx": "32768", "temperature": 0}`)
}

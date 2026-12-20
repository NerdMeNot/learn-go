// A pretend OpenAI-compatible model provider. It always gives the same answer,
// writes one line to its log for every request it receives, and can be told to misbehave.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	name := flag.String("name", "primary", "the name this provider answers to")
	port := flag.String("port", "9101", "port to listen on")
	status := flag.Int("status", 200, "answer every request with this status")
	logFile := flag.String("log", "", "write one line per request to this file")
	flag.Parse()

	answer := "The capital of Australia is Canberra."
	if *name != "primary" {
		answer = "Canberra is the capital of Australia."
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var req struct {
			Model    string
			Stream   bool
			Messages []struct{ Role, Content string }
		}
		json.Unmarshal(raw, &req)

		line := fmt.Sprintf("%s got %s %s (model %q, %d messages)\n", *name, r.Method, r.URL.Path, req.Model, len(req.Messages))
		if *logFile != "" {
			f, _ := os.OpenFile(*logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			f.WriteString(line)
			f.Close()
		}

		w.Header().Set("Content-Type", "application/json")
		if *status != 200 {
			w.WriteHeader(*status)
			fmt.Fprintf(w, `{"error": {"message": %q}}`, http.StatusText(*status))
			return
		}
		if req.Stream {
			stream(w, answer)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"id": "fake-1", "object": "chat.completion", "created": time.Now().Unix(), "model": req.Model,
			"choices": []any{map[string]any{
				"index": 0, "finish_reason": "stop",
				"message": map[string]any{"role": "assistant", "content": answer},
			}},
			"usage": map[string]int{"prompt_tokens": 12, "completion_tokens": 8, "total_tokens": 20},
		})
	})

	log.Printf("%s listening on :%s", *name, *port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+*port, nil))
}

func stream(w http.ResponseWriter, answer string) {
	w.Header().Set("Content-Type", "text/event-stream")
	flush := http.NewResponseController(w).Flush
	for _, word := range strings.Fields(answer) {
		event, _ := json.Marshal(map[string]any{
			"id": "fake-1", "object": "chat.completion.chunk", "model": "fake",
			"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"role": "assistant", "content": word + " "}}},
		})
		fmt.Fprintf(w, "data: %s\n\n", event)
		flush()
	}
	last, _ := json.Marshal(map[string]any{
		"id": "fake-1", "object": "chat.completion.chunk", "model": "fake",
		"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}},
		"usage":   map[string]int{"prompt_tokens": 12, "completion_tokens": 8, "total_tokens": 20},
	})
	fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", last)
}

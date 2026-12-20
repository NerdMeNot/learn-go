// A pretend model provider. It speaks enough of the OpenAI chat API to sit behind a gateway,
// always gives the same answer, and can be told to misbehave. GET /last shows the last request
// body it received, so you can see what the gateway really sent.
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
	"sync"
	"time"
)

var answers = map[string]string{
	"primary": "The capital of Australia is Canberra.",
	"backup":  "Canberra is the capital of Australia.",
}

func main() {
	name := flag.String("name", "primary", "primary or backup")
	port := flag.String("port", "9101", "port to listen on")
	hang := flag.Bool("hang", false, "accept requests and never answer them")
	dieAfter := flag.Int("die-after", -1, "crash after streaming this many words")
	noUsage := flag.Bool("no-usage", false, "leave the token counts out of every answer")
	flag.Parse()

	var mu sync.Mutex
	var last []byte

	http.HandleFunc("/last", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Write(last)
	})

	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		last = body
		mu.Unlock()

		var req struct {
			Model  string
			Stream bool
		}
		json.Unmarshal(body, &req)

		switch {
		case *hang:
			<-r.Context().Done()
		case req.Stream:
			stream(w, req.Model, answers[*name], *dieAfter, !*noUsage)
		default:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(chunk("chat.completion", "message", req.Model, answers[*name], "stop", !*noUsage))
		}
	})

	log.Printf("%s listening on :%s", *name, *port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+*port, nil))
}

func chunk(object, field, model, text string, finish any, usage bool) map[string]any {
	c := map[string]any{
		"id": "fake", "object": object, "model": model,
		"choices": []any{map[string]any{
			"index": 0, "finish_reason": finish,
			field: map[string]any{"role": "assistant", "content": text},
		}},
	}
	if usage {
		c["usage"] = map[string]any{"prompt_tokens": 11, "completion_tokens": 7, "total_tokens": 18}
	}
	return c
}

func stream(w http.ResponseWriter, model, answer string, dieAfter int, usage bool) {
	w.Header().Set("Content-Type", "text/event-stream")
	flush := http.NewResponseController(w).Flush
	flush() // the headers: 200, here comes a stream

	for i, word := range strings.Fields(answer) {
		if i == dieAfter {
			time.Sleep(300 * time.Millisecond)
			os.Exit(1)
		}
		event, _ := json.Marshal(chunk("chat.completion.chunk", "delta", model, word+" ", nil, false))
		fmt.Fprintf(w, "data: %s\n\n", event)
		flush()
		time.Sleep(200 * time.Millisecond)
	}
	last, _ := json.Marshal(chunk("chat.completion.chunk", "delta", model, "", "stop", usage))
	fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", last)
}

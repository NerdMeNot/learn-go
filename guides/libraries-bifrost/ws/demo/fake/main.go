// A pretend model provider. It speaks enough of the OpenAI API to sit behind Bifrost,
// always gives the same answer, and can be told to misbehave.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

var answers = map[string]string{
	"primary": "The capital of Australia is Canberra.",
	"backup":  "Canberra is the capital of Australia.",
}

func main() {
	name := flag.String("name", "primary", "primary or backup")
	port := flag.String("port", "9101", "port to listen on")
	status := flag.Int("status", 200, "answer every request with this status")
	hang := flag.Bool("hang", false, "accept requests and never answer them")
	dieAfter := flag.Int("die-after", -1, "crash after streaming this many words")
	flag.Parse()

	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Stream bool }
		json.NewDecoder(r.Body).Decode(&req)

		switch {
		case *hang:
			<-r.Context().Done()
		case *status != 200:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(*status)
			fmt.Fprintf(w, `{"error": {"message": %q}}`, http.StatusText(*status))
		case req.Stream:
			stream(w, answers[*name], *dieAfter)
		default:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(chunk("chat.completion", "message", answers[*name], "stop"))
		}
	})

	// Bifrost downloads a price list when it starts. This lets it download an empty one.
	http.HandleFunc("/datasheet", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "{}")
	})

	log.Printf("%s listening on :%s", *name, *port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+*port, nil))
}

func chunk(object, field, text string, finish any) map[string]any {
	return map[string]any{
		"id": "fake", "object": object, "model": "small",
		"choices": []any{map[string]any{
			"index": 0, "finish_reason": finish,
			field: map[string]any{"role": "assistant", "content": text},
		}},
	}
}

func stream(w http.ResponseWriter, answer string, dieAfter int) {
	w.Header().Set("Content-Type", "text/event-stream")
	flush := http.NewResponseController(w).Flush
	flush() // the headers: 200, here comes a stream

	for i, word := range strings.Fields(answer) {
		if i == dieAfter {
			time.Sleep(300 * time.Millisecond)
			os.Exit(1)
		}
		event, _ := json.Marshal(chunk("chat.completion.chunk", "delta", word+" ", nil))
		fmt.Fprintf(w, "data: %s\n\n", event)
		flush()
		time.Sleep(200 * time.Millisecond)
	}
	last, _ := json.Marshal(chunk("chat.completion.chunk", "delta", "", "stop"))
	fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", last)
}

// Two ways a chat can go wrong after the answer has started, and what comes back from
// Client.Chat each time. The server is a net/http stand-in, because a real one won't fail on cue.
// The error text is the one Ollama's server sends when its model runner dies.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/ollama/ollama/api"
)

func chunk(w http.ResponseWriter, text string) {
	json.NewEncoder(w).Encode(api.ChatResponse{Message: api.Message{Role: "assistant", Content: text}})
	w.(http.Flusher).Flush()
}

func standIn(w http.ResponseWriter, r *http.Request) {
	var req api.ChatRequest
	json.NewDecoder(r.Body).Decode(&req)
	switch req.Model {
	case "fails-midway":
		// The 200 has gone out with the first words, so the error is another line of the stream.
		chunk(w, "Blue light ")
		chunk(w, "bounces ")
		json.NewEncoder(w).Encode(map[string]string{"error": "model runner has unexpectedly stopped, this may be due to resource limitations or an internal error, check ollama server logs for details"})
	case "hangs-up":
		// Two words, then the server just ends the response without saying done.
		chunk(w, "Blue light ")
		chunk(w, "bounces ")
	}
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(standIn))
	defer srv.Close()
	os.Setenv("OLLAMA_HOST", srv.URL)
	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	for _, model := range []string{"fails-midway", "hangs-up"} {
		fmt.Printf("--- %s\n", model)
		req := &api.ChatRequest{Model: model, Messages: []api.Message{{Role: "user", Content: "Why is the sky blue?"}}}
		err := client.Chat(context.Background(), req, func(resp api.ChatResponse) error {
			fmt.Printf("got %q\n", resp.Message.Content)
			return nil
		})

		var statusErr api.StatusError
		fmt.Printf("error:       %v\n", err)
		fmt.Printf("%-12s %T\n", "type:", err)
		fmt.Printf("%-12s %v\n", "StatusError?", errors.As(err, &statusErr))
	}
}

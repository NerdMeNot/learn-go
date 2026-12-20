// Ask a LocalAI server one question, twice, using nothing but the standard library.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// The name LocalAI gave the model: the file name it was downloaded as.
const model = "SmolLM2-135M-Instruct-Q4_K_M.gguf"

type reply struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

func ask(base, question string) (reply, time.Duration, error) {
	body, _ := json.Marshal(map[string]any{
		"model":       model,
		"messages":    []map[string]string{{"role": "user", "content": question}},
		"temperature": 0,
		"max_tokens":  40,
	})
	start := time.Now()
	resp, err := http.Post(base+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		return reply{}, 0, err
	}
	defer resp.Body.Close()
	var r reply
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return reply{}, 0, err
	}
	return r, time.Since(start), nil
}

func main() {
	base := os.Getenv("LOCALAI_URL")
	if base == "" {
		base = "http://localhost:8080"
	}
	for i := 1; i <= 2; i++ {
		r, took, err := ask(base, "What is the capital of France?")
		if err != nil {
			log.Fatal(err)
		}
		c := r.Choices[0]
		fmt.Printf("#%d %q\n", i, c.Message.Content)
		fmt.Printf("   finish_reason=%s, %d tokens in, %d tokens out, took %s\n",
			c.FinishReason, r.Usage.PromptTokens, r.Usage.CompletionTokens, took.Round(100*time.Millisecond))
	}
}

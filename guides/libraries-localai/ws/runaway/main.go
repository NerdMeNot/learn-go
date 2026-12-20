// What a request without max_tokens does to a small model on a CPU: we stream it for 20 seconds, then hang up.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const model = "SmolLM2-135M-Instruct-Q4_K_M.gguf"

func post(ctx context.Context, req map[string]any) (*http.Response, error) {
	body, _ := json.Marshal(req)
	r, _ := http.NewRequestWithContext(ctx, http.MethodPost, "http://localhost:8080/v1/chat/completions", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return http.DefaultClient.Do(r)
}

func messages(prompt string) []map[string]string {
	return []map[string]string{{"role": "user", "content": prompt}}
}

func main() {
	// 1: no max_tokens. Read the stream until our own 20 second deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp, err := post(ctx, map[string]any{
		"model": model, "messages": messages("Write a story."), "temperature": 0, "stream": true,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	var text strings.Builder
	chunks := 0
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		data, ok := strings.CutPrefix(sc.Text(), "data: ")
		if !ok || data == "[DONE]" {
			continue
		}
		var c struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &c) == nil && len(c.Choices) > 0 {
			text.WriteString(c.Choices[0].Delta.Content)
			chunks++
		}
	}
	resp.Body.Close()
	s := strings.Join(strings.Fields(text.String()), " ")
	fmt.Printf("no max_tokens, hung up after 20s (%v)\n", sc.Err())
	fmt.Printf("it had sent %d chunks, and the text ended: ...%s\n", chunks, s[max(0, len(s)-90):])

	// 2: we hung up, so is the server free? A short question.
	start := time.Now()
	resp, err = post(context.Background(), map[string]any{
		"model": model, "messages": messages("Say hi."), "temperature": 0, "max_tokens": 10,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	resp.Body.Close()
	fmt.Println("next request, max_tokens=10:", resp.Status, "in", time.Since(start).Round(time.Second))

	// 3: the same story with a limit.
	resp, err = post(context.Background(), map[string]any{
		"model": model, "messages": messages("Write a story."), "temperature": 0, "max_tokens": 100,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	var r struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	json.NewDecoder(resp.Body).Decode(&r)
	fmt.Println("same story, max_tokens=100: finish_reason =", r.Choices[0].FinishReason)
}

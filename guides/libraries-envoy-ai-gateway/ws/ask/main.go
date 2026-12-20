// ask sends one question to the gateway, like any OpenAI client would, and prints what came back.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type reply struct {
	Model   string
	Choices []struct {
		Message struct{ Content string }
		Delta   struct{ Content string }
	}
	Error *struct{ Message string }
}

func main() {
	stream := flag.Bool("stream", false, "ask for a streamed answer")
	patience := flag.Duration("patience", 90*time.Second, "how long to wait before giving up")
	flag.Parse()

	req := map[string]any{
		"model":    flag.Arg(0),
		"stream":   *stream,
		"messages": []any{map[string]string{"role": "user", "content": "What's the capital of Australia?"}},
	}
	body, _ := json.Marshal(req)

	start := time.Now()
	client := &http.Client{Timeout: *patience}
	res, err := client.Post("http://localhost:1975/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Printf("no answer after %s. gave up.\n", time.Since(start).Round(time.Second))
		return
	}
	defer res.Body.Close()

	if strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		fmt.Printf("HTTP %d\n", res.StatusCode)
		printStream(res.Body)
		return
	}

	raw, _ := io.ReadAll(res.Body)
	var r reply
	if err := json.Unmarshal(raw, &r); err != nil {
		fmt.Printf("HTTP %d, and the body isn't JSON: %q\n", res.StatusCode, strings.TrimSpace(string(raw)))
		return
	}
	fmt.Printf("HTTP %d after %s", res.StatusCode, time.Since(start).Round(time.Second))
	switch {
	case r.Error != nil:
		fmt.Printf("\n  error: %s\n", r.Error.Message)
	case len(r.Choices) > 0:
		fmt.Printf(", model %s\n  %s\n", r.Model, r.Choices[0].Message.Content)
	}
}

func printStream(body io.Reader) {
	var text strings.Builder
	done := false
	lines := bufio.NewScanner(body)
	for lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data: ")
		if !ok {
			continue
		}
		if data == "[DONE]" {
			done = true
			break
		}
		var r reply
		if json.Unmarshal([]byte(data), &r) == nil && len(r.Choices) > 0 {
			text.WriteString(r.Choices[0].Delta.Content)
		}
	}
	fmt.Printf("  %s\n", strings.TrimSpace(text.String()))
	if !done {
		fmt.Println("  (the stream ended without [DONE])")
	}
}

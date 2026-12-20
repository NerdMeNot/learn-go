// ask sends one question to Bifrost, like any OpenAI client would, and prints what came back.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type reply struct {
	Choices []struct {
		Message struct{ Content string }
		Delta   struct{ Content string }
	}
	Error *struct{ Message string }
	Extra struct {
		Routing struct {
			Provider   string
			IsFallback bool `json:"is_fallback"`
		} `json:"routing_info"`
	} `json:"extra_fields"`
}

func main() {
	stream := flag.Bool("stream", false, "ask for a streamed answer")
	fallback := flag.String("fallback", "", "provider/model to try if the first one fails")
	patience := flag.Duration("patience", 30*time.Second, "how long to wait before giving up")
	port := flag.String("port", "8080", "the port Bifrost is on")
	flag.Parse()

	req := map[string]any{
		"model":    flag.Arg(0),
		"stream":   *stream,
		"messages": []any{map[string]string{"role": "user", "content": "What's the capital of Australia?"}},
	}
	if *fallback != "" {
		req["fallbacks"] = []string{*fallback}
	}
	body, _ := json.Marshal(req)

	start := time.Now()
	client := &http.Client{Timeout: *patience}
	res, err := client.Post("http://localhost:"+*port+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Printf("no answer after %s. gave up.\n", time.Since(start).Round(time.Second))
		return
	}
	defer res.Body.Close()

	if strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		fmt.Printf("HTTP %d\n", res.StatusCode)
		printStream(res)
		return
	}

	var r reply
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		fmt.Println("could not read the reply:", err)
		return
	}
	fmt.Printf("HTTP %d after %s", res.StatusCode, time.Since(start).Round(time.Second))
	switch {
	case r.Error != nil:
		fmt.Printf("\n  error: %s\n", r.Error.Message)
	case len(r.Choices) > 0:
		who := r.Extra.Routing.Provider
		if r.Extra.Routing.IsFallback {
			who += " (the fallback)"
		}
		fmt.Printf(", answered by %s\n  %s\n", who, r.Choices[0].Message.Content)
	}
}

func printStream(res *http.Response) {
	lines := bufio.NewScanner(res.Body)
	for lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data: ")
		if !ok {
			continue
		}
		if data == "[DONE]" {
			fmt.Println("  [DONE]")
			return
		}
		var r reply
		if err := json.Unmarshal([]byte(data), &r); err != nil {
			continue
		}
		switch {
		case r.Error != nil:
			fmt.Printf("  error: %s\n", r.Error.Message)
		case len(r.Choices) > 0 && r.Choices[0].Delta.Content != "":
			fmt.Printf("  %-7s  %s\n", r.Extra.Routing.Provider, r.Choices[0].Delta.Content)
		}
	}
}

// ask sends a question to One API, like any OpenAI client would, and prints what came back.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

type reply struct {
	Choices []struct {
		Message      struct{ Content string }
		Delta        struct{ Content string }
		FinishReason *string `json:"finish_reason"`
	}
	Error *struct{ Message string }
}

func main() {
	stream := flag.Bool("stream", false, "ask for a streamed answer")
	patience := flag.Duration("patience", 30*time.Second, "how long to wait before giving up")
	port := flag.String("port", "3000", "the port One API is on")
	times := flag.Int("n", 1, "ask this many times and count the answers")
	flag.Parse()

	body, _ := json.Marshal(map[string]any{
		"model":    "small",
		"stream":   *stream,
		"messages": []any{map[string]string{"role": "user", "content": "What's the capital of Australia?"}},
	})
	url := "http://localhost:" + *port + "/v1/chat/completions"
	client := &http.Client{Timeout: *patience}

	tally := map[string]int{}
	for range *times {
		start := time.Now()
		req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer sk-demotoken")
		res, err := client.Do(req)
		if err != nil {
			fmt.Printf("no answer after %s. gave up.\n", time.Since(start).Round(time.Second))
			return
		}
		if *times == 1 {
			fmt.Printf("HTTP %d after %s\n", res.StatusCode, time.Since(start).Round(time.Second))
		}
		var line string
		if *stream {
			line = readStream(res)
		} else {
			line = readReply(res)
		}
		res.Body.Close()
		if *times == 1 {
			fmt.Println(line)
		}
		tally[line]++
	}
	if *times > 1 {
		var lines []string
		for line := range tally {
			lines = append(lines, line)
		}
		sort.Strings(lines)
		for _, line := range lines {
			fmt.Printf("%2d x %s\n", tally[line], strings.TrimSpace(line))
		}
	}
}

func readReply(res *http.Response) string {
	var r reply
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return "  could not read the reply: " + err.Error()
	}
	if r.Error != nil {
		// One API ends every error with the request id, which is different each time.
		msg, _, _ := strings.Cut(r.Error.Message, " (request id")
		return "  error: " + msg
	}
	if len(r.Choices) > 0 {
		return "  " + r.Choices[0].Message.Content
	}
	return "  empty reply"
}

func readStream(res *http.Response) string {
	var words []string
	finish := "none"
	done := false
	lines := bufio.NewScanner(res.Body)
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
		if err := json.Unmarshal([]byte(data), &r); err != nil {
			continue
		}
		if r.Error != nil {
			return "  error in the stream: " + r.Error.Message
		}
		if len(r.Choices) > 0 && r.Choices[0].Delta.Content != "" {
			words = append(words, strings.TrimSpace(r.Choices[0].Delta.Content))
		}
		if len(r.Choices) > 0 && r.Choices[0].FinishReason != nil {
			finish = *r.Choices[0].FinishReason
		}
	}
	text := strings.Join(words, " ")
	if done {
		return fmt.Sprintf("  got [DONE], no error, finish_reason %s: %q", finish, text)
	}
	return fmt.Sprintf("  the stream just ended: %q", text)
}

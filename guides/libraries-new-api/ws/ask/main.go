// ask sends one question through New API, as an OpenAI client or as an Anthropic one,
// and prints the status and the answer.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
)

func main() {
	api := flag.String("api", "openai", "openai or anthropic: which API to speak")
	token := flag.String("token", "big", "name of a token in keys.json")
	key := flag.String("key", "", "use this key instead")
	model := flag.String("model", "gpt-4o-mini", "model name")
	flag.Parse()

	if *key == "" {
		raw, _ := os.ReadFile("keys.json")
		keys := map[string]string{}
		json.Unmarshal(raw, &keys)
		*key = keys[*token]
	}

	question := []any{map[string]string{"role": "user", "content": "What's the capital of Australia?"}}
	req := map[string]any{"model": *model, "messages": question}
	path, header := "/v1/chat/completions", "Authorization"
	value := "Bearer " + *key
	if *api == "anthropic" {
		path, header, value = "/v1/messages", "x-api-key", *key
		req["max_tokens"] = 100
	}

	body, _ := json.Marshal(req)
	r, _ := http.NewRequest("POST", "http://localhost:3000"+path, bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(header, value)
	if *api == "anthropic" {
		r.Header.Set("anthropic-version", "2023-06-01")
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		fmt.Println("no answer:", err)
		return
	}
	defer res.Body.Close()

	var reply struct {
		Choices []struct{ Message struct{ Content string } }
		Content []struct{ Text string }
		Error   struct{ Message, Code string }
	}
	json.NewDecoder(res.Body).Decode(&reply)
	fmt.Printf("%s API, HTTP %d\n", *api, res.StatusCode)
	switch {
	case reply.Error.Message != "":
		fmt.Printf("  error: %s\n", reply.Error.Message)
	case len(reply.Choices) > 0:
		fmt.Printf("  %s\n", reply.Choices[0].Message.Content)
	case len(reply.Content) > 0:
		fmt.Printf("  %s\n", reply.Content[0].Text)
	}
}

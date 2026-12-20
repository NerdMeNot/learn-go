package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"example.com/gptcalls/standin"
)

func main() {
	srv := standin.New(func(w http.ResponseWriter, n int) {
		standin.Text(w, "Gophers dig because the tunnel is already half done.")
	})
	defer srv.Close()

	body, err := json.Marshal(map[string]any{
		"model":        "gpt-6.2-sol",
		"instructions": "Answer in one sentence.",
		"input":        "Why do gophers dig?",
	})
	if err != nil {
		panic(err)
	}
	req, err := http.NewRequest("POST", srv.BaseURL()+"/responses", bytes.NewReader(body))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Authorization", "Bearer not-a-real-key")
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		panic(res.Status)
	}

	var resp struct {
		Status string `json:"status"`
		Output []struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		panic(err)
	}

	var text strings.Builder
	for _, item := range resp.Output {
		for _, part := range item.Content {
			if part.Type == "output_text" {
				text.WriteString(part.Text)
			}
		}
	}
	fmt.Println("status:", resp.Status)
	fmt.Println("text:  ", text.String())
	fmt.Println("tokens:", resp.Usage.InputTokens, "in,", resp.Usage.OutputTokens, "out")
}

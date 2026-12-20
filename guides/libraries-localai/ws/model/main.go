// Ask for a model name that code written for OpenAI would use.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	body, _ := json.Marshal(map[string]any{
		"model":    "gpt-4o-mini",
		"messages": []map[string]string{{"role": "user", "content": "hi"}},
	})
	resp, err := http.Post("http://localhost:8080/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var e struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&e)
	fmt.Println("status:", resp.Status)
	fmt.Println("type:  ", e.Error.Type)
	fmt.Println("error: ", e.Error.Message)
}

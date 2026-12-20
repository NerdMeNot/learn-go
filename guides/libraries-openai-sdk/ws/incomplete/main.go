package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"

	"example.com/gptcalls/standin"
)

type Pet struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func main() {
	srv := standin.New(func(w http.ResponseWriter, n int) {
		switch n {
		case 1:
			// The model ran out of output tokens in the middle of the JSON.
			standin.Incomplete(w, `{"name": "Biscuit", "ki`)
		case 2:
			// The model wants you to run a function. It says nothing else.
			standin.ToolCall(w, "get_weather", `{"city":"Oslo"}`)
		default:
			standin.Text(w, `{"name": "Biscuit", "kind": "gopher"}`)
		}
	})
	defer srv.Close()

	client := openai.NewClient(
		option.WithBaseURL(srv.BaseURL()),
		option.WithAPIKey("not-a-real-key"),
		option.WithUnsafeAllowHTTP(),
	)

	for _, label := range []string{"ran out of tokens", "asked for a tool", "finished"} {
		resp, err := client.Responses.New(context.Background(), responses.ResponseNewParams{
			Model: openai.ChatModelGPT6_2Sol,
			Input: responses.ResponseNewParamsInputUnion{OfString: openai.String("Describe a pet as JSON")},
		})
		fmt.Printf("%s:\n", label)
		fmt.Printf("   err=%v  status=%s  reason=%q\n", err, resp.Status, resp.IncompleteDetails.Reason)
		fmt.Printf("   OutputText()=%q\n", resp.OutputText())

		var pet Pet
		fmt.Println("   json.Unmarshal:         ", json.Unmarshal([]byte(resp.OutputText()), &pet))
		fmt.Println("   DecodeStructuredOutput: ", resp.DecodeStructuredOutput(&pet))
	}
}

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"

	"example.com/gptcalls/standin"
)

func main() {
	srv := standin.New(func(w http.ResponseWriter, n int) {
		standin.Error(w, http.StatusUnauthorized, "invalid_request_error", "invalid_api_key",
			"Incorrect API key provided: not-a-real-key.")
	})
	defer srv.Close()

	client := openai.NewClient(
		option.WithBaseURL(srv.BaseURL()),
		option.WithAPIKey("not-a-real-key"),
		option.WithUnsafeAllowHTTP(),
	)

	_, err := client.Responses.New(context.Background(), responses.ResponseNewParams{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String("Hello")},
	})

	fmt.Println("what your log line says:")
	fmt.Println("  ", err)
	fmt.Printf("  %v\n  %+v\n\n", err, err)

	var apierr *openai.Error
	if errors.As(err, &apierr) {
		fmt.Println("what the error is carrying:")
		fmt.Println("   StatusCode:", apierr.StatusCode)
		fmt.Println("   Code:      ", apierr.Code)
		fmt.Println("   Message:   ", apierr.Message)
	}
}

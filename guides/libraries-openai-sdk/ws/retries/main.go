package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"

	"example.com/gptcalls/standin"
)

// askWithRetries is the retry loop you write when you don't know the SDK has one:
// three tries, then give up.
func askWithRetries(client openai.Client) error {
	var err error
	for try := 1; try <= 3; try++ {
		_, err = client.Responses.New(context.Background(), responses.ResponseNewParams{
			Model: openai.ChatModelGPT6_2Sol,
			Input: responses.ResponseNewParamsInputUnion{OfString: openai.String("Hello")},
		})
		if err == nil {
			return nil
		}
	}
	return err
}

func main() {
	srv := standin.New(func(w http.ResponseWriter, n int) {
		standin.Error(w, http.StatusInternalServerError, "server_error", "server_error", "The server had an error.")
	})
	defer srv.Close()

	for _, c := range []struct {
		label string
		opts  []option.RequestOption
	}{
		{"SDK defaults", nil},
		{"WithMaxRetries(0)", []option.RequestOption{option.WithMaxRetries(0)}},
	} {
		before := srv.Count()
		opts := append([]option.RequestOption{
			option.WithBaseURL(srv.BaseURL()),
			option.WithAPIKey("not-a-real-key"),
			option.WithUnsafeAllowHTTP(),
		}, c.opts...)
		err := askWithRetries(openai.NewClient(opts...))
		fmt.Printf("%-18s my loop made 3 tries; the server saw %d requests (%v)\n", c.label+":", srv.Count()-before, err)
	}
}

package main

import (
	"context"
	"fmt"
	"os"

	bifrost "github.com/maximhq/bifrost/core"
	"github.com/maximhq/bifrost/core/schemas"
)

// account tells Bifrost which providers exist, which keys they use and where they live.
// Here there is one provider, "anthropic", and its address is whatever ANTHROPIC_BASE_URL says.
type account struct{}

func (account) GetConfiguredProviders() ([]schemas.ModelProvider, error) {
	return []schemas.ModelProvider{schemas.Anthropic}, nil
}

func (account) GetKeysForProvider(ctx context.Context, p schemas.ModelProvider) ([]schemas.Key, error) {
	return []schemas.Key{{Value: schemas.SecretVar{Val: os.Getenv("ANTHROPIC_API_KEY")}, Models: schemas.WhiteList{"*"}, Weight: 1}}, nil
}

func (account) GetConfigForProvider(p schemas.ModelProvider) (*schemas.ProviderConfig, error) {
	nc := schemas.DefaultNetworkConfig
	nc.BaseURL = os.Getenv("ANTHROPIC_BASE_URL")
	return &schemas.ProviderConfig{NetworkConfig: nc, ConcurrencyAndBufferSize: schemas.DefaultConcurrencyAndBufferSize}, nil
}

func main() {
	client, err := bifrost.Init(context.Background(), schemas.BifrostConfig{Account: account{}})
	if err != nil {
		panic(err)
	}
	defer client.Shutdown()

	ctx := schemas.NewBifrostContext(context.Background(), schemas.NoDeadline)
	resp, berr := client.ChatCompletionRequest(ctx, &schemas.BifrostChatRequest{
		Provider: schemas.Anthropic,
		Model:    "claude-sonnet-5-5",
		Input: []schemas.ChatMessage{{
			Role:    schemas.ChatMessageRoleUser,
			Content: &schemas.ChatMessageContent{ContentStr: schemas.Ptr("what is a goroutine?")},
		}},
	})
	if berr != nil {
		fmt.Fprintln(os.Stderr, "error:", berr.Error.Message)
		os.Exit(1)
	}
	fmt.Println(*resp.Choices[0].Message.Content.ContentStr)
}

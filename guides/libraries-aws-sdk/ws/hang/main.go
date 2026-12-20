package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

func newClient(url string, opts ...func(*config.LoadOptions) error) *sqs.Client {
	opts = append(opts,
		config.WithRegion("eu-west-2"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("AKIDEXAMPLE", "not-a-real-secret", "")),
	)
	cfg, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		log.Fatal(err)
	}
	return sqs.NewFromConfig(cfg, func(o *sqs.Options) { o.BaseEndpoint = aws.String(url) })
}

func main() {
	// A server that accepts the request and then never answers.
	release := make(chan struct{})
	var requests atomic.Int32
	silent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	in := &sqs.GetQueueUrlInput{QueueName: aws.String("orders")}

	// 1. The context has no deadline. Wait three seconds, then stop watching.
	done := make(chan error, 1)
	go func() {
		_, err := newClient(silent.URL).GetQueueUrl(context.Background(), in)
		done <- err
	}()
	select {
	case err := <-done:
		fmt.Println("1. returned:", err)
	case <-time.After(3 * time.Second):
		fmt.Println("1. three seconds in: no error, no answer. The call is still waiting.")
	}

	// 2. The same call with a deadline on the context.
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	_, err := newClient(silent.URL).GetQueueUrl(ctx, in)
	cancel()
	fmt.Println("2.", err)
	fmt.Println("   after about", time.Since(start).Round(time.Second))

	// 3. No deadline on the context, but the HTTP client gives up on a silent connection.
	before := requests.Load()
	start = time.Now()
	hc := awshttp.NewBuildableClient().WithReadTimeout(500 * time.Millisecond)
	_, err = newClient(silent.URL, config.WithHTTPClient(hc)).GetQueueUrl(context.Background(), in)
	fmt.Println("3.", err)
	fmt.Println("   requests that arrived:", requests.Load()-before)
	fmt.Println("   under ten seconds:", time.Since(start) < 10*time.Second)

	close(release)
}

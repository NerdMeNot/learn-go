package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

func main() {
	ctx := context.Background()
	in := &sqs.GetQueueUrlInput{QueueName: aws.String("orders")}

	// This machine has no region and no credentials configured. Load the default config anyway.
	cfg, err := config.LoadDefaultConfig(ctx)
	fmt.Printf("LoadDefaultConfig: err=%v, region=%q\n", err, cfg.Region)

	// 1. Credentials, but no region.
	cfg.Credentials = credentials.NewStaticCredentialsProvider("AKIDEXAMPLE", "not-a-real-secret", "")
	_, err = sqs.NewFromConfig(cfg).GetQueueUrl(ctx, in)
	fmt.Println("1. no region:", err)

	// 2. A region, but no credentials.
	cfg, _ = config.LoadDefaultConfig(ctx, config.WithRegion("eu-west-2"))
	_, err = sqs.NewFromConfig(cfg).GetQueueUrl(ctx, in)
	fmt.Println("2. no credentials:", err)
}

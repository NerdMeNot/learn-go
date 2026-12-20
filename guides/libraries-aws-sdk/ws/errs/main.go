package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/aws/smithy-go"

	"example.com/awsdemo/fakesqs"
)

func main() {
	fake := fakesqs.Start("orders")
	defer fake.Close()

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("eu-west-2"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("AKIDEXAMPLE", "not-a-real-secret", "")),
	)
	if err != nil {
		log.Fatal(err)
	}
	client := sqs.NewFromConfig(cfg, func(o *sqs.Options) { o.BaseEndpoint = aws.String(fake.URL) })

	// 1. A required field left nil. The SDK refuses before sending anything.
	_, err = client.SendMessage(ctx, &sqs.SendMessageInput{MessageBody: aws.String("hello")})
	fmt.Println("1.", err)
	fmt.Println("   requests the stand-in saw:", len(fake.Requests()))

	// 2. A queue that is not there. The service answers with an error code.
	_, err = client.GetQueueUrl(ctx, &sqs.GetQueueUrlInput{QueueName: aws.String("invoices")})
	fmt.Println("2.", err)

	var missing *types.QueueDoesNotExist
	fmt.Println("   errors.As to *types.QueueDoesNotExist:", errors.As(err, &missing))

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		fmt.Printf("   as smithy.APIError: code=%q message=%q\n", apiErr.ErrorCode(), apiErr.ErrorMessage())
	}
}

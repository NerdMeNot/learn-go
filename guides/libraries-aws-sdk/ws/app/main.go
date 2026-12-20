package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"example.com/awsdemo/fakesqs"
)

func main() {
	// The stand-in for SQS, running in this process. Nothing here leaves the machine.
	fake := fakesqs.Start("orders")
	defer fake.Close()

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("eu-west-2"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			"AKIDEXAMPLE", "not-a-real-secret", "")),
	)
	if err != nil {
		log.Fatal(err)
	}
	// Against the real service you would leave BaseEndpoint out.
	client := sqs.NewFromConfig(cfg, func(o *sqs.Options) {
		o.BaseEndpoint = aws.String(fake.URL)
	})

	found, err := client.GetQueueUrl(ctx, &sqs.GetQueueUrlInput{QueueName: aws.String("orders")})
	if err != nil {
		log.Fatal(err)
	}
	url := found.QueueUrl // a *string

	sent, err := client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    url,
		MessageBody: aws.String("order 1042: two flat whites"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("sent", aws.ToString(sent.MessageId))

	got, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{QueueUrl: url})
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range got.Messages {
		fmt.Printf("received %q\n", aws.ToString(m.Body))
		_, err := client.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: url, ReceiptHandle: m.ReceiptHandle})
		if err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println("left in the queue:", len(fake.Bodies()))

	// What the SDK did without being asked: every call was signed.
	fmt.Println()
	for _, r := range fake.Requests() {
		fields := strings.Fields(r.Authorization)
		scope := strings.Split(strings.TrimSuffix(strings.TrimPrefix(fields[1], "Credential="), ","), "/")
		fmt.Printf("%-24s %s  key=%s region=%s service=%s\n", r.Target, fields[0], scope[0], scope[2], scope[3])
	}
}

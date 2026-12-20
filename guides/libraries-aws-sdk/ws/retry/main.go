package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"sync/atomic"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"example.com/awsdemo/fakesqs"
)

func newClient(url string) *sqs.Client {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("eu-west-2"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("AKIDEXAMPLE", "not-a-real-secret", "")),
	)
	if err != nil {
		log.Fatal(err)
	}
	return sqs.NewFromConfig(cfg, func(o *sqs.Options) { o.BaseEndpoint = aws.String(url) })
}

func main() {
	ctx := context.Background()
	input := func(q *fakesqs.Queue) *sqs.SendMessageInput {
		return &sqs.SendMessageInput{QueueUrl: aws.String(q.QueueURL()), MessageBody: aws.String("charge card 1042")}
	}

	// A: the queue stores the message, but the answer is lost on the way back.
	// The first SendMessage reaches the stand-in and then gets a 500.
	queueA := fakesqs.Start("orders")
	defer queueA.Close()
	var sendsA atomic.Int32
	lossy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Amz-Target") == "AmazonSQS.SendMessage" && sendsA.Add(1) == 1 {
			queueA.ServeHTTP(httptest.NewRecorder(), r) // stored; the reply is thrown away
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		queueA.ServeHTTP(w, r)
	}))
	defer lossy.Close()

	_, err := newClient(lossy.URL).SendMessage(ctx, input(queueA))
	fmt.Println("A: your code sees err =", err)
	fmt.Println("A: SendMessage requests that arrived:", sendsA.Load())
	fmt.Printf("A: messages in the queue: %q\n", queueA.Bodies())

	// B: the service is down. Every request gets a 500.
	queueB := fakesqs.Start("orders")
	defer queueB.Close()
	var sendsB atomic.Int32
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sendsB.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer down.Close()

	_, err = newClient(down.URL).SendMessage(ctx, input(queueB))
	fmt.Println()
	fmt.Println("B: your code sees err =", err)
	fmt.Println("B: requests that arrived:", sendsB.Load())
}

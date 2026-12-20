package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/hibiken/asynq"
)

func main() {
	redisOpt := asynq.RedisClientOpt{Addr: "localhost:6379"}
	switch os.Args[1] {
	case "add":
		client := asynq.NewClient(redisOpt)
		defer client.Close()
		if _, err := client.Enqueue(asynq.NewTask("email:welcome", []byte(os.Args[2]))); err != nil {
			panic(err)
		}
		fmt.Println("queued a welcome email for", os.Args[2])
	case "work":
		start := time.Now()
		done := make(chan struct{})
		mux := asynq.NewServeMux()
		mux.HandleFunc("email:welcome", func(ctx context.Context, t *asynq.Task) error {
			retried, _ := asynq.GetRetryCount(ctx)
			// The email goes out first, then we "update the CRM" (sleep). The outbox is our stand-in for the inbox.
			f, _ := os.OpenFile("outbox.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			fmt.Fprintf(f, "welcome, %s\n", t.Payload())
			f.Close()
			fmt.Printf("[%v] email sent to %s (retry count %d)\n", time.Since(start).Round(time.Second), t.Payload(), retried)
			time.Sleep(5 * time.Second)
			fmt.Printf("[%v] CRM updated\n", time.Since(start).Round(time.Second))
			close(done)
			return nil
		})
		srv := asynq.NewServer(redisOpt, asynq.Config{LogLevel: asynq.FatalLevel})
		if err := srv.Start(mux); err != nil {
			panic(err)
		}
		<-done
		srv.Shutdown()
	}
}

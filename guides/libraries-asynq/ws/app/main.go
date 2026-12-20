package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/hibiken/asynq"
)

type welcomeEmail struct{ To string }

func main() {
	redisOpt := asynq.RedisClientOpt{Addr: "localhost:6379"}

	// The client side: put tasks on a queue. In a real app this is your web server.
	client := asynq.NewClient(redisOpt)
	defer client.Close()

	for _, who := range []string{"ada@example.com", "bob@example.com", "ada@example.com"} {
		payload, _ := json.Marshal(welcomeEmail{To: who})
		task := asynq.NewTask("email:welcome", payload)
		info, err := client.Enqueue(task, asynq.Unique(time.Hour))
		if errors.Is(err, asynq.ErrDuplicateTask) {
			fmt.Printf("client: %s again? %v\n", who, err)
			continue
		}
		fmt.Printf("client: queued %s, state %s, retries %d, timeout %v\n",
			who, info.State, info.MaxRetry, info.Timeout)
	}

	// The worker side: a handler per task type. In a real app this is a separate program.
	var wg sync.WaitGroup
	wg.Add(2)
	mux := asynq.NewServeMux()
	mux.HandleFunc("email:welcome", func(ctx context.Context, t *asynq.Task) error {
		defer wg.Done()
		var p welcomeEmail
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return err
		}
		fmt.Println("worker: sending a welcome email to", p.To)
		return nil
	})
	srv := asynq.NewServer(redisOpt, asynq.Config{Concurrency: 1, LogLevel: asynq.ErrorLevel})
	if err := srv.Start(mux); err != nil {
		panic(err)
	}
	wg.Wait()
	srv.Shutdown()
}

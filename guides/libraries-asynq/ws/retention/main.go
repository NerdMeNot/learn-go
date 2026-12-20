package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/hibiken/asynq"
)

func main() {
	redisOpt := asynq.RedisClientOpt{Addr: "localhost:6379"}
	client := asynq.NewClient(redisOpt)
	defer client.Close()
	inspector := asynq.NewInspector(redisOpt)
	defer inspector.Close()

	var wg sync.WaitGroup
	wg.Add(2)
	mux := asynq.NewServeMux()
	mux.HandleFunc("email:welcome", func(ctx context.Context, t *asynq.Task) error {
		defer wg.Done()
		return nil
	})

	plain, err := client.Enqueue(asynq.NewTask("email:welcome", []byte("ada")))
	if err != nil {
		panic(err)
	}
	kept, err := client.Enqueue(asynq.NewTask("email:welcome", []byte("bob")), asynq.Retention(time.Hour))
	if err != nil {
		panic(err)
	}

	srv := asynq.NewServer(redisOpt, asynq.Config{LogLevel: asynq.FatalLevel})
	if err := srv.Start(mux); err != nil {
		panic(err)
	}
	wg.Wait()
	time.Sleep(500 * time.Millisecond)
	srv.Shutdown()

	for _, c := range []struct{ name, id string }{
		{"ada (no retention)", plain.ID},
		{"bob (kept for an hour)", kept.ID},
	} {
		info, err := inspector.GetTaskInfo("default", c.id)
		if errors.Is(err, asynq.ErrTaskNotFound) {
			fmt.Printf("%s: %v\n", c.name, err)
			continue
		}
		fmt.Printf("%s: %s\n", c.name, info.State)
	}
	q, _ := inspector.GetQueueInfo("default")
	fmt.Printf("the queue's own counters: %d processed today, %d completed tasks on file\n", q.Processed, q.Completed)
}

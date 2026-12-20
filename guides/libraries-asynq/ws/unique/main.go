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
	wg.Add(1)
	mux := asynq.NewServeMux()
	mux.HandleFunc("report", func(ctx context.Context, t *asynq.Task) error {
		defer wg.Done()
		return errors.New("the database is down")
	})
	srv := asynq.NewServer(redisOpt, asynq.Config{LogLevel: asynq.FatalLevel})
	if err := srv.Start(mux); err != nil {
		panic(err)
	}

	// One report a day, and no retries: if it fails, it fails.
	task := asynq.NewTask("report", []byte("2026-12-18"))
	info, err := client.Enqueue(task, asynq.Unique(24*time.Hour), asynq.MaxRetry(0))
	if err != nil {
		panic(err)
	}
	wg.Wait()
	time.Sleep(500 * time.Millisecond)
	info, _ = inspector.GetTaskInfo("default", info.ID)
	fmt.Println("first attempt:", info.State, "-", info.LastErr)
	srv.Shutdown()

	_, err = client.Enqueue(task, asynq.Unique(24*time.Hour), asynq.MaxRetry(0))
	fmt.Println("try again:", err)

	// Deleting the dead task gives the lock back.
	if err := inspector.DeleteTask("default", info.ID); err != nil {
		panic(err)
	}
	_, err = client.Enqueue(task, asynq.Unique(24*time.Hour), asynq.MaxRetry(0))
	fmt.Println("after DeleteTask:", err)
}

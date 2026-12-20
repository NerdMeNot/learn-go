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

	var wg sync.WaitGroup
	wg.Add(2)
	mux := asynq.NewServeMux()
	mux.HandleFunc("flaky", func(ctx context.Context, t *asynq.Task) error {
		defer wg.Done()
		return errors.New("smtp: connection refused")
	})
	mux.HandleFunc("panicky", func(ctx context.Context, t *asynq.Task) error {
		defer wg.Done()
		var order map[string]int
		order["ada"] = 1
		return nil
	})

	ids := map[string]string{}
	for _, kind := range []string{"flaky", "panicky"} {
		info, err := client.Enqueue(asynq.NewTask(kind, nil))
		if err != nil {
			panic(err)
		}
		ids[kind] = info.ID
	}

	srv := asynq.NewServer(redisOpt, asynq.Config{Concurrency: 2, LogLevel: asynq.FatalLevel})
	if err := srv.Start(mux); err != nil {
		panic(err)
	}
	wg.Wait()
	time.Sleep(500 * time.Millisecond) // let the server write the failure down

	inspector := asynq.NewInspector(redisOpt)
	defer inspector.Close()
	for _, kind := range []string{"flaky", "panicky"} {
		info, err := inspector.GetTaskInfo("default", ids[kind])
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s: state=%s, retried %d of %d\n", kind, info.State, info.Retried, info.MaxRetry)
		fmt.Printf("  last error: %s\n", info.LastErr)
		fmt.Printf("  next attempt in about %v\n", time.Until(info.NextProcessAt).Round(5*time.Second))
	}
	srv.Shutdown()

	// What the default back-off adds up to if the task never succeeds.
	var total time.Duration
	for n := range 25 {
		total += asynq.DefaultRetryDelayFunc(n, nil, nil)
	}
	fmt.Printf("25 retries at the default delays: about %d days\n", int(total.Hours()/24))
}

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

func main() {
	redisOpt := asynq.RedisClientOpt{Addr: "localhost:6379"}
	client := asynq.NewClient(redisOpt)
	defer client.Close()
	inspector := asynq.NewInspector(redisOpt)
	defer inspector.Close()

	var begin time.Time
	at := func() time.Duration { return time.Since(begin).Round(time.Second) }

	started := make(chan struct{})
	finished := make(chan struct{})
	mux := asynq.NewServeMux()
	mux.HandleFunc("slow", func(ctx context.Context, t *asynq.Task) error {
		begin = time.Now()
		close(started)
		fmt.Printf("%v: handler starts a three second job\n", at())
		time.Sleep(3 * time.Second) // never looks at ctx
		fmt.Printf("%v: handler finishes, ctx.Err() is %v\n", at(), ctx.Err())
		close(finished)
		return nil
	})
	srv := asynq.NewServer(redisOpt, asynq.Config{LogLevel: asynq.FatalLevel})
	if err := srv.Start(mux); err != nil {
		panic(err)
	}

	info, err := client.Enqueue(asynq.NewTask("slow", nil), asynq.Timeout(time.Second))
	if err != nil {
		panic(err)
	}
	<-started
	time.Sleep(2 * time.Second)
	info, _ = inspector.GetTaskInfo("default", info.ID)
	fmt.Printf("%v: Asynq says state=%s, last error: %s\n", at(), info.State, info.LastErr)

	<-finished
	srv.Shutdown()
}

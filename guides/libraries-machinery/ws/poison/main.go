package main

import (
	"fmt"
	"io"
	stdlog "log"
	"time"

	"github.com/RichardKnop/machinery/v2"
	redisbackend "github.com/RichardKnop/machinery/v2/backends/redis"
	redisbroker "github.com/RichardKnop/machinery/v2/brokers/redis"
	"github.com/RichardKnop/machinery/v2/config"
	eagerlock "github.com/RichardKnop/machinery/v2/locks/eager"
	machlog "github.com/RichardKnop/machinery/v2/log"
	"github.com/RichardKnop/machinery/v2/tasks"
)

func main() {
	machlog.Set(stdlog.New(io.Discard, "", 0))

	cnf := &config.Config{DefaultQueue: "machinery_tasks", ResultsExpireIn: 3600}
	addr := []string{"localhost:6379"}
	server := machinery.NewServer(cnf, redisbroker.NewGR(cnf, addr, 0), redisbackend.NewGR(cnf, addr, 0), eagerlock.New())
	err := server.RegisterTasks(map[string]interface{}{
		"add": func(a, b int64) (int64, error) { return a + b, nil },
	})
	if err != nil {
		stdlog.Fatal(err)
	}
	worker := server.NewWorker("worker-1", 1)
	worker.SetErrorHandler(func(err error) { fmt.Println("  worker error handler:", err) })
	worker.LaunchAsync(make(chan error, 1))

	// One task with a bad argument: the value 2 is a string, but the type says int64.
	bad, err := server.SendTask(&tasks.Signature{
		Name: "add",
		Args: []tasks.Arg{{Type: "int64", Value: "2"}, {Type: "int64", Value: 3}},
	})
	if err != nil {
		stdlog.Fatal(err)
	}
	_, err = bad.GetWithTimeout(2*time.Second, 50*time.Millisecond)
	fmt.Println("the bad task:", err)

	// Then ten good ones, one at a time.
	lost := 0
	for i := 1; i <= 10; i++ {
		res, err := server.SendTask(&tasks.Signature{
			Name: "add",
			Args: []tasks.Arg{{Type: "int64", Value: int64(i)}, {Type: "int64", Value: 100}},
		})
		if err != nil {
			stdlog.Fatal(err)
		}
		vals, err := res.GetWithTimeout(2*time.Second, 50*time.Millisecond)
		if err != nil {
			lost++
			fmt.Printf("good task %2d: %v, state %s\n", i, err, res.GetState().State)
			continue
		}
		fmt.Printf("good task %2d: %d\n", i, vals[0].Int())
	}
	fmt.Println(lost, "of 10 good tasks never ran")
}

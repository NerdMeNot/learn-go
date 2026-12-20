package main

import (
	"fmt"
	"io"
	stdlog "log"
	"sync/atomic"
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
	// Machinery logs a lot. Silence it so we only see our own lines.
	machlog.Set(stdlog.New(io.Discard, "", 0))

	cnf := &config.Config{
		DefaultQueue:    "machinery_tasks",
		ResultsExpireIn: 3600,
	}
	addr := []string{"localhost:6379"}
	server := machinery.NewServer(cnf, redisbroker.NewGR(cnf, addr, 0), redisbackend.NewGR(cnf, addr, 0), eagerlock.New())

	var attempts atomic.Int32
	err := server.RegisterTasks(map[string]interface{}{
		"add":   func(a, b int64) (int64, error) { return a + b, nil },
		"times": func(a, b int64) (int64, error) { return a * b, nil },
		"flaky": func() (string, error) {
			n := attempts.Add(1)
			fmt.Println("flaky: attempt", n)
			if n < 3 {
				return "", fmt.Errorf("attempt %d failed", n)
			}
			return fmt.Sprintf("worked on attempt %d", n), nil
		},
	})
	if err != nil {
		stdlog.Fatal(err)
	}

	// A worker in this same process. Normally it would be a separate program.
	worker := server.NewWorker("worker-1", 2)
	worker.LaunchAsync(make(chan error, 1))

	// 1. One task, one result.
	res, err := server.SendTask(&tasks.Signature{
		Name: "add",
		Args: []tasks.Arg{{Type: "int64", Value: 2}, {Type: "int64", Value: 3}},
	})
	if err != nil {
		stdlog.Fatal(err)
	}
	vals, err := res.Get(100 * time.Millisecond)
	if err != nil {
		stdlog.Fatal(err)
	}
	fmt.Println("add(2, 3) =", vals[0].Int())

	// 2. A chain: add(1, 2), then multiply the answer by 10.
	chain, err := tasks.NewChain(
		&tasks.Signature{Name: "add", Args: []tasks.Arg{{Type: "int64", Value: 1}, {Type: "int64", Value: 2}}},
		&tasks.Signature{Name: "times", Args: []tasks.Arg{{Type: "int64", Value: 10}}},
	)
	if err != nil {
		stdlog.Fatal(err)
	}
	chainRes, err := server.SendChain(chain)
	if err != nil {
		stdlog.Fatal(err)
	}
	vals, err = chainRes.Get(100 * time.Millisecond)
	if err != nil {
		stdlog.Fatal(err)
	}
	fmt.Println("add(1, 2) then times 10 =", vals[0].Int())

	// 3. A task that fails twice. RetryCount: 3 lets it try again.
	res, err = server.SendTask(&tasks.Signature{Name: "flaky", RetryCount: 3})
	if err != nil {
		stdlog.Fatal(err)
	}
	vals, err = res.Get(100 * time.Millisecond)
	if err != nil {
		stdlog.Fatal(err)
	}
	fmt.Println("flaky:", vals[0].String(), "- state", res.GetState().State)
}

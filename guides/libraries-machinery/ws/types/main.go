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
	server.NewWorker("worker-1", 1).LaunchAsync(make(chan error, 1))

	tries := []struct {
		label string
		args  []tasks.Arg
	}{
		{"int64 and int64", []tasks.Arg{{Type: "int64", Value: 2}, {Type: "int64", Value: 3}}},
		{"int and int", []tasks.Arg{{Type: "int", Value: 2}, {Type: "int", Value: 3}}},
		{"one argument short", []tasks.Arg{{Type: "int64", Value: 2}}},
	}
	for _, t := range tries {
		fmt.Printf("%s\n", t.label)
		res, err := server.SendTask(&tasks.Signature{Name: "add", Args: t.args})
		fmt.Println("  send error:", err)
		if err != nil {
			continue
		}
		vals, err := res.GetWithTimeout(2*time.Second, 50*time.Millisecond)
		if err != nil {
			fmt.Println("  get error: ", err)
			continue
		}
		fmt.Println("  result:    ", vals[0].Int())
	}
}

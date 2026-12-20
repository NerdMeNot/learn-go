package main

import (
	"flag"
	"fmt"
	"io"
	stdlog "log"
	"strings"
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

// counter is a logger that throws everything away except
// how many times the worker said it was requeuing a message.
type counter struct {
	*stdlog.Logger
	requeues atomic.Int64
}

func (c *counter) Printf(format string, v ...interface{}) {
	if strings.Contains(format, "Requeuing") {
		c.requeues.Add(1)
	}
}

func main() {
	ignore := flag.Bool("ignore", false, "set IgnoreWhenTaskNotRegistered on the task")
	flag.Parse()

	c := &counter{Logger: stdlog.New(io.Discard, "", 0)}
	machlog.Set(c.Logger)
	machlog.SetInfo(c)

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

	// "ad", not "add".
	res, err := server.SendTask(&tasks.Signature{
		Name:                        "ad",
		Args:                        []tasks.Arg{{Type: "int64", Value: 2}, {Type: "int64", Value: 3}},
		IgnoreWhenTaskNotRegistered: *ignore,
	})
	fmt.Println("send error:", err)

	_, err = res.GetWithTimeout(2*time.Second, 100*time.Millisecond)
	fmt.Println("get after 2 seconds:", err)
	fmt.Println("state:", res.GetState().State)
	fmt.Println("worker requeued it", c.requeues.Load(), "times")
}

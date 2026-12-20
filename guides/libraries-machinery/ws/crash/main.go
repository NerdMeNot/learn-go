package main

import (
	"flag"
	"fmt"
	"io"
	stdlog "log"
	"os"
	"time"

	"github.com/RichardKnop/machinery/v2"
	redisbackend "github.com/RichardKnop/machinery/v2/backends/redis"
	redisbroker "github.com/RichardKnop/machinery/v2/brokers/redis"
	"github.com/RichardKnop/machinery/v2/config"
	eagerlock "github.com/RichardKnop/machinery/v2/locks/eager"
	machlog "github.com/RichardKnop/machinery/v2/log"
	"github.com/RichardKnop/machinery/v2/tasks"
)

const taskID = "task_welcome_ada"

func main() {
	machlog.Set(stdlog.New(io.Discard, "", 0))

	cnf := &config.Config{DefaultQueue: "machinery_tasks", ResultsExpireIn: 3600}
	addr := []string{"localhost:6379"}
	server := machinery.NewServer(cnf, redisbroker.NewGR(cnf, addr, 0), redisbackend.NewGR(cnf, addr, 0), eagerlock.New())
	err := server.RegisterTasks(map[string]interface{}{
		"welcome": func(email string) error {
			fmt.Println("emailed", email)
			time.Sleep(5 * time.Second) // "update the CRM"
			fmt.Println("updated the CRM for", email)
			return nil
		},
	})
	if err != nil {
		stdlog.Fatal(err)
	}

	if len(os.Args) < 2 {
		fmt.Println("usage: mailer send | work [-for 10s] | state")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "send":
		_, err := server.SendTask(&tasks.Signature{
			UUID: taskID,
			Name: "welcome",
			Args: []tasks.Arg{{Type: "string", Value: "ada@example.com"}},
		})
		if err != nil {
			stdlog.Fatal(err)
		}
		fmt.Println("sent", taskID)
	case "work":
		fs := flag.NewFlagSet("work", flag.ExitOnError)
		stopAfter := fs.Duration("for", 0, "stop the worker after this long (0 means run until killed)")
		fs.Parse(os.Args[2:])

		worker := server.NewWorker("worker", 1)
		errs := make(chan error, 1)
		worker.LaunchAsync(errs)
		fmt.Println("worker started")
		if *stopAfter == 0 {
			stdlog.Fatal(<-errs)
		}
		time.Sleep(*stopAfter)
		worker.Quit()
		fmt.Println("worker stopped")
	case "state":
		state, err := backendState(server)
		if err != nil {
			stdlog.Fatal(err)
		}
		fmt.Println(taskID, "is", state)
	}
}

func backendState(server *machinery.Server) (string, error) {
	st, err := server.GetBackend().GetState(taskID)
	if err != nil {
		return "", err
	}
	return st.State, nil
}

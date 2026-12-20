// A worker whose job does two things: send an email (a line appended to outbox.txt)
// and then update a CRM (five seconds of sleep). Long enough to kill it in between.
//
//	./mailer add ada@example.com          queue the job
//	./mailer work                         work, with River's default settings
//	./mailer work -rescue-after 15s       work, and treat a job as stuck after 15 seconds
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

type WelcomeArgs struct {
	Email string `json:"email"`
}

func (WelcomeArgs) Kind() string { return "welcome" }

type WelcomeWorker struct {
	river.WorkerDefaults[WelcomeArgs]
}

func (*WelcomeWorker) Work(ctx context.Context, job *river.Job[WelcomeArgs]) error {
	if err := sendEmail(job.Args.Email, job.Attempt); err != nil {
		return err
	}
	fmt.Printf("attempt %d: email sent. updating the CRM, which takes 5s\n", job.Attempt)

	select {
	case <-time.After(5 * time.Second):
		fmt.Printf("attempt %d: CRM updated. done\n", job.Attempt)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// sendEmail stands in for a call to a mail provider. Once it has returned, the email is gone.
func sendEmail(to string, attempt int) error {
	f, err := os.OpenFile("outbox.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "to %s: welcome aboard! (sent by attempt %d)\n", to, attempt)
	return err
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	must(err)
	defer pool.Close()

	workers := river.NewWorkers()
	river.AddWorker(workers, &WelcomeWorker{})
	config := &river.Config{
		Logger:  slog.New(slog.DiscardHandler),
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers: workers,
	}

	switch os.Args[1] {
	case "add":
		migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
		must(err)
		_, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
		must(err)
		client, err := river.NewClient(riverpgxv5.New(pool), config)
		must(err)
		res, err := client.Insert(ctx, WelcomeArgs{Email: os.Args[2]}, nil)
		must(err)
		fmt.Printf("queued job %d\n", res.Job.ID)

	case "work":
		flags := flag.NewFlagSet("work", flag.ExitOnError)
		rescueAfter := flags.Duration("rescue-after", 0, "RescueStuckJobsAfter (0 means River's default)")
		flags.Parse(os.Args[2:])
		if *rescueAfter > 0 {
			config.RescueStuckJobsAfter = *rescueAfter
			config.JobTimeout = 10 * time.Second // must be shorter than RescueStuckJobsAfter
		}

		client, err := river.NewClient(riverpgxv5.New(pool), config)
		must(err)
		must(client.Start(ctx))
		fmt.Println("worker started")

		// Report on the job until it's completed, or for 90 seconds.
		start, last := time.Now(), ""
		for {
			var state string
			var attempt int
			must(pool.QueryRow(ctx, `SELECT state, attempt FROM river_job`).Scan(&state, &attempt))
			after := time.Since(start).Round(time.Second)
			if now := fmt.Sprintf("job is %s, attempt %d", state, attempt); now != last {
				fmt.Printf("%4s  %s\n", after, now)
				last = now
			}
			if state == "completed" {
				break
			}
			if after >= 90*time.Second {
				fmt.Printf("%4s  still %s. giving up watching\n", after, state)
				break
			}
			time.Sleep(time.Second)
		}
		must(client.Stop(ctx))
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

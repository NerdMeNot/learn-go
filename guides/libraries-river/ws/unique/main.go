// A password reset job, made unique so that hammering the button doesn't send ten emails.
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

type ResetArgs struct {
	Email string `json:"email"`
}

func (ResetArgs) Kind() string { return "password_reset" }

func (ResetArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

type ResetWorker struct {
	river.WorkerDefaults[ResetArgs]
}

func (*ResetWorker) Work(ctx context.Context, job *river.Job[ResetArgs]) error {
	fmt.Printf("  worker: sent a reset link to %s\n", job.Args.Email)
	return nil
}

func ask(ctx context.Context, client *river.Client[pgx.Tx], when string) {
	fmt.Printf("ada clicks \"forgot my password\" %s\n", when)
	res, err := client.Insert(ctx, ResetArgs{Email: "ada@example.com"}, nil)
	must(err)
	if res.UniqueSkippedAsDuplicate {
		fmt.Printf("  nothing queued: duplicate of job %d, which is %s. err = %v\n", res.Job.ID, res.Job.State, err)
	} else {
		fmt.Printf("  queued job %d. err = %v\n", res.Job.ID, err)
	}
	time.Sleep(3 * time.Second)
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	must(err)
	defer pool.Close()

	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	must(err)
	_, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	must(err)

	workers := river.NewWorkers()
	river.AddWorker(workers, &ResetWorker{})
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger:  slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})),
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers: workers,
	})
	must(err)
	must(client.Start(ctx))

	ask(ctx, client, "on Monday morning")
	ask(ctx, client, "again, a bit later, because she deleted the email")
	ask(ctx, client, "a third time, getting annoyed")

	must(client.Stop(ctx))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

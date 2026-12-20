// Two people sign up. Each signup inserts a user and a "send the welcome email" job
// in one transaction. Ada's commits. Bob's card is declined, so his rolls back.
package main

import (
	"context"
	"errors"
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

// WelcomeArgs is what gets stored with the job. Kind is how River finds its worker.
type WelcomeArgs struct {
	Email string `json:"email"`
}

func (WelcomeArgs) Kind() string { return "welcome" }

type WelcomeWorker struct {
	river.WorkerDefaults[WelcomeArgs]
}

func (*WelcomeWorker) Work(ctx context.Context, job *river.Job[WelcomeArgs]) error {
	fmt.Printf("worker: sending the welcome email to %s\n", job.Args.Email)
	return nil
}

func signUp(ctx context.Context, pool *pgxpool.Pool, client *river.Client[pgx.Tx], email string, charge error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO users (email) VALUES ($1)`, email); err != nil {
			return err
		}
		if _, err := client.InsertTx(ctx, tx, WelcomeArgs{Email: email}, nil); err != nil {
			return err
		}
		return charge // an error here rolls back the user and the job
	})
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	must(err)
	defer pool.Close()

	// River keeps its jobs in tables of its own. This creates them.
	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	must(err)
	_, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	must(err)
	_, err = pool.Exec(ctx, `CREATE TABLE users (email text PRIMARY KEY)`)
	must(err)

	workers := river.NewWorkers()
	river.AddWorker(workers, &WelcomeWorker{})
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger:  slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})),
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers: workers,
	})
	must(err)

	err = signUp(ctx, pool, client, "ada@example.com", nil)
	fmt.Println("ada signs up, error:", err)
	err = signUp(ctx, pool, client, "bob@example.com", errors.New("card declined"))
	fmt.Println("bob signs up, error:", err)

	rows, _ := pool.Query(ctx, `SELECT kind || ' ' || args::text FROM river_job`)
	jobs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	must(err)
	fmt.Printf("jobs in the database: %d\n", len(jobs))
	for _, j := range jobs {
		fmt.Println("  ", j)
	}

	fmt.Println("starting a worker for three seconds")
	must(client.Start(ctx))
	time.Sleep(3 * time.Second)
	must(client.Stop(ctx))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// The signup from the quick example, with one call different: Insert where InsertTx was.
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
		// Compiles, runs, and is not part of the transaction.
		if _, err := client.Insert(ctx, WelcomeArgs{Email: email}, nil); err != nil {
			return err
		}
		return charge
	})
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

	err = signUp(ctx, pool, client, "bob@example.com", errors.New("card declined"))
	fmt.Println("bob signs up, error:", err)

	var users int
	must(pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&users))
	fmt.Println("users in the database:", users)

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

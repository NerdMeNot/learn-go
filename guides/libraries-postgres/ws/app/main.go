// Talk to PostgreSQL with pgx v5: one pool, an insert in a transaction, rows read and
// closed for you, and "no such row" turned into an error your callers can test for.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID    int64
	Email string
	Name  string
}

var ErrNotFound = errors.New("user not found")

// AddUsers inserts every user or none of them: BeginFunc commits when the function
// returns nil and rolls back when it returns an error.
func AddUsers(ctx context.Context, pool *pgxpool.Pool, users []User) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		for _, u := range users {
			_, err := tx.Exec(ctx, `INSERT INTO users (email, name) VALUES ($1, $2)`, u.Email, u.Name)
			if err != nil {
				return fmt.Errorf("insert %s: %w", u.Email, err)
			}
		}
		return nil
	})
}

// UserByEmail returns ErrNotFound when no row matches.
func UserByEmail(ctx context.Context, pool *pgxpool.Pool, email string) (User, error) {
	var u User
	err := pool.QueryRow(ctx, `SELECT id, email, name FROM users WHERE email = $1`, email).
		Scan(&u.ID, &u.Email, &u.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("user by email: %w", err)
	}
	return u, nil
}

// UsersAt returns every user whose address ends in @domain. CollectRows reads all the
// rows, closes them, and returns the error from reading them.
func UsersAt(ctx context.Context, pool *pgxpool.Pool, domain string) ([]User, error) {
	rows, err := pool.Query(ctx, `SELECT id, email, name FROM users WHERE email LIKE $1 ORDER BY id`, "%@"+domain)
	if err != nil {
		return nil, fmt.Errorf("users at %s: %w", domain, err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[User])
}

func main() {
	log.SetFlags(0)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// One pool for the whole program. It connects when the first query needs it.
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, `DROP TABLE IF EXISTS users`); err != nil {
		log.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE users (
		id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		email text NOT NULL UNIQUE,
		name  text NOT NULL)`); err != nil {
		log.Fatal(err)
	}

	err = AddUsers(ctx, pool, []User{
		{Email: "ada@example.com", Name: "Ada"},
		{Email: "grace@example.com", Name: "Grace"},
		{Email: "linus@example.org", Name: "Linus"},
	})
	fmt.Println("add three users:", err)

	u, err := UserByEmail(ctx, pool, "grace@example.com")
	fmt.Printf("grace: %+v, %v\n", u, err)

	u, err = UserByEmail(ctx, pool, "nobody@example.com")
	fmt.Printf("nobody: %+v, %v, not found: %t\n", u, err, errors.Is(err, ErrNotFound))

	users, err := UsersAt(ctx, pool, "example.com")
	fmt.Println("at example.com:", users, err)

	// The second user below repeats an address, so the whole batch is rolled back,
	// including the first user, which was fine.
	err = AddUsers(ctx, pool, []User{
		{Email: "new@example.com", Name: "New"},
		{Email: "ada@example.com", Name: "Ada again"},
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		fmt.Println("batch failed:", pgErr.Code, pgErr.ConstraintName)
	}
	_, err = UserByEmail(ctx, pool, "new@example.com")
	fmt.Println("new@example.com after the rollback:", err)
}

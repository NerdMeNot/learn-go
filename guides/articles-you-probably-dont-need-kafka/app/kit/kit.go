// Package kit is the boring part of every version of the app: connecting to Postgres,
// serving POST /signup, and calling the email provider. Each cmd/app-* brings only the
// code that runs when somebody signs up.
package kit

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB connects to the Postgres on this machine.
func DB() *pgxpool.Pool {
	db, err := pgxpool.New(context.Background(), "postgres://root@/root?host=/var/run/postgresql")
	if err != nil {
		log.Fatal(err)
	}
	return db
}

// Serve listens on :8080 and calls signup for every POST /signup.
func Serve(signup func(ctx context.Context, email string) error) {
	http.HandleFunc("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		err := signup(r.Context(), r.FormValue("email"))
		var pgErr *pgconn.PgError
		switch {
		case err == nil:
			fmt.Fprint(w, "Welcome!")
		case errors.As(err, &pgErr) && pgErr.Code == "23505": // unique_violation
			w.WriteHeader(http.StatusConflict)
			fmt.Fprint(w, "That email address is already taken.")
		default:
			log.Print(err)
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "Something went wrong. Please try again.")
		}
	})
	ln, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("listening on :8080")
	log.Fatal(http.Serve(ln, nil))
}

var client = &http.Client{Timeout: 5 * time.Second}

// SendWelcome asks the email provider to send one welcome email.
func SendWelcome(email string) error {
	return Post("/send", email)
}

// Post calls our stand-in for the outside world (cmd/mail) on :4025.
func Post(path, email string) error {
	resp, err := client.PostForm("http://localhost:4025"+path, url.Values{"email": {email}})
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("provider said %s", resp.Status)
	}
	return nil
}

// Die is our power cord. If the program was started with DIE=1, it kills itself
// with SIGKILL, right here, which is what kill -9 sends.
func Die() {
	if os.Getenv("DIE") == "" {
		return
	}
	syscall.Kill(os.Getpid(), syscall.SIGKILL)
	select {}
}

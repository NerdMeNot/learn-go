// Package app is the part of the server that stays the same all the way through the
// article: starting up, and handling an order.
package app

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

// Version is set when the server is built, with -ldflags "-X example.com/deploy/app.Version=v2".
var Version = "v1"

// Start does what a server has to do before it can answer anybody. It takes about a second.
func Start() {
	log.SetFlags(0)
	log.SetPrefix(Version + ": ")

	// Stands in for connecting to the database, running checks, filling a cache.
	time.Sleep(time.Second)

	data, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatal(err)
	}
	var config struct {
		Currency string
		Receipts bool
	}
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatal("can't read config.json: ", err)
	}
}

// Ready announces that the server is up, and leaves its process id
// where the deploy script can find it.
func Ready() {
	os.WriteFile("server.pid", []byte(strconv.Itoa(os.Getpid())), 0o644)
	log.Println("listening on :8080")
}

// Buy handles one click on the Buy button.
func Buy(w http.ResponseWriter, r *http.Request) {
	order := r.FormValue("order")

	charge(order) // the money has now left their account

	if order == "the-slow-one" {
		time.Sleep(3 * time.Second) // there's always one
	} else {
		time.Sleep(300 * time.Millisecond) // save the order, send the receipt
	}

	fmt.Fprintln(w, Version)
}

// charge stands in for the payment provider. It writes the order in a file,
// so that afterwards we can check who paid.
func charge(order string) {
	f, err := os.OpenFile("charges.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Fprintln(f, order)
	f.Close()
}

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
)

func main() {
	flush := flag.Bool("flush", false, "wait for the SDK to send before exiting")
	flag.Parse()

	if err := sentry.Init(sentry.ClientOptions{Dsn: "http://key@localhost:9000/1"}); err != nil {
		log.Fatal(err)
	}

	// A batch job that reports each failed row, then quits.
	for i := 1; i <= 20; i++ {
		sentry.CaptureException(fmt.Errorf("row %d: bad date", i))
	}

	if *flush {
		log.Println("flushed:", sentry.Flush(2*time.Second))
	}
	log.Println("giving up")
	os.Exit(1)
}

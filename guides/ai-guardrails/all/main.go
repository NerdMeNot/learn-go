// pulse checks whether your services are up.
//
//	pulse urls.txt            check once and print a report
//	pulse -every 10s urls.txt keep checking until Ctrl-C
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	every := flag.Duration("every", 0, "keep checking at this interval until Ctrl-C")
	save := flag.String("save", "", "also write the report to this file")
	flag.Parse()

	urls, err := LoadURLs(flag.Args()...)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	w := New()
	if *every > 0 {
		w.Start(ctx, urls, *every)
		<-ctx.Done()
	} else {
		w.CheckAll(ctx, urls)
	}
	fmt.Print(w.Report())

	if *save != "" {
		return w.Save(*save)
	}
	return nil
}

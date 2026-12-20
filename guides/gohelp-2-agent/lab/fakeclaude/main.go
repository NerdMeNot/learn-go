// fakeclaude is a stand-in for api.anthropic.com. There is no model in it.
//
//	fakeclaude -scenario ../scenarios/fix-blog.json
//	fakeclaude -scenario builtin:flaky
//	fakeclaude -script ok,429:2,529,ok
//
// Point a client at it with ANTHROPIC_BASE_URL=http://127.0.0.1:8080 and any non-empty
// ANTHROPIC_API_KEY. It prints "fakeclaude listening on ADDR" when it is ready.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"fakeclaude/fake"
)

func main() {
	var (
		addr     = flag.String("addr", "127.0.0.1:8080", "listen address (port 0 picks a free one)")
		scenario = flag.String("scenario", "", "a scenario file, or builtin:NAME")
		script   = flag.String("script", "", "short form, one word per request: ok,429:N,429:N!,529,500no,spend,early,midstream,cut,stall,lose")
		gap      = flag.Duration("gap", 40*time.Millisecond, "default pause between two text deltas")
		logPath  = flag.String("log", "", "also write the log to this file")
		record   = flag.String("record", "", "save every request in this folder as N.json, with a log.txt")
		list     = flag.Bool("list", false, "list the built-in scenarios and stop")
	)
	flag.Parse()
	log.SetFlags(0)
	if *list {
		fmt.Println(strings.Join(fake.Builtins(), "\n"))
		return
	}

	var sc fake.Scenario
	var err error
	switch {
	case *scenario != "" && *script != "":
		log.Fatal("give -scenario or -script, not both")
	case *scenario != "":
		sc, err = fake.Load(*scenario)
	case *script != "":
		sc, err = fake.Script(*script)
	default:
		sc, err = fake.Builtin("hello")
	}
	if err != nil {
		log.Fatal(err)
	}

	srv := fake.New(sc)
	srv.Gap = *gap
	srv.RecordDir = *record
	var logFile *os.File
	if *logPath != "" {
		if logFile, err = os.Create(*logPath); err != nil {
			log.Fatal(err)
		}
	}
	srv.Logf = func(format string, args ...any) {
		if logFile != nil {
			fmt.Fprintf(logFile, format+"\n", args...)
		}
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("fakeclaude listening on %s (scenario %s)\n", ln.Addr(), sc.Name)
	log.Fatal(http.Serve(ln, srv))
}

package main

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/redis/rueidis"
)

const workers, perWorker = 100, 100

func main() {
	ctx := context.Background()
	direct, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{"localhost:6379"}})
	if err != nil {
		panic(err)
	}
	defer direct.Close()
	direct.Do(ctx, direct.B().Set().Key("greeting").Value("hello").Build())

	// stat reads one counter from INFO stats.
	stat := func(name string) string {
		info, _ := direct.Do(ctx, direct.B().Info().Section("stats").Build()).ToString()
		for _, line := range strings.Split(info, "\r\n") {
			if v, ok := strings.CutPrefix(line, name+":"); ok {
				return v
			}
		}
		return "?"
	}

	run := func(label string, opt rueidis.ClientOption) {
		client, err := rueidis.NewClient(opt)
		if err != nil {
			panic(err)
		}
		defer client.Close()

		load := func() {
			var wg sync.WaitGroup
			for range workers {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for range perWorker {
						client.Do(ctx, client.B().Get().Key("greeting").Build())
					}
				}()
			}
			wg.Wait()
		}
		load() // warm up: open the connections
		direct.Do(ctx, direct.B().ConfigResetstat().Build())
		load()
		fmt.Printf("%-24s commands run: %6s, times Redis read from a socket: %6s\n",
			label, stat("total_commands_processed"), stat("total_reads_processed"))
	}

	opt := rueidis.ClientOption{InitAddress: []string{"localhost:6379"}}
	run("default:", opt)
	opt.DisableAutoPipelining = true
	run("DisableAutoPipelining:", opt)
}

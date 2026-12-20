// zap.NewProduction samples: of the entries with the same level and message in one
// second, it writes the first 100 and then every 100th.
package main

import (
	"bytes"
	"fmt"
	"os"

	"go.uber.org/zap"
)

func main() {
	cfg := zap.NewProductionConfig() // the config zap.NewProduction() builds
	fmt.Printf("sampling: first %d, then every %d\n", cfg.Sampling.Initial, cfg.Sampling.Thereafter)

	cfg.OutputPaths = []string{"warnings.log"} // a file instead of stderr, to count the lines
	logger, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	for i := range 1000 {
		logger.Warn("payment declined", zap.Int("order", i))
	}
	logger.Sync()

	out, err := os.ReadFile("warnings.log")
	if err != nil {
		panic(err)
	}
	fmt.Println("1000 warnings logged, lines written:", bytes.Count(out, []byte("\n")))
}

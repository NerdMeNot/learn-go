// Where does the client think Ollama is? It reads OLLAMA_HOST, so we try a few values.
package main

import (
	"fmt"
	"os"

	"github.com/ollama/ollama/envconfig"
)

func main() {
	for _, host := range []string{
		"",
		"myserver",
		"myserver:9000",
		"http://myserver",
		"https://myserver",
		"http://myserver:11434",
		"192.168.1.20",
	} {
		os.Setenv("OLLAMA_HOST", host)
		fmt.Printf("OLLAMA_HOST=%-24q ->  %s\n", host, envconfig.Host())
	}
}

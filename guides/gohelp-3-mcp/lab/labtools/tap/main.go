// tap: sits between a client and a server and prints every line that goes by.
//
//	tap [-m] <server command...>   (the client talks to tap; tap talks to the server)
//
// Lines the client sends are shown as "-->", lines the server writes to stdout as "<--",
// and lines the server writes to stderr as "err". Everything is passed on untouched.
// With -m each JSON-RPC message is summarised on one short line instead of printed whole.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
)

var (
	mu    sync.Mutex
	brief bool
)

func show(prefix, line string) {
	mu.Lock()
	defer mu.Unlock()
	if brief && prefix != "err" {
		line = summarise(line)
	}
	fmt.Fprintf(os.Stderr, "%s %s\n", prefix, line)
}

// summarise turns one JSON-RPC line into "tools/call go_doc (id 2)", "result (id 2)" and so on.
func summarise(line string) string {
	var m struct {
		ID     any    `json:"id"`
		Method string `json:"method"`
		Params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
			RequestID any             `json:"requestId"`
			Reason    string          `json:"reason"`
		} `json:"params"`
		Result *struct {
			IsError bool `json:"isError"`
		} `json:"result"`
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		return "(not JSON) " + line
	}
	switch {
	case m.Method == "notifications/cancelled":
		return fmt.Sprintf("%s (request %v, %q)", m.Method, m.Params.RequestID, m.Params.Reason)
	case m.Method != "" && m.Params.Name != "":
		return fmt.Sprintf("%s %s %s (id %v)", m.Method, m.Params.Name, m.Params.Arguments, m.ID)
	case m.Method != "":
		return fmt.Sprintf("%s (id %v)", m.Method, m.ID)
	case m.Error != nil:
		return fmt.Sprintf("error %d %q (id %v)", m.Error.Code, m.Error.Message, m.ID)
	case m.Result != nil && m.Result.IsError:
		return fmt.Sprintf("result with isError: true (id %v)", m.ID)
	default:
		return fmt.Sprintf("result (id %v)", m.ID)
	}
}

func pump(prefix string, from io.Reader, to io.Writer) {
	r := bufio.NewReader(from)
	for {
		line, err := r.ReadString('\n')
		if line != "" {
			show(prefix, trim(line))
			io.WriteString(to, line)
		}
		if err != nil {
			return
		}
	}
}

func trim(s string) string {
	if n := len(s); n > 0 && s[n-1] == '\n' {
		return s[:n-1]
	}
	return s
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "-m" {
		brief, args = true, args[1:]
	}
	cmd := exec.Command(args[0], args[1:]...)
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	errPipe, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); pump("<--", out, os.Stdout) }()
	go func() { defer wg.Done(); pump("err", errPipe, io.Discard) }()
	go func() { pump("-->", os.Stdin, in); in.Close() }()
	wg.Wait()
	cmd.Wait()
}

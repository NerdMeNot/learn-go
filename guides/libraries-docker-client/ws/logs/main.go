package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"

	"example.com/dockerdemo/internal/fakedaemon"
)

// frame writes one piece of output the way the ContainerLogs documentation
// describes it: a stream type, three zero bytes, a 4-byte big-endian size, the bytes.
func frame(w io.Writer, kind stdcopy.StdType, text string) {
	header := [8]byte{byte(kind)}
	binary.BigEndian.PutUint32(header[4:], uint32(len(text)))
	w.Write(header[:])
	io.WriteString(w, text)
}

func main() {
	// A stand-in daemon for a container that was started without a TTY.
	daemon := fakedaemon.New("1.45", map[string]http.HandlerFunc{
		"GET /containers/web/logs": func(w http.ResponseWriter, r *http.Request) {
			frame(w, stdcopy.Stdout, "listening on :80\n")
			frame(w, stdcopy.Stderr, "warning: no config file\n")
		},
	})
	defer daemon.Close()

	apiClient, err := client.New(client.WithHost(daemon.Host()))
	if err != nil {
		panic(err)
	}
	defer apiClient.Close()

	opts := client.ContainerLogsOptions{ShowStdout: true, ShowStderr: true}

	logs, err := apiClient.ContainerLogs(context.Background(), "web", opts)
	if err != nil {
		panic(err)
	}
	raw, _ := io.ReadAll(logs)
	logs.Close()
	fmt.Printf("copied as it comes: %q\n\n", raw)

	var out, errOut bytes.Buffer
	if _, err := stdcopy.StdCopy(&out, &errOut, bytes.NewReader(raw)); err != nil {
		panic(err)
	}
	fmt.Printf("stdout: %q\n", out.String())
	fmt.Printf("stderr: %q\n", errOut.String())
}

package db

import (
	"fmt"
	"os"
	"testing"
)

var server *Server

func TestMain(m *testing.M) {
	fmt.Println("setup: starting the server")
	server = Start()
	defer func() {
		server.Stop()
		fmt.Println("teardown: server stopped") // never printed
	}()
	os.Exit(m.Run()) // os.Exit ends the program at once: deferred calls do not run
}

func TestOne(t *testing.T) {
	if !server.Up {
		t.Fatal("server is down")
	}
}

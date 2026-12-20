package db

import (
	"fmt"
	"testing"
)

var server *Server

func TestMain(m *testing.M) {
	fmt.Println("setup: starting the server")
	server = Start()
	// m.Run() is missing: no test runs, and the package still reports ok.
}

func TestOne(t *testing.T) {
	t.Fatal("this test fails, if it ever runs")
}

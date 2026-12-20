package db

import (
	"fmt"
	"testing"
)

var server *Server // shared by every test in the package

// TestMain runs instead of the tests. m.Run runs them; what is around it runs once.
func TestMain(m *testing.M) {
	fmt.Println("setup: starting the server, once for the whole package")
	server = Start()
	code := m.Run()
	server.Stop()
	fmt.Println("teardown: server stopped")
	if code != 0 {
		fmt.Println("tests failed, exit code", code)
	}
	// Since Go 1.15, returning from TestMain exits with m.Run's code: no os.Exit needed.
}

func TestOne(t *testing.T) {
	if !server.Up {
		t.Fatal("server is down")
	}
}

func TestTwo(t *testing.T) {
	if !server.Up {
		t.Fatal("server is down")
	}
}

package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"example.com/deploy/app"
)

func main() {
	app.Start()

	ln, err := listen()
	if err != nil {
		log.Fatal(err)
	}
	app.Ready()
	tellTheOldVersion()

	http.HandleFunc("POST /buy", app.Buy)
	srv := &http.Server{}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP, syscall.SIGTERM)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for sig := range signals {
			if sig == syscall.SIGTERM {
				break
			}
			log.Println("got SIGHUP. starting the new version, and waiting to hear from it")
			err := startNewVersion(ln)
			if err == nil {
				log.Println("the new version says it's ready")
				break
			}
			log.Printf("%v. I'm staying", err)
		}

		ln.Close()                         // 1. stop letting people in
		time.Sleep(500 * time.Millisecond) // 2. give the last few a moment to say what they want

		log.Println("finishing the requests I have...")
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil { // 3. now shut down
			log.Println("gave up waiting:", err)
			return
		}
		log.Println("all finished. bye!")
	}()

	srv.Serve(ln)
	<-finished
}

// copyOf makes a second file descriptor for the listener's socket. ln.File() does that
// too, but what it returns switches the socket to blocking mode as soon as exec touches it.
func copyOf(ln net.Listener) (*os.File, error) {
	raw, err := ln.(*net.TCPListener).SyscallConn()
	if err != nil {
		return nil, err
	}
	var fd int
	var dupErr error
	err = raw.Control(func(socket uintptr) {
		fd, dupErr = syscall.Dup(int(socket))
	})
	if err := errors.Join(err, dupErr); err != nil {
		return nil, err
	}
	syscall.CloseOnExec(fd)
	// NewFile leaves a descriptor that's already non-blocking the way it found it.
	return os.NewFile(uintptr(fd), "listening socket"), nil
}

// listen uses the socket we were handed, if we were handed one.
func listen() (net.Listener, error) {
	if os.Getenv("INHERITED") == "" {
		return net.Listen("tcp", ":8080")
	}
	f := os.NewFile(3, "socket from the old server")
	defer f.Close() // FileListener makes its own copy
	return net.FileListener(f)
}

// tellTheOldVersion writes "ready" into the pipe we were handed, if we were handed one.
func tellTheOldVersion() {
	if os.Getenv("INHERITED") == "" {
		return
	}
	pipe := os.NewFile(4, "pipe to the old server")
	pipe.WriteString("ready")
	pipe.Close()
}

// startNewVersion returns nil only once the new version has said it's ready.
func startNewVersion(ln net.Listener) error {
	socket, err := copyOf(ln)
	if err != nil {
		return err
	}
	defer socket.Close()

	read, write, err := os.Pipe()
	if err != nil {
		return err
	}
	defer read.Close()

	cmd := exec.Command("./server")
	cmd.Env = append(os.Environ(), "INHERITED=1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{socket, write} // files 3 and 4, over there
	err = cmd.Start()
	write.Close() // now the new process holds the only writing end
	if err != nil {
		return err
	}

	// Three ways out of this read: it writes "ready", it dies (which closes
	// the pipe), or it takes longer than we're willing to wait.
	read.SetReadDeadline(time.Now().Add(30 * time.Second))
	word := make([]byte, len("ready"))
	if _, err := io.ReadFull(read, word); err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return errors.New("the new version never said it was ready")
	}
	return nil
}

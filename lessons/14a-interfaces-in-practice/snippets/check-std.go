package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

// Each pair of assignments proves that the standard interface has exactly
// the methods the lesson's table lists: no more (first line), no fewer
// (second line).
var (
	_ interface{ Read([]byte) (int, error) } = io.Reader(nil)
	_ io.Reader                              = interface{ Read([]byte) (int, error) }(nil)

	_ interface{ Write([]byte) (int, error) } = io.Writer(nil)
	_ io.Writer                               = interface{ Write([]byte) (int, error) }(nil)

	_ interface{ Close() error } = io.Closer(nil)
	_ io.Closer                  = interface{ Close() error }(nil)

	_ interface {
		io.Reader
		io.Writer
		io.Closer
	} = io.ReadWriteCloser(nil)
	_ io.ReadWriteCloser = interface {
		io.Reader
		io.Writer
		io.Closer
	}(nil)

	_ interface{ String() string } = fmt.Stringer(nil)
	_ fmt.Stringer                 = interface{ String() string }(nil)

	_ interface{ Error() string } = error(nil)
	_ error                       = interface{ Error() string }(nil)

	_ interface {
		Len() int
		Less(i, j int) bool
		Swap(i, j int)
	} = sort.Interface(nil)
	_ sort.Interface = interface {
		Len() int
		Less(i, j int) bool
		Swap(i, j int)
	}(nil)

	_ interface {
		ServeHTTP(http.ResponseWriter, *http.Request)
	} = http.Handler(nil)
	_ http.Handler = interface {
		ServeHTTP(http.ResponseWriter, *http.Request)
	}(nil)

	_ interface {
		Deadline() (time.Time, bool)
		Done() <-chan struct{}
		Err() error
		Value(key any) any
	} = context.Context(nil)
	_ context.Context = interface {
		Deadline() (time.Time, bool)
		Done() <-chan struct{}
		Err() error
		Value(key any) any
	}(nil)

	_ interface {
		WriteTo(io.Writer) (int64, error)
	} = io.WriterTo(nil)
	_ io.WriterTo = interface {
		WriteTo(io.Writer) (int64, error)
	}(nil)

	_ interface{ Flush() } = http.Flusher(nil)
	_ http.Flusher         = interface{ Flush() }(nil)
)

func main() { fmt.Println("every interface has the methods the table lists") }

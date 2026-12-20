package main

import (
	"context"
	"fmt"

	"example.com/notes/kitex_gen/notes"
	"example.com/notes/kitex_gen/notes/noteservice"
)

type handler struct{}

func (handler) Get(ctx context.Context, req *notes.GetRequest) (*notes.Note, error) {
	return &notes.Note{Id: req.Id}, nil
}

func main() {
	noteservice.NewServer(handler{}) // a value, not &handler{}
	fmt.Println("server built")
}

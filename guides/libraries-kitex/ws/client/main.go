package main

import (
	"context"
	"fmt"
	"time"

	"example.com/notes/kitex_gen/notes"
	"example.com/notes/kitex_gen/notes/noteservice"
	"github.com/cloudwego/kitex/client"
)

func main() {
	cli := noteservice.MustNewClient("notes",
		client.WithHostPorts("127.0.0.1:8888"),
		client.WithRPCTimeout(time.Second),
	)

	for _, id := range []int64{1, 99} {
		note, err := cli.Get(context.Background(), &notes.GetRequest{Id: id})
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Printf("note %d: %s\n", note.Id, note.Text)
	}
}

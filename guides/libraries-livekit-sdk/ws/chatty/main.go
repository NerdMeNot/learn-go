package main

import (
	"fmt"

	lksdk "github.com/livekit/server-sdk-go/v2"
)

func main() {
	// No SetLogger call: this is what you get out of the box.
	room, err := lksdk.ConnectToRoom("ws://127.0.0.1:7880", lksdk.ConnectInfo{
		APIKey:              "devkey", // the dev server's built-in key and secret
		APISecret:           "secret",
		RoomName:            "standup",
		ParticipantIdentity: "bot",
	}, lksdk.NewRoomCallback())
	if err != nil {
		panic(err)
	}
	room.Disconnect()
	fmt.Println("joined and left")
}

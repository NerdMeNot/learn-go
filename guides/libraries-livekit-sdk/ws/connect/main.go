package main

import (
	"fmt"
	"net"
	"time"

	"github.com/livekit/protocol/logger"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

func try(label, url, secret string) {
	start := time.Now()
	room, err := lksdk.ConnectToRoom(url, lksdk.ConnectInfo{
		APIKey:              "devkey",
		APISecret:           secret,
		RoomName:            "standup",
		ParticipantIdentity: "bot",
	}, lksdk.NewRoomCallback())
	fmt.Printf("%s\n  err=%v\n  took %v\n\n", label, err, time.Since(start).Round(time.Second))
	if room != nil {
		room.Disconnect()
	}
}

func main() {
	lksdk.SetLogger(logger.GetDiscardLogger())
	// A port with nothing listening on it.
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	dead := l.Addr().String()
	l.Close()

	try("nothing listening", "ws://"+dead, "secret")
	try("the server is there, the secret is wrong", "ws://127.0.0.1:7880", "not-the-secret")
}

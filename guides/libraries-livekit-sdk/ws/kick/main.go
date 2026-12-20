package main

import (
	"context"
	"fmt"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/logger"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

const (
	hostURL   = "ws://127.0.0.1:7880"
	apiKey    = "devkey" // the dev server's built-in key and secret
	apiSecret = "secret"
)

func main() {
	lksdk.SetLogger(logger.GetDiscardLogger())
	ctx := context.Background()
	api, err := lksdk.NewLiveKitAPI(lksdk.WithURL(hostURL), lksdk.WithAPIKey(apiKey, apiSecret))
	if err != nil {
		panic(err)
	}

	// The default lifetime, as in the first example: no SetValidFor.
	token, err := auth.NewAccessToken(apiKey, apiSecret).
		SetIdentity("troll").
		SetVideoGrant(&auth.VideoGrant{RoomJoin: true, Room: "town-hall"}).
		ToJWT()
	if err != nil {
		panic(err)
	}

	left := make(chan struct{})
	cb := lksdk.NewRoomCallback()
	cb.OnDisconnected = func() { close(left) }
	room, err := lksdk.ConnectToRoomWithToken(hostURL, token, cb)
	if err != nil {
		panic(err)
	}
	fmt.Println("troll joined")

	_, err = api.Room().RemoveParticipant(ctx, &livekit.RoomParticipantIdentity{Room: "town-hall", Identity: "troll"})
	fmt.Println("RemoveParticipant, err =", err)
	<-left
	fmt.Println("troll was disconnected")

	// The same token, a moment later.
	room, err = lksdk.ConnectToRoomWithToken(hostURL, token, lksdk.NewRoomCallback())
	if err != nil {
		fmt.Println("troll tried to rejoin:", err)
		return
	}
	defer room.Disconnect()
	fmt.Println("troll rejoined with the same token")
}

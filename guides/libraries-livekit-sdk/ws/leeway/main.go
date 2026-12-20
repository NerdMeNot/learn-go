package main

import (
	"fmt"
	"time"

	"github.com/livekit/protocol/auth"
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
	token, err := auth.NewAccessToken(apiKey, apiSecret).
		SetIdentity("late").
		SetVideoGrant(&auth.VideoGrant{RoomJoin: true, Room: "late-night"}).
		SetValidFor(time.Second).
		ToJWT()
	if err != nil {
		panic(err)
	}
	minted := time.Now()

	for _, wait := range []time.Duration{0, 5 * time.Second, 65 * time.Second} {
		time.Sleep(wait - time.Since(minted))
		room, err := lksdk.ConnectToRoomWithToken(hostURL, token, lksdk.NewRoomCallback())
		age := time.Since(minted).Round(time.Second)
		if err != nil {
			fmt.Printf("token minted %v ago, valid for 1s: %v\n", age, err)
			continue
		}
		fmt.Printf("token minted %v ago, valid for 1s: joined\n", age)
		room.Disconnect()
	}
}

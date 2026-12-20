package main

import (
	"context"
	"fmt"
	"time"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/logger"
	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/pion/webrtc/v4"
)

const (
	hostURL   = "ws://127.0.0.1:7880"
	apiKey    = "devkey" // the dev server's built-in key and secret
	apiSecret = "secret"
)

func try(api *lksdk.LiveKitAPI, label, identity string, grant *auth.VideoGrant) {
	token, err := auth.NewAccessToken(apiKey, apiSecret).SetIdentity(identity).SetVideoGrant(grant).ToJWT()
	if err != nil {
		panic(err)
	}
	room, err := lksdk.ConnectToRoomWithToken(hostURL, token, lksdk.NewRoomCallback())
	if err != nil {
		panic(err)
	}
	defer room.Disconnect()

	mic, err := lksdk.NewLocalTrack(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypePCMU, ClockRate: 8000, Channels: 1})
	if err != nil {
		panic(err)
	}
	start := time.Now()
	_, err = room.LocalParticipant.PublishTrack(mic, &lksdk.TrackPublicationOptions{Name: "mic"})
	fmt.Printf("%s\n  PublishTrack: err=%v (after %v)\n", label, err, time.Since(start).Round(time.Second))

	p, err := api.Room().GetParticipant(context.Background(), &livekit.RoomParticipantIdentity{Room: "town-hall", Identity: identity})
	if err != nil {
		panic(err)
	}
	fmt.Printf("  the server says canPublish=%v, canSubscribe=%v\n\n", p.Permission.CanPublish, p.Permission.CanSubscribe)
}

func main() {
	lksdk.SetLogger(logger.GetDiscardLogger())
	api, err := lksdk.NewLiveKitAPI(lksdk.WithURL(hostURL), lksdk.WithAPIKey(apiKey, apiSecret))
	if err != nil {
		panic(err)
	}

	// Only what the page's first example had: join this room.
	try(api, "join, and nothing about publishing", "ana", &auth.VideoGrant{RoomJoin: true, Room: "town-hall"})

	// The same, with publishing switched off.
	viewer := &auth.VideoGrant{RoomJoin: true, Room: "town-hall"}
	viewer.SetCanPublish(false)
	try(api, "join, with SetCanPublish(false)", "ben", viewer)
}

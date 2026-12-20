package main

import (
	"context"
	"fmt"
	"time"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/logger"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

const (
	hostURL = "ws://127.0.0.1:7880"
	// The key and secret a LiveKit server in dev mode makes up for itself.
	apiKey    = "devkey"
	apiSecret = "secret"
)

func main() {
	lksdk.SetLogger(logger.GetDiscardLogger())
	ctx := context.Background()
	api, err := lksdk.NewLiveKitAPI(lksdk.WithURL(hostURL), lksdk.WithAPIKey(apiKey, apiSecret))
	if err != nil {
		panic(err)
	}

	room, err := api.Room().CreateRoom(ctx, &livekit.CreateRoomRequest{Name: "standup", EmptyTimeout: 60})
	if err != nil {
		panic(err)
	}
	fmt.Printf("created room %q, empty timeout %ds\n", room.Name, room.EmptyTimeout)

	// A bot joins the room. It will hear about anybody who arrives after it.
	arrived := make(chan string, 1)
	cb := lksdk.NewRoomCallback()
	cb.OnParticipantConnected = func(p *lksdk.RemoteParticipant) { arrived <- p.Identity() }
	bot, err := lksdk.ConnectToRoom(hostURL, lksdk.ConnectInfo{
		APIKey: apiKey, APISecret: apiSecret,
		RoomName: "standup", ParticipantIdentity: "notetaker",
	}, cb)
	if err != nil {
		panic(err)
	}
	defer bot.Disconnect()

	// Your web server would sign this for Maya's browser. Here a second Go
	// participant plays the browser and joins with the token.
	token, err := auth.NewAccessToken(apiKey, apiSecret).
		SetIdentity("maya").
		SetVideoGrant(&auth.VideoGrant{RoomJoin: true, Room: "standup"}).
		SetValidFor(10 * time.Minute).
		ToJWT()
	if err != nil {
		panic(err)
	}
	maya, err := lksdk.ConnectToRoomWithToken(hostURL, token, lksdk.NewRoomCallback())
	if err != nil {
		panic(err)
	}
	defer maya.Disconnect()
	fmt.Printf("%s saw %s arrive\n", bot.LocalParticipant.Identity(), <-arrived)

	// Ask the server who is in the room.
	list, err := api.Room().ListParticipants(ctx, &livekit.ListParticipantsRequest{Room: "standup"})
	if err != nil {
		panic(err)
	}
	for _, p := range list.Participants {
		fmt.Printf("in the room: %-10s %v\n", p.Identity, p.State)
	}

	if _, err := api.Room().DeleteRoom(ctx, &livekit.DeleteRoomRequest{Room: "standup"}); err != nil {
		panic(err)
	}
	rooms, _ := api.Room().ListRooms(ctx, &livekit.ListRoomsRequest{})
	fmt.Println("rooms left after DeleteRoom:", len(rooms.Rooms))
}

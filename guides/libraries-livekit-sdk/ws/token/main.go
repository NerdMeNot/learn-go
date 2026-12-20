package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/livekit/protocol/auth"
)

// These are made-up credentials, not real ones.
const (
	apiKey    = "example-key"
	apiSecret = "example-secret-that-is-long-enough-to-sign-with"
)

// show prints what a token says. It never looks at the secret: a JWT is
// signed, not encrypted, so anybody holding it can read the claims.
func show(label string, at *auth.AccessToken) {
	jwt, err := at.ToJWT()
	if err != nil {
		fmt.Println(label, "error:", err)
		return
	}
	payload, _ := base64.RawURLEncoding.DecodeString(strings.Split(jwt, ".")[1])
	var claims map[string]any
	json.Unmarshal(payload, &claims)

	exp, iat := claims["exp"].(float64), claims["iat"].(float64)
	valid := time.Duration(exp-iat) * time.Second
	for _, k := range []string{"exp", "iat", "nbf"} {
		delete(claims, k)
	}
	out, _ := json.Marshal(claims)
	fmt.Printf("%s\n  valid for %v\n  %s\n\n", label, valid, out)
}

func main() {
	join := func() *auth.VideoGrant { return &auth.VideoGrant{RoomJoin: true, Room: "standup"} }

	show("1. join a room, nothing else",
		auth.NewAccessToken(apiKey, apiSecret).SetIdentity("maya").SetVideoGrant(join()))

	viewer := join()
	viewer.SetCanPublish(false)
	show("2. the same, with SetCanPublish(false)",
		auth.NewAccessToken(apiKey, apiSecret).SetIdentity("sam").SetVideoGrant(viewer))

	show("3. the same as 1, valid for ten minutes",
		auth.NewAccessToken(apiKey, apiSecret).SetIdentity("maya").SetVideoGrant(join()).SetValidFor(10*time.Minute))

	show("4. no identity, no room, no grant",
		auth.NewAccessToken(apiKey, apiSecret))
}

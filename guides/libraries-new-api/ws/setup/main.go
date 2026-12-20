// setup does what you would otherwise click through in New API's web console:
// create the administrator, log in, add channels (the providers behind the gateway)
// and tokens (the keys your apps use), and save those keys to keys.json.
// With -report it prints what each token has left. With -retry it changes RetryTimes.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const base = "http://localhost:3000"

func main() {
	channels := flag.String("channels", "", "name=port:priority, comma separated")
	tokens := flag.String("tokens", "", "name=quota, comma separated")
	models := flag.String("models", "gpt-4o-mini", "models every channel serves")
	retry := flag.String("retry", "", "set the RetryTimes option")
	report := flag.Bool("report", false, "print what each token has left")
	flag.Parse()

	// The first run creates the administrator. Later runs find it already there.
	call("", "POST", "/api/setup", map[string]any{
		"username": "admin", "password": "correct-horse-1", "confirmPassword": "correct-horse-1",
	}, nil)
	var login struct{ Data struct{ Access_token string } }
	call("", "POST", "/api/user/login", map[string]any{"username": "admin", "password": "correct-horse-1"}, &login)
	jwt := login.Data.Access_token

	if *retry != "" {
		call(jwt, "PUT", "/api/option/", map[string]any{"key": "RetryTimes", "value": *retry}, nil)
		fmt.Println("RetryTimes is now", *retry)
	}
	for _, c := range split(*channels) {
		name, rest, _ := strings.Cut(c, "=")
		port, priority, _ := strings.Cut(rest, ":")
		call(jwt, "POST", "/api/channel/", map[string]any{"mode": "single", "channel": map[string]any{
			"type": 1, "name": name, "key": "sk-fake-" + name, "status": 1, "group": "default",
			"base_url": "http://127.0.0.1:" + port, "models": *models, "priority": atoi(priority),
		}}, nil)
		fmt.Printf("channel %s -> :%s (priority %s)\n", name, port, priority)
	}
	for _, t := range split(*tokens) {
		name, quota, _ := strings.Cut(t, "=")
		call(jwt, "POST", "/api/token/", map[string]any{
			"name": name, "remain_quota": atoi(quota), "expired_time": -1, "group": "default",
		}, nil)
	}

	var list struct {
		Data struct {
			Items []struct {
				Id           int
				Name         string
				Remain_quota int
				Used_quota   int
			}
		}
	}
	call(jwt, "GET", "/api/token/?p=1&page_size=50", nil, &list)
	if *report {
		time.Sleep(2 * time.Second) // the counters are updated a moment after the answer
		for _, t := range list.Data.Items {
			fmt.Printf("token %-6s used %d, left %d\n", t.Name, t.Used_quota, t.Remain_quota)
		}
		return
	}
	keys := map[string]string{}
	for _, t := range list.Data.Items {
		var k struct{ Data struct{ Key string } }
		call(jwt, "POST", fmt.Sprintf("/api/token/%d/key", t.Id), nil, &k)
		keys[t.Name] = "sk-" + k.Data.Key
	}
	out, _ := json.Marshal(keys)
	os.WriteFile("keys.json", out, 0o600)
	if *tokens != "" {
		fmt.Printf("%d token(s) saved to keys.json\n", len(keys))
	}
}

func call(jwt, method, path string, in, out any) {
	var body bytes.Buffer
	if in != nil {
		json.NewEncoder(&body).Encode(in)
	}
	req, _ := http.NewRequest(method, base+path, &body)
	req.Header.Set("Content-Type", "application/json")
	if jwt != "" {
		req.Header.Set("Authorization", "Bearer "+jwt)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		json.NewDecoder(res.Body).Decode(out)
	}
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

func atoi(s string) int {
	var n int
	fmt.Sscan(s, &n)
	return n
}

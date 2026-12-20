// admin does the few things you would otherwise click in One API's web page.
//
//	admin channel <name> <port> <priority>   add a provider that lives on localhost:<port>
//	admin option <Key> <value>               change a setting
//	admin login                              log in as the user a fresh install starts with
//	admin logs                               count the answers One API logged, per channel
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
)

const base = "http://localhost:3000"

func main() {
	args := os.Args[1:]
	switch {
	case len(args) == 4 && args[0] == "channel":
		port, priority := args[2], args[3]
		p, _ := strconv.Atoi(priority)
		send("POST", "/api/channel/", map[string]any{
			"name":     args[1],
			"type":     1, // an OpenAI channel
			"key":      "sk-not-a-real-key",
			"base_url": "http://127.0.0.1:" + port,
			"models":   "small",
			"group":    "default",
			"priority": p,
		})
	case len(args) == 3 && args[0] == "option":
		send("PUT", "/api/option/", map[string]any{"key": args[1], "value": args[2]})
	case len(args) == 1 && args[0] == "login":
		login()
	case len(args) == 1 && args[0] == "logs":
		logs()
	default:
		fmt.Println("usage: admin channel <name> <port> <priority> | option <Key> <value> | login | logs")
		os.Exit(2)
	}
}

func send(method, path string, body any) {
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, base+path, bytes.NewReader(data))
	req.Header.Set("Authorization", "demoadmin")
	req.Header.Set("Content-Type", "application/json")
	show(http.DefaultClient.Do(req))
}

func login() {
	body := `{"username": "root", "password": "123456"}`
	show(http.Post(base+"/api/user/login", "application/json", bytes.NewReader([]byte(body))))
}

// logs counts the "consume" entries in One API's log, which is where it writes down who answered.
func logs() {
	var channels struct{ Data []struct{ Id int; Name string } }
	get("/api/channel/?p=0", &channels)
	names := map[int]string{}
	for _, c := range channels.Data {
		names[c.Id] = c.Name
	}

	counts := map[string]int{}
	for page := 0; page < 20; page++ { // the log comes ten entries at a time
		var entries struct{ Data []struct{ Type, Channel int } }
		get(fmt.Sprintf("/api/log/?p=%d", page), &entries)
		if len(entries.Data) == 0 {
			break
		}
		for _, e := range entries.Data {
			if e.Type == 2 { // a request that was answered
				counts[names[e.Channel]]++
			}
		}
	}
	for _, c := range channels.Data {
		fmt.Printf("%-8s answered %d\n", c.Name, counts[c.Name])
	}
}

func get(path string, into any) {
	req, _ := http.NewRequest("GET", base+path, nil)
	req.Header.Set("Authorization", "demoadmin")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer res.Body.Close()
	json.NewDecoder(res.Body).Decode(into)
}

func show(res *http.Response, err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	var r struct {
		Success bool
		Message string
	}
	json.Unmarshal(out, &r)
	fmt.Printf("success=%v message=%q\n", r.Success, r.Message)
}

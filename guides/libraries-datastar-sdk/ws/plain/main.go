package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"

	"github.com/starfederation/datastar-go/datastar"
)

// withSDK answers with the Datastar SDK.
func withSDK(w http.ResponseWriter, r *http.Request) {
	sse := datastar.NewSSE(w, r)
	sse.PatchElements(`<div id="status">deployed</div>`)
	sse.MarshalAndPatchSignals(map[string]any{"done": true})
}

// byHand writes the same two events with nothing but net/http.
func byHand(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)

	fmt.Fprint(w, "event: datastar-patch-elements\n")
	fmt.Fprint(w, "data: elements <div id=\"status\">deployed</div>\n\n")
	rc.Flush()

	fmt.Fprint(w, "event: datastar-patch-signals\n")
	fmt.Fprint(w, "data: signals {\"done\":true}\n\n")
	rc.Flush()
}

func fetch(h http.HandlerFunc) []byte {
	srv := httptest.NewServer(h)
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return body
}

// events reads a stream the way the SSE specification says a browser does: a blank line
// ends an event, and a blank line with nothing collected before it ends nothing.
func events(stream []byte) []string {
	var out, data []string
	var kind string
	sc := bufio.NewScanner(bytes.NewReader(stream))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "":
			if len(data) > 0 {
				out = append(out, kind+" | "+strings.Join(data, " | "))
			}
			kind, data = "", nil
		case strings.HasPrefix(line, "event: "):
			kind = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data = append(data, strings.TrimPrefix(line, "data: "))
		}
	}
	return out
}

func main() {
	sdk := fetch(withSDK)
	hand := fetch(byHand)
	fmt.Print(string(hand))
	fmt.Println("bytes from the SDK:", len(sdk))
	fmt.Println("bytes by hand:", len(hand))
	fmt.Println("same bytes:", bytes.Equal(sdk, hand))
	fmt.Println("same events:", reflect.DeepEqual(events(sdk), events(hand)))
}

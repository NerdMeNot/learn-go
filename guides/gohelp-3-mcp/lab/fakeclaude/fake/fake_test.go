package fake

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBuiltinsLoad(t *testing.T) {
	for _, name := range Builtins() {
		sc, err := Builtin(name)
		if err != nil || len(sc.Turns) == 0 {
			t.Errorf("%s: %v (%d turns)", name, err, len(sc.Turns))
		}
	}
}

func TestScenarioTyposAreErrors(t *testing.T) {
	if _, err := parse([]byte(`{"turns":[{"txet":"hi"}]}`), "x"); err == nil {
		t.Error("an unknown field was accepted")
	}
}

func TestScript(t *testing.T) {
	sc, err := Script("ok,429:2!,529,midstream")
	if err != nil || len(sc.Turns) != 4 {
		t.Fatalf("%v %v", sc, err)
	}
	if f := sc.Turns[1].Fault; f.Kind != "rate_limit" || f.RetryAfter != 2 || !f.Enforce {
		t.Errorf("%+v", f)
	}
	if _, err := Script("nonsense"); err == nil {
		t.Error("accepted a step it does not know")
	}
}

func TestCheckMessages(t *testing.T) {
	msg := func(role, content string) Message { return Message{role, json.RawMessage(content)} }
	use := `[{"type":"tool_use","id":"t1","name":"x","input":{}}]`
	res := `[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]`
	tests := []struct {
		name string
		msgs []Message
		bad  string // substring of the complaint; "" means fine
	}{
		{"plain", []Message{msg("user", `"hi"`)}, ""},
		{"answered", []Message{msg("user", `"q"`), msg("assistant", use), msg("user", res)}, ""},
		{"unanswered at the end", []Message{msg("user", `"q"`), msg("assistant", use)}, "tool_use"},
		{"not answered by the next message", []Message{msg("user", `"q"`), msg("assistant", use), msg("user", `"something else"`)}, "without `tool_result`"},
		{"result with nothing to answer", []Message{msg("user", res)}, "unexpected `tool_use_id`"},
		{"text before the result", []Message{msg("user", `"q"`), msg("assistant", use), msg("user", `[{"type":"text","text":"x"},{"type":"tool_result","tool_use_id":"t1","content":"ok"}]`)}, "must come before"},
		{"ends with assistant", []Message{msg("user", `"q"`), msg("assistant", `[{"type":"text","text":"x"}]`)}, "last message"},
	}
	for _, tt := range tests {
		got := checkMessages(tt.msgs)
		if (tt.bad == "") != (got == "") || !strings.Contains(got, tt.bad) {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.bad)
		}
	}
}

func post(t *testing.T, url, body string, headers map[string]string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("POST", url+"/v1/messages", strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestWireRules(t *testing.T) {
	srv := New(Scenario{Turns: []Turn{Say("hi")}, RepeatLast: true})
	ts := httptest.NewServer(srv)
	defer ts.Close()
	auth := map[string]string{"authorization": "Bearer k", "anthropic-version": Version}
	ok := `{"model":"m","max_tokens":5,"messages":[{"role":"user","content":"hi"}]}`

	if r, _ := post(t, ts.URL, ok, map[string]string{"anthropic-version": Version}); r.StatusCode != 401 {
		t.Errorf("no credential: %d", r.StatusCode)
	}
	if r, _ := post(t, ts.URL, ok, map[string]string{"x-api-key": "k"}); r.StatusCode != 400 {
		t.Errorf("no anthropic-version: %d", r.StatusCode)
	}
	if r, body := post(t, ts.URL, strings.Replace(ok, `"max_tokens":5`, `"max_tokens":5,"temperature":0`, 1), auth); r.StatusCode != 400 || !strings.Contains(body, "temperature") {
		t.Errorf("temperature: %d %s", r.StatusCode, body)
	}
	r, body := post(t, ts.URL, ok, auth)
	if r.StatusCode != 200 || !strings.Contains(body, `"stop_reason":"end_turn"`) || r.Header.Get("request-id") == "" {
		t.Errorf("%d %s", r.StatusCode, body)
	}
}

func TestExpect(t *testing.T) {
	two := 2
	srv := New(Scenario{Turns: []Turn{{Text: "x", Expect: &Expect{Messages: &two, LastMessageContains: "needle", ToolsOffered: []string{"read_file"}}}}})
	ts := httptest.NewServer(srv)
	defer ts.Close()
	auth := map[string]string{"authorization": "Bearer k", "anthropic-version": Version}
	r, body := post(t, ts.URL, `{"model":"m","max_tokens":5,"messages":[{"role":"user","content":"hay"}]}`, auth)
	if r.StatusCode != 400 || !strings.Contains(body, "expectation failed") {
		t.Errorf("%d %s", r.StatusCode, body)
	}
}

// A POST that creates something, retried because the answer was lost: the thing is made twice, unless the
// request carries an Idempotency-Key and the server remembers it. (Messages calls are not like this: a
// duplicate costs tokens, nothing more. This is the shape of the other kind.)
func TestRetryingAPostThatCreatesSomething(t *testing.T) {
	post := func(url, key string) (int, error) {
		req, _ := http.NewRequest("POST", url+"/v1/things", strings.NewReader(`{}`))
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, err
		}
		res.Body.Close()
		return res.StatusCode, nil
	}
	sc, _ := Script("lose,ok")
	for _, tt := range []struct {
		name, key string
		want      int
	}{{"naive retry", "", 2}, {"with an idempotency key", "order-42", 1}} {
		srv := New(sc)
		ts := httptest.NewServer(srv)
		if _, err := post(ts.URL, tt.key); err == nil {
			t.Fatal("the first answer should have been lost")
		}
		if code, err := post(ts.URL, tt.key); err != nil || code != 200 {
			t.Fatalf("the retry: %d %v", code, err)
		}
		ts.Close()
		if srv.Things() != tt.want {
			t.Errorf("%s: %d things were created, want %d", tt.name, srv.Things(), tt.want)
		}
	}
}
